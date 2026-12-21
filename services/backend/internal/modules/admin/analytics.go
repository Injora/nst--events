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
			start, startErr := time.Parse(time.RFC3339, r.URL.Query().Get("start"))
			end, endErr := time.Parse(time.RFC3339, r.URL.Query().Get("end"))
			if startErr != nil || endErr != nil || !start.Before(end) {
				return httputil.BadRequest("start and end must be RFC3339 timestamps with start before end")
			}
			var tsRows pgx.Rows
			var qErr error
			if sc.Scope == "GLOBAL" {
				tsRows, qErr = tx.Query(ctx, `
					SELECT to_char(date_trunc('day', marked_at), 'YYYY-MM-DD') AS d,
						COUNT(*) FILTER (WHERE status = 'PRESENT')::bigint,
						COUNT(*) FILTER (WHERE status <> 'PRESENT')::bigint
					FROM attendance_records
					WHERE marked_at BETWEEN $1 AND $2
					GROUP BY d ORDER BY d ASC
				`, start, end)
			} else {
				tsRows, qErr = tx.Query(ctx, `
					SELECT to_char(date_trunc('day', ar.marked_at), 'YYYY-MM-DD') AS d,
						COUNT(*) FILTER (WHERE ar.status = 'PRESENT')::bigint,
						COUNT(*) FILTER (WHERE ar.status <> 'PRESENT')::bigint
					FROM attendance_records ar
					JOIN attendance_sessions s ON s.id = ar.session_id
					JOIN event_clubs ec ON ec.event_id = s.event_id
					WHERE ar.marked_at BETWEEN $1 AND $2 AND ec.club_id = ANY($3::uuid[])
					GROUP BY d ORDER BY d ASC
				`, start, end, sc.ClubIDs)
			}
			if qErr != nil {
				return qErr
			}
			defer tsRows.Close()
			series := make([]map[string]any, 0)
			for tsRows.Next() {
				var d string
				var succ, fail int64
				if sErr := tsRows.Scan(&d, &succ, &fail); sErr != nil {
					return sErr
				}
				count += succ
				series = append(series, map[string]any{"date": d, "success": succ, "fail": fail})
			}
			if rErr := tsRows.Err(); rErr != nil {
				return rErr
			}
			payload = map[string]any{
				"total":             count,
				"series":            series,
				"time_series":       series,
				"failure_breakdown": []map[string]any{},
			}
		case "events":
			var pRows pgx.Rows
			var qErr error
			if sc.Scope == "GLOBAL" {
				pRows, qErr = tx.Query(ctx, `SELECT state::text, COUNT(*)::bigint FROM events WHERE deleted_at IS NULL GROUP BY state`)
			} else {
				pRows, qErr = tx.Query(ctx, `SELECT e.state::text, COUNT(DISTINCT e.id)::bigint FROM events e JOIN event_clubs ec ON ec.event_id = e.id WHERE e.deleted_at IS NULL AND ec.club_id = ANY($1::uuid[]) GROUP BY e.state`, sc.ClubIDs)
			}
			if qErr != nil {
				return qErr
			}
			pipeline := map[string]int64{}
			for pRows.Next() {
				var st string
				var c int64
				if sErr := pRows.Scan(&st, &c); sErr != nil {
					pRows.Close()
					return sErr
				}
				pipeline[st] = c
				count += c
			}
			if rErr := pRows.Err(); rErr != nil {
				pRows.Close()
				return rErr
			}
			pRows.Close()

			var recRows pgx.Rows
			if sc.Scope == "GLOBAL" {
				recRows, qErr = tx.Query(ctx, `SELECT id, title, state::text, created_at FROM events WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT 10`)
			} else {
				recRows, qErr = tx.Query(ctx, `SELECT DISTINCT e.id, e.title, e.state::text, e.created_at FROM events e JOIN event_clubs ec ON ec.event_id = e.id WHERE e.deleted_at IS NULL AND ec.club_id = ANY($1::uuid[]) ORDER BY e.created_at DESC LIMIT 10`, sc.ClubIDs)
			}
			if qErr != nil {
				return qErr
			}
			defer recRows.Close()
			recent := make([]map[string]any, 0)
			for recRows.Next() {
				var id uuid.UUID
				var title, st string
				var created time.Time
				if sErr := recRows.Scan(&id, &title, &st, &created); sErr != nil {
					return sErr
				}
				recent = append(recent, map[string]any{"id": id.String(), "title": title, "state": st, "createdAt": created.UTC().Format(time.RFC3339Nano)})
			}
			if rErr := recRows.Err(); rErr != nil {
				return rErr
			}
			payload = map[string]any{
				"total":           count,
				"pipeline_counts": pipeline,
				"recent_events":   recent,
			}
		case "registrations":
			var regRows pgx.Rows
			var qErr error
			if sc.Scope == "GLOBAL" {
				regRows, qErr = tx.Query(ctx, `
					SELECT to_char(date_trunc('day', registered_at), 'YYYY-MM-DD') AS d, COUNT(*)::bigint
					FROM event_registrations
					WHERE deleted_at IS NULL
					GROUP BY d ORDER BY d ASC LIMIT 90
				`)
			} else {
				regRows, qErr = tx.Query(ctx, `
					SELECT to_char(date_trunc('day', er.registered_at), 'YYYY-MM-DD') AS d, COUNT(DISTINCT er.id)::bigint
					FROM event_registrations er
					JOIN event_clubs ec ON ec.event_id = er.event_id
					WHERE er.deleted_at IS NULL AND ec.club_id = ANY($1::uuid[])
					GROUP BY d ORDER BY d ASC LIMIT 90
				`, sc.ClubIDs)
			}
			if qErr != nil {
				return qErr
			}
			defer regRows.Close()
			series := make([]map[string]any, 0)
			for regRows.Next() {
				var d string
				var c int64
				if sErr := regRows.Scan(&d, &c); sErr != nil {
					return sErr
				}
				count += c
				series = append(series, map[string]any{"date": d, "count": c})
			}
			if rErr := regRows.Err(); rErr != nil {
				return rErr
			}
			payload = map[string]any{"total": count, "time_series": series}
		case "clubs":
			var cRows pgx.Rows
			var qErr error
			if sc.Scope == "GLOBAL" {
				cRows, qErr = tx.Query(ctx, `
					SELECT c.id, c.name,
						(SELECT COUNT(*)::bigint FROM event_clubs ec JOIN events e ON e.id = ec.event_id WHERE ec.club_id = c.id AND e.deleted_at IS NULL),
						(SELECT COUNT(*)::bigint FROM club_memberships cm WHERE cm.club_id = c.id AND cm.deleted_at IS NULL)
					FROM clubs c
					WHERE c.deleted_at IS NULL
					ORDER BY c.name ASC
				`)
			} else {
				cRows, qErr = tx.Query(ctx, `
					SELECT c.id, c.name,
						(SELECT COUNT(*)::bigint FROM event_clubs ec JOIN events e ON e.id = ec.event_id WHERE ec.club_id = c.id AND e.deleted_at IS NULL),
						(SELECT COUNT(*)::bigint FROM club_memberships cm WHERE cm.club_id = c.id AND cm.deleted_at IS NULL)
					FROM clubs c
					WHERE c.id = ANY($1::uuid[]) AND c.deleted_at IS NULL
					ORDER BY c.name ASC
				`, sc.ClubIDs)
			}
			if qErr != nil {
				return qErr
			}
			defer cRows.Close()
			clubsList := make([]map[string]any, 0)
			for cRows.Next() {
				var id uuid.UUID
				var name string
				var evCnt, memCnt int64
				if sErr := cRows.Scan(&id, &name, &evCnt, &memCnt); sErr != nil {
					return sErr
				}
				count++
				clubsList = append(clubsList, map[string]any{
					"id":            id.String(),
					"name":          name,
					"events_count":  evCnt,
					"members_count": memCnt,
				})
			}
			if rErr := cRows.Err(); rErr != nil {
				return rErr
			}
			payload = map[string]any{"total": count, "clubs": clubsList}
		case "disputes":
			var dRows pgx.Rows
			var qErr error
			if sc.Scope == "GLOBAL" {
				dRows, qErr = tx.Query(ctx, `SELECT status::text, COUNT(*)::bigint FROM attendance_disputes GROUP BY status`)
			} else {
				dRows, qErr = tx.Query(ctx, `SELECT ad.status::text, COUNT(DISTINCT ad.id)::bigint FROM attendance_disputes ad JOIN attendance_sessions s ON s.id = ad.session_id JOIN event_clubs ec ON ec.event_id = s.event_id WHERE ec.club_id = ANY($1::uuid[]) GROUP BY ad.status`, sc.ClubIDs)
			}
			if qErr != nil {
				return qErr
			}
			defer dRows.Close()
			breakdown := make([]map[string]any, 0)
			for dRows.Next() {
				var st string
				var c int64
				if sErr := dRows.Scan(&st, &c); sErr != nil {
					return sErr
				}
				count += c
				breakdown = append(breakdown, map[string]any{"status": st, "count": c})
			}
			if rErr := dRows.Err(); rErr != nil {
				return rErr
			}
			payload = map[string]any{"total": count, "breakdown": breakdown}
		case "users":
			if sc.Scope != "GLOBAL" {
				return httputil.Forbidden("User analytics require global admin role")
			}
			uRows, qErr := tx.Query(ctx, `SELECT global_role::text, COUNT(*)::bigint FROM users WHERE deleted_at IS NULL GROUP BY global_role ORDER BY global_role ASC`)
			if qErr != nil {
				return qErr
			}
			defer uRows.Close()
			roleBreakdown := make([]map[string]any, 0)
			for uRows.Next() {
				var role string
				var c int64
				if sErr := uRows.Scan(&role, &c); sErr != nil {
					return sErr
				}
				count += c
				roleBreakdown = append(roleBreakdown, map[string]any{"role": role, "count": c})
			}
			if rErr := uRows.Err(); rErr != nil {
				return rErr
			}
			payload = map[string]any{"total": count, "role_breakdown": roleBreakdown}
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, payload)
}
