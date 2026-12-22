// Package server provides HTTP router composition and graceful server lifecycle management.
package server

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/handlers"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/problem"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/academics"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/admin"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/attendance"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/clubs"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/dashboard"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/eventforms"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/eventresults"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/events"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/fielddefs"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/notifications"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/policies"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/projects"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/registrations"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/sse"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/students"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/teams"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/tekron"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/users"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
	"github.com/nst-sdc/nst--events/services/backend/internal/realtime"
)

// ReadinessChecker abstracts database readiness checks for /ready.
type ReadinessChecker interface {
	Liveness() error
	ReadinessAppPool(ctx context.Context) error
}

// RouterDeps bundles explicit dependencies for the API HTTP router.
type RouterDeps struct {
	Config         config.Config
	Logger         *slog.Logger
	Metrics        *observability.Metrics
	Health         ReadinessChecker
	RealtimeHealth func() error
	RateLimiter    middleware.RateLimiter
	Pool           *database.AppPool
	AuthService    *auth.Service
	SSEHub         *realtime.Hub
	TekronMailer   *tekron.Mailer
}

// ValidateRouterDeps enforces production safety invariants before serving traffic.
// Specifically, NoopRateLimiter is rejected in NODE_ENV=production.
func ValidateRouterDeps(deps RouterDeps) error {
	if deps.Config.NodeEnv == "production" && middleware.IsNoopRateLimiter(deps.RateLimiter) {
		return errors.New("server: [STARTUP_VALIDATION_FAILED] production requires a configured non-noop RateLimiter")
	}
	return nil
}

// NewRouter constructs the Chi router with the Phase C middleware pipeline and operational endpoints.
func NewRouter(deps RouterDeps) http.Handler {
	if err := ValidateRouterDeps(deps); err != nil {
		panic(err.Error())
	}
	r := chi.NewRouter()

	r.Use(middleware.Recover(deps.Logger))
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CORS(deps.Config.AllowedOrigins))
	r.Use(middleware.RequestID)
	r.Use(middleware.RequestLoggerAndMetrics(deps.Logger, deps.Metrics))
	r.Use(middleware.RouteLimits)
	r.Use(middleware.AppVersion(deps.Config.MinAppVersion, deps.Config.AllowedOrigins))

	if deps.RateLimiter != nil {
		r.Use(deps.RateLimiter.Middleware("general"))
	}

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		problem.Write(w, problem.Details{
			Type:   "https://api.nstsdc.org/errors/not-found",
			Title:  "Not Found",
			Status: http.StatusNotFound,
			Detail: "The requested endpoint does not exist.",
			Code:   "NOT_FOUND",
		})
	})

	r.Get("/health", handleHealth(deps.Health))
	r.Get("/ready", handleReady(deps.Health, deps.RealtimeHealth))
	r.Get("/metrics", handleMetrics(deps.Config, deps.Metrics))

	if deps.AuthService != nil {
		authHandler := handlers.NewAuthHandler(deps.AuthService, deps.Config, deps.Logger)
		r.Route("/auth", func(ar chi.Router) {
			ar.Mount("/", authHandler.Routes())
		})

		if deps.Pool != nil {
			authn := middleware.Authenticate(deps.AuthService, deps.Logger)
			optAuthn := middleware.OptionalAuthenticate(deps.AuthService, deps.Logger)
			authz := middleware.NewAuthorizer(deps.Pool, deps.Logger)

			// Phase E: Users (DEC-07 retained /users/* compatibility alongside /v1/users/*)
			regHandler := registrations.NewHandler(deps.Pool)
			regHandler.MountUserRoutes(r, authn)
			attHandler := attendance.NewHandler(deps.Pool, deps.Logger, deps.Config.TOTPWindowSeconds)
			attHandler.MountUserRoutes(r, authn)
			usersHandler := users.NewHandler(deps.Pool)
			r.Mount("/users", usersHandler.Routes(authn))
			r.Mount("/v1/users", usersHandler.Routes(authn))

			// Phase E: Clubs
			r.Mount("/clubs", clubs.NewHandler(deps.Pool).Routes(authn, authz))

			// Phase E: Academics, Policies, Field Definitions, Notifications, Dashboard, Students, Projects
			acadHandler := academics.NewHandler(deps.Pool)
			polHandler := policies.NewHandler(deps.Pool)
			projHandler := projects.NewHandler(deps.Pool)
			evHandler := events.NewHandler(deps.Pool)
			evFormsHandler := eventforms.NewHandler(deps.Pool)
			evResultsHandler := eventresults.NewHandler(deps.Pool)
			teamsHandler := teams.NewHandler(deps.Pool)
			adminHandler := admin.NewHandler(deps.Pool)

			r.Route("/v1", func(v1 chi.Router) {
				v1.With(authn).Get("/academic-batches", acadHandler.ListBatches)
				v1.With(authn).Get("/academic-programs", acadHandler.ListPrograms)
				v1.Mount("/policies", polHandler.PublicRoutes())
				v1.Mount("/field-definitions", fielddefs.NewHandler(deps.Pool).Routes(authn))
				v1.Mount("/notifications", notifications.NewHandler(deps.Pool).Routes(authn))
				if deps.SSEHub != nil {
					ticketSigner := sse.NewTicketSigner(deps.Config.JWTSecret)
					sseHandler := sse.NewHandler(
						deps.SSEHub,
						sse.NewAppPoolStore(deps.Pool),
						deps.AuthService,
						sse.Config{
							HeartbeatInterval:    deps.Config.SSEHeartbeatInterval,
							RevalidationInterval: deps.Config.SSERevalidationInterval,
							TicketSigner:         ticketSigner,
						},
						deps.Logger,
						deps.Metrics,
					)
					ticketConsumer := sse.NewPoolTicketConsumer(deps.Pool)
					v1.With(authn).Post("/sse/ticket", sseHandler.IssueTicket)
					v1.Method(http.MethodGet, "/notifications/live", sse.AuthenticateSSEOrTicket(deps.AuthService, ticketSigner, http.HandlerFunc(sseHandler.NotificationsLive), ticketConsumer))
					v1.Method(http.MethodGet, "/events/{id}/live", sse.AuthenticateSSEOrTicket(deps.AuthService, ticketSigner, http.HandlerFunc(sseHandler.EventsLive), ticketConsumer))
				}
				v1.With(authn).Get("/dashboard/summary", dashboard.NewHandler(deps.Pool).Summary)
				v1.Mount("/students", students.NewHandler(deps.Pool).Routes(authn, optAuthn))
				v1.Mount("/projects", projHandler.Routes(authn, optAuthn))

				v1.Route("/events", func(er chi.Router) {
					evHandler.Mount(er, authn, optAuthn, authz)
					evFormsHandler.Mount(er, authn, authz)
					evResultsHandler.Mount(er, authn, optAuthn, authz)
					regHandler.MountEventRoutes(er, authn, authz)
					teamsHandler.MountEventRoutes(er, authn)
					attHandler.MountEventRoutes(er, authn, authz)
				})

				v1.Route("/attendance", func(atr chi.Router) {
					attHandler.MountAttendanceRoutes(atr, authn, authz)
				})

				v1.Route("/teams", func(tr chi.Router) {
					// DEC-07 approved deprecated compatibility stub (returns [] for team leader)
					tr.With(authn).Get("/{id}/invitations", handlers.TeamInvitationsCompat(deps.Pool))
					teamsHandler.MountTeamRoutes(tr, authn)
				})

				v1.Route("/tekron", func(tr chi.Router) {
					tekron.NewHandler(deps.Pool, deps.Config, deps.AuthService, deps.TekronMailer).Mount(tr, authn)
				})

				v1.Route("/admin", func(ar chi.Router) {
					ar.Mount("/policies", polHandler.AdminRoutes(authn, authz))
					ar.Mount("/projects", projHandler.AdminRoutes(authn, authz))
					ar.Route("/teams", func(atr chi.Router) {
						teamsHandler.MountAdminRoutes(atr, authn, authz)
					})
					adminHandler.Mount(ar, authn, authz)
				})
			})
		}
	}

	return r
}

func handleHealth(health ReadinessChecker) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if health != nil {
			if err := health.Liveness(); err != nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "error"})
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func handleReady(health ReadinessChecker, realtimeHealth func() error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if health == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status":  "error",
				"message": "Database connection failed",
			})
			return
		}
		if err := health.ReadinessAppPool(r.Context()); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status":  "error",
				"message": "Database connection failed",
			})
			return
		}
		if realtimeHealth != nil {
			if err := realtimeHealth(); err != nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{
					"status":  "error",
					"message": "Realtime listener unavailable",
				})
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	}
}

func handleMetrics(cfg config.Config, metrics *observability.Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.NodeEnv == "production" || cfg.MetricsToken != "" {
			provided := extractMetricsToken(r)
			if !timingSafeTokenCompare(provided, cfg.MetricsToken) {
				problem.Write(w, problem.Details{
					Type:   "https://api.nstsdc.org/errors/unauthorized",
					Title:  "Unauthorized",
					Status: http.StatusUnauthorized,
					Detail: "Valid metrics authorization token required",
					Code:   "UNAUTHORIZED",
				})
				return
			}
		} else if !isLoopbackRemoteAddr(r.RemoteAddr) {
			problem.Write(w, problem.Details{
				Type:   "https://api.nstsdc.org/errors/forbidden",
				Title:  "Forbidden",
				Status: http.StatusForbidden,
				Detail: "Metrics endpoint is restricted to internal access",
				Code:   "FORBIDDEN",
			})
			return
		}

		if metrics == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		metrics.Handler().ServeHTTP(w, r)
	}
}

func extractMetricsToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	}
	if tok := strings.TrimSpace(r.Header.Get("X-Metrics-Token")); tok != "" {
		return tok
	}
	return strings.TrimSpace(r.Header.Get("X-Internal-Token"))
}

func timingSafeTokenCompare(provided, expected string) bool {
	if provided == "" || expected == "" {
		return false
	}
	h1 := sha256.Sum256([]byte(provided))
	h2 := sha256.Sum256([]byte(expected))
	return subtle.ConstantTimeCompare(h1[:], h2[:]) == 1
}

func isLoopbackRemoteAddr(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(strings.TrimSpace(host))
	return ip != nil && ip.IsLoopback()
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
