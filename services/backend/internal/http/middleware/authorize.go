package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
)

// IDExtractor extracts a target UUID (club ID or event ID) from an HTTP request.
type IDExtractor func(r *http.Request) (uuid.UUID, error)

// Authorizer enforces Node-parity global and club-scoped RBAC via transaction-scoped WithUserContext.
type Authorizer struct {
	pool   *database.AppPool
	logger *slog.Logger
}

// NewAuthorizer creates an Authorizer backed by AppPool.
func NewAuthorizer(pool *database.AppPool, logger *slog.Logger) *Authorizer {
	return &Authorizer{pool: pool, logger: logger}
}

// RequireRole restricts access to users whose live global_role is in roles.
func (a *Authorizer) RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			a.enforce(w, r, next, func(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) (bool, string, error) {
				user, err := q.GetUserByID(ctx, userID)
				if err != nil {
					return false, "User not found", err
				}
				if user.DeletedAt.Valid || !slices.Contains(roles, string(user.GlobalRole)) {
					return false, "Insufficient global role", nil
				}
				return true, "", nil
			})
		})
	}
}

// CanManageClubDetails allows PLATFORM_ADMIN, FACULTY_ADMIN globally, or CLUB_ADMIN for the club.
func (a *Authorizer) CanManageClubDetails(getClubID IDExtractor) func(http.Handler) http.Handler {
	return a.clubGuard(getClubID, []string{"PLATFORM_ADMIN", "FACULTY_ADMIN"}, []string{"CLUB_ADMIN"}, "Insufficient club role")
}

// CanViewClubOversight allows PLATFORM_ADMIN, FACULTY_ADMIN globally, or CLUB_ADMIN, CORE_MEMBER, FACULTY_MENTOR for the club.
func (a *Authorizer) CanViewClubOversight(getClubID IDExtractor) func(http.Handler) http.Handler {
	return a.clubGuard(getClubID, []string{"PLATFORM_ADMIN", "FACULTY_ADMIN"}, []string{"CLUB_ADMIN", "CORE_MEMBER", "FACULTY_MENTOR"}, "Insufficient club role for oversight")
}

// CanManageClubMembers allows PLATFORM_ADMIN or FACULTY_ADMIN globally, or allowedRoles (default CLUB_ADMIN) for the club.
func (a *Authorizer) CanManageClubMembers(getClubID IDExtractor, allowedRoles ...string) func(http.Handler) http.Handler {
	if len(allowedRoles) == 0 {
		allowedRoles = []string{"CLUB_ADMIN"}
	}
	return a.clubGuard(getClubID, []string{"PLATFORM_ADMIN", "FACULTY_ADMIN"}, allowedRoles, "Insufficient club role")
}

// CanManageEvent allows PLATFORM_ADMIN, FACULTY_ADMIN globally, or allowedRoles (default CLUB_ADMIN, CORE_MEMBER) in the event's primary club.
func (a *Authorizer) CanManageEvent(getEventID IDExtractor, allowedRoles ...string) func(http.Handler) http.Handler {
	if len(allowedRoles) == 0 {
		allowedRoles = []string{"CLUB_ADMIN", "CORE_MEMBER"}
	}
	return a.primaryEventClubGuard(getEventID, []string{"PLATFORM_ADMIN", "FACULTY_ADMIN"}, allowedRoles)
}

// CanApproveEvent allows PLATFORM_ADMIN, FACULTY_ADMIN globally, or FACULTY_MENTOR in the event's primary club.
func (a *Authorizer) CanApproveEvent(getEventID IDExtractor) func(http.Handler) http.Handler {
	return a.primaryEventClubGuard(getEventID, []string{"PLATFORM_ADMIN", "FACULTY_ADMIN"}, []string{"FACULTY_MENTOR"})
}

// CanLockEvent allows PLATFORM_ADMIN, FACULTY_ADMIN globally, or CLUB_ADMIN, CORE_MEMBER, FACULTY_MENTOR in the event's primary club.
func (a *Authorizer) CanLockEvent(getEventID IDExtractor) func(http.Handler) http.Handler {
	return a.primaryEventClubGuard(getEventID, []string{"PLATFORM_ADMIN", "FACULTY_ADMIN"}, []string{"CLUB_ADMIN", "CORE_MEMBER", "FACULTY_MENTOR"})
}

func (a *Authorizer) clubGuard(
	getClubID IDExtractor,
	globalBypass []string,
	clubRoles []string,
	denyMsg string,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if getClubID == nil {
				writeProblem(w, http.StatusForbidden, "FORBIDDEN", "Club ID is required for this operation")
				return
			}
			clubID, err := getClubID(r)
			if err != nil {
				writeExtractorError(w, err, "Invalid club ID")
				return
			}
			if clubID == uuid.Nil {
				writeProblem(w, http.StatusForbidden, "FORBIDDEN", "Club ID is required for this operation")
				return
			}
			a.enforce(w, r, next, func(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) (bool, string, error) {
				user, uErr := q.GetUserByID(ctx, userID)
				if uErr != nil {
					return false, "User not found", uErr
				}
				if user.DeletedAt.Valid {
					return false, "Account deactivated", nil
				}
				if slices.Contains(globalBypass, string(user.GlobalRole)) {
					return true, "", nil
				}
				ok, qErr := q.HasClubMembershipRole(ctx, sqlc.HasClubMembershipRoleParams{
					ClubID:  clubID,
					UserID:  userID,
					Column3: clubRoles,
				})
				if qErr != nil {
					return false, denyMsg, qErr
				}
				if !ok {
					return false, denyMsg, nil
				}
				return true, "", nil
			})
		})
	}
}

func (a *Authorizer) primaryEventClubGuard(
	getEventID IDExtractor,
	globalBypass []string,
	clubRoles []string,
) func(http.Handler) http.Handler {
	const denyMsg = "Insufficient primary club role for this event"
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if getEventID == nil {
				writeProblem(w, http.StatusForbidden, "FORBIDDEN", "Event ID is required")
				return
			}
			eventID, err := getEventID(r)
			if err != nil {
				writeExtractorError(w, err, "Invalid event ID")
				return
			}
			if eventID == uuid.Nil {
				writeProblem(w, http.StatusForbidden, "FORBIDDEN", "Event ID is required")
				return
			}
			a.enforce(w, r, next, func(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) (bool, string, error) {
				user, uErr := q.GetUserByID(ctx, userID)
				if uErr != nil {
					return false, "User not found", uErr
				}
				if user.DeletedAt.Valid {
					return false, "Account deactivated", nil
				}
				if slices.Contains(globalBypass, string(user.GlobalRole)) {
					return true, "", nil
				}
				ok, qErr := q.HasPrimaryEventClubRole(ctx, sqlc.HasPrimaryEventClubRoleParams{
					EventID: eventID,
					UserID:  userID,
					Column3: clubRoles,
				})
				if qErr != nil {
					return false, denyMsg, qErr
				}
				if !ok {
					return false, denyMsg, nil
				}
				return true, "", nil
			})
		})
	}
}

func (a *Authorizer) enforce(
	w http.ResponseWriter,
	r *http.Request,
	next http.Handler,
	check func(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) (bool, string, error),
) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeProblem(w, http.StatusForbidden, "FORBIDDEN", "Unauthorized access")
		return
	}
	if a == nil || a.pool == nil {
		writeProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Authorization database unavailable")
		return
	}

	ctx := r.Context()
	var allowed bool
	var denyMsg string
	err := database.WithUserContext(ctx, a.pool, userID, func(q *sqlc.Queries) error {
		var cErr error
		allowed, denyMsg, cErr = check(ctx, q, userID)
		return cErr
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeProblem(w, http.StatusForbidden, "FORBIDDEN", "User not found")
			return
		}
		if a.logger != nil {
			a.logger.Error("authorize_check_failed", slog.String("error", err.Error()))
		}
		writeProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Authorization verification failed")
		return
	}
	if !allowed {
		writeProblem(w, http.StatusForbidden, "FORBIDDEN", denyMsg)
		return
	}

	next.ServeHTTP(w, r)
}

type httpProblemError interface {
	error
	HTTPProblem() (status int, code, detail string)
}

func writeExtractorError(w http.ResponseWriter, err error, fallbackDetail string) {
	var probErr httpProblemError
	if errors.As(err, &probErr) {
		status, code, detail := probErr.HTTPProblem()
		if detail == "" {
			detail = fallbackDetail
		}
		writeProblem(w, status, code, detail)
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		writeProblem(w, http.StatusNotFound, "NOT_FOUND", "Resource not found")
		return
	}
	writeProblem(w, http.StatusBadRequest, "BAD_REQUEST", fallbackDetail)
}
