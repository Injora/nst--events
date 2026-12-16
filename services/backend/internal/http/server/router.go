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
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
)

// ReadinessChecker abstracts database readiness checks for /ready.
type ReadinessChecker interface {
	Liveness() error
	ReadinessAppPool(ctx context.Context) error
}

// RouterDeps bundles explicit dependencies for the API HTTP router.
type RouterDeps struct {
	Config      config.Config
	Logger      *slog.Logger
	Metrics     *observability.Metrics
	Health      ReadinessChecker
	RateLimiter middleware.RateLimiter
	Pool        *database.AppPool
	AuthService *auth.Service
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
	r.Get("/ready", handleReady(deps.Health))
	r.Get("/metrics", handleMetrics(deps.Config, deps.Metrics))

	if deps.AuthService != nil {
		authHandler := handlers.NewAuthHandler(deps.AuthService, deps.Config, deps.Logger)
		r.Route("/auth", func(ar chi.Router) {
			if deps.RateLimiter != nil {
				ar.Use(deps.RateLimiter.Middleware("auth"))
			}
			ar.Mount("/", authHandler.Routes())
		})

		if deps.Pool != nil {
			authn := middleware.Authenticate(deps.AuthService, deps.Logger)
			// DEC-07 approved temporary compatibility aliases (/users/* alongside /v1/users/*)
			r.With(authn).Get("/users/me", handlers.CurrentUserCompat(deps.Pool))
			r.With(authn).Get("/v1/users/me", handlers.CurrentUserCompat(deps.Pool))
			// DEC-07 approved deprecated compatibility stub (returns [] for team leader)
			r.With(authn).Get("/v1/teams/{id}/invitations", handlers.TeamInvitationsCompat(deps.Pool))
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

func handleReady(health ReadinessChecker) http.HandlerFunc {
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
