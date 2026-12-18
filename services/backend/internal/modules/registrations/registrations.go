// Package registrations implements Phase F event registration endpoints.
package registrations

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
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
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/notifications"
)

// Handler serves registration endpoints under /v1.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs a registrations Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// MountEventRoutes registers /events/{id}/* registration routes under /v1.
func (h *Handler) MountEventRoutes(r chi.Router, authn func(http.Handler) http.Handler, authz *middleware.Authorizer) {
	eventIDExtractor := func(req *http.Request) (uuid.UUID, error) {
		return httputil.ParseUUIDParam(req, "id")
	}

	r.With(authn).Post("/{id}/register", h.registerEvent)
	r.With(authn).Delete("/{id}/register", h.cancelRegistration)
	r.With(authn, authz.CanManageEvent(eventIDExtractor)).Get("/{id}/registrations", h.listEventRegistrations)
	r.With(authn, authz.CanManageEvent(eventIDExtractor)).Get("/{id}/registrations/{registrationId}/responses", h.getRegistrationResponses)
	r.With(authn).Get("/{id}/my-registration", h.getMyRegistrationStatus)
}

// MountUserRoutes registers /v1/users/me/registrations before /v1/users subrouter mount.
func (h *Handler) MountUserRoutes(r chi.Router, authn func(http.Handler) http.Handler) {
	r.With(authn).Get("/v1/users/me/registrations", h.getMyRegistrations)
}

// FormResponseInput represents a single registration form field answer.
type FormResponseInput struct {
	FieldDefinitionID string `json:"fieldDefinitionId"`
	Value             string `json:"value"`
}

func (h *Handler) registerEvent(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eventID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Responses []FormResponseInput `json:"responses"`
	}
	if r.ContentLength > 0 {
		if dErr := httputil.DecodeJSON(r, &body); dErr != nil {
			httputil.HandleError(w, dErr)
			return
		}
	}

	ctx := r.Context()
	var regResult json.RawMessage
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		if eErr := ValidateRegistrationEligibility(ctx, tx, q, uid, eventID); eErr != nil {
			return eErr
		}
		if vErr := ValidateRegistrationResponses(ctx, tx, eventID, body.Responses); vErr != nil {
			return vErr
		}
		if qErr := tx.QueryRow(ctx, `SELECT register_event($1::uuid)`, eventID).Scan(&regResult); qErr != nil {
			return qErr
		}
		if len(body.Responses) > 0 {
			var regID uuid.UUID
			if rErr := tx.QueryRow(ctx, `SELECT id FROM event_registrations WHERE event_id = $1 AND user_id = $2 AND deleted_at IS NULL LIMIT 1`, eventID, uid).Scan(&regID); rErr == nil {
				if sErr := SaveRegistrationResponses(ctx, tx, uid, regID, body.Responses); sErr != nil {
					return sErr
				}
			} else if !errors.Is(rErr, pgx.ErrNoRows) {
				return rErr
			}
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var out any
	if uErr := json.Unmarshal(regResult, &out); uErr != nil {
		httputil.WriteJSON(w, http.StatusCreated, regResult)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, out)
}

func (h *Handler) cancelRegistration(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eventID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}

	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var regID uuid.UUID
		var teamID pgtype.UUID
		qErr := tx.QueryRow(ctx, `
			SELECT id, team_id
			FROM event_registrations
			WHERE event_id = $1 AND user_id = $2 AND deleted_at IS NULL
			LIMIT 1
		`, eventID, uid).Scan(&regID, &teamID)
		if errors.Is(qErr, pgx.ErrNoRows) {
			return httputil.NotFound("Registration not found")
		}
		if qErr != nil {
			return qErr
		}
		if teamID.Valid {
			return httputil.BadRequest("Cannot cancel individual registration for a team event. Please leave or manage your team.")
		}

		var promoted []uuid.UUID
		if cErr := tx.QueryRow(ctx, `SELECT cancel_registration($1::uuid, $2::uuid)`, eventID, uid).Scan(&promoted); cErr != nil {
			return cErr
		}
		for _, promotedUID := range promoted {
			if nErr := notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
				UserID:            promotedUID,
				Type:              "WAITLIST_PROMOTED",
				Title:             "You are off the waitlist!",
				Body:              "A spot opened up and you are now registered.",
				PreferenceGate:    "push_enabled",
				IdempotencyString: "WAITLIST_PROMOTED:" + promotedUID.String() + ":" + eventID.String(),
				Metadata: map[string]any{
					"schema_version": 1,
					"routing": map[string]any{
						"target":   "event_details",
						"fallback": "/events",
						"params":   map[string]any{"id": eventID.String()},
					},
					"entity_ids": map[string]any{"event_id": eventID.String()},
				},
			}); nErr != nil {
				return nErr
			}
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listEventRegistrations(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eventID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 20, 100)
	cursorStr := strings.TrimSpace(r.URL.Query().Get("cursor"))
	filterStatus := strings.TrimSpace(r.URL.Query().Get("filter_status"))

	var cursorID pgtype.UUID
	if cursorStr != "" {
		cid, pErr := uuid.Parse(cursorStr)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("invalid cursor"))
			return
		}
		cursorID = pgtype.UUID{Bytes: cid, Valid: true}
	}

	ctx := r.Context()
	var items []map[string]any
	var hasMore bool
	var nextCursor any

	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var cursorRegAt pgtype.Timestamptz
		if cursorID.Valid {
			cErr := tx.QueryRow(ctx, `SELECT registered_at FROM event_registrations WHERE id = $1 AND event_id = $2 AND deleted_at IS NULL`, cursorID.Bytes, eventID).Scan(&cursorRegAt)
			if cErr != nil && !errors.Is(cErr, pgx.ErrNoRows) {
				return cErr
			}
		}

		query := `
			SELECT er.id, er.event_id, er.user_id, er.team_id, er.registration_status::text, er.registered_at,
				u.full_name, u.email, u.global_role::text
			FROM event_registrations er
			JOIN users u ON u.id = er.user_id
			WHERE er.event_id = $1 AND er.deleted_at IS NULL
		`
		args := []any{eventID}
		idx := 2
		if filterStatus != "" {
			query += ` AND er.registration_status::text = $` + strconv.Itoa(idx)
			args = append(args, filterStatus)
			idx++
		}
		if cursorID.Valid && cursorRegAt.Valid {
			query += ` AND (er.registered_at < $` + strconv.Itoa(idx) + ` OR (er.registered_at = $` + strconv.Itoa(idx) + ` AND er.id > $` + strconv.Itoa(idx+1) + `))`
			args = append(args, cursorRegAt.Time, cursorID.Bytes)
			idx += 2
		}
		query += ` ORDER BY er.registered_at DESC, er.id ASC LIMIT $` + strconv.Itoa(idx)
		args = append(args, limit+1)

		rows, qErr := tx.Query(ctx, query, args...)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()

		items = make([]map[string]any, 0, limit)
		for rows.Next() {
			var id, eid, regUID uuid.UUID
			var teamID pgtype.UUID
			var status, fullName, email, globalRole string
			var regAt time.Time
			if sErr := rows.Scan(&id, &eid, &regUID, &teamID, &status, &regAt, &fullName, &email, &globalRole); sErr != nil {
				return sErr
			}
			var tID any
			if teamID.Valid {
				tID = teamID.String()
			}
			items = append(items, map[string]any{
				"id":                 id.String(),
				"eventId":            eid.String(),
				"userId":             regUID.String(),
				"teamId":             tID,
				"registrationStatus": status,
				"registeredAt":       regAt.UTC().Format(time.RFC3339Nano),
				"user": map[string]any{
					"id":         regUID.String(),
					"fullName":   fullName,
					"email":      email,
					"globalRole": globalRole,
				},
			})
		}
		if rErr := rows.Err(); rErr != nil {
			return rErr
		}
		if len(items) > limit {
			hasMore = true
			items = items[:limit]
			nextCursor = items[len(items)-1]["id"]
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"data": items,
		"pagination": map[string]any{
			"next_cursor": nextCursor,
			"has_more":    hasMore,
		},
	})
}

func (h *Handler) getRegistrationResponses(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eventID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	regID, err := httputil.ParseUUIDParam(r, "registrationId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}

	ctx := r.Context()
	var items []map[string]any
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var exists bool
		if qErr := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM event_registrations WHERE id = $1 AND event_id = $2 AND deleted_at IS NULL)`, regID, eventID).Scan(&exists); qErr != nil {
			return qErr
		}
		if !exists {
			return httputil.NotFound("Registration not found")
		}
		rows, qErr := tx.Query(ctx, `
			SELECT r.id, r.event_registration_id, r.field_definition_id, r.value, r.created_at,
				fd.key, fd.label, fd.field_type::text
			FROM event_registration_responses r
			JOIN field_definitions fd ON fd.id = r.field_definition_id
			WHERE r.event_registration_id = $1
			ORDER BY r.created_at ASC
		`, regID)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, erID, fdID uuid.UUID
			var val, key, label, ftype string
			var createdAt time.Time
			if sErr := rows.Scan(&id, &erID, &fdID, &val, &createdAt, &key, &label, &ftype); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{
				"id":                  id.String(),
				"eventRegistrationId": erID.String(),
				"fieldDefinitionId":   fdID.String(),
				"value":               val,
				"createdAt":           createdAt.UTC().Format(time.RFC3339Nano),
				"fieldDefinition": map[string]any{
					"id":        fdID.String(),
					"key":       key,
					"label":     label,
					"fieldType": ftype,
				},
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

func (h *Handler) getMyRegistrations(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		rows, qErr := tx.Query(ctx, `
			SELECT er.id, er.event_id, er.user_id, er.team_id, er.registration_status::text, er.registered_at,
				e.title, e.slug, e.start_time, e.end_time, e.state::text, e.location_name
			FROM event_registrations er
			JOIN events e ON e.id = er.event_id
			WHERE er.user_id = $1 AND er.deleted_at IS NULL
			ORDER BY er.registered_at DESC
		`, uid)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, eid, ruid uuid.UUID
			var teamID pgtype.UUID
			var status, title, state string
			var slug, loc pgtype.Text
			var regAt, st, et time.Time
			if sErr := rows.Scan(&id, &eid, &ruid, &teamID, &status, &regAt, &title, &slug, &st, &et, &state, &loc); sErr != nil {
				return sErr
			}
			var tID, sVal, lVal any
			if teamID.Valid {
				tID = teamID.String()
			}
			if slug.Valid {
				sVal = slug.String
			}
			if loc.Valid {
				lVal = loc.String
			}
			items = append(items, map[string]any{
				"id":                 id.String(),
				"eventId":            eid.String(),
				"userId":             ruid.String(),
				"teamId":             tID,
				"registrationStatus": status,
				"registeredAt":       regAt.UTC().Format(time.RFC3339Nano),
				"event": map[string]any{
					"id":           eid.String(),
					"title":        title,
					"slug":         sVal,
					"startTime":    st.UTC().Format(time.RFC3339Nano),
					"endTime":      et.UTC().Format(time.RFC3339Nano),
					"state":        state,
					"locationName": lVal,
				},
			})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *Handler) getMyRegistrationStatus(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eventID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var regType string
		if eErr := tx.QueryRow(ctx, `SELECT registration_type::text FROM events WHERE id = $1`, eventID).Scan(&regType); eErr != nil {
			if errors.Is(eErr, pgx.ErrNoRows) {
				return httputil.NotFound("Event not found")
			}
			return eErr
		}
		var regID uuid.UUID
		var teamID pgtype.UUID
		var status string
		var regAt time.Time
		rErr := tx.QueryRow(ctx, `
			SELECT id, team_id, registration_status::text, registered_at
			FROM event_registrations
			WHERE event_id = $1 AND user_id = $2 AND deleted_at IS NULL
			LIMIT 1
		`, eventID, uid).Scan(&regID, &teamID, &status, &regAt)
		if errors.Is(rErr, pgx.ErrNoRows) {
			resp = map[string]any{"status": "NOT_REGISTERED"}
			return nil
		}
		if rErr != nil {
			return rErr
		}

		finalStatus := status
		if teamID.Valid {
			var teamStatus string
			if tErr := tx.QueryRow(ctx, `SELECT status::text FROM teams WHERE id = $1`, teamID.Bytes).Scan(&teamStatus); tErr == nil && teamStatus == "FORMING" {
				finalStatus = "FORMING"
			}
		}

		var waitlistPos any
		if finalStatus == "WAITLISTED" {
			var count int32
			if regType == "INDIVIDUAL" {
				if cErr := tx.QueryRow(ctx, `
					SELECT COUNT(*)::int
					FROM event_registrations er
					WHERE er.event_id = $1
					  AND er.registration_status = 'WAITLISTED'
					  AND er.team_id IS NULL
					  AND er.deleted_at IS NULL
					  AND (er.registered_at < $2 OR (er.registered_at = $2 AND er.id < $3))
				`, eventID, regAt, regID).Scan(&count); cErr != nil {
					return cErr
				}
				waitlistPos = count + 1
			} else if regType == "TEAM" && teamID.Valid {
				var myMinReg pgtype.Timestamptz
				if mErr := tx.QueryRow(ctx, `SELECT min(registered_at) FROM event_registrations WHERE team_id = $1 AND deleted_at IS NULL`, teamID.Bytes).Scan(&myMinReg); mErr != nil {
					return mErr
				}
				if myMinReg.Valid {
					if cErr := tx.QueryRow(ctx, `
						SELECT COUNT(t.id)::int
						FROM teams t
						WHERE t.event_id = $1
						  AND t.status = 'WAITLISTED'
						  AND t.deleted_at IS NULL
						  AND (
						    (SELECT min(er.registered_at) FROM event_registrations er WHERE er.team_id = t.id AND er.deleted_at IS NULL) < $2
						    OR (
						      (SELECT min(er.registered_at) FROM event_registrations er WHERE er.team_id = t.id AND er.deleted_at IS NULL) = $2
						      AND t.id < $3
						    )
						  )
					`, eventID, myMinReg.Time, teamID.Bytes).Scan(&count); cErr != nil {
						return cErr
					}
					waitlistPos = count + 1
				}
			}
		}

		var tID any
		if teamID.Valid {
			tID = teamID.String()
		}
		resp = map[string]any{
			"status":            finalStatus,
			"team_id":           tID,
			"waitlist_position": waitlistPos,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// ValidateRegistrationEligibility verifies the user account is active, Google-linked, and not an admin for the event.
func ValidateRegistrationEligibility(ctx context.Context, tx pgx.Tx, _ *sqlc.Queries, uid, eventID uuid.UUID) error {
	var email, googleSub, globalRole string
	var deletedAt pgtype.Timestamptz
	if err := tx.QueryRow(ctx, `SELECT email, COALESCE(google_sub, ''), global_role::text, deleted_at FROM users WHERE id = $1`, uid).Scan(&email, &googleSub, &globalRole, &deletedAt); err != nil {
		return httputil.Forbidden("Verified user account required")
	}
	if deletedAt.Valid || email == "" || googleSub == "" {
		return httputil.Forbidden("Verified user account required")
	}
	if globalRole == "PLATFORM_ADMIN" || globalRole == "FACULTY_ADMIN" {
		return httputil.Forbidden("Administrator accounts cannot register for events")
	}
	var isClubAdmin bool
	if qErr := tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM club_memberships cm
			JOIN event_clubs ec ON ec.club_id = cm.club_id
			WHERE cm.user_id = $1
			  AND ec.event_id = $2
			  AND cm.deleted_at IS NULL
			  AND cm.role = 'CLUB_ADMIN'
		)
	`, uid, eventID).Scan(&isClubAdmin); qErr != nil {
		return qErr
	}
	if isClubAdmin {
		return httputil.Forbidden("Administrator accounts cannot register for events")
	}
	return nil
}

// ValidateRegistrationResponses validates submitted form responses against the event's active registration form fields.
func ValidateRegistrationResponses(ctx context.Context, tx pgx.Tx, eventID uuid.UUID, responses []FormResponseInput) error {
	rows, err := tx.Query(ctx, `
		SELECT eff.field_definition_id, eff.is_required, fd.field_type::text, COALESCE(fd.options::text, ''), fd.label
		FROM event_form_fields eff
		JOIN field_definitions fd ON fd.id = eff.field_definition_id
		WHERE eff.event_id = $1 AND eff.form_id IS NULL
	`, eventID)
	if err != nil {
		return err
	}
	defer rows.Close()

	type fieldMeta struct {
		required  bool
		fieldType string
		options   []string
		label     string
	}
	allowed := make(map[uuid.UUID]fieldMeta)
	for rows.Next() {
		var fdID uuid.UUID
		var req bool
		var ftype, optsRaw, label string
		if sErr := rows.Scan(&fdID, &req, &ftype, &optsRaw, &label); sErr != nil {
			return sErr
		}
		var opts []string
		if optsRaw != "" {
			_ = json.Unmarshal([]byte(optsRaw), &opts)
		}
		allowed[fdID] = fieldMeta{required: req, fieldType: ftype, options: opts, label: label}
	}
	if rErr := rows.Err(); rErr != nil {
		return rErr
	}

	provided := make(map[uuid.UUID]string, len(responses))
	for _, resp := range responses {
		fdID, pErr := uuid.Parse(resp.FieldDefinitionID)
		if pErr != nil {
			return httputil.BadRequest("Invalid fieldDefinitionId")
		}
		meta, ok := allowed[fdID]
		if !ok {
			return httputil.BadRequest("Field " + resp.FieldDefinitionID + " is not part of this event's registration form")
		}
		if vErr := validateFieldValue(meta.fieldType, meta.options, meta.label, resp.Value); vErr != nil {
			return vErr
		}
		provided[fdID] = resp.Value
	}

	var missing []string
	for fdID, meta := range allowed {
		if !meta.required {
			continue
		}
		val, ok := provided[fdID]
		trimmed := strings.TrimSpace(val)
		if !ok || trimmed == "" || trimmed == "[]" {
			missing = append(missing, fdID.String())
		}
	}
	if len(missing) > 0 {
		return httputil.BadRequest("Missing required registration fields: " + strings.Join(missing, ", "))
	}
	return nil
}

func validateFieldValue(fieldType string, options []string, label, value string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	switch fieldType {
	case "NUMBER":
		if _, err := strconv.ParseFloat(trimmed, 64); err != nil {
			return httputil.BadRequest(label + " must be a valid number")
		}
	case "URL":
		u, err := url.ParseRequestURI(trimmed)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			return httputil.BadRequest(label + " must be a valid HTTP/HTTPS URL")
		}
	case "BOOLEAN":
		if trimmed != "true" && trimmed != "false" {
			return httputil.BadRequest(label + " must be true or false")
		}
	case "SELECT":
		if len(options) > 0 && !slices.Contains(options, value) {
			return httputil.BadRequest(label + " has an invalid selection")
		}
	case "MULTISELECT":
		var selected []string
		if err := json.Unmarshal([]byte(trimmed), &selected); err != nil {
			return httputil.BadRequest(label + " must be a JSON array")
		}
		if len(options) > 0 {
			for _, s := range selected {
				if !slices.Contains(options, s) {
					return httputil.BadRequest(label + " contains an invalid selection")
				}
			}
		}
	}
	return nil
}

// SaveRegistrationResponses persists validated form responses and updates student profile values.
func SaveRegistrationResponses(ctx context.Context, tx pgx.Tx, uid, regID uuid.UUID, responses []FormResponseInput) error {
	deduped := make(map[uuid.UUID]string, len(responses))
	order := make([]uuid.UUID, 0, len(responses))
	for _, r := range responses {
		fdID, err := uuid.Parse(r.FieldDefinitionID)
		if err != nil {
			return httputil.BadRequest("Invalid fieldDefinitionId")
		}
		if _, exists := deduped[fdID]; !exists {
			order = append(order, fdID)
		}
		deduped[fdID] = r.Value
	}

	for _, fdID := range order {
		val := deduped[fdID]
		if _, err := tx.Exec(ctx, `
			INSERT INTO event_registration_responses (id, event_registration_id, form_id, field_definition_id, value, created_at)
			VALUES (gen_random_uuid(), $1, NULL, $2, $3, now())
			ON CONFLICT (event_registration_id, field_definition_id) WHERE form_id IS NULL
			DO UPDATE SET value = EXCLUDED.value
		`, regID, fdID, val); err != nil {
			return err
		}
		var isReusable bool
		if err := tx.QueryRow(ctx, `SELECT is_reusable FROM field_definitions WHERE id = $1`, fdID).Scan(&isReusable); err == nil && isReusable {
			if _, uErr := tx.Exec(ctx, `
				INSERT INTO student_profile_values (id, user_id, field_definition_id, value, updated_at)
				VALUES (gen_random_uuid(), $1, $2, $3, now())
				ON CONFLICT (user_id, field_definition_id)
				DO UPDATE SET value = EXCLUDED.value, updated_at = now()
			`, uid, fdID, val); uErr != nil {
				return uErr
			}
		}
	}
	return nil
}
