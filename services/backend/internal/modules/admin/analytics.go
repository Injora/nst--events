package admin

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
)

type analyticsScope struct {
	Scope   string
	ClubIDs []uuid.UUID
}

// resolveAnalyticsScope preserves AdminAnalyticsService.getScope:
// PLATFORM_ADMIN & FACULTY_ADMIN -> GLOBAL; ClubRole.CLUB_ADMIN -> CLUB; FACULTY_MENTOR -> 403.
func resolveAnalyticsScope(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, userID uuid.UUID) (analyticsScope, error) {
	user, err := q.GetUserByID(ctx, userID)
	if err != nil {
		return analyticsScope{}, httputil.Forbidden("User not found")
	}
	if user.DeletedAt.Valid {
		return analyticsScope{}, httputil.Forbidden("Account deactivated")
	}
	if slices.Contains([]string{"PLATFORM_ADMIN", "FACULTY_ADMIN"}, string(user.GlobalRole)) {
		return analyticsScope{Scope: "GLOBAL"}, nil
	}
	rows, err := tx.Query(ctx, `SELECT club_id FROM club_memberships WHERE user_id = $1 AND role = 'CLUB_ADMIN' AND deleted_at IS NULL`, userID)
	if err != nil {
		return analyticsScope{}, err
	}
	defer rows.Close()
	var clubIDs []uuid.UUID
	for rows.Next() {
		var cid uuid.UUID
		if sErr := rows.Scan(&cid); sErr != nil {
			return analyticsScope{}, sErr
		}
		clubIDs = append(clubIDs, cid)
	}
	if err := rows.Err(); err != nil {
		return analyticsScope{}, err
	}
	if len(clubIDs) > 0 {
		return analyticsScope{Scope: "CLUB", ClubIDs: clubIDs}, nil
	}
	return analyticsScope{}, httputil.Forbidden("Insufficient role for analytics access")
}

func (h *Handler) analyticsAccess(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var sc analyticsScope
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, q *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var rErr error
		sc, rErr = resolveAnalyticsScope(ctx, tx, q, uid)
		return rErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	if sc.Scope == "GLOBAL" {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"scope": "GLOBAL"})
		return
	}
	ids := make([]string, 0, len(sc.ClubIDs))
	for _, id := range sc.ClubIDs {
		ids = append(ids, id.String())
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"scope": "CLUB", "clubIds": ids})
}

func (h *Handler) analyticsOverview(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, q *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		sc, rErr := resolveAnalyticsScope(ctx, tx, q, uid)
		if rErr != nil {
			return rErr
		}
		var totalEvents, totalRegs, totalAtt, activeClubs int64
		if sc.Scope == "GLOBAL" {
			if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE deleted_at IS NULL`).Scan(&totalEvents); qErr != nil {
				return qErr
			}
			if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM event_registrations WHERE deleted_at IS NULL`).Scan(&totalRegs); qErr != nil {
				return qErr
			}
			if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM attendance_records WHERE status = 'PRESENT'`).Scan(&totalAtt); qErr != nil {
				return qErr
			}
			if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM clubs WHERE status = 'ACTIVE' AND deleted_at IS NULL`).Scan(&activeClubs); qErr != nil {
				return qErr
			}
		} else {
			if qErr := tx.QueryRow(ctx, `SELECT COUNT(DISTINCT e.id) FROM events e JOIN event_clubs ec ON ec.event_id = e.id WHERE e.deleted_at IS NULL AND ec.club_id = ANY($1::uuid[])`, sc.ClubIDs).Scan(&totalEvents); qErr != nil {
				return qErr
			}
			if qErr := tx.QueryRow(ctx, `SELECT COUNT(DISTINCT er.id) FROM event_registrations er JOIN event_clubs ec ON ec.event_id = er.event_id WHERE er.deleted_at IS NULL AND ec.club_id = ANY($1::uuid[])`, sc.ClubIDs).Scan(&totalRegs); qErr != nil {
				return qErr
			}
			if qErr := tx.QueryRow(ctx, `SELECT COUNT(DISTINCT ar.id) FROM attendance_records ar JOIN attendance_sessions s ON s.id = ar.session_id JOIN event_clubs ec ON ec.event_id = s.event_id WHERE ar.status = 'PRESENT' AND ec.club_id = ANY($1::uuid[])`, sc.ClubIDs).Scan(&totalAtt); qErr != nil {
				return qErr
			}
			if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM clubs WHERE id = ANY($1::uuid[]) AND status = 'ACTIVE' AND deleted_at IS NULL`, sc.ClubIDs).Scan(&activeClubs); qErr != nil {
				return qErr
			}
		}
		rate := int64(0)
		if totalRegs > 0 {
			rate = (totalAtt * 100) / totalRegs
		}
		resp = map[string]any{"total_events": totalEvents, "total_registrations": totalRegs, "attendance_rate": rate, "active_clubs": activeClubs}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) analyticsAttendance(w http.ResponseWriter, r *http.Request) {
	if strings.TrimSpace(r.URL.Query().Get("start")) == "" || strings.TrimSpace(r.URL.Query().Get("end")) == "" {
		httputil.HandleError(w, httputil.BadRequest("Missing start or end date"))
		return
	}
	h.runScopedAnalyticsCount(w, r, "attendance")
}

func (h *Handler) analyticsEvents(w http.ResponseWriter, r *http.Request) {
	h.runScopedAnalyticsCount(w, r, "events")
}

func (h *Handler) analyticsRegistrations(w http.ResponseWriter, r *http.Request) {
	h.runScopedAnalyticsCount(w, r, "registrations")
}

func (h *Handler) analyticsClubs(w http.ResponseWriter, r *http.Request) {
	h.runScopedAnalyticsCount(w, r, "clubs")
}

func (h *Handler) analyticsDisputes(w http.ResponseWriter, r *http.Request) {
	h.runScopedAnalyticsCount(w, r, "disputes")
}

func (h *Handler) analyticsUsers(w http.ResponseWriter, r *http.Request) {
	h.runScopedAnalyticsCount(w, r, "users")
}

func (h *Handler) runScopedAnalyticsCount(w http.ResponseWriter, r *http.Request, kind string) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var payload map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, q *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		sc, rErr := resolveAnalyticsScope(ctx, tx, q, uid)
		if rErr != nil {
			return rErr
		}
		var count int64
		switch kind {
		case "attendance":
			start, _ := time.Parse(time.RFC3339, r.URL.Query().Get("start"))
			end, _ := time.Parse(time.RFC3339, r.URL.Query().Get("end"))
			if sc.Scope == "GLOBAL" {
				if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM attendance_records WHERE status = 'PRESENT' AND marked_at BETWEEN $1 AND $2`, start, end).Scan(&count); qErr != nil {
					return qErr
				}
			} else {
				if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM attendance_records ar JOIN attendance_sessions s ON s.id = ar.session_id JOIN event_clubs ec ON ec.event_id = s.event_id WHERE ar.status = 'PRESENT' AND ar.marked_at BETWEEN $1 AND $2 AND ec.club_id = ANY($3::uuid[])`, start, end, sc.ClubIDs).Scan(&count); qErr != nil {
					return qErr
				}
			}
			payload = map[string]any{"total": count, "series": []any{}}
		case "events":
			if sc.Scope == "GLOBAL" {
				if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE deleted_at IS NULL`).Scan(&count); qErr != nil {
					return qErr
				}
			} else {
				if qErr := tx.QueryRow(ctx, `SELECT COUNT(DISTINCT e.id) FROM events e JOIN event_clubs ec ON ec.event_id = e.id WHERE e.deleted_at IS NULL AND ec.club_id = ANY($1::uuid[])`, sc.ClubIDs).Scan(&count); qErr != nil {
					return qErr
				}
			}
			payload = map[string]any{"total": count}
		case "registrations":
			if sc.Scope == "GLOBAL" {
				if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM event_registrations WHERE deleted_at IS NULL`).Scan(&count); qErr != nil {
					return qErr
				}
			} else {
				if qErr := tx.QueryRow(ctx, `SELECT COUNT(DISTINCT er.id) FROM event_registrations er JOIN event_clubs ec ON ec.event_id = er.event_id WHERE er.deleted_at IS NULL AND ec.club_id = ANY($1::uuid[])`, sc.ClubIDs).Scan(&count); qErr != nil {
					return qErr
				}
			}
			payload = map[string]any{"total": count}
		case "clubs":
			if sc.Scope == "GLOBAL" {
				if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM clubs WHERE deleted_at IS NULL`).Scan(&count); qErr != nil {
					return qErr
				}
			} else {
				if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM clubs WHERE id = ANY($1::uuid[]) AND deleted_at IS NULL`, sc.ClubIDs).Scan(&count); qErr != nil {
					return qErr
				}
			}
			payload = map[string]any{"total": count}
		case "disputes":
			if sc.Scope == "GLOBAL" {
				if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM attendance_disputes`).Scan(&count); qErr != nil {
					return qErr
				}
			} else {
				if qErr := tx.QueryRow(ctx, `SELECT COUNT(DISTINCT ad.id) FROM attendance_disputes ad JOIN attendance_sessions s ON s.id = ad.session_id JOIN event_clubs ec ON ec.event_id = s.event_id WHERE ec.club_id = ANY($1::uuid[])`, sc.ClubIDs).Scan(&count); qErr != nil {
					return qErr
				}
			}
			payload = map[string]any{"total": count}
		case "users":
			if sc.Scope != "GLOBAL" {
				return httputil.Forbidden("User analytics require global admin role")
			}
			if qErr := tx.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE deleted_at IS NULL`).Scan(&count); qErr != nil {
				return qErr
			}
			payload = map[string]any{"total": count}
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, payload)
}
