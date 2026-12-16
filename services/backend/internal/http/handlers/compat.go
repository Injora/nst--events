package handlers

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func mustParseUUID(u *auth.UserSummary) uuid.UUID {
	if u == nil {
		return uuid.Nil
	}
	id, err := uuid.Parse(u.ID)
	if err != nil {
		return uuid.Nil
	}
	return id
}

// CurrentUserCompat serves GET /users/me and GET /v1/users/me (DEC-07 retained alias).
func CurrentUserCompat(pool *database.AppPool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			writeAuthProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
			return
		}
		ctx := r.Context()
		var user sqlc.GetUserByIDRow
		err := database.WithUserContext(ctx, pool, uid, func(q *sqlc.Queries) error {
			row, qErr := q.GetUserByID(ctx, uid)
			if qErr != nil {
				return qErr
			}
			user = row
			return nil
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeAuthProblem(w, http.StatusNotFound, "NOT_FOUND", "User not found")
				return
			}
			writeAuthProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Failed to load user profile")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id":          user.ID.String(),
			"email":       user.Email,
			"full_name":   user.FullName,
			"global_role": string(user.GlobalRole),
		})
	}
}

// TeamInvitationsCompat serves GET /v1/teams/{id}/invitations (DEC-07 deprecated compatibility stub).
func TeamInvitationsCompat(pool *database.AppPool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			writeAuthProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
			return
		}
		teamID, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeAuthProblem(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid team ID")
			return
		}
		ctx := r.Context()
		var team sqlc.GetTeamForInvitationsCheckRow
		err = database.WithUserContext(ctx, pool, uid, func(q *sqlc.Queries) error {
			row, qErr := q.GetTeamForInvitationsCheck(ctx, teamID)
			if qErr != nil {
				return qErr
			}
			team = row
			return nil
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeAuthProblem(w, http.StatusNotFound, "NOT_FOUND", "Team not found")
				return
			}
			writeAuthProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Failed to check team")
			return
		}
		if team.LeaderID != uid {
			writeAuthProblem(w, http.StatusForbidden, "FORBIDDEN", "Only the team leader can view sent invitations")
			return
		}
		writeJSON(w, http.StatusOK, []any{})
	}
}
