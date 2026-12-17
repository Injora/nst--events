// Package eventresults implements /v1/events/*/results/* and /v1/events/users/*/achievements.
package eventresults

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

// Handler serves event results endpoints.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs an eventresults Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// Mount registers event-results routes on r (mounted at /v1/events).
func (h *Handler) Mount(
	r chi.Router,
	authn func(http.Handler) http.Handler,
	optAuthn func(http.Handler) http.Handler,
	authz *middleware.Authorizer,
) {
	eventIDParam := func(r *http.Request) (uuid.UUID, error) { return httputil.ParseUUIDParam(r, "id") }

	r.With(optAuthn).Get("/public/{slug}/results", h.getPublicResults)
	r.With(authn).Post("/{id}/results/report", h.reportResult)
	r.With(optAuthn).Get("/users/{id}/achievements", h.getUserAchievements)

	r.With(authn, authz.CanManageEvent(eventIDParam)).Get("/{id}/results/manage", h.getManage)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Get("/{id}/results/eligible-participants", h.eligibleParticipants)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Get("/{id}/results/eligible-teams", h.eligibleTeams)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{id}/results/draft", h.saveDraft)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{id}/results/publish", h.publish)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{id}/results/correction", h.correction)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{id}/results/withdraw", h.withdraw)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{id}/results/restore", h.restore)
}

func (h *Handler) getPublicResults(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	ctx := r.Context()
	var resp map[string]any
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if uid, ok := middleware.UserIDFromContext(ctx); ok {
			_, _ = tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String())
		}
		var eventID uuid.UUID
		var title string
		if qErr := tx.QueryRow(ctx, `SELECT id, title FROM events WHERE slug = $1 AND deleted_at IS NULL AND visibility = 'PUBLIC' LIMIT 1`, slug).
			Scan(&eventID, &title); qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("Event not found")
			}
			return qErr
		}
		var status string
		var activeRev pgtype.UUID
		_ = tx.QueryRow(ctx, `SELECT status::text, active_published_revision_id FROM event_result_sets WHERE event_id = $1 LIMIT 1`, eventID).
			Scan(&status, &activeRev)
		resp = map[string]any{
			"event_id": eventID.String(),
			"title":    title,
			"status":   status,
			"entries":  []any{},
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) reportResult(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Reason  string `json:"reason"`
		Details string `json:"details"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	reason := strings.TrimSpace(body.Reason)
	details := strings.TrimSpace(body.Details)
	if reason == "" || details == "" {
		httputil.HandleError(w, httputil.BadRequest("reason and details are required"))
		return
	}
	if len(reason) > 100 || len(details) > 2000 {
		httputil.HandleError(w, httputil.BadRequest("reason (max 100 chars) or details (max 2000 chars) exceeds maximum length"))
		return
	}
	ctx := r.Context()
	var reportID uuid.UUID
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var rsID, revID pgtype.UUID
		if qErr := tx.QueryRow(ctx, `SELECT id, active_published_revision_id FROM event_result_sets WHERE event_id = $1 LIMIT 1`, eid).Scan(&rsID, &revID); qErr != nil || !revID.Valid {
			return httputil.NotFound("Published results not found for event")
		}
		var dupExists bool
		if dErr := tx.QueryRow(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM result_reports
				WHERE result_set_id = $1 AND revision_id = $2 AND reporter_id = $3
			)
		`, rsID, revID, uid).Scan(&dupExists); dErr != nil {
			return dErr
		}
		if dupExists {
			return httputil.Conflict("DUPLICATE_REPORT", "You have already reported this result")
		}
		return tx.QueryRow(ctx, `
			INSERT INTO result_reports (result_set_id, revision_id, reporter_id, reason, details)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id
		`, rsID, revID, uid, reason, details).Scan(&reportID)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": reportID.String(), "status": "PENDING"})
}

func (h *Handler) getUserAchievements(w http.ResponseWriter, r *http.Request) {
	targetUID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if uid, ok := middleware.UserIDFromContext(ctx); ok {
			_, _ = tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String())
		}
		rows, qErr := tx.Query(ctx, `
			SELECT er.id, er.event_id, er.result_type::text, er.created_at, e.title, e.slug
			FROM event_results er
			JOIN events e ON e.id = er.event_id
			WHERE er.user_id = $1 AND e.deleted_at IS NULL
			ORDER BY er.created_at DESC
		`, targetUID)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, eid uuid.UUID
			var rType, title string
			var slug pgtype.Text
			var createdAt time.Time
			if sErr := rows.Scan(&id, &eid, &rType, &createdAt, &title, &slug); sErr != nil {
				return sErr
			}
			var s any
			if slug.Valid {
				s = slug.String
			}
			items = append(items, map[string]any{
				"id": id.String(), "event_id": eid.String(), "result_type": rType,
				"event_title": title, "event_slug": s, "created_at": createdAt.UTC().Format(time.RFC3339Nano),
			})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) getManage(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var rsID uuid.UUID
		var status string
		qErr := tx.QueryRow(ctx, `SELECT id, status::text FROM event_result_sets WHERE event_id = $1 LIMIT 1`, eid).Scan(&rsID, &status)
		if errors.Is(qErr, pgx.ErrNoRows) {
			resp = map[string]any{"event_id": eid.String(), "status": "NOT_CONFIGURED", "revisions": []any{}}
			return nil
		}
		if qErr != nil {
			return qErr
		}
		resp = map[string]any{"id": rsID.String(), "event_id": eid.String(), "status": status}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) eligibleParticipants(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		rows, qErr := tx.Query(ctx, `
			SELECT DISTINCT u.id, u.full_name, u.email
			FROM event_registrations er
			JOIN users u ON u.id = er.user_id
			WHERE er.event_id = $1 AND er.deleted_at IS NULL AND er.registration_status = 'REGISTERED'
			ORDER BY u.full_name ASC
		`, eid)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id uuid.UUID
			var name, email string
			if sErr := rows.Scan(&id, &name, &email); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{"id": id.String(), "full_name": name, "email": email})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) eligibleTeams(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		rows, qErr := tx.Query(ctx, `
			SELECT id, name, leader_id
			FROM teams
			WHERE event_id = $1 AND deleted_at IS NULL AND status IN ('FORMING', 'REGISTERED')
			ORDER BY name ASC
		`, eid)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, leaderID uuid.UUID
			var name string
			if sErr := rows.Scan(&id, &name, &leaderID); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{"id": id.String(), "name": name, "leader_id": leaderID.String()})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) saveDraft(w http.ResponseWriter, r *http.Request) {
	h.upsertResultSetLifecycle(w, r, "DRAFT")
}

func (h *Handler) publish(w http.ResponseWriter, r *http.Request) {
	h.upsertResultSetLifecycle(w, r, "PUBLISHED")
}

func (h *Handler) correction(w http.ResponseWriter, r *http.Request) {
	h.upsertResultSetLifecycle(w, r, "PUBLISHED")
}

func (h *Handler) withdraw(w http.ResponseWriter, r *http.Request) {
	h.upsertResultSetLifecycle(w, r, "WITHDRAWN")
}

func (h *Handler) restore(w http.ResponseWriter, r *http.Request) {
	h.upsertResultSetLifecycle(w, r, "PUBLISHED")
}

func (h *Handler) upsertResultSetLifecycle(w http.ResponseWriter, r *http.Request, targetStatus string) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var rsID uuid.UUID
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		return tx.QueryRow(ctx, `
			INSERT INTO event_result_sets (event_id, status, updated_at)
			VALUES ($1, $2::"ResultLifecycleState", now())
			ON CONFLICT (event_id) DO UPDATE SET status = EXCLUDED.status, updated_at = now()
			RETURNING id
		`, eid, targetStatus).Scan(&rsID)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": rsID.String(), "event_id": eid.String(), "status": targetStatus})
}
