// Package events implements /v1/events/* endpoints (excluding Phase F team endpoints).
package events

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

// Handler serves /v1/events/* endpoints.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs an events Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// Mount registers /v1/events routes on r (assuming r is mounted at /v1/events).
func (h *Handler) Mount(
	r chi.Router,
	authn func(http.Handler) http.Handler,
	optAuthn func(http.Handler) http.Handler,
	authz *middleware.Authorizer,
) {
	eventIDParam := func(r *http.Request) (uuid.UUID, error) { return httputil.ParseUUIDParam(r, "id") }

	r.Get("/public", h.listPublic)
	r.With(optAuthn).Get("/public/{slug}", h.getPublicBySlug)
	r.With(authn).Get("/validate-slug", h.validateSlug)

	r.With(authn).Get("/", h.list)
	r.With(authn).Get("/{id}", h.getByID)
	r.With(authn).Post("/", h.create)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Patch("/{id}", h.update)
	r.With(authn, authz.CanManageEvent(eventIDParam, "CLUB_ADMIN")).Delete("/{id}", h.delete)

	r.With(optAuthn).Get("/{id}/form-fields", h.getFormFields)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Put("/{id}/form-fields", h.putFormFields)

	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{id}/submit-for-approval", h.submitForApproval)
	r.With(authn, authz.CanApproveEvent(eventIDParam)).Post("/{id}/approve", h.approve)
	r.With(authn, authz.CanApproveEvent(eventIDParam)).Post("/{id}/reject", h.reject)
	r.With(authn, authz.CanLockEvent(eventIDParam)).Post("/{id}/lock", h.lock)
	r.With(authn, authz.CanLockEvent(eventIDParam)).Post("/{id}/unlock", h.unlock)
	r.With(authn, authz.CanManageEvent(eventIDParam, "CLUB_ADMIN")).Post("/{id}/cancel", h.cancel)
	r.With(authn, authz.CanManageEvent(eventIDParam, "CLUB_ADMIN")).Post("/{id}/archive", h.archive)

	r.With(authn).Get("/{id}/sessions", h.listSessions)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{id}/sessions", h.createSession)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Patch("/{id}/sessions/{sessionId}", h.updateSession)
}

func (h *Handler) listPublic(w http.ResponseWriter, r *http.Request) {
	limit := httputil.ParseLimit(r, 20, 100)
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if search == "" {
		search = strings.TrimSpace(r.URL.Query().Get("search"))
	}
	eventTypeFilter := strings.TrimSpace(r.URL.Query().Get("filter_event_type"))
	if eventTypeFilter == "" {
		eventTypeFilter = strings.TrimSpace(r.URL.Query().Get("event_type"))
	}
	ctx := r.Context()
	var items []map[string]any
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		q := `
			SELECT id, title, slug, description, start_time, end_time, location_name,
				event_type::text, state::text, registration_type::text, max_capacity, registration_count,
				is_locked, COALESCE(visibility::text, 'PUBLIC'), registration_mode::text, COALESCE(metadata::text, '{}'),registration_start_time,registration_end_time,attendance_type::text,audience::text,max_participants
			FROM events
			WHERE deleted_at IS NULL
				AND visibility = 'PUBLIC'
				AND state IN ('PUBLISHED', 'ARCHIVED')
		`
		args := []any{}
		idx := 1
		if search != "" {
			q += ` AND (title ILIKE $` + strconv.Itoa(idx) + ` OR description ILIKE $` + strconv.Itoa(idx) + `)`
			args = append(args, "%"+search+"%")
			idx++
		}
		if eventTypeFilter != "" {
			q += ` AND event_type::text = $` + strconv.Itoa(idx)
			args = append(args, eventTypeFilter)
			idx++
		}
		q += ` ORDER BY start_time ASC LIMIT $` + strconv.Itoa(idx)
		args = append(args, limit)
		rows, qErr := tx.Query(ctx, q, args...)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			ev, sErr := scanEventSummary(rows)
			if sErr != nil {
				return sErr
			}
			items = append(items, ev)
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"data":       items,
		"pagination": map[string]any{"next_cursor": nil, "has_more": false},
	})
}

func (h *Handler) getPublicBySlug(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	ctx := r.Context()
	var resp map[string]any
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if uid, ok := middleware.UserIDFromContext(ctx); ok {
			if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
				return sErr
			}
		}
		row := tx.QueryRow(ctx, `
			SELECT id, title, slug, description, start_time, end_time, location_name,
				event_type::text, state::text, registration_type::text, max_capacity, registration_count,
				is_locked, COALESCE(visibility::text, 'PUBLIC'), registration_mode::text, COALESCE(metadata::text, '{}'),registration_start_time,registration_end_time,attendance_type::text,audience::text,max_participants
			FROM events
			WHERE slug = $1 AND deleted_at IS NULL AND visibility = 'PUBLIC'
			LIMIT 1
		`, slug)
		ev, sErr := scanEventSummary(row)
		if sErr != nil {
			if errors.Is(sErr, pgx.ErrNoRows) {
				return httputil.NotFound("Event not found")
			}
			return sErr
		}
		resp = ev
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) validateSlug(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	slug := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("slug")))
	if slug == "" {
		httputil.HandleError(w, httputil.BadRequest("slug query parameter is required"))
		return
	}
	eventIDStr := strings.TrimSpace(r.URL.Query().Get("event_id"))
	ctx := r.Context()
	var available bool
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var exists bool
		if eventIDStr != "" {
			eid, pErr := uuid.Parse(eventIDStr)
			if pErr != nil {
				return httputil.BadRequest("invalid event_id")
			}
			if qErr := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM events WHERE slug = $1 AND id <> $2 AND deleted_at IS NULL)`, slug, eid).Scan(&exists); qErr != nil {
				return qErr
			}
		} else {
			if qErr := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM events WHERE slug = $1 AND deleted_at IS NULL)`, slug).Scan(&exists); qErr != nil {
				return qErr
			}
		}
		available = !exists
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"available": available, "slug": slug})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 20, 100)
	stateFilter := strings.TrimSpace(r.URL.Query().Get("filter_state"))
	if stateFilter == "" {
		stateFilter = strings.TrimSpace(r.URL.Query().Get("state"))
	}
	clubIDFilter := strings.TrimSpace(r.URL.Query().Get("filter_club_id"))
	if clubIDFilter == "" {
		clubIDFilter = strings.TrimSpace(r.URL.Query().Get("club_id"))
	}
	eventTypeFilter := strings.TrimSpace(r.URL.Query().Get("filter_event_type"))
	if eventTypeFilter == "" {
		eventTypeFilter = strings.TrimSpace(r.URL.Query().Get("event_type"))
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if search == "" {
		search = strings.TrimSpace(r.URL.Query().Get("search"))
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		q := `
			SELECT DISTINCT e.id, e.title, e.slug, e.description, e.start_time, e.end_time, e.location_name,
				e.event_type::text, e.state::text, e.registration_type::text, e.max_capacity, e.registration_count,
				e.is_locked, COALESCE(e.visibility::text, 'PUBLIC'), e.registration_mode::text, COALESCE(e.metadata::text, '{}'),e.registration_start_time,e.registration_end_time,e.attendance_type::text,e.audience::text,e.max_participants
			FROM events e
			LEFT JOIN event_clubs ec ON ec.event_id = e.id
			WHERE e.deleted_at IS NULL
		`
		args := []any{}
		idx := 1
		if stateFilter != "" {
			q += ` AND e.state::text = $` + strconv.Itoa(idx)
			args = append(args, stateFilter)
			idx++
		}
		if clubIDFilter != "" {
			cid, pErr := uuid.Parse(clubIDFilter)
			if pErr != nil {
				return httputil.BadRequest("invalid club_id")
			}
			q += ` AND ec.club_id = $` + strconv.Itoa(idx)
			args = append(args, cid)
			idx++
		}
		if eventTypeFilter != "" {
			q += ` AND e.event_type::text = $` + strconv.Itoa(idx)
			args = append(args, eventTypeFilter)
			idx++
		}
		if search != "" {
			q += ` AND (e.title ILIKE $` + strconv.Itoa(idx) + ` OR e.description ILIKE $` + strconv.Itoa(idx) + `)`
			args = append(args, "%"+search+"%")
			idx++
		}
		if raw := r.URL.Query().Get("cursor"); raw != "" {
			id, err := uuid.Parse(raw)
			if err != nil {
				return httputil.BadRequest("invalid cursor")
			}
			q += ` AND (e.start_time,e.id)<(SELECT start_time,id FROM events WHERE id=$` + strconv.Itoa(idx) + `)`
			args = append(args, id)
			idx++
		}
		q += ` ORDER BY e.start_time DESC,e.id DESC LIMIT $` + strconv.Itoa(idx)
		args = append(args, limit+1)
		rows, qErr := tx.Query(ctx, q, args...)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0, limit+1)
		// pgx can encode string slices without parameter OIDs in both PgBouncer modes.
		eventIDs := make([]string, 0, limit+1)
		for rows.Next() {
			ev, sErr := scanEventSummary(rows)
			if sErr != nil {
				return sErr
			}
			items = append(items, ev)
			eventIDs = append(eventIDs, ev["id"].(string))
		}
		if rErr := rows.Err(); rErr != nil {
			rows.Close()
			return rErr
		}
		rows.Close()
		if len(eventIDs) > 0 {
			cRows, cErr := tx.Query(ctx, `
				SELECT ec.event_id, ec.is_primary, c.id, c.name
				FROM event_clubs ec
				JOIN clubs c ON c.id = ec.club_id
				WHERE ec.event_id = ANY($1::uuid[]) AND c.deleted_at IS NULL
				ORDER BY ec.is_primary DESC, c.name ASC
			`, eventIDs)
			if cErr != nil {
				return cErr
			}
			defer cRows.Close()
			byEvent := make(map[string][]map[string]any, len(eventIDs))
			for cRows.Next() {
				var eid, cid uuid.UUID
				var isPrimary bool
				var cname string
				if sErr := cRows.Scan(&eid, &isPrimary, &cid, &cname); sErr != nil {
					return sErr
				}
				k := eid.String()
				byEvent[k] = append(byEvent[k], map[string]any{
					"clubId":    cid.String(),
					"isPrimary": isPrimary,
					"club":      map[string]any{"id": cid.String(), "name": cname},
				})
			}
			if rErr := cRows.Err(); rErr != nil {
				return rErr
			}
			for _, ev := range items {
				if cls, ok := byEvent[ev["id"].(string)]; ok {
					ev["eventClubs"] = cls
				} else {
					ev["eventClubs"] = []map[string]any{}
				}
			}
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var next any
	if len(items) > limit {
		items = items[:limit]
		next = items[limit-1]["id"]
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"data":       items,
		"pagination": map[string]any{"next_cursor": next, "has_more": next != nil, "nextCursor": next, "hasMore": next != nil},
	})
}

func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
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
		row := tx.QueryRow(ctx, `
			SELECT id, title, slug, description, start_time, end_time, location_name,
				event_type::text, state::text, registration_type::text, max_capacity, registration_count,
				is_locked, COALESCE(visibility::text, 'PUBLIC'), registration_mode::text, COALESCE(metadata::text, '{}'),registration_start_time,registration_end_time,attendance_type::text,audience::text,max_participants
			FROM events
			WHERE id = $1 AND deleted_at IS NULL
			LIMIT 1
		`, eid)
		ev, sErr := scanEventSummary(row)
		if sErr != nil {
			if errors.Is(sErr, pgx.ErrNoRows) {
				return httputil.NotFound("Event not found")
			}
			return sErr
		}
		cRows, cErr := tx.Query(ctx, `
			SELECT ec.is_primary, c.id, c.name
			FROM event_clubs ec
			JOIN clubs c ON c.id = ec.club_id
			WHERE ec.event_id = $1 AND c.deleted_at IS NULL
			ORDER BY ec.is_primary DESC, c.name ASC
		`, eid)
		if cErr != nil {
			return cErr
		}
		defer cRows.Close()
		clubsList := make([]map[string]any, 0)
		for cRows.Next() {
			var isPrimary bool
			var cid uuid.UUID
			var cname string
			if scErr := cRows.Scan(&isPrimary, &cid, &cname); scErr != nil {
				return scErr
			}
			clubsList = append(clubsList, map[string]any{
				"clubId":    cid.String(),
				"isPrimary": isPrimary,
				"club":      map[string]any{"id": cid.String(), "name": cname},
			})
		}
		if rErr := cRows.Err(); rErr != nil {
			return rErr
		}
		var batches []string
		if err := tx.QueryRow(ctx, `SELECT ARRAY(SELECT batch_id::text FROM event_audience_batches WHERE event_id=$1 ORDER BY batch_id)`, eid).Scan(&batches); err != nil {
			return err
		}
		ev["audienceBatchIds"] = batches
		ev["audience_batch_ids"] = batches
		ev["eventClubs"] = clubsList
		resp = ev
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

type eventSettings struct {
	Slug            *string         `json:"slug"`
	Metadata        json.RawMessage `json:"metadata"`
	AttendanceType  *string         `json:"attendance_type"`
	MaxParticipants *int32          `json:"max_participants"`
	Audience        *string         `json:"audience"`
	BatchIDs        []uuid.UUID     `json:"audience_batch_ids"`
}

func saveAudience(ctx context.Context, tx pgx.Tx, id uuid.UUID, settings eventSettings) error {
	if settings.Audience == nil && settings.BatchIDs == nil {
		return nil
	}
	if settings.Audience == nil || (*settings.Audience == "SPECIFIC_BATCHES" && len(settings.BatchIDs) == 0) {
		return httputil.BadRequest("invalid audience batches")
	}
	if _, err := tx.Exec(ctx, `DELETE FROM event_audience_batches WHERE event_id=$1`, id); err != nil {
		return err
	}
	if *settings.Audience == "ALL_STUDENTS" {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO event_audience_batches(id,event_id,batch_id) SELECT gen_random_uuid(),$1,b FROM unnest($2::uuid[]) b`, id, settings.BatchIDs)
	return err
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Title                 string  `json:"title"`
		Description           *string `json:"description"`
		StartTime             string  `json:"start_time"`
		EndTime               string  `json:"end_time"`
		LocationName          *string `json:"location_name"`
		EventType             string  `json:"event_type"`
		Visibility            *string `json:"visibility"`
		RegistrationType      string  `json:"registration_type"`
		RegistrationMode      string  `json:"registration_mode"`
		RegistrationStartTime *string `json:"registration_start_time"`
		RegistrationEndTime   *string `json:"registration_end_time"`
		MaxCapacity           *int32  `json:"max_capacity"`
		ClubID                string  `json:"club_id"`
		eventSettings
		ClubIDs []struct {
			ID      uuid.UUID `json:"club_id"`
			Primary bool      `json:"is_primary"`
		} `json:"club_ids"`
		PrimaryClubID string `json:"primary_club_id"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	clubStr := strings.TrimSpace(body.PrimaryClubID)
	if clubStr == "" {
		clubStr = strings.TrimSpace(body.ClubID)
	}
	clubs := make([]uuid.UUID, 0, len(body.ClubIDs)+1)
	for _, c := range body.ClubIDs {
		if c.ID == uuid.Nil || slices.Contains(clubs, c.ID) {
			httputil.HandleError(w, httputil.BadRequest("invalid or repeated club_id"))
			return
		}
		if c.Primary {
			if clubStr != "" && clubStr != c.ID.String() {
				httputil.HandleError(w, httputil.BadRequest("only one primary club is allowed"))
				return
			}
			clubStr = c.ID.String()
		}
		clubs = append(clubs, c.ID)
	}
	if clubStr == "" && len(clubs) > 0 {
		clubStr = clubs[0].String()
	}
	clubID, pErr := uuid.Parse(clubStr)
	if !slices.Contains(clubs, clubID) {
		clubs = append(clubs, clubID)
	}
	startTime, stErr := time.Parse(time.RFC3339, body.StartTime)
	endTime, etErr := time.Parse(time.RFC3339, body.EndTime)
	if strings.TrimSpace(body.Title) == "" || pErr != nil || clubID == uuid.Nil || stErr != nil || etErr != nil || !endTime.After(startTime) {
		httputil.HandleError(w, httputil.BadRequest("title, primary_club_id/club_id, and valid start_time < end_time are required"))
		return
	}
	if body.EventType == "" {
		body.EventType = "WORKSHOP"
	}
	if body.RegistrationType == "" {
		body.RegistrationType = "INDIVIDUAL"
	}
	if body.RegistrationMode == "" {
		body.RegistrationMode = "REQUIRED"
	}
	if len(strings.TrimSpace(body.Title)) > 200 {
		httputil.HandleError(w, httputil.BadRequest("title must not exceed 200 characters"))
		return
	}
	if body.Description != nil && len(*body.Description) > 10000 {
		httputil.HandleError(w, httputil.BadRequest("description must not exceed 10000 characters"))
		return
	}
	if body.LocationName != nil && len(*body.LocationName) > 300 {
		httputil.HandleError(w, httputil.BadRequest("location_name must not exceed 300 characters"))
		return
	}
	if body.MaxCapacity != nil && *body.MaxCapacity <= 0 {
		httputil.HandleError(w, httputil.BadRequest("max_capacity must be greater than 0"))
		return
	}
	switch body.EventType {
	case "WORKSHOP", "SEMINAR", "COMPETITION", "MEETUP", "HACKATHON", "OTHER", "CULTURAL", "SPORTS":
	default:
		httputil.HandleError(w, httputil.BadRequest("invalid event_type; must be WORKSHOP, SEMINAR, COMPETITION, MEETUP, HACKATHON, OTHER, CULTURAL, or SPORTS"))
		return
	}
	if body.Visibility != nil {
		switch *body.Visibility {
		case "PUBLIC", "UNLISTED", "RESTRICTED":
		default:
			httputil.HandleError(w, httputil.BadRequest("invalid visibility; must be PUBLIC, UNLISTED, or RESTRICTED"))
			return
		}
	}
	switch body.RegistrationType {
	case "INDIVIDUAL", "TEAM":
	default:
		httputil.HandleError(w, httputil.BadRequest("invalid registration_type; must be INDIVIDUAL or TEAM"))
		return
	}
	switch body.RegistrationMode {
	case "REQUIRED", "NOT_REQUIRED":
	default:
		httputil.HandleError(w, httputil.BadRequest("invalid registration_mode; must be REQUIRED or NOT_REQUIRED"))
		return
	}

	ctx := r.Context()
	var createdID uuid.UUID
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, q *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		user, uErr := q.GetUserByID(ctx, uid)
		if uErr != nil {
			return httputil.Forbidden("User not found")
		}
		if !slices.Contains([]string{"PLATFORM_ADMIN", "FACULTY_ADMIN"}, string(user.GlobalRole)) {
			var allowed bool
			if err := tx.QueryRow(ctx, `SELECT bool_and(has_club_role(c,$2,ARRAY['CLUB_ADMIN','CORE_MEMBER'])) FROM unnest($1::uuid[]) c`, clubs, uid).Scan(&allowed); err != nil {
				return err
			}
			if !allowed {
				return httputil.Forbidden("Insufficient club role to create event")
			}
		}

		var regStart, regEnd pgtype.Timestamptz
		if body.RegistrationStartTime != nil && strings.TrimSpace(*body.RegistrationStartTime) != "" {
			tVal, tErr := time.Parse(time.RFC3339, strings.TrimSpace(*body.RegistrationStartTime))
			if tErr != nil {
				return httputil.BadRequest("invalid registration_start_time")
			}
			regStart = pgtype.Timestamptz{Time: tVal, Valid: true}
		}
		if body.RegistrationEndTime != nil && strings.TrimSpace(*body.RegistrationEndTime) != "" {
			tVal, tErr := time.Parse(time.RFC3339, strings.TrimSpace(*body.RegistrationEndTime))
			if tErr != nil {
				return httputil.BadRequest("invalid registration_end_time")
			}
			regEnd = pgtype.Timestamptz{Time: tVal, Valid: true}
		}
		vis := pgtype.Text{}
		if body.Visibility != nil {
			vis = pgtype.Text{String: *body.Visibility, Valid: true}
		}
		var maxCap pgtype.Int4
		if body.MaxCapacity != nil {
			maxCap = pgtype.Int4{Int32: *body.MaxCapacity, Valid: true}
		}
		if iErr := tx.QueryRow(ctx, `
			INSERT INTO events (id, title, description, start_time, end_time, location_name, event_type, state, visibility, registration_type, registration_mode, registration_start_time, registration_end_time, max_capacity, created_by, updated_at,slug,metadata,attendance_type,max_participants,audience)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6::"EventType", 'DRAFT', $7::"EventVisibility", $8::"RegistrationType", $9::"RegistrationMode", $10, $11, $12,$13,now(),$14,COALESCE($15::jsonb,'{}'),COALESCE($16::"AttendanceType",'SINGLE'),$17,COALESCE($18::"EventAudience",'ALL_STUDENTS'))
			RETURNING id
		`, strings.TrimSpace(body.Title), optText(body.Description), startTime, endTime, optText(body.LocationName), body.EventType, vis, body.RegistrationType, body.RegistrationMode, regStart, regEnd, maxCap, uid, body.Slug, body.Metadata, body.AttendanceType, body.MaxParticipants, body.Audience).Scan(&createdID); iErr != nil {
			return iErr
		}
		if _, err := tx.Exec(ctx, `INSERT INTO event_clubs(event_id,club_id,is_primary) SELECT $1,c,c=$3 FROM unnest($2::uuid[]) c`, createdID, clubs, clubID); err != nil {
			return err
		}
		return saveAudience(ctx, tx, createdID, body.eventSettings)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": createdID.String(), "state": "DRAFT"})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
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
		eventSettings
		Start        *time.Time `json:"start_time"`
		End          *time.Time `json:"end_time"`
		RegStart     *time.Time `json:"registration_start_time"`
		RegEnd       *time.Time `json:"registration_end_time"`
		RegMode      *string    `json:"registration_mode"`
		RegType      *string    `json:"registration_type"`
		Visibility   *string
		EventType    *string `json:"event_type"`
		Title        *string `json:"title"`
		Description  *string `json:"description"`
		LocationName *string `json:"location_name"`
		MaxCapacity  *int32  `json:"max_capacity"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if body.Title != nil {
		trimmed := strings.TrimSpace(*body.Title)
		if trimmed == "" || len(trimmed) > 200 {
			httputil.HandleError(w, httputil.BadRequest("title must be 1 to 200 characters"))
			return
		}
	}
	if body.Description != nil && len(*body.Description) > 10000 {
		httputil.HandleError(w, httputil.BadRequest("description must not exceed 10000 characters"))
		return
	}
	if body.LocationName != nil && len(*body.LocationName) > 300 {
		httputil.HandleError(w, httputil.BadRequest("location_name must not exceed 300 characters"))
		return
	}
	if body.MaxCapacity != nil && *body.MaxCapacity <= 0 {
		httputil.HandleError(w, httputil.BadRequest("max_capacity must be greater than 0"))
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var start, end time.Time
		var curState, curTitle string
		var curDesc, curLoc pgtype.Text
		var curCap pgtype.Int4
		if cErr := tx.QueryRow(ctx, `
			SELECT state::text, title, description, location_name, max_capacity,start_time,end_time
			FROM events WHERE id = $1 AND deleted_at IS NULL FOR UPDATE
		`, eid).Scan(&curState, &curTitle, &curDesc, &curLoc, &curCap, &start, &end); cErr != nil {
			if errors.Is(cErr, pgx.ErrNoRows) {
				return httputil.NotFound("Event not found")
			}
			return cErr
		}

		if body.Start != nil {
			start = *body.Start
		}
		if body.End != nil {
			end = *body.End
		}
		if !start.Before(end) || (body.RegStart != nil && body.RegEnd != nil && !body.RegStart.Before(*body.RegEnd)) {
			return httputil.BadRequest("invalid event or registration dates")
		}
		materialChanged := body.Start != nil || body.End != nil || body.RegMode != nil || body.RegType != nil || body.RegStart != nil || body.RegEnd != nil || body.Visibility != nil || body.EventType != nil || body.Metadata != nil || body.AttendanceType != nil || body.Audience != nil || body.MaxParticipants != nil || body.Slug != nil || (body.Title != nil && strings.TrimSpace(*body.Title) != curTitle) ||
			(body.Description != nil && (!curDesc.Valid || *body.Description != curDesc.String)) ||
			(body.LocationName != nil && (!curLoc.Valid || *body.LocationName != curLoc.String)) ||
			(body.MaxCapacity != nil && (!curCap.Valid || *body.MaxCapacity != curCap.Int32))

		nextState := curState
		if curState == "PUBLISHED" && materialChanged {
			var actorGlobalRole string
			_ = tx.QueryRow(ctx, `SELECT global_role::text FROM users WHERE id = $1 AND deleted_at IS NULL`, uid).Scan(&actorGlobalRole)
			if actorGlobalRole != "PLATFORM_ADMIN" && actorGlobalRole != "FACULTY_ADMIN" {
				nextState = "PENDING_APPROVAL"
			}
		}

		var maxCap pgtype.Int4
		if body.MaxCapacity != nil {
			maxCap = pgtype.Int4{Int32: *body.MaxCapacity, Valid: true}
		}
		row := tx.QueryRow(ctx, `
			UPDATE events
			SET title = COALESCE($2, title),
				description = COALESCE($3, description),
				location_name = COALESCE($4, location_name),
				max_capacity = COALESCE($5, max_capacity),
				state = $6::"EventState",start_time=$7,end_time=$8,
                registration_mode=COALESCE($9::"RegistrationMode",registration_mode),
                registration_type=COALESCE($10::"RegistrationType",registration_type),
                registration_start_time=CASE WHEN $9::"RegistrationMode"='NOT_REQUIRED' THEN NULL ELSE COALESCE($11,registration_start_time) END,
                registration_end_time=CASE WHEN $9::"RegistrationMode"='NOT_REQUIRED' THEN NULL ELSE COALESCE($12,registration_end_time) END,
                visibility=COALESCE($13::"EventVisibility",visibility),event_type=COALESCE($14::"EventType",event_type),
                slug=COALESCE($15,slug),metadata=COALESCE($16::jsonb,metadata),attendance_type=COALESCE($17::"AttendanceType",attendance_type),
                max_participants=COALESCE($18,max_participants),audience=COALESCE($19::"EventAudience",audience),
				updated_at = now()
			WHERE id = $1 AND deleted_at IS NULL
			RETURNING id, title, slug, description, start_time, end_time, location_name,
				event_type::text, state::text, registration_type::text, max_capacity, registration_count,is_locked,COALESCE(visibility::text,'PUBLIC'),registration_mode::text,metadata::text,registration_start_time,registration_end_time,attendance_type::text,audience::text,max_participants
		`, eid, optText(body.Title), optText(body.Description), optText(body.LocationName), maxCap, nextState, start, end, body.RegMode, body.RegType, body.RegStart, body.RegEnd, body.Visibility, body.EventType, body.Slug, body.Metadata, body.AttendanceType, body.MaxParticipants, body.Audience)
		ev, sErr := scanEventSummary(row)
		if sErr != nil {
			if errors.Is(sErr, pgx.ErrNoRows) {
				return httputil.NotFound("Event not found")
			}
			return sErr
		}
		if err := saveAudience(ctx, tx, eid, body.eventSettings); err != nil {
			return err
		}
		if nextState == "PENDING_APPROVAL" && curState == "PUBLISHED" {
			var capVal any
			if curCap.Valid {
				capVal = curCap.Int32
			}
			prevJSON, _ := json.Marshal(map[string]any{
				"state": curState, "title": curTitle, "description": nullableText(curDesc),
				"location_name": nullableText(curLoc), "max_capacity": capVal,
			})
			newJSON, _ := json.Marshal(map[string]any{
				"state": nextState, "title": ev["title"], "description": ev["description"],
				"location_name": ev["location_name"], "max_capacity": ev["max_capacity"],
			})
			if _, aErr := tx.Exec(ctx, `
				INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, ip_address)
				VALUES ($1, 'MATERIAL_EDIT_REAPPROVAL_REQUIRED', 'EVENT', $2, $3::jsonb, $4::jsonb, $5)
			`, uid, eid, string(prevJSON), string(newJSON), middleware.ClientIP(r)); aErr != nil {
				return aErr
			}
		}
		resp = ev
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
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
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, dErr := tx.Exec(ctx, `UPDATE events SET deleted_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, eid)
		if dErr != nil {
			return dErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Event not found")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) getFormFields(w http.ResponseWriter, r *http.Request) {
	eid, err := httputil.ParseUUIDParam(r, "id")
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
			SELECT eff.id, eff.field_definition_id, eff.is_required, eff."order",
				fd.key, fd.label, fd.field_type::text, fd.options::text
			FROM event_form_fields eff
			JOIN field_definitions fd ON fd.id = eff.field_definition_id
			WHERE eff.event_id = $1
			ORDER BY eff."order" ASC
		`, eid)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, fdID uuid.UUID
			var isReq bool
			var dispOrder int32
			var key, label, ftype string
			var optsRaw pgtype.Text
			if sErr := rows.Scan(&id, &fdID, &isReq, &dispOrder, &key, &label, &ftype, &optsRaw); sErr != nil {
				return sErr
			}
			var opts any
			if optsRaw.Valid && optsRaw.String != "" {
				_ = json.Unmarshal([]byte(optsRaw.String), &opts)
			}
			items = append(items, map[string]any{
				"id": id.String(), "field_definition_id": fdID.String(),
				"is_required": isReq, "display_order": dispOrder,
				"key": key, "label": label, "field_type": ftype, "options": opts,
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

func (h *Handler) putFormFields(w http.ResponseWriter, r *http.Request) {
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
		if _, dErr := tx.Exec(ctx, `DELETE FROM event_form_fields WHERE event_id = $1`, eid); dErr != nil {
			return dErr
		}
		for _, f := range body.Fields {
			fdID, pErr := uuid.Parse(f.FieldDefinitionID)
			if pErr != nil {
				return httputil.BadRequest("invalid field_definition_id")
			}
			if _, iErr := tx.Exec(ctx, `
				INSERT INTO event_form_fields (id, event_id, field_definition_id, is_required, "order")
				VALUES (gen_random_uuid(), $1, $2, $3, $4)
			`, eid, fdID, f.IsRequired, f.DisplayOrder); iErr != nil {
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

func (h *Handler) submitForApproval(w http.ResponseWriter, r *http.Request) {
	h.callStateRPC(w, r, "PENDING_APPROVAL", `SELECT id FROM submit_event_for_approval($1::uuid)`)
}

func (h *Handler) approve(w http.ResponseWriter, r *http.Request) {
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
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		// L2: Prevent an editor who triggered a material-edit reapproval from approving their own change.
		var lastEditorID pgtype.UUID
		_ = tx.QueryRow(ctx, `
			SELECT actor_id FROM audit_logs
			WHERE entity_type = 'EVENT' AND entity_id = $1 AND action = 'MATERIAL_EDIT_REAPPROVAL_REQUIRED'
			ORDER BY created_at DESC LIMIT 1
		`, eid).Scan(&lastEditorID)
		if lastEditorID.Valid && uuid.UUID(lastEditorID.Bytes) == uid {
			return httputil.Forbidden("Cannot approve your own material edit to a published event")
		}
		var out uuid.UUID
		return tx.QueryRow(ctx, `SELECT id FROM approve_event($1::uuid)`, eid).Scan(&out)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": eid.String(), "state": "PUBLISHED"})
}

func (h *Handler) reject(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Reason          string `json:"reason"`
		RejectionReason string `json:"rejection_reason"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, httputil.BadRequest("invalid rejection body"))
		return
	}
	body.Reason = strings.TrimSpace(body.Reason)
	if body.Reason == "" {
		body.Reason = strings.TrimSpace(body.RejectionReason)
	}
	if n := utf8.RuneCountInString(body.Reason); n < 10 || n > 1000 {
		httputil.HandleError(w, httputil.BadRequest("rejection reason must contain 10 to 1000 characters"))
		return
	}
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
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var out uuid.UUID
		return tx.QueryRow(ctx, `SELECT id FROM reject_event($1::uuid, $2::text)`, eid, body.Reason).Scan(&out)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": eid.String(), "state": "DRAFT"})
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Reason string `json:"reason"`
	}
	_ = httputil.DecodeJSON(r, &body)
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
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var out uuid.UUID
		return tx.QueryRow(ctx, `SELECT id FROM cancel_event($1::uuid, $2::text)`, eid, body.Reason).Scan(&out)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": eid.String(), "state": "CANCELLED"})
}

func (h *Handler) archive(w http.ResponseWriter, r *http.Request) {
	h.callStateRPC(w, r, "ARCHIVED", `SELECT id FROM archive_event($1::uuid)`)
}

func (h *Handler) lock(w http.ResponseWriter, r *http.Request) {
	h.setLock(w, r, true)
}

func (h *Handler) unlock(w http.ResponseWriter, r *http.Request) {
	h.setLock(w, r, false)
}

func (h *Handler) callStateRPC(w http.ResponseWriter, r *http.Request, targetState, query string) {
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
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var out uuid.UUID
		return tx.QueryRow(ctx, query, eid).Scan(&out)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": eid.String(), "state": targetState})
}

func (h *Handler) setLock(w http.ResponseWriter, r *http.Request, locked bool) {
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
	query := `SELECT id FROM unlock_event($1::uuid)`
	if locked {
		query = `SELECT id FROM lock_event($1::uuid)`
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var out uuid.UUID
		return tx.QueryRow(ctx, query, eid).Scan(&out)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": eid.String(), "is_locked": locked})
}

func (h *Handler) listSessions(w http.ResponseWriter, r *http.Request) {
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
			SELECT id, title, start_time, end_time, (now() >= open_at AND now() <= close_at) AS is_open, open_at, close_at
			FROM attendance_sessions
			WHERE event_id = $1 AND deleted_at IS NULL
			ORDER BY start_time ASC
		`, eid)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id uuid.UUID
			var title string
			var st, et time.Time
			var isOpen bool
			var openedAt, closedAt pgtype.Timestamptz
			if sErr := rows.Scan(&id, &title, &st, &et, &isOpen, &openedAt, &closedAt); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{
				"id": id.String(), "title": title,
				"start_time": st.UTC().Format(time.RFC3339Nano), "end_time": et.UTC().Format(time.RFC3339Nano),
				"is_open": isOpen, "opened_at": nullableTime(openedAt), "closed_at": nullableTime(closedAt),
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

func (h *Handler) createSession(w http.ResponseWriter, r *http.Request) {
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
		Title            string   `json:"title"`
		StartTime        string   `json:"start_time"`
		EndTime          string   `json:"end_time"`
		OpenAt           string   `json:"open_at"`
		CloseAt          string   `json:"close_at"`
		GeofenceRadius   *float64 `json:"geofence_radius"`
		VenueLatitude    *float64 `json:"venue_latitude"`
		VenueLongitude   *float64 `json:"venue_longitude"`
		LocationAccuracy *float64 `json:"location_accuracy"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	st, stErr := time.Parse(time.RFC3339, body.StartTime)
	et, etErr := time.Parse(time.RFC3339, body.EndTime)
	if strings.TrimSpace(body.Title) == "" || stErr != nil || etErr != nil || !et.After(st) {
		httputil.HandleError(w, httputil.BadRequest("title and valid start_time < end_time are required"))
		return
	}
	openAt := st
	if strings.TrimSpace(body.OpenAt) != "" {
		parsed, pErr := time.Parse(time.RFC3339, body.OpenAt)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("invalid open_at"))
			return
		}
		openAt = parsed
	}
	closeAt := et
	if strings.TrimSpace(body.CloseAt) != "" {
		parsed, pErr := time.Parse(time.RFC3339, body.CloseAt)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("invalid close_at"))
			return
		}
		closeAt = parsed
	}
	if !closeAt.After(openAt) {
		httputil.HandleError(w, httputil.BadRequest("open_at must be before close_at"))
		return
	}
	geofenceRadius := 50.0
	if body.GeofenceRadius != nil && *body.GeofenceRadius > 0 {
		geofenceRadius = *body.GeofenceRadius
	}

	secretBytes := make([]byte, 32)
	if _, rErr := rand.Read(secretBytes); rErr != nil {
		httputil.HandleError(w, rErr)
		return
	}
	qrSecret := hex.EncodeToString(secretBytes)

	ctx := r.Context()
	var sid uuid.UUID
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var state, attType string
		var isLocked bool
		var evEndTime, dbNow time.Time
		var sessionCount int
		if qErr := tx.QueryRow(ctx, `
			SELECT e.state::text, e.attendance_type::text, e.is_locked, e.end_time, now(),
			       (SELECT COUNT(*)::int FROM attendance_sessions s WHERE s.event_id = e.id AND s.deleted_at IS NULL)
			FROM events e
			WHERE e.id = $1 AND e.deleted_at IS NULL
		`, eid).Scan(&state, &attType, &isLocked, &evEndTime, &dbNow, &sessionCount); qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("Event not found")
			}
			return qErr
		}
		if state != "PUBLISHED" {
			return httputil.UnprocessableEntity("Cannot add sessions to non-published events")
		}
		if attType == "SINGLE" && sessionCount > 0 {
			return httputil.UnprocessableEntity("Event is configured for a single attendance session only.")
		}
		if isLocked || !evEndTime.Add(24*time.Hour).After(dbNow) {
			return httputil.UnprocessableEntity("EVENT_LOCKED")
		}

		return tx.QueryRow(ctx, `
			INSERT INTO attendance_sessions (
				id, event_id, title, start_time, end_time,
				open_at, close_at, geofence_radius,
				venue_latitude, venue_longitude, location_accuracy,
				qr_secret, created_by, updated_at
			)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, now())
			RETURNING id
		`, eid, strings.TrimSpace(body.Title), st, et, openAt, closeAt, geofenceRadius, body.VenueLatitude, body.VenueLongitude, body.LocationAccuracy, qrSecret, uid).Scan(&sid)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": sid.String(), "title": strings.TrimSpace(body.Title)})
}

func (h *Handler) updateSession(w http.ResponseWriter, r *http.Request) {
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
	sid, err := httputil.ParseUUIDParam(r, "sessionId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Title  *string `json:"title"`
		IsOpen *bool   `json:"is_open"`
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
		var isOpen pgtype.Bool
		if body.IsOpen != nil {
			isOpen = pgtype.Bool{Bool: *body.IsOpen, Valid: true}
		}
		tag, uErr := tx.Exec(ctx, `
			UPDATE attendance_sessions
			SET title = COALESCE($3, title),
				open_at = CASE WHEN $4::boolean = true THEN LEAST(open_at, now()) ELSE open_at END,
				close_at = CASE
					WHEN $4::boolean = true THEN GREATEST(close_at, end_time, now() + interval '1 hour')
					WHEN $4::boolean = false THEN LEAST(close_at, now() - interval '1 second')
					ELSE close_at
				END,
				updated_at = now()
			WHERE id = $1 AND event_id = $2 AND deleted_at IS NULL
		`, sid, eid, optText(body.Title), isOpen)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Session not found")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": sid.String(), "status": "updated"})
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEventSummary(r rowScanner) (map[string]any, error) {
	var id uuid.UUID
	var title, evType, state, regType, visibility, regMode, metaRaw string
	var slug, desc, loc pgtype.Text
	var st, et time.Time
	var maxCap pgtype.Int4
	var regCnt int32
	var regStart, regEnd pgtype.Timestamptz
	var attendance, audience string
	var participants *int32
	var isLocked bool
	if err := r.Scan(&id, &title, &slug, &desc, &st, &et, &loc, &evType, &state, &regType, &maxCap, &regCnt, &isLocked, &visibility, &regMode, &metaRaw, &regStart, &regEnd, &attendance, &audience, &participants); err != nil {
		return nil, err
	}
	var mc any
	if maxCap.Valid {
		mc = maxCap.Int32
	}
	var meta any
	if metaRaw != "" {
		_ = json.Unmarshal([]byte(metaRaw), &meta)
	}
	if meta == nil {
		meta = map[string]any{}
	}
	lockState := "UNLOCKED"
	if isLocked {
		lockState = "MANUALLY_LOCKED"
	}
	startStr := st.UTC().Format(time.RFC3339Nano)
	endStr := et.UTC().Format(time.RFC3339Nano)
	return map[string]any{
		"id":                    id.String(),
		"title":                 title,
		"slug":                  nullableText(slug),
		"description":           nullableText(desc),
		"registrationStartTime": nullableTime(regStart), "registrationEndTime": nullableTime(regEnd),
		"attendanceType": attendance, "audience": audience, "maxParticipants": participants,
		"registration_start_time": nullableTime(regStart), "registration_end_time": nullableTime(regEnd), "attendance_type": attendance, "max_participants": participants,
		"startTime":          startStr,
		"start_time":         startStr,
		"endTime":            endStr,
		"end_time":           endStr,
		"locationName":       nullableText(loc),
		"location_name":      nullableText(loc),
		"eventType":          evType,
		"event_type":         evType,
		"state":              state,
		"visibility":         visibility,
		"registrationType":   regType,
		"registration_type":  regType,
		"registrationMode":   regMode,
		"registration_mode":  regMode,
		"maxCapacity":        mc,
		"max_capacity":       mc,
		"registrationCount":  regCnt,
		"registration_count": regCnt,
		"isLocked":           isLocked,
		"lock_state":         lockState,
		"metadata":           meta,
	}, nil
}

func nullableText(t pgtype.Text) any {
	if !t.Valid {
		return nil
	}
	return t.String
}

func nullableTime(t pgtype.Timestamptz) any {
	if !t.Valid {
		return nil
	}
	return t.Time.UTC().Format(time.RFC3339Nano)
}

func optText(p *string) pgtype.Text {
	if p == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *p, Valid: true}
}
