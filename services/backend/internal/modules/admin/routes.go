// Package admin implements the Phase E /v1/admin/* sub-routers.
package admin

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

// Handler serves /v1/admin/* endpoints.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs an admin Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// Mount registers all Phase E /v1/admin/* sub-routers on r.
func (h *Handler) Mount(r chi.Router, authn func(http.Handler) http.Handler, authz *middleware.Authorizer) {
	r.Route("/users", func(ur chi.Router) {
		ur.Use(authn)
		ur.With(authz.RequireRole("PLATFORM_ADMIN", "FACULTY_ADMIN")).Get("/", h.listUsers)
		ur.With(authz.RequireRole("PLATFORM_ADMIN", "FACULTY_ADMIN")).Get("/{userId}", h.getUser)
		ur.With(authz.RequireRole("PLATFORM_ADMIN")).Post("/{userId}/role", h.updateUserRole)
		ur.With(authz.RequireRole("PLATFORM_ADMIN")).Post("/provision", h.provisionUser)
		ur.With(authz.RequireRole("PLATFORM_ADMIN")).Get("/{userId}/sessions", h.getUserSessions)
		ur.With(authz.RequireRole("PLATFORM_ADMIN")).Post("/{userId}/revoke-sessions", h.revokeUserSessions)
		ur.With(authz.RequireRole("PLATFORM_ADMIN", "FACULTY_ADMIN")).Patch("/{userId}/academic-batch", h.updateUserBatch)
	})

	r.Route("/students", func(sr chi.Router) {
		sr.Use(authn)
		sr.With(authz.RequireRole("PLATFORM_ADMIN", "FACULTY_ADMIN")).Get("/", h.listStudents)
		sr.With(authz.RequireRole("PLATFORM_ADMIN")).Post("/", h.addStudent)
		sr.With(authz.RequireRole("PLATFORM_ADMIN")).Post("/import", h.importStudentsCSV)
		sr.With(authz.RequireRole("PLATFORM_ADMIN")).Delete("/{id}", h.deleteStudent)
	})

	r.With(authn, authz.RequireRole("PLATFORM_ADMIN")).Get("/audit-logs", h.listAuditLogs)

	r.Route("/academic-programs", func(pr chi.Router) {
		pr.Use(authn, authz.RequireRole("PLATFORM_ADMIN"))
		pr.Post("/", h.createProgram)
		pr.Patch("/{programId}", h.updateProgram)
	})

	r.Route("/academic-batches", func(br chi.Router) {
		br.Use(authn, authz.RequireRole("PLATFORM_ADMIN"))
		br.Post("/", h.createBatch)
		br.Patch("/{batchId}", h.updateBatch)
	})

	r.Route("/rate-limits", func(rl chi.Router) {
		rl.Use(authn, authz.RequireRole("PLATFORM_ADMIN"))
		rl.Get("/", h.listRateLimits)
		rl.Put("/{bucket}", h.updateRateLimitBucket)
		rl.Post("/reset", h.resetRateLimits)
		rl.Get("/overrides", h.listRateLimitOverrides)
		rl.Post("/overrides", h.createRateLimitOverride)
		brDelete := rl
		brDelete.Delete("/overrides/{id}", h.deleteRateLimitOverride)
	})

	r.Group(func(ar chi.Router) {
		ar.Use(authn, authz.RequireRole("PLATFORM_ADMIN"))
		ar.Get("/auth-events", h.listAuthEvents)
		ar.Get("/auth-stats", h.getAuthStats)
		ar.Get("/queue/monitoring", h.queueMonitoring)
		ar.Get("/queue/dead-letters", h.queueDeadLetters)
		ar.Post("/queue/dead-letters/{id}/replay", h.queueReplayDeadLetter)
		ar.Get("/queue/jobs", h.queueJobs)
		ar.Get("/queue/jobs/{id}", h.queueJobByID)
		ar.Post("/queue/jobs/{id}/retry", h.queueRetryJob)
	})

	r.Route("/analytics", func(an chi.Router) {
		an.Use(authn)
		an.Get("/access", h.analyticsAccess)
		an.Get("/overview", h.analyticsOverview)
		an.Get("/attendance", h.analyticsAttendance)
		an.Get("/events", h.analyticsEvents)
		an.Get("/registrations", h.analyticsRegistrations)
		an.Get("/clubs", h.analyticsClubs)
		an.Get("/disputes", h.analyticsDisputes)
		an.Get("/users", h.analyticsUsers)
	})
}
