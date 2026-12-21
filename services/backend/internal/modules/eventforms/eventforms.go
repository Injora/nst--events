// Package eventforms implements /v1/events/{eventId}/forms/* endpoints.
package eventforms

import (
	"encoding/json"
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

// Handler serves /v1/events/{eventId}/forms/*.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs an eventforms Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// Mount registers form routes on r (mounted at /v1/events).
func (h *Handler) Mount(r chi.Router, authn func(http.Handler) http.Handler, authz *middleware.Authorizer) {
	eventIDParam := func(r *http.Request) (uuid.UUID, error) { return httputil.ParseUUIDParam(r, "eventId") }

	r.With(authn).Get("/{eventId}/forms", h.listForms)
	r.With(authn).Get("/{eventId}/forms/{formId}", h.getForm)
	r.With(authn).Post("/{eventId}/forms/{formId}/responses", h.submitResponses)

	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{eventId}/forms", h.createForm)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Patch("/{eventId}/forms/{formId}", h.updateForm)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Delete("/{eventId}/forms/{formId}", h.deleteForm)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{eventId}/forms/{formId}/publish", h.publishForm)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{eventId}/forms/{formId}/unpublish", h.unpublishForm)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Patch("/{eventId}/forms/{formId}/fields", h.updateFields)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Get("/{eventId}/forms/{formId}/responses", h.listResponses)
}

func (h *Handler) listForms(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "eventId")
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
			SELECT id, title, purpose::text, release_at, close_at, published_at, created_at
			FROM event_forms
			WHERE event_id = $1
			ORDER BY created_at DESC
		`, eid)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id uuid.UUID
			var title, purpose string
			var releaseAt, closeAt, publishedAt pgtype.Timestamptz
			var createdAt time.Time
			if sErr := rows.Scan(&id, &title, &purpose, &releaseAt, &closeAt, &publishedAt, &createdAt); sErr != nil {
				return sErr
			}
			status := "DRAFT"
			if publishedAt.Valid {
				status = "PUBLISHED"
			}
			var relAt, clsAt, pubAt any
			if releaseAt.Valid {
				relAt = releaseAt.Time.UTC().Format(time.RFC3339Nano)
			}
			if closeAt.Valid {
				clsAt = closeAt.Time.UTC().Format(time.RFC3339Nano)
			}
			if publishedAt.Valid {
				pubAt = publishedAt.Time.UTC().Format(time.RFC3339Nano)
			}
			items = append(items, map[string]any{
				"id":           id.String(),
				"title":        title,
				"purpose":      purpose,
				"status":       status,
				"release_at":   relAt,
				"close_at":     clsAt,
				"published_at": pubAt,
				"created_at":   createdAt.UTC().Format(time.RFC3339Nano),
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

func (h *Handler) getForm(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "eventId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	fid, err := httputil.ParseUUIDParam(r, "formId")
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
		var title, purpose string
		var publishedAt pgtype.Timestamptz
		if qErr := tx.QueryRow(ctx, `SELECT title, purpose::text, published_at FROM event_forms WHERE id = $1 AND event_id = $2`, fid, eid).
			Scan(&title, &purpose, &publishedAt); qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("Form not found")
			}
			return qErr
		}
		status := "DRAFT"
		if publishedAt.Valid {
			status = "PUBLISHED"
		}
		resp = map[string]any{"id": fid.String(), "event_id": eid.String(), "title": title, "purpose": purpose, "status": status}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) createForm(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "eventId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Title   string `json:"title"`
		Purpose string `json:"purpose"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if strings.TrimSpace(body.Title) == "" {
		httputil.HandleError(w, httputil.BadRequest("title is required"))
		return
	}
	if body.Purpose == "" {
		body.Purpose = "FEEDBACK"
	}
	ctx := r.Context()
	var fid uuid.UUID
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		return tx.QueryRow(ctx, `
			INSERT INTO event_forms (id, event_id, purpose, title)
			VALUES (gen_random_uuid(), $1, $2::"FormPurpose", $3)
			RETURNING id
		`, eid, body.Purpose, strings.TrimSpace(body.Title)).Scan(&fid)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": fid.String(), "title": strings.TrimSpace(body.Title), "status": "DRAFT"})
}

func (h *Handler) updateForm(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "eventId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	fid, err := httputil.ParseUUIDParam(r, "formId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var title pgtype.Text
		if body.Title != nil {
			title = pgtype.Text{String: strings.TrimSpace(*body.Title), Valid: true}
		}
		tag, uErr := tx.Exec(ctx, `UPDATE event_forms SET title = COALESCE($3, title) WHERE id = $1 AND event_id = $2`, fid, eid, title)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Form not found")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": fid.String(), "status": "updated"})
}

func (h *Handler) deleteForm(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "eventId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	fid, err := httputil.ParseUUIDParam(r, "formId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, dErr := tx.Exec(ctx, `DELETE FROM event_forms WHERE id = $1 AND event_id = $2`, fid, eid)
		if dErr != nil {
			return dErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Form not found")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) publishForm(w http.ResponseWriter, r *http.Request) {
	h.setFormStatus(w, r, "PUBLISHED")
}

func (h *Handler) unpublishForm(w http.ResponseWriter, r *http.Request) {
	h.setFormStatus(w, r, "DRAFT")
}

func (h *Handler) setFormStatus(w http.ResponseWriter, r *http.Request, status string) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "eventId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	fid, err := httputil.ParseUUIDParam(r, "formId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, uErr := tx.Exec(ctx, `UPDATE event_forms SET published_at = CASE WHEN $3 = 'PUBLISHED' THEN COALESCE(published_at, now()) ELSE NULL END WHERE id = $1 AND event_id = $2`, fid, eid, status)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Form not found")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": fid.String(), "status": status})
}

func (h *Handler) updateFields(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	fid, err := httputil.ParseUUIDParam(r, "formId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Fields []struct {
			FieldDefinitionID string `json:"field_definition_id"`
			IsRequired        bool   `json:"is_required"`
			DisplayOrder      int32  `json:"display_order"`
		} `json:"fields"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var formEventID uuid.UUID
		if fErr := tx.QueryRow(ctx, `SELECT event_id FROM event_forms WHERE id = $1`, fid).Scan(&formEventID); fErr != nil {
			if errors.Is(fErr, pgx.ErrNoRows) {
				return httputil.NotFound("Form not found")
			}
			return fErr
		}
		if _, dErr := tx.Exec(ctx, `DELETE FROM event_form_fields WHERE form_id = $1`, fid); dErr != nil {
			return dErr
		}
		for _, f := range body.Fields {
			fdID, pErr := uuid.Parse(f.FieldDefinitionID)
			if pErr != nil {
				return httputil.BadRequest("invalid field_definition_id")
			}
			if _, iErr := tx.Exec(ctx, `
				INSERT INTO event_form_fields (id, event_id, form_id, field_definition_id, is_required, "order")
				VALUES (gen_random_uuid(), $1, $2, $3, $4, $5)
			`, formEventID, fid, fdID, f.IsRequired, f.DisplayOrder); iErr != nil {
				return iErr
			}
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"status": "updated", "count": len(body.Fields)})
}

func (h *Handler) submitResponses(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	fid, err := httputil.ParseUUIDParam(r, "formId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Responses []struct {
			FieldDefinitionID string `json:"field_definition_id"`
			Value             any    `json:"value"`
		} `json:"responses"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var regID uuid.UUID
		if rErr := tx.QueryRow(ctx, `
			SELECT er.id
			FROM event_forms ef
			JOIN event_registrations er ON er.event_id = ef.event_id
			WHERE ef.id = $1 AND er.user_id = $2 AND er.deleted_at IS NULL
			LIMIT 1
		`, fid, uid).Scan(&regID); rErr != nil {
			if errors.Is(rErr, pgx.ErrNoRows) {
				return httputil.Forbidden("Registration required to submit form responses")
			}
			return rErr
		}
		for _, resp := range body.Responses {
			fdID, pErr := uuid.Parse(resp.FieldDefinitionID)
			if pErr != nil {
				return httputil.BadRequest("invalid field_definition_id")
			}
			valBytes, _ := json.Marshal(resp.Value)
			if _, iErr := tx.Exec(ctx, `
				INSERT INTO event_registration_responses (id, event_registration_id, form_id, field_definition_id, value)
				VALUES (gen_random_uuid(), $1, $2, $3, $4)
				ON CONFLICT (event_registration_id, form_id, field_definition_id) DO UPDATE SET value = EXCLUDED.value
			`, regID, fid, fdID, string(valBytes)); iErr != nil {
				return iErr
			}
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{"submitted": len(body.Responses)}})
}

func (h *Handler) listResponses(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	fid, err := httputil.ParseUUIDParam(r, "formId")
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
			SELECT err.id, er.user_id, err.field_definition_id, err.value, err.created_at
			FROM event_registration_responses err
			JOIN event_registrations er ON er.id = err.event_registration_id
			WHERE err.form_id = $1 AND er.deleted_at IS NULL
			ORDER BY err.created_at DESC
		`, fid)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, rUID, fdID uuid.UUID
			var val string
			var subAt time.Time
			if sErr := rows.Scan(&id, &rUID, &fdID, &val, &subAt); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{
				"id": id.String(), "user_id": rUID.String(), "field_definition_id": fdID.String(),
				"value": val, "submitted_at": subAt.UTC().Format(time.RFC3339Nano),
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
