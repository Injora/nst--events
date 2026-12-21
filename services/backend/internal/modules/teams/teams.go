// Package teams implements Phase F team and admin-team endpoints.
package teams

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
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/notifications"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/registrations"
)

// Handler serves /v1/events/{id}/teams, /v1/teams/*, and /v1/admin/teams/* endpoints.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs a teams Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// MountEventRoutes registers /events/{id}/teams routes under /v1.
func (h *Handler) MountEventRoutes(r chi.Router, authn func(http.Handler) http.Handler) {
	r.With(authn).Get("/{id}/teams", h.listTeams)
	r.With(authn).Post("/{id}/teams", h.createTeam)
}

// MountTeamRoutes registers /v1/teams/{id}/* routes (excluding GET /{id}/invitations preserved from Phase D).
func (h *Handler) MountTeamRoutes(r chi.Router, authn func(http.Handler) http.Handler) {
	r.With(authn).Get("/{id}", h.getTeamByID)
	r.With(authn).Post("/{id}/join", h.joinTeam)
	r.With(authn).Delete("/{id}/leave", h.leaveTeam)
	r.With(authn).Post("/{id}/transfer-leadership", h.transferLeadership)
	r.With(authn).Delete("/{id}/members/{userId}", h.removeMember)
}

// MountAdminRoutes registers /v1/admin/teams/{id}/* routes with CLUB_ADMIN primary-club scoping.
func (h *Handler) MountAdminRoutes(r chi.Router, authn func(http.Handler) http.Handler, authz *middleware.Authorizer) {
	eventIDFromTeam := func(req *http.Request) (uuid.UUID, error) {
		uid, uErr := httputil.RequireUserID(req)
		if uErr != nil {
			return uuid.Nil, uErr
		}
		teamID, err := httputil.ParseUUIDParam(req, "id")
		if err != nil {
			return uuid.Nil, err
		}
		ctx := req.Context()
		var eventID uuid.UUID
		qErr := database.WithUserContextTx(ctx, h.pool, uid, func(_ pgx.Tx, q *sqlc.Queries) error {
			id, err := q.GetTeamEventID(ctx, teamID)
			if err != nil {
				return err
			}
			eventID = id
			return nil
		})
		if errors.Is(qErr, pgx.ErrNoRows) {
			return uuid.Nil, nil
		}
		if qErr != nil {
			return uuid.Nil, qErr
		}
		return eventID, nil
	}

	r.With(authn, authz.CanManageEvent(eventIDFromTeam, "CLUB_ADMIN")).Post("/{id}/promote-waitlist", h.adminPromoteWaitlist)
	r.With(authn, authz.CanManageEvent(eventIDFromTeam, "CLUB_ADMIN")).Post("/{id}/cancel", h.adminCancelTeam)
	r.With(authn, authz.CanManageEvent(eventIDFromTeam, "CLUB_ADMIN")).Delete("/{id}/members/{userId}", h.adminRemoveMember)
	r.With(authn, authz.CanManageEvent(eventIDFromTeam, "CLUB_ADMIN")).Post("/{id}/transfer-leadership", h.adminTransferLeadership)
}

type teamMemberDTO struct {
	UserID             string `json:"user_id"`
	FullName           string `json:"full_name"`
	RegistrationStatus string `json:"registration_status"`
}

type teamListItemDTO struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	LeaderID     string          `json:"leader_id"`
	Status       string          `json:"status"`
	BelowMinimum bool            `json:"below_minimum"`
	LeaderName   string          `json:"leader_name"`
	MemberCount  int             `json:"member_count"`
	Members      []teamMemberDTO `json:"members"`
}

type teamDetailDTO struct {
	teamListItemDTO
	EventID         string `json:"event_id"`
	MinimumTeamSize *int   `json:"minimum_team_size"`
	MaximumTeamSize *int   `json:"maximum_team_size"`
}

type listTeamsPaginationDTO struct {
	NextCursor *string `json:"nextCursor,omitempty"`
}

type listTeamsResponseDTO struct {
	Data       []teamListItemDTO      `json:"data"`
	Pagination listTeamsPaginationDTO `json:"pagination"`
}

type teamProjections struct {
	counts      map[uuid.UUID]int
	leaderNames map[uuid.UUID]string
	rosters     map[uuid.UUID][]teamMemberDTO
}

func hydrateTeamProjections(ctx context.Context, tx pgx.Tx, teamIDs []uuid.UUID) (teamProjections, error) {
	proj := teamProjections{
		counts:      make(map[uuid.UUID]int, len(teamIDs)),
		leaderNames: make(map[uuid.UUID]string, len(teamIDs)),
		rosters:     make(map[uuid.UUID][]teamMemberDTO, len(teamIDs)),
	}
	if len(teamIDs) == 0 {
		return proj, nil
	}

	pgIDs := make([]pgtype.UUID, len(teamIDs))
	for i, id := range teamIDs {
		pgIDs[i] = pgtype.UUID{Bytes: id, Valid: true}
	}

	countRows, err := tx.Query(ctx, `SELECT team_id, member_count FROM public.get_team_member_counts($1::uuid[])`, pgIDs)
	if err != nil {
		return proj, err
	}
	for countRows.Next() {
		var tid uuid.UUID
		var cnt int
		if sErr := countRows.Scan(&tid, &cnt); sErr != nil {
			countRows.Close()
			return proj, sErr
		}
		proj.counts[tid] = cnt
	}
	if rErr := countRows.Err(); rErr != nil {
		countRows.Close()
		return proj, rErr
	}
	countRows.Close()

	leaderRows, err := tx.Query(ctx, `SELECT team_id, leader_name FROM public.get_team_leader_display_names($1::uuid[])`, pgIDs)
	if err != nil {
		return proj, err
	}
	for leaderRows.Next() {
		var tid uuid.UUID
		var name string
		if sErr := leaderRows.Scan(&tid, &name); sErr != nil {
			leaderRows.Close()
			return proj, sErr
		}
		if name == "" {
			name = "Team Leader"
		}
		proj.leaderNames[tid] = name
	}
	if rErr := leaderRows.Err(); rErr != nil {
		leaderRows.Close()
		return proj, rErr
	}
	leaderRows.Close()

	rosterRows, err := tx.Query(ctx, `SELECT team_id, user_id, full_name, registration_status FROM public.get_authorized_team_rosters($1::uuid[])`, pgIDs)
	if err != nil {
		return proj, err
	}
	defer rosterRows.Close()
	for rosterRows.Next() {
		var tid, memberID uuid.UUID
		var fullName, regStatus string
		if sErr := rosterRows.Scan(&tid, &memberID, &fullName, &regStatus); sErr != nil {
			return proj, sErr
		}
		if fullName == "" {
			fullName = "Unknown"
		}
		proj.rosters[tid] = append(proj.rosters[tid], teamMemberDTO{
			UserID:             memberID.String(),
			FullName:           fullName,
			RegistrationStatus: regStatus,
		})
	}
	if rErr := rosterRows.Err(); rErr != nil {
		return proj, rErr
	}
	return proj, nil
}

func parseEventTeamBounds(metadata []byte) (minSize *int, maxSize *int) {
	if len(metadata) == 0 {
		return nil, nil
	}
	var meta struct {
		MinimumTeamSize *int `json:"minimum_team_size"`
		MaximumTeamSize *int `json:"maximum_team_size"`
	}
	if err := json.Unmarshal(metadata, &meta); err != nil {
		return nil, nil
	}
	return meta.MinimumTeamSize, meta.MaximumTeamSize
}

func isCallerEventOrganizer(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, uid, eventID, createdBy uuid.UUID) (bool, bool, error) {
	var globalRole string
	if err := tx.QueryRow(ctx, `SELECT global_role::text FROM users WHERE id = $1`, uid).Scan(&globalRole); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, false, err
	}
	if globalRole == "PLATFORM_ADMIN" || globalRole == "FACULTY_ADMIN" {
		return true, true, nil
	}
	if createdBy == uid {
		return false, true, nil
	}
	isOrg, err := q.IsEventOrganizerForTeams(ctx, sqlc.IsEventOrganizerForTeamsParams{
		EventID: eventID,
		UserID:  uid,
	})
	if err != nil {
		return false, false, err
	}
	return false, isOrg, nil
}

func buildTeamListItem(id uuid.UUID, name string, leaderID uuid.UUID, status string, minSize *int, proj teamProjections) teamListItemDTO {
	cnt := proj.counts[id]
	leaderName := proj.leaderNames[id]
	if leaderName == "" {
		leaderName = "Team Leader"
	}
	members := proj.rosters[id]
	if members == nil {
		members = []teamMemberDTO{}
	}
	belowMin := false
	if status == "REGISTERED" && minSize != nil {
		belowMin = cnt < *minSize
	}
	return teamListItemDTO{
		ID:           id.String(),
		Name:         name,
		LeaderID:     leaderID.String(),
		Status:       status,
		BelowMinimum: belowMin,
		LeaderName:   leaderName,
		MemberCount:  cnt,
		Members:      members,
	}
}

func (h *Handler) listTeams(w http.ResponseWriter, r *http.Request) {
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
	var cursorID pgtype.UUID
	if rawCursor := strings.TrimSpace(r.URL.Query().Get("cursor")); rawCursor != "" {
		parsed, pErr := uuid.Parse(rawCursor)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid cursor"))
			return
		}
		cursorID = pgtype.UUID{Bytes: parsed, Valid: true}
	}

	const pageLimit = 50
	ctx := r.Context()
	var resp listTeamsResponseDTO
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		ev, evErr := q.GetEventForTeams(ctx, eventID)
		if errors.Is(evErr, pgx.ErrNoRows) || ev.DeletedAt.Valid {
			return httputil.NotFound("Event not found")
		}
		if evErr != nil {
			return evErr
		}
		minSize, _ := parseEventTeamBounds(ev.Metadata)

		isGlobalAdmin, isEventOrganizer, orgErr := isCallerEventOrganizer(ctx, tx, q, uid, eventID, ev.CreatedBy)
		if orgErr != nil {
			return orgErr
		}

		if !isGlobalAdmin && !isEventOrganizer {
			userTeamID, tErr := q.GetUserActiveTeamForEvent(ctx, sqlc.GetUserActiveTeamForEventParams{
				EventID: eventID,
				UserID:  uid,
			})
			if errors.Is(tErr, pgx.ErrNoRows) || !userTeamID.Valid {
				return httputil.Forbidden("Public squad directory enumeration is disabled. Join using a Squad Identifier.")
			}
			if tErr != nil {
				return tErr
			}

			userTeam, uErr := q.GetTeamByID(ctx, uuid.UUID(userTeamID.Bytes))
			if errors.Is(uErr, pgx.ErrNoRows) {
				resp = listTeamsResponseDTO{Data: []teamListItemDTO{}}
				return nil
			}
			if uErr != nil {
				return uErr
			}
			tid := userTeam.ID
			proj, pErr := hydrateTeamProjections(ctx, tx, []uuid.UUID{tid})
			if pErr != nil {
				return pErr
			}
			resp = listTeamsResponseDTO{
				Data: []teamListItemDTO{buildTeamListItem(tid, userTeam.Name, userTeam.LeaderID, userTeam.Status, minSize, proj)},
			}
			return nil
		}

		var cursorCreatedAt pgtype.Timestamptz
		if cursorID.Valid {
			if cErr := tx.QueryRow(ctx, `SELECT created_at FROM teams WHERE id = $1 AND deleted_at IS NULL`, cursorID).Scan(&cursorCreatedAt); cErr != nil && !errors.Is(cErr, pgx.ErrNoRows) {
				return cErr
			}
		}

		rows, lErr := q.ListEventTeamsAsc(ctx, sqlc.ListEventTeamsAscParams{
			EventID:         eventID,
			Limit:           pageLimit + 1,
			CursorCreatedAt: cursorCreatedAt,
			CursorID:        cursorID,
		})
		if lErr != nil {
			return lErr
		}

		var nextCursor *string
		if len(rows) > pageLimit {
			nc := rows[pageLimit-1].ID.String()
			nextCursor = &nc
			rows = rows[:pageLimit]
		}

		teamIDs := make([]uuid.UUID, len(rows))
		for i, row := range rows {
			teamIDs[i] = row.ID
		}
		proj, pErr := hydrateTeamProjections(ctx, tx, teamIDs)
		if pErr != nil {
			return pErr
		}

		items := make([]teamListItemDTO, 0, len(rows))
		for _, row := range rows {
			items = append(items, buildTeamListItem(
				row.ID,
				row.Name,
				row.LeaderID,
				row.Status,
				minSize,
				proj,
			))
		}
		resp = listTeamsResponseDTO{
			Data:       items,
			Pagination: listTeamsPaginationDTO{NextCursor: nextCursor},
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) createTeam(w http.ResponseWriter, r *http.Request) {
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
		TeamName  string                            `json:"team_name"`
		Responses []registrations.FormResponseInput `json:"responses"`
	}
	if dErr := httputil.DecodeJSON(r, &body); dErr != nil {
		httputil.HandleError(w, dErr)
		return
	}
	if len(body.TeamName) < 3 || len(body.TeamName) > 50 {
		httputil.HandleError(w, httputil.BadRequest("team_name must be between 3 and 50 characters"))
		return
	}

	ctx := r.Context()
	var out struct {
		TeamID         string `json:"team_id"`
		Name           string `json:"name"`
		LeaderID       string `json:"leader_id"`
		Status         string `json:"status"`
		RegistrationID string `json:"registration_id"`
	}
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		if eErr := registrations.ValidateRegistrationEligibility(ctx, tx, q, uid, eventID); eErr != nil {
			return eErr
		}
		if vErr := registrations.ValidateRegistrationResponses(ctx, tx, eventID, body.Responses); vErr != nil {
			return vErr
		}
		var raw json.RawMessage
		if qErr := tx.QueryRow(ctx, `SELECT create_team($1::uuid, $2)`, eventID, body.TeamName).Scan(&raw); qErr != nil {
			return qErr
		}
		var created struct {
			TeamID         string `json:"team_id"`
			Status         string `json:"status"`
			RegistrationID string `json:"registration_id"`
		}
		if uErr := json.Unmarshal(raw, &created); uErr != nil {
			return uErr
		}
		if len(body.Responses) > 0 && created.RegistrationID != "" {
			regID, pErr := uuid.Parse(created.RegistrationID)
			if pErr != nil {
				return pErr
			}
			if sErr := registrations.SaveRegistrationResponses(ctx, tx, uid, regID, body.Responses); sErr != nil {
				return sErr
			}
		}
		out.TeamID = created.TeamID
		out.Name = body.TeamName
		out.LeaderID = uid.String()
		out.Status = created.Status
		out.RegistrationID = created.RegistrationID
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, out)
}

func (h *Handler) getTeamByID(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	teamID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, httputil.BadRequest("Invalid Squad Identifier (must be a valid UUID)"))
		return
	}
	var expectedEventID *uuid.UUID
	if rawEv := strings.TrimSpace(r.URL.Query().Get("eventId")); rawEv != "" {
		parsed, pErr := uuid.Parse(rawEv)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid event ID"))
			return
		}
		expectedEventID = &parsed
	}

	ctx := r.Context()
	var resp teamDetailDTO
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		team, tErr := q.GetTeamByID(ctx, teamID)
		if errors.Is(tErr, pgx.ErrNoRows) {
			return httputil.NotFound("Team not found")
		}
		if tErr != nil {
			return tErr
		}
		teamEventID := team.EventID
		teamLeaderID := team.LeaderID

		ev, evErr := q.GetEventForTeams(ctx, team.EventID)
		if errors.Is(evErr, pgx.ErrNoRows) || ev.DeletedAt.Valid {
			return httputil.NotFound("Team not found")
		}
		if evErr != nil {
			return evErr
		}

		isGlobalAdmin, isEventOrganizer, orgErr := isCallerEventOrganizer(ctx, tx, q, uid, teamEventID, ev.CreatedBy)
		if orgErr != nil {
			return orgErr
		}

		isTeamMember := teamLeaderID == uid
		if !isGlobalAdmin && !isEventOrganizer && !isTeamMember {
			reg, rErr := q.GetUserActiveRegistrationForEvent(ctx, sqlc.GetUserActiveRegistrationForEventParams{
				EventID: team.EventID,
				UserID:  uid,
			})
			if rErr == nil && reg.TeamID.Valid && uuid.UUID(reg.TeamID.Bytes) == teamID {
				isTeamMember = true
			} else if rErr != nil && !errors.Is(rErr, pgx.ErrNoRows) {
				return rErr
			}
		}

		if !isGlobalAdmin && !isEventOrganizer && !isTeamMember && expectedEventID == nil {
			return httputil.BadRequest("Event ID is required for squad lookup")
		}
		if expectedEventID != nil && *expectedEventID != teamEventID {
			return httputil.BadRequest("This squad does not belong to this event")
		}

		proj, pErr := hydrateTeamProjections(ctx, tx, []uuid.UUID{teamID})
		if pErr != nil {
			return pErr
		}
		minSize, maxSize := parseEventTeamBounds(ev.Metadata)
		memberCount := proj.counts[teamID]

		if expectedEventID != nil {
			if vErr := validateTeamLookupJoinability(ctx, tx, q, uid, teamEventID, teamID, team.Status, ev, memberCount, maxSize); vErr != nil {
				return vErr
			}
		}

		resp = teamDetailDTO{
			teamListItemDTO: buildTeamListItem(teamID, team.Name, teamLeaderID, team.Status, minSize, proj),
			EventID:         teamEventID.String(),
			MinimumTeamSize: minSize,
			MaximumTeamSize: maxSize,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func validateTeamLookupJoinability(
	ctx context.Context,
	_ pgx.Tx,
	q *sqlc.Queries,
	uid, eventID, teamID uuid.UUID,
	teamStatus string,
	ev sqlc.GetEventForTeamsRow,
	memberCount int,
	maxSize *int,
) error {
	if teamStatus == "CANCELLED" {
		return httputil.BadRequest("This squad has been cancelled and is not accepting members")
	}
	now := time.Now().UTC()
	if ev.State != "PUBLISHED" {
		return httputil.BadRequest("Event is not accepting squad registrations")
	}
	if ev.IsLocked || !ev.EndTime.Add(24*time.Hour).After(now) {
		return httputil.BadRequest("Event is locked")
	}
	if ev.RegistrationStartTime.Valid && now.Before(ev.RegistrationStartTime.Time) {
		return httputil.BadRequest("Registration has not opened yet")
	}
	if ev.RegistrationEndTime.Valid && !now.Before(ev.RegistrationEndTime.Time) {
		return httputil.BadRequest("Registration is closed for this event")
	}
	if maxSize != nil && memberCount >= *maxSize {
		return httputil.BadRequest("This squad is full")
	}
	existingReg, err := q.GetUserActiveRegistrationForEvent(ctx, sqlc.GetUserActiveRegistrationForEventParams{
		EventID: eventID,
		UserID:  uid,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil {
		if existingReg.TeamID.Valid && uuid.UUID(existingReg.TeamID.Bytes) == teamID {
			return httputil.BadRequest("You are already a member of this squad")
		}
		return httputil.BadRequest("You are already part of another squad for this event")
	}
	return nil
}

func (h *Handler) joinTeam(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	teamID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, httputil.BadRequest("Invalid Squad Identifier (must be a valid UUID)"))
		return
	}
	var body struct {
		EventID   string                            `json:"eventId"`
		Responses []registrations.FormResponseInput `json:"responses"`
	}
	if dErr := httputil.DecodeJSON(r, &body); dErr != nil {
		httputil.HandleError(w, dErr)
		return
	}
	expectedEventID, pErr := uuid.Parse(body.EventID)
	if pErr != nil {
		httputil.HandleError(w, httputil.BadRequest("Event ID is required and must be a valid UUID"))
		return
	}

	ctx := r.Context()
	var joinRaw json.RawMessage
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		team, tErr := q.GetTeamByID(ctx, teamID)
		if errors.Is(tErr, pgx.ErrNoRows) {
			return httputil.NotFound("Team not found")
		}
		if tErr != nil {
			return tErr
		}
		teamEventID := team.EventID
		if teamEventID != expectedEventID {
			return httputil.BadRequest("This squad does not belong to this event")
		}
		if eErr := registrations.ValidateRegistrationEligibility(ctx, tx, q, uid, teamEventID); eErr != nil {
			return eErr
		}
		if vErr := registrations.ValidateRegistrationResponses(ctx, tx, teamEventID, body.Responses); vErr != nil {
			return vErr
		}

		if qErr := tx.QueryRow(ctx, `SELECT join_team($1::uuid, $2::uuid)`, teamEventID, teamID).Scan(&joinRaw); qErr != nil {
			return qErr
		}
		var joinRes struct {
			RegistrationID string `json:"registration_id"`
			Status         string `json:"status"`
		}
		if uErr := json.Unmarshal(joinRaw, &joinRes); uErr != nil {
			return uErr
		}
		if len(body.Responses) > 0 && joinRes.RegistrationID != "" {
			regID, rErr := uuid.Parse(joinRes.RegistrationID)
			if rErr != nil {
				return rErr
			}
			if sErr := registrations.SaveRegistrationResponses(ctx, tx, uid, regID, body.Responses); sErr != nil {
				return sErr
			}
		}

		switch joinRes.Status {
		case "REGISTERED":
			return notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
				UserID:            uid,
				Type:              "TEAM_REGISTERED",
				Title:             "Team Registered",
				Body:              "Your team is now registered.",
				PreferenceGate:    "push_enabled",
				IdempotencyString: "TEAM_REGISTERED:" + joinRes.RegistrationID,
				Metadata:          eventDetailsMetadata(teamEventID),
			})
		case "WAITLISTED":
			return notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
				UserID:            uid,
				Type:              "TEAM_WAITLISTED",
				Title:             "Team Waitlisted",
				Body:              "Your team has been waitlisted.",
				PreferenceGate:    "push_enabled",
				IdempotencyString: "TEAM_WAITLISTED:" + joinRes.RegistrationID,
				Metadata:          eventDetailsMetadata(teamEventID),
			})
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var out any
	if uErr := json.Unmarshal(joinRaw, &out); uErr != nil {
		httputil.WriteJSON(w, http.StatusCreated, joinRaw)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, out)
}

func (h *Handler) leaveTeam(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	teamID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, httputil.BadRequest("Invalid Squad Identifier (must be a valid UUID)"))
		return
	}

	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var teamEventID, teamLeaderID uuid.UUID
		var teamStatus string
		tErr := tx.QueryRow(ctx, `SELECT event_id, leader_id, status::text FROM teams WHERE id = $1`, teamID).Scan(&teamEventID, &teamLeaderID, &teamStatus)
		if errors.Is(tErr, pgx.ErrNoRows) {
			return httputil.NotFound("Team not found")
		}
		if tErr != nil {
			return tErr
		}

		var preMembers []uuid.UUID
		if mErr := tx.QueryRow(ctx, `SELECT get_team_members($1::uuid)`, teamID).Scan(&preMembers); mErr != nil {
			return mErr
		}
		wasRegistered := teamStatus == "REGISTERED"

		var promoted []uuid.UUID
		if lErr := tx.QueryRow(ctx, `SELECT leave_team($1::uuid, $2::uuid, $3::uuid)`, teamEventID, teamID, uid).Scan(&promoted); lErr != nil {
			return lErr
		}

		if nErr := enqueueWaitlistNotifications(ctx, tx, teamEventID, promoted, "WAITLIST_PROMOTED", "You are off the waitlist!", "A spot opened up and your team is now registered.", "WAITLIST_PROMOTED", false); nErr != nil {
			return nErr
		}

		postStatus := "CANCELLED"
		if teamLeaderID != uid {
			if sErr := tx.QueryRow(ctx, `SELECT status::text FROM teams WHERE id = $1`, teamID).Scan(&postStatus); sErr != nil && !errors.Is(sErr, pgx.ErrNoRows) {
				return sErr
			}
		}

		if postStatus == "CANCELLED" {
			for _, memberID := range preMembers {
				if memberID == uid {
					continue
				}
				if nErr := notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
					UserID:            memberID,
					Type:              "TEAM_CANCELLED",
					Title:             "Team Cancelled",
					Body:              "Your team leader left, causing the team to dissolve.",
					PreferenceGate:    "push_enabled",
					IdempotencyString: "TEAM_CANCEL_LEAD:" + teamID.String() + ":" + memberID.String(),
					Metadata:          eventDetailsMetadata(teamEventID),
				}); nErr != nil {
					return nErr
				}
			}
		} else if wasRegistered && postStatus == "WAITLISTED" {
			for _, memberID := range preMembers {
				if memberID == uid {
					continue
				}
				if nErr := notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
					UserID:            memberID,
					Type:              "TEAM_WAITLISTED",
					Title:             "Team Demoted to Waitlist",
					Body:              "A member left and your team fell below the minimum size.",
					PreferenceGate:    "push_enabled",
					IdempotencyString: "TEAM_DEMOTE:" + teamID.String() + ":" + memberID.String(),
					Metadata:          eventDetailsMetadata(teamEventID),
				}); nErr != nil {
					return nErr
				}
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

func (h *Handler) transferLeadership(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	teamID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, httputil.BadRequest("Invalid Squad Identifier (must be a valid UUID)"))
		return
	}
	var body struct {
		NewLeaderID string `json:"new_leader_id"`
	}
	if dErr := httputil.DecodeJSON(r, &body); dErr != nil {
		httputil.HandleError(w, dErr)
		return
	}
	newLeaderID, pErr := uuid.Parse(body.NewLeaderID)
	if pErr != nil {
		httputil.HandleError(w, httputil.BadRequest("Invalid new_leader_id"))
		return
	}

	ctx := r.Context()
	var transferRaw json.RawMessage
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var teamEventID, teamLeaderID uuid.UUID
		tErr := tx.QueryRow(ctx, `SELECT event_id, leader_id FROM teams WHERE id = $1`, teamID).Scan(&teamEventID, &teamLeaderID)
		if errors.Is(tErr, pgx.ErrNoRows) {
			return httputil.NotFound("Team not found")
		}
		if tErr != nil {
			return tErr
		}
		if teamLeaderID != uid {
			return httputil.BadRequest("Only the leader can transfer leadership")
		}
		if qErr := tx.QueryRow(ctx, `SELECT transfer_leadership($1::uuid, $2::uuid, $3::uuid)`, teamEventID, teamID, newLeaderID).Scan(&transferRaw); qErr != nil {
			return qErr
		}
		return notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
			UserID:            newLeaderID,
			Type:              "TEAM_LEADERSHIP_TRANSFERRED",
			Title:             "Leadership Transferred",
			Body:              "You are now the leader of your team.",
			PreferenceGate:    "push_enabled",
			IdempotencyString: "TEAM_LEAD_TRANS:" + teamID.String() + ":" + newLeaderID.String(),
			Metadata:          eventDetailsMetadata(teamEventID),
		})
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var out any
	if uErr := json.Unmarshal(transferRaw, &out); uErr != nil {
		httputil.WriteJSON(w, http.StatusOK, transferRaw)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) removeMember(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	teamID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetUserID, err := httputil.ParseUUIDParam(r, "userId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}

	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var teamEventID, teamLeaderID uuid.UUID
		tErr := tx.QueryRow(ctx, `SELECT event_id, leader_id FROM teams WHERE id = $1`, teamID).Scan(&teamEventID, &teamLeaderID)
		if errors.Is(tErr, pgx.ErrNoRows) {
			return httputil.NotFound("Team not found")
		}
		if tErr != nil {
			return tErr
		}
		if teamLeaderID != uid {
			return httputil.BadRequest("Only the leader can remove members")
		}
		if targetUserID == uid {
			return httputil.BadRequest("Leader cannot be removed. Transfer leadership or leave team instead.")
		}

		var promoted []uuid.UUID
		if lErr := tx.QueryRow(ctx, `SELECT leave_team($1::uuid, $2::uuid, $3::uuid)`, teamEventID, teamID, targetUserID).Scan(&promoted); lErr != nil {
			return lErr
		}
		if nErr := notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
			UserID:            targetUserID,
			Type:              "TEAM_MEMBER_REMOVED",
			Title:             "Removed from Team",
			Body:              "You have been removed from your team.",
			PreferenceGate:    "push_enabled",
			IdempotencyString: "TEAM_MEM_REM:" + teamID.String() + ":" + targetUserID.String(),
			Metadata:          eventDetailsMetadata(teamEventID),
		}); nErr != nil {
			return nErr
		}
		return enqueueWaitlistNotifications(ctx, tx, teamEventID, promoted, "TEAM_WAITLIST_PROMOTED", "Team Registered!", "A spot opened up and your team is now registered.", "TEAM_WAIT_PROM", true)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) adminPromoteWaitlist(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	teamID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}

	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		var teamEventID uuid.UUID
		tErr := tx.QueryRow(ctx, `SELECT event_id FROM teams WHERE id = $1`, teamID).Scan(&teamEventID)
		if errors.Is(tErr, pgx.ErrNoRows) {
			return httputil.NotFound("Team not found")
		}
		if tErr != nil {
			return tErr
		}
		if _, pErr := tx.Exec(ctx, `SELECT manual_promote_team($1::uuid)`, teamID); pErr != nil {
			return pErr
		}
		if aErr := insertTeamAuditLog(ctx, q, "TEAM_WAITLIST_OVERRIDE", teamID, uid, map[string]string{"team_id": teamID.String()}); aErr != nil {
			return aErr
		}
		members, mErr := q.GetActiveTeamMemberIDs(ctx, pgtype.UUID{Bytes: teamID, Valid: true})
		if mErr != nil {
			return mErr
		}
		return enqueueWaitlistNotifications(ctx, tx, teamEventID, members, "WAITLIST_PROMOTED", "You are off the waitlist!", "A spot opened up and your team is now registered.", "WAITLIST_PROMOTED", false)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "REGISTERED"})
}

func (h *Handler) adminCancelTeam(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	teamID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}

	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		var teamEventID, teamLeaderID uuid.UUID
		tErr := tx.QueryRow(ctx, `SELECT event_id, leader_id FROM teams WHERE id = $1`, teamID).Scan(&teamEventID, &teamLeaderID)
		if errors.Is(tErr, pgx.ErrNoRows) {
			return httputil.NotFound("Team not found")
		}
		if tErr != nil {
			return tErr
		}
		var promoted []uuid.UUID
		if cErr := tx.QueryRow(ctx, `SELECT cancel_team($1::uuid, $2::uuid)`, teamEventID, teamID).Scan(&promoted); cErr != nil {
			return cErr
		}
		if aErr := insertTeamAuditLog(ctx, q, "TEAM_CANCELLED", teamID, uid, map[string]string{"team_id": teamID.String()}); aErr != nil {
			return aErr
		}
		if nErr := notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
			UserID:            teamLeaderID,
			Type:              "TEAM_CANCELLED",
			Title:             "Team Cancelled",
			Body:              "Your team has been cancelled by an administrator.",
			PreferenceGate:    "push_enabled",
			IdempotencyString: "TEAM_CANCEL_ADMIN:" + teamID.String(),
			Metadata:          eventDetailsMetadata(teamEventID),
		}); nErr != nil {
			return nErr
		}
		return enqueueWaitlistNotifications(ctx, tx, teamEventID, promoted, "WAITLIST_PROMOTED", "You are off the waitlist!", "A spot opened up and your team is now registered.", "WAITLIST_PROMOTED", false)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "CANCELLED"})
}

func (h *Handler) adminRemoveMember(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	teamID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetUserID, err := httputil.ParseUUIDParam(r, "userId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}

	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		var teamEventID, teamLeaderID uuid.UUID
		tErr := tx.QueryRow(ctx, `SELECT event_id, leader_id FROM teams WHERE id = $1`, teamID).Scan(&teamEventID, &teamLeaderID)
		if errors.Is(tErr, pgx.ErrNoRows) {
			return httputil.NotFound("Team not found")
		}
		if tErr != nil {
			return tErr
		}
		if teamLeaderID == targetUserID {
			return httputil.BadRequest("Cannot remove leader. Transfer leadership first.")
		}
		var promoted []uuid.UUID
		if lErr := tx.QueryRow(ctx, `SELECT leave_team($1::uuid, $2::uuid, $3::uuid)`, teamEventID, teamID, targetUserID).Scan(&promoted); lErr != nil {
			return lErr
		}
		if aErr := insertTeamAuditLog(ctx, q, "TEAM_MEMBER_REMOVED", teamID, uid, map[string]string{"team_id": teamID.String(), "removed_user_id": targetUserID.String()}); aErr != nil {
			return aErr
		}
		return enqueueWaitlistNotifications(ctx, tx, teamEventID, promoted, "TEAM_WAITLIST_PROMOTED", "Team Registered!", "A spot opened up and your team is now registered.", "TEAM_WAIT_PROM_ADMIN", true)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) adminTransferLeadership(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	teamID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		NewLeaderID string `json:"new_leader_id"`
	}
	if dErr := httputil.DecodeJSON(r, &body); dErr != nil {
		httputil.HandleError(w, dErr)
		return
	}
	newLeaderID, pErr := uuid.Parse(body.NewLeaderID)
	if pErr != nil {
		httputil.HandleError(w, httputil.BadRequest("Invalid new_leader_id"))
		return
	}

	ctx := r.Context()
	var transferRaw json.RawMessage
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		var teamEventID uuid.UUID
		tErr := tx.QueryRow(ctx, `SELECT event_id FROM teams WHERE id = $1`, teamID).Scan(&teamEventID)
		if errors.Is(tErr, pgx.ErrNoRows) {
			return httputil.NotFound("Team not found")
		}
		if tErr != nil {
			return tErr
		}

		ev, evErr := q.GetEventForTeams(ctx, teamEventID)
		if errors.Is(evErr, pgx.ErrNoRows) {
			return httputil.NotFound("Event not found")
		}
		if evErr != nil {
			return evErr
		}
		if ev.IsLocked || !ev.EndTime.Add(24*time.Hour).After(time.Now().UTC()) {
			return httputil.BadRequest("Event is locked")
		}
		if aErr := checkAudienceEligibility(ctx, tx, teamEventID, newLeaderID); aErr != nil {
			return aErr
		}
		if qErr := tx.QueryRow(ctx, `SELECT transfer_leadership($1::uuid, $2::uuid, $3::uuid)`, teamEventID, teamID, newLeaderID).Scan(&transferRaw); qErr != nil {
			return qErr
		}
		return insertTeamAuditLog(ctx, q, "TEAM_LEAD_TRANSFERRED", teamID, uid, map[string]string{"team_id": teamID.String(), "new_leader_id": newLeaderID.String()})
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var out any
	if uErr := json.Unmarshal(transferRaw, &out); uErr != nil {
		httputil.WriteJSON(w, http.StatusOK, transferRaw)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func checkAudienceEligibility(ctx context.Context, tx pgx.Tx, eventID, userID uuid.UUID) error {
	var audience string
	err := tx.QueryRow(ctx, `SELECT audience::text FROM events WHERE id = $1`, eventID).Scan(&audience)
	if errors.Is(err, pgx.ErrNoRows) {
		return httputil.NotFound("Event not found")
	}
	if err != nil {
		return err
	}
	if audience == "ALL_STUDENTS" {
		return nil
	}
	var batchID pgtype.UUID
	bErr := tx.QueryRow(ctx, `SELECT batch_id FROM user_academic_profiles WHERE user_id = $1`, userID).Scan(&batchID)
	if errors.Is(bErr, pgx.ErrNoRows) || !batchID.Valid {
		return httputil.Forbidden("AUDIENCE_NOT_ELIGIBLE")
	}
	if bErr != nil {
		return bErr
	}
	var eligible bool
	if eErr := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM event_audience_batches WHERE event_id = $1 AND batch_id = $2)`, eventID, batchID).Scan(&eligible); eErr != nil {
		return eErr
	}
	if !eligible {
		return httputil.Forbidden("AUDIENCE_NOT_ELIGIBLE")
	}
	return nil
}

func insertTeamAuditLog(ctx context.Context, q *sqlc.Queries, action string, teamID, actorID uuid.UUID, newState any) error {
	raw, err := json.Marshal(newState)
	if err != nil {
		return err
	}
	return q.CreateTeamAuditLog(ctx, sqlc.CreateTeamAuditLogParams{
		Action:   action,
		EntityID: pgtype.UUID{Bytes: teamID, Valid: true},
		ActorID:  pgtype.UUID{Bytes: actorID, Valid: true},
		Column4:  string(raw),
	})
}

func eventDetailsMetadata(eventID uuid.UUID) map[string]any {
	evStr := eventID.String()
	return map[string]any{
		"schema_version": 1,
		"routing": map[string]any{
			"target":   "event_details",
			"fallback": "/events",
			"params":   map[string]any{"id": evStr},
		},
		"entity_ids": map[string]any{"event_id": evStr},
	}
}

func enqueueWaitlistNotifications(ctx context.Context, tx pgx.Tx, eventID uuid.UUID, userIDs []uuid.UUID, notifType, title, body, keyPrefix string, eventFirst bool) error {
	meta := eventDetailsMetadata(eventID)
	evStr := eventID.String()
	for _, uid := range userIDs {
		idemKey := keyPrefix + ":" + uid.String() + ":" + evStr
		if eventFirst {
			idemKey = keyPrefix + ":" + evStr + ":" + uid.String()
		}
		if err := notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
			UserID:            uid,
			Type:              notifType,
			Title:             title,
			Body:              body,
			PreferenceGate:    "push_enabled",
			IdempotencyString: idemKey,
			Metadata:          meta,
		}); err != nil {
			return err
		}
	}
	return nil
}
