// Package eventforms implements /v1/events/{eventId}/forms/* endpoints.
package eventforms

import (
	"context"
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
	r.With(authn).Get("/{eventId}/forms/{formId}/my-response", h.myResponse)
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
				"eventId": eid, "releaseAt": relAt, "closeAt": clsAt, "publishedAt": pubAt, "createdAt": createdAt,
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
		var metadata json.RawMessage
		if err := tx.QueryRow(ctx, `SELECT to_jsonb(f) || jsonb_build_object('eventId',event_id,'createdAt',created_at,'releaseAt',release_at,'closeAt',close_at,'publishedAt',published_at,'notifiedAt',notified_at,
        'status',CASE WHEN published_at IS NULL THEN 'DRAFT' ELSE 'PUBLISHED' END) FROM event_forms f WHERE id=$1 AND event_id=$2`, fid, eid).Scan(&metadata); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httputil.NotFound("Form not found")
			}
			return err
		}
		if err := json.Unmarshal(metadata, &resp); err != nil {
			return err
		}
		fields, err := formFields(ctx, tx, fid)
		if err != nil {
			return err
		}
		resp["fields"] = fields
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func formFields(ctx context.Context, tx pgx.Tx, fid uuid.UUID) (json.RawMessage, error) {
	var fields json.RawMessage
	err := tx.QueryRow(ctx, `SELECT COALESCE(jsonb_agg(jsonb_build_object(
    'id',f.id,'eventId',f.event_id,'formId',f.form_id,'fieldDefinitionId',d.id,'isRequired',f.is_required,'order',f."order",
    'fieldDefinition',jsonb_build_object('id',d.id,'label',d.label,'key',d.key,'fieldType',d.field_type,'isReusable',d.is_reusable,'options',d.options)
    ) ORDER BY f."order",f.id),'[]'::jsonb)
    FROM event_form_fields f JOIN field_definitions d ON d.id=f.field_definition_id WHERE f.form_id=$1`, fid).Scan(&fields)
	return fields, err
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
		Title     string `json:"title"`
		Purpose   string `json:"purpose"`
		ReleaseAt *time.Time
		CloseAt   *time.Time
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if body.ReleaseAt != nil && body.CloseAt != nil && !body.ReleaseAt.Before(*body.CloseAt) {
		httputil.HandleError(w, httputil.BadRequest("releaseAt must precede closeAt"))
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
	var created time.Time
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		return tx.QueryRow(ctx, `
			INSERT INTO event_forms (id, event_id, purpose, title,release_at,close_at)
			VALUES (gen_random_uuid(), $1, $2::"FormPurpose", $3,$4,$5)
			RETURNING id,created_at
		`, eid, body.Purpose, strings.TrimSpace(body.Title), body.ReleaseAt, body.CloseAt).Scan(&fid, &created)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": fid.String(), "title": strings.TrimSpace(body.Title), "status": "DRAFT", "eventId": eid, "purpose": body.Purpose, "releaseAt": body.ReleaseAt, "closeAt": body.CloseAt, "createdAt": created, "publishedAt": nil})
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
		Title     *string `json:"title"`
		ReleaseAt json.RawMessage
		CloseAt   json.RawMessage
		Purpose   *string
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
		var release, closeAt *time.Time
		if (body.ReleaseAt != nil && json.Unmarshal(body.ReleaseAt, &release) != nil) || (body.CloseAt != nil && json.Unmarshal(body.CloseAt, &closeAt) != nil) {
			return httputil.BadRequest("invalid form dates")
		}
		tag, uErr := tx.Exec(ctx, `UPDATE event_forms SET title = COALESCE($3, title),purpose=COALESCE($4::"FormPurpose",purpose),
        release_at=CASE WHEN $5 THEN $6 ELSE release_at END, close_at=CASE WHEN $7 THEN $8 ELSE close_at END WHERE id = $1 AND event_id = $2`, fid, eid, title, body.Purpose, body.ReleaseAt != nil, release, body.CloseAt != nil, closeAt)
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

type inlineDefinition struct {
	ID                    uuid.UUID
	Key, Label, FieldType string
	IsReusable            bool
	Options               []string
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
	eid, err := httputil.ParseUUIDParam(r, "eventId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var data json.RawMessage
	var body struct {
		Fields []struct {
			DefinitionID      string `json:"fieldDefinitionId"`
			Required          bool   `json:"isRequired"`
			Order             int32
			Definition        *inlineDefinition
			FieldDefinitionID string `json:"field_definition_id"`
			IsRequired        bool   `json:"is_required"`
			DisplayOrder      int32  `json:"display_order"`
		} `json:"fields"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if len(body.Fields) == 0 || len(body.Fields) > 200 {
		httputil.HandleError(w, httputil.BadRequest("fields array required (maximum 200)"))
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var formEventID uuid.UUID
		if fErr := tx.QueryRow(ctx, `SELECT event_id FROM event_forms WHERE id = $1 AND event_id=$2 FOR UPDATE`, fid, eid).Scan(&formEventID); fErr != nil {
			if errors.Is(fErr, pgx.ErrNoRows) {
				return httputil.NotFound("Form not found")
			}
			return fErr
		}
		definitions := make([]inlineDefinition, 0, len(body.Fields))
		ids := make([]uuid.UUID, 0, len(body.Fields))
		required := make([]bool, 0, len(body.Fields))
		orders := make([]int32, 0, len(body.Fields))
		seen := make(map[uuid.UUID]bool, len(body.Fields))
		for _, f := range body.Fields {
			if f.FieldDefinitionID == "" {
				f.FieldDefinitionID = f.DefinitionID
			}
			if f.Order != 0 {
				f.DisplayOrder = f.Order
			}
			if d := f.Definition; d != nil && f.FieldDefinitionID == "" {
				if strings.TrimSpace(d.Key) == "" || strings.TrimSpace(d.Label) == "" {
					return httputil.BadRequest("field key and label required")
				}
				d.ID = uuid.New()
				f.FieldDefinitionID = d.ID.String()
				definitions = append(definitions, *d)
			}
			id, err := uuid.Parse(f.FieldDefinitionID)
			if err != nil || seen[id] || f.DisplayOrder < 0 {
				return httputil.BadRequest("invalid or duplicate field")
			}
			seen[id] = true
			ids = append(ids, id)
			required = append(required, f.IsRequired || f.Required)
			orders = append(orders, f.DisplayOrder)
		}
		if len(definitions) > 0 {
			encoded, err := json.Marshal(definitions)
			if err != nil {
				return err
			}
			tag, err := tx.Exec(ctx, `INSERT INTO field_definitions(id,key,label,field_type,options,is_reusable,created_by_club_id)
             SELECT d."ID",d."Key",d."Label",d."FieldType",d."Options",d."IsReusable",
              (SELECT club_id FROM event_clubs WHERE event_id=$1 AND is_primary LIMIT 1)
             FROM jsonb_to_recordset($2::jsonb) d("ID" uuid,"Key" text,"Label" text,"FieldType" "FieldType","Options" jsonb,"IsReusable" boolean)
             ON CONFLICT(key) DO NOTHING`, eid, string(encoded))
			if err != nil {
				return err
			}
			if tag.RowsAffected() != int64(len(definitions)) {
				return httputil.BadRequest("field key already exists")
			}
		}
		if _, dErr := tx.Exec(ctx, `DELETE FROM event_form_fields WHERE form_id = $1`, fid); dErr != nil {
			return dErr
		}
		if _, err := tx.Exec(ctx, `INSERT INTO event_form_fields(id,event_id,form_id,field_definition_id,is_required,"order")
            SELECT gen_random_uuid(),$1,$2,* FROM unnest($3::uuid[],$4::boolean[],$5::integer[])`, formEventID, fid, ids, required, orders); err != nil {
			return err
		}
		var loadErr error
		data, loadErr = formFields(ctx, tx, fid)
		return loadErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"status": "updated", "count": len(body.Fields), "data": data})
}

func (h *Handler) submitResponses(w http.ResponseWriter, r *http.Request) {
	h.responses(w, r, true, true)
}
func (h *Handler) myResponse(w http.ResponseWriter, r *http.Request) { h.responses(w, r, true, false) }
func (h *Handler) listResponses(w http.ResponseWriter, r *http.Request) {
	h.responses(w, r, false, false)
}

func (h *Handler) responses(w http.ResponseWriter, r *http.Request, mine, submit bool) {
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
		Responses []struct {
			FieldDefinitionID string
			LegacyID          string `json:"field_definition_id"`
			Value             *string
		}
	}
	status := http.StatusOK
	if submit {
		if err := httputil.DecodeJSON(r, &body); err != nil || len(body.Responses) == 0 || len(body.Responses) > 200 {
			httputil.HandleError(w, httputil.BadRequest("responses array required (maximum 200)"))
			return
		}
		status = http.StatusCreated
	}
	var data json.RawMessage
	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if submit {
			var regID uuid.UUID
			if err := tx.QueryRow(ctx, `SELECT er.id FROM event_forms f JOIN event_registrations er ON er.event_id=f.event_id
            WHERE f.id=$1 AND f.event_id=$2 AND er.user_id=$3 AND er.deleted_at IS NULL AND er.registration_status='REGISTERED'
            AND f.published_at IS NOT NULL AND (f.release_at IS NULL OR f.release_at<=now()) AND (f.close_at IS NULL OR f.close_at>now())
            LIMIT 1`, fid, eid, uid).Scan(&regID); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return httputil.Forbidden("An open form and registration are required")
				}
				return err
			}
			ids := make([]uuid.UUID, 0, len(body.Responses))
			vals := make([]string, 0, len(body.Responses))
			seen := make(map[uuid.UUID]bool, len(body.Responses))
			for _, v := range body.Responses {
				if v.FieldDefinitionID == "" {
					v.FieldDefinitionID = v.LegacyID
				}
				id, err := uuid.Parse(v.FieldDefinitionID)
				if err != nil || seen[id] || v.Value == nil {
					return httputil.BadRequest("invalid or duplicate answer")
				}
				seen[id] = true
				ids = append(ids, id)
				vals = append(vals, *v.Value)
			}
			tag, err := tx.Exec(ctx, `WITH answers AS (SELECT * FROM unnest($3::uuid[],$4::text[]) AS a(id,val))
            INSERT INTO event_registration_responses(id,event_registration_id,form_id,field_definition_id,value)
            SELECT gen_random_uuid(),$1,$2,a.id,a.val FROM answers a JOIN event_form_fields f ON f.form_id=$2 AND f.field_definition_id=a.id
            WHERE NOT EXISTS(SELECT 1 FROM event_form_fields ff LEFT JOIN answers x ON x.id=ff.field_definition_id
              WHERE ff.form_id=$2 AND ff.is_required AND COALESCE(trim(x.val),'')='')
            ON CONFLICT(event_registration_id,form_id,field_definition_id) DO UPDATE SET value=excluded.value`, regID, fid, ids, vals)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != int64(len(ids)) {
				return httputil.BadRequest("missing required or unknown form field")
			}
		}
		return tx.QueryRow(ctx, `SELECT COALESCE(jsonb_agg(jsonb_build_object(
        'id',a.id,'user_id',er.user_id,'field_definition_id',a.field_definition_id,'fieldDefinitionId',a.field_definition_id,
        'value',a.value,'submitted_at',a.created_at,'createdAt',a.created_at,'eventRegistrationId',er.id,'formId',a.form_id
        ) ORDER BY a.created_at DESC,a.id),'[]'::jsonb)
        FROM event_registration_responses a JOIN event_registrations er ON er.id=a.event_registration_id
        JOIN event_forms f ON f.id=a.form_id AND f.event_id=er.event_id
        WHERE a.form_id=$1 AND f.event_id=$2 AND er.deleted_at IS NULL AND (NOT $3::boolean OR er.user_id=$4)`, fid, eid, mine, uid).Scan(&data)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, status, struct {
		Data json.RawMessage `json:"data"`
	}{data})
}
