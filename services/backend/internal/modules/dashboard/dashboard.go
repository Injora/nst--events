// Package dashboard implements GET /v1/dashboard/summary.
package dashboard

import (
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
)

const attendancePointsPerEvent = 5

// Handler serves /v1/dashboard/summary.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs a dashboard Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// Summary handles GET /v1/dashboard/summary.
func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any

	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		upcomingRows, uErr := q.ListUpcomingRegisteredEvents(ctx, uid)
		if uErr != nil {
			return uErr
		}
		upcoming := make([]map[string]any, 0, len(upcomingRows))
		for _, ev := range upcomingRows {
			upcoming = append(upcoming, map[string]any{
				"id":         ev.ID.String(),
				"title":      ev.Title,
				"start_time": ev.StartTime.UTC().Format(time.RFC3339Nano),
			})
		}

		user, usrErr := q.GetUserByID(ctx, uid)
		if usrErr != nil {
			return usrErr
		}

		pending := make([]map[string]any, 0)
		if slices.Contains([]string{"PLATFORM_ADMIN", "FACULTY_ADMIN"}, string(user.GlobalRole)) {
			pRows, pErr := q.ListAllPendingApprovalEvents(ctx)
			if pErr != nil {
				return pErr
			}
			for _, ev := range pRows {
				pending = append(pending, map[string]any{"id": ev.ID.String(), "title": ev.Title})
			}
		} else {
			memberships, mErr := q.ListUserClubMembershipsWithClub(ctx, uid)
			if mErr != nil {
				return mErr
			}
			clubIDs := make([]uuid.UUID, 0, len(memberships))
			for _, m := range memberships {
				if slices.Contains([]string{"CLUB_ADMIN", "CORE_MEMBER", "FACULTY_MENTOR"}, m.Role) {
					if cid, pErr := uuid.Parse(m.ClubID.String()); pErr == nil {
						clubIDs = append(clubIDs, cid)
					}
				}
			}
			if len(clubIDs) > 0 {
				pRows, pErr := q.ListClubPendingApprovalEvents(ctx, clubIDs)
				if pErr != nil {
					return pErr
				}
				for _, ev := range pRows {
					pending = append(pending, map[string]any{"id": ev.ID.String(), "title": ev.Title})
				}
			}
		}

		clubRows, cErr := q.ListUserClubsWithMemberCount(ctx, uid)
		if cErr != nil {
			return cErr
		}
		myClubs := make([]map[string]any, 0, len(clubRows))
		for _, c := range clubRows {
			myClubs = append(myClubs, map[string]any{
				"id":           c.ID.String(),
				"name":         c.Name,
				"member_count": c.MemberCount,
			})
		}

		attendedCount, aErr := q.CountDistinctAttendedEvents(ctx, uid)
		if aErr != nil {
			return aErr
		}

		resp = map[string]any{
			"upcoming_events":     upcoming,
			"pending_approvals":   pending,
			"my_clubs":            myClubs,
			"totalPoints":         attendedCount * attendancePointsPerEvent,
			"eventsAttendedCount": attendedCount,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}
