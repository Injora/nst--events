// Package clubs implements /clubs/* endpoints.
package clubs

import (
	"context"
	"errors"
	"net/http"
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

// Handler serves /clubs/*.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs a clubs Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// Routes returns /clubs routes.
func (h *Handler) Routes(authn func(http.Handler) http.Handler, authz *middleware.Authorizer) chi.Router {
	r := chi.NewRouter()
	r.Use(authn)
	clubIDParam := func(r *http.Request) (uuid.UUID, error) { return httputil.ParseUUIDParam(r, "id") }

	r.Get("/search", h.search)
	r.Get("/", h.list)
	r.Get("/{id}", h.get)
	r.With(authz.CanViewClubOversight(clubIDParam)).Get("/{id}/analytics", h.analytics)
	r.With(authz.CanViewClubOversight(clubIDParam)).Get("/{id}/activity", h.activity)
	r.With(authz.RequireRole("PLATFORM_ADMIN")).Post("/", h.create)
	r.With(authz.CanManageClubDetails(clubIDParam)).Patch("/{id}", h.update)
	r.With(authz.RequireRole("PLATFORM_ADMIN")).Patch("/{id}/status", h.updateStatus)
	r.With(authz.CanManageClubMembers(clubIDParam, "CLUB_ADMIN")).Post("/{id}/members", h.addMember)
	r.With(authz.CanManageClubMembers(clubIDParam, "CLUB_ADMIN")).Patch("/{id}/members/{userId}", h.updateMemberRole)
	r.With(authz.CanManageClubMembers(clubIDParam, "CLUB_ADMIN")).Delete("/{id}/members/{userId}", h.removeMember)
	return r
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	if typ := strings.TrimSpace(r.URL.Query().Get("type")); typ != "" && typ != "clubs" {
		httputil.HandleError(w, httputil.BadRequest("Only type=clubs is supported currently"))
		return
	}
	qStr := strings.TrimSpace(r.URL.Query().Get("q"))
	if qStr == "" {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"data":       []any{},
			"pagination": map[string]any{"next_cursor": nil, "has_more": false},
		})
		return
	}
	limit := httputil.ParseLimit(r, 20, 100)
	h.queryClubsList(w, r, uid, qStr, "name", "asc", limit)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 20, 100)
	sortBy := r.URL.Query().Get("sort")
	if sortBy != "created_at" {
		sortBy = "name"
	}
	order := r.URL.Query().Get("order")
	if order != "desc" {
		order = "asc"
	}
	h.queryClubsList(w, r, uid, "", sortBy, order, limit)
}

func (h *Handler) queryClubsList(w http.ResponseWriter, r *http.Request, uid uuid.UUID, searchQ, sortBy, order string, limit int) {
	var cursorID uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("cursor")); raw != "" {
		p, pErr := uuid.Parse(raw)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid cursor UUID"))
			return
		}
		cursorID = p
	}

	ctx := r.Context()
	var items []map[string]any
	var nextCursor any
	var hasMore bool

	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		query := `
			SELECT c.id, c.name, c.description, c.banner_url, c.status::text,
				(SELECT COUNT(*)::bigint FROM club_memberships cm WHERE cm.club_id = c.id AND cm.deleted_at IS NULL) AS member_count,
				(SELECT COUNT(*)::bigint FROM event_clubs ec WHERE ec.club_id = c.id) AS event_count
			FROM clubs c
			WHERE c.deleted_at IS NULL
		`
		args := []any{}
		idx := 1
		if searchQ != "" {
			query += " AND c.name ILIKE $" + strconv.Itoa(idx)
			args = append(args, "%"+searchQ+"%")
			idx++
		}
		col := "c.name"
		if sortBy == "created_at" {
			col = "c.created_at"
		}
		dir := "ASC"
		cmp := ">"
		if order == "desc" {
			dir = "DESC"
			cmp = "<"
		}
		if cursorID != uuid.Nil {
			var curName string
			var curCreatedAt time.Time
			if cErr := tx.QueryRow(ctx, `SELECT name, created_at FROM clubs WHERE id = $1 AND deleted_at IS NULL`, cursorID).Scan(&curName, &curCreatedAt); cErr != nil {
				if errors.Is(cErr, pgx.ErrNoRows) {
					return httputil.BadRequest("Invalid cursor UUID")
				}
				return cErr
			}
			if sortBy == "created_at" {
				query += " AND (c.created_at, c.id) " + cmp + " ($" + strconv.Itoa(idx) + ", $" + strconv.Itoa(idx+1) + ")"
				args = append(args, curCreatedAt, cursorID)
			} else {
				query += " AND (c.name, c.id) " + cmp + " ($" + strconv.Itoa(idx) + ", $" + strconv.Itoa(idx+1) + ")"
				args = append(args, curName, cursorID)
			}
			idx += 2
		}
		query += " ORDER BY " + col + " " + dir + ", c.id " + dir + " LIMIT $" + strconv.Itoa(idx)
		args = append(args, limit+1)

		rows, qErr := tx.Query(ctx, query, args...)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()

		items = make([]map[string]any, 0, limit+1)
		for rows.Next() {
			var id uuid.UUID
			var name, status string
			var desc, banner pgtype.Text
			var memCnt, evCnt int64
			if sErr := rows.Scan(&id, &name, &desc, &banner, &status, &memCnt, &evCnt); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{
				"id":           id.String(),
				"name":         name,
				"description":  nullableText(desc),
				"banner_url":   nullableText(banner),
				"status":       status,
				"member_count": memCnt,
				"event_count":  evCnt,
			})
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(items) > limit {
			hasMore = true
			items = items[:limit]
			nextCursor = items[limit-1]["id"]
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"data":       items,
		"pagination": map[string]any{"next_cursor": nextCursor, "has_more": hasMore},
	})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	clubID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		return h.buildClubDetail(ctx, q, clubID, &resp)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) analytics(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	clubID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		counts, cErr := q.GetClubAnalyticsCounts(ctx, clubID)
		if cErr != nil {
			return cErr
		}

		pipeline := map[string]int{
			"DRAFT":            0,
			"PENDING_APPROVAL": 0,
			"PUBLISHED":        0,
			"LOCKED":           0,
			"ARCHIVED":         0,
		}
		rows, pErr := tx.Query(ctx, `
			SELECT e.state::text, COUNT(*)::int
			FROM events e
			JOIN event_clubs ec ON ec.event_id = e.id
			WHERE ec.club_id = $1 AND e.deleted_at IS NULL
			GROUP BY e.state
		`, clubID)
		if pErr != nil {
			return pErr
		}
		for rows.Next() {
			var state string
			var cnt int
			if sErr := rows.Scan(&state, &cnt); sErr != nil {
				rows.Close()
				return sErr
			}
			pipeline[state] = cnt
		}
		if rErr := rows.Err(); rErr != nil {
			rows.Close()
			return rErr
		}
		rows.Close()

		var totalAttendance, uniqueAttendees, attendedRegistrations int
		if aErr := tx.QueryRow(ctx, `
			SELECT
				COUNT(*)::int,
				COUNT(DISTINCT ar.user_id)::int, COUNT(DISTINCT er.id)::int
			FROM attendance_records ar
			JOIN attendance_sessions s ON s.id = ar.session_id
			JOIN event_clubs ec ON ec.event_id = s.event_id
			LEFT JOIN event_registrations er ON er.event_id=s.event_id AND er.user_id=ar.user_id
              AND er.deleted_at IS NULL AND er.registration_status='REGISTERED'
            WHERE ec.club_id = $1 AND ar.status = 'PRESENT'
		`, clubID).Scan(&totalAttendance, &uniqueAttendees, &attendedRegistrations); aErr != nil {
			return aErr
		}

		attendanceRate := 0
		if counts.TotalRegistrations > 0 {
			attendanceRate = int((float64(attendedRegistrations)/float64(counts.TotalRegistrations))*100 + 0.5)
		}

		resp = map[string]any{
			"club_id":             clubID.String(),
			"total_events":        counts.TotalEvents,
			"member_count":        counts.MemberCount,
			"total_registrations": counts.TotalRegistrations,
			"total_attendance":    totalAttendance,
			"unique_attendees":    uniqueAttendees,
			"attendance_rate":     attendanceRate,
			"pipeline_counts":     pipeline,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) activity(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	clubID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		rows, qErr := q.ListClubRecentEvents(ctx, clubID)
		if qErr != nil {
			return qErr
		}
		items = make([]map[string]any, 0, len(rows))
		for _, ev := range rows {
			items = append(items, map[string]any{
				"id":         ev.ID.String(),
				"title":      ev.Title,
				"state":      ev.State,
				"created_at": ev.CreatedAt.UTC().Format(time.RFC3339Nano),
			})
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Name           string  `json:"name"`
		Description    *string `json:"description"`
		InitialAdminID string  `json:"initial_admin_id"`
		BannerURL      *string `json:"banner_url"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	initAdminID, pErr := uuid.Parse(strings.TrimSpace(body.InitialAdminID))
	if body.Name == "" || len(body.Name) > 120 || pErr != nil || initAdminID == uuid.Nil {
		httputil.HandleError(w, httputil.BadRequest("name (1-120 chars) and valid initial_admin_id are required"))
		return
	}
	if body.Description != nil && len(*body.Description) > 5000 {
		httputil.HandleError(w, httputil.BadRequest("description must not exceed 5000 characters"))
		return
	}
	if body.BannerURL != nil {
		if uErr := httputil.ValidateHTTPURL(*body.BannerURL); uErr != nil {
			httputil.HandleError(w, uErr)
			return
		}
	}

	ctx := r.Context()
	var created sqlc.CreateClubRow
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		c, cErr := q.CreateClub(ctx, sqlc.CreateClubParams{
			Name:        body.Name,
			Description: optText(body.Description),
			BannerUrl:   optText(body.BannerURL),
		})
		if cErr != nil {
			return cErr
		}
		if _, mErr := q.AddClubMembership(ctx, sqlc.AddClubMembershipParams{
			ClubID:  c.ID,
			UserID:  initAdminID,
			Column3: "CLUB_ADMIN",
		}); mErr != nil {
			return mErr
		}
		if sErr := q.IncrementUserSecurityVersion(ctx, initAdminID); sErr != nil {
			return sErr
		}
		created = c
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	_ = database.WithUserContext(ctx, h.pool, initAdminID, func(q *sqlc.Queries) error {
		return q.RevokeUserRefreshTokens(ctx, initAdminID)
	})
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":     created.ID.String(),
		"name":   created.Name,
		"status": created.Status,
	})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	clubID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		BannerURL   *string `json:"banner_url"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if body.Name != nil {
		trimmed := strings.TrimSpace(*body.Name)
		if trimmed == "" || len(trimmed) > 120 {
			httputil.HandleError(w, httputil.BadRequest("name must be 1 to 120 characters"))
			return
		}
	}
	if body.Description != nil && len(*body.Description) > 5000 {
		httputil.HandleError(w, httputil.BadRequest("description must not exceed 5000 characters"))
		return
	}
	if body.BannerURL != nil {
		if uErr := httputil.ValidateHTTPURL(*body.BannerURL); uErr != nil {
			httputil.HandleError(w, uErr)
			return
		}
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		cur, cErr := q.GetClubByID(ctx, clubID)
		if cErr != nil || cur.DeletedAt.Valid {
			return httputil.NotFound("Club not found")
		}
		name := cur.Name
		if body.Name != nil && strings.TrimSpace(*body.Name) != "" {
			name = strings.TrimSpace(*body.Name)
		}
		if _, uErr := q.UpdateClubDetails(ctx, sqlc.UpdateClubDetailsParams{
			ID:          clubID,
			Name:        name,
			Column3:     body.Description != nil,
			Description: optText(body.Description),
			Column5:     body.BannerURL != nil,
			BannerUrl:   optText(body.BannerURL),
		}); uErr != nil {
			return uErr
		}
		return h.buildClubDetail(ctx, q, clubID, &resp)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) updateStatus(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	clubID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if body.Status != "ACTIVE" && body.Status != "SUSPENDED" && body.Status != "ARCHIVED" {
		httputil.HandleError(w, httputil.BadRequest("Invalid club status"))
		return
	}
	ctx := r.Context()
	var updated sqlc.UpdateClubStatusRow
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		row, qErr := q.UpdateClubStatus(ctx, sqlc.UpdateClubStatusParams{ID: clubID, Column2: sqlc.ClubStatus(body.Status)})
		if qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("Club not found")
			}
			return qErr
		}
		updated = row
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":     updated.ID.String(),
		"name":   updated.Name,
		"status": updated.Status,
	})
}

func isPrivilegedClubRole(role string) bool {
	return role == "FACULTY_MENTOR" || role == "CLUB_ADMIN"
}

func isEligibleForFacultyMentor(globalRole string) bool {
	return globalRole == "FACULTY_MENTOR" || globalRole == "FACULTY_ADMIN" || globalRole == "PLATFORM_ADMIN"
}

// ensureClubMembershipMutationAllowed enforces DEC-07 role boundaries in Go before DB mutation:
// - Only PLATFORM_ADMIN or FACULTY_ADMIN may grant, modify, or remove FACULTY_MENTOR or CLUB_ADMIN.
// - Granting club FACULTY_MENTOR requires the target user to hold a global faculty/admin role.
func ensureClubMembershipMutationAllowed(ctx context.Context, tx pgx.Tx, actorUID, targetUID uuid.UUID, existingRole, targetRole string) error {
	var actorGlobalRole string
	if err := tx.QueryRow(ctx, `SELECT global_role::text FROM users WHERE id = $1 AND deleted_at IS NULL`, actorUID).Scan(&actorGlobalRole); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httputil.Forbidden("Actor not found")
		}
		return err
	}
	if actorGlobalRole == "FACULTY_ADMIN" {
		if !isPrivilegedClubRole(existingRole) && !isPrivilegedClubRole(targetRole) {
			return httputil.Forbidden("FACULTY_ADMIN can only manage FACULTY_MENTOR or CLUB_ADMIN roles")
		}
	} else if actorGlobalRole != "PLATFORM_ADMIN" && (isPrivilegedClubRole(existingRole) || isPrivilegedClubRole(targetRole)) {
		return httputil.Forbidden("Only PLATFORM_ADMIN or FACULTY_ADMIN can manage FACULTY_MENTOR or CLUB_ADMIN roles")
	}

	if targetRole == "FACULTY_MENTOR" {
		var targetGlobalRole string
		if err := tx.QueryRow(ctx, `SELECT global_role::text FROM users WHERE id = $1 AND deleted_at IS NULL`, targetUID).Scan(&targetGlobalRole); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httputil.NotFound("Target user not found")
			}
			return err
		}
		if !isEligibleForFacultyMentor(targetGlobalRole) {
			return httputil.UnprocessableEntity("Target user must hold a global FACULTY_MENTOR, FACULTY_ADMIN, or PLATFORM_ADMIN role")
		}
	}
	return nil
}

func (h *Handler) addMember(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	clubID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		UserID string `json:"user_id"`
		Role   string `json:"role"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetUID, pErr := uuid.Parse(strings.TrimSpace(body.UserID))
	if pErr != nil || targetUID == uuid.Nil || !isValidClubRole(body.Role) {
		httputil.HandleError(w, httputil.BadRequest("valid user_id and role are required"))
		return
	}
	ctx := r.Context()
	var added sqlc.AddClubMembershipRow
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		if authErr := ensureClubMembershipMutationAllowed(ctx, tx, uid, targetUID, "", body.Role); authErr != nil {
			return authErr
		}
		if _, gErr := q.GetActiveClubMembership(ctx, sqlc.GetActiveClubMembershipParams{ClubID: clubID, UserID: targetUID}); gErr == nil {
			return httputil.Conflict("ALREADY_MEMBER", "User is already an active member of this club")
		} else if !errors.Is(gErr, pgx.ErrNoRows) {
			return gErr
		}
		m, mErr := q.AddClubMembership(ctx, sqlc.AddClubMembershipParams{
			ClubID:  clubID,
			UserID:  targetUID,
			Column3: sqlc.ClubRole(body.Role),
		})
		if mErr != nil {
			return mErr
		}
		if sErr := q.IncrementUserSecurityVersion(ctx, targetUID); sErr != nil {
			return sErr
		}
		added = m
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	_ = database.WithUserContext(ctx, h.pool, targetUID, func(q *sqlc.Queries) error {
		return q.RevokeUserRefreshTokens(ctx, targetUID)
	})
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":      added.ID.String(),
		"user_id": added.UserID.String(),
		"role":    added.Role,
	})
}

func (h *Handler) updateMemberRole(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	clubID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetUID, err := httputil.ParseUUIDParam(r, "userId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Role string `json:"role"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if !isValidClubRole(body.Role) {
		httputil.HandleError(w, httputil.BadRequest("Invalid club role"))
		return
	}
	ctx := r.Context()
	var updated sqlc.UpdateClubMembershipRoleRow
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		mem, mErr := q.GetActiveClubMembership(ctx, sqlc.GetActiveClubMembershipParams{ClubID: clubID, UserID: targetUID})
		if mErr != nil {
			if errors.Is(mErr, pgx.ErrNoRows) {
				return httputil.NotFound("Membership not found")
			}
			return mErr
		}
		if authErr := ensureClubMembershipMutationAllowed(ctx, tx, uid, targetUID, mem.Role, body.Role); authErr != nil {
			return authErr
		}
		row, uErr := q.UpdateClubMembershipRole(ctx, sqlc.UpdateClubMembershipRoleParams{ID: mem.ID, Column2: sqlc.ClubRole(body.Role)})
		if uErr != nil {
			return uErr
		}
		if sErr := q.IncrementUserSecurityVersion(ctx, targetUID); sErr != nil {
			return sErr
		}
		clubName := "the club"
		if c, cErr := q.GetClubByID(ctx, clubID); cErr == nil {
			clubName = c.Name
		}
		if nErr := notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
			UserID:         targetUID,
			Type:           "ROLE_CHANGED",
			Title:          "Your role has been updated",
			Body:           "You are now a " + body.Role + " in " + clubName + ".",
			PreferenceGate: "push_enabled",
			Metadata: map[string]any{
				"schema_version": 1,
				"routing":        map[string]any{"target": "/clubs/" + clubID.String(), "fallback": "/clubs", "params": map[string]any{"club_id": clubID.String()}},
				"entity_ids":     map[string]any{"club_id": clubID.String()},
				"action_payload": map[string]any{"role": body.Role},
			},
			IdempotencyString: "ROLE_CHANGED" + targetUID.String() + clubID.String() + body.Role,
		}); nErr != nil {
			return nErr
		}
		updated = row
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	_ = database.WithUserContext(ctx, h.pool, targetUID, func(q *sqlc.Queries) error {
		return q.RevokeUserRefreshTokens(ctx, targetUID)
	})
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":      updated.ID.String(),
		"user_id": updated.UserID.String(),
		"role":    updated.Role,
	})
}

func (h *Handler) removeMember(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	clubID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetUID, err := httputil.ParseUUIDParam(r, "userId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		mem, mErr := q.GetActiveClubMembership(ctx, sqlc.GetActiveClubMembershipParams{ClubID: clubID, UserID: targetUID})
		if mErr != nil {
			if errors.Is(mErr, pgx.ErrNoRows) {
				return httputil.NotFound("Membership not found")
			}
			return mErr
		}
		if authErr := ensureClubMembershipMutationAllowed(ctx, tx, uid, targetUID, mem.Role, ""); authErr != nil {
			return authErr
		}
		if dErr := q.SoftDeleteClubMembership(ctx, mem.ID); dErr != nil {
			return dErr
		}
		return q.IncrementUserSecurityVersion(ctx, targetUID)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	_ = database.WithUserContext(ctx, h.pool, targetUID, func(q *sqlc.Queries) error {
		return q.RevokeUserRefreshTokens(ctx, targetUID)
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) buildClubDetail(ctx context.Context, q *sqlc.Queries, clubID uuid.UUID, out *map[string]any) error {
	club, err := q.GetClubByID(ctx, clubID)
	if err != nil || club.DeletedAt.Valid {
		return httputil.NotFound("Club not found")
	}
	members, err := q.ListClubMembersWithProfile(ctx, clubID)
	if err != nil {
		return err
	}
	evCount, err := q.CountClubEvents(ctx, clubID)
	if err != nil {
		return err
	}
	memDTOs := make([]map[string]any, 0, len(members))
	for _, m := range members {
		memDTOs = append(memDTOs, map[string]any{
			"user_id":    m.UserID.String(),
			"role":       m.Role,
			"full_name":  m.FullName,
			"avatar_url": nullableText(m.AvatarUrl),
		})
	}
	*out = map[string]any{
		"id":          club.ID.String(),
		"name":        club.Name,
		"description": nullableText(club.Description),
		"banner_url":  nullableText(club.BannerUrl),
		"status":      club.Status,
		"event_count": evCount,
		"members":     memDTOs,
	}
	return nil
}

func isValidClubRole(role string) bool {
	return role == "CLUB_ADMIN" || role == "CORE_MEMBER" || role == "MEMBER" || role == "FACULTY_MENTOR"
}

func optText(p *string) pgtype.Text {
	if p == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *p, Valid: true}
}

func nullableText(t pgtype.Text) any {
	if !t.Valid {
		return nil
	}
	return t.String
}
