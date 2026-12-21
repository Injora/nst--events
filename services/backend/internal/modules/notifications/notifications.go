// Package notifications implements /v1/notifications/*.
package notifications

import (
	"encoding/json"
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
)

// Handler serves /v1/notifications/*.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs a notifications Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// Routes returns /v1/notifications routes.
func (h *Handler) Routes(authn func(http.Handler) http.Handler) chi.Router {
	r := chi.NewRouter()
	r.Use(authn)
	r.Get("/", h.list)
	r.Get("/unread-count", h.unreadCount)
	r.Patch("/read-all", h.markAllRead)
	r.Patch("/{id}/read", h.markRead)
	r.Get("/preferences", h.getPreferences)
	r.Patch("/preferences", h.updatePreferences)
	return r
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 20, 100)
	var cursorID uuid.UUID
	if rawCursor := strings.TrimSpace(r.URL.Query().Get("cursor")); rawCursor != "" {
		parsed, pErr := uuid.Parse(rawCursor)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid cursor UUID"))
			return
		}
		cursorID = parsed
	}
	var filterRead *bool
	if rawFR := strings.TrimSpace(r.URL.Query().Get("filter_read")); rawFR != "" {
		b, bErr := strconv.ParseBool(rawFR)
		if bErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid filter_read boolean"))
			return
		}
		filterRead = &b
	}

	ctx := r.Context()
	var items []map[string]any
	var nextCursor any
	var hasMore bool

	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		args := []any{uid, limit + 1}
		query := "SELECT id, title, body, type::text, metadata::text, read_at, created_at FROM notifications WHERE user_id = $1"
		idx := 3
		if filterRead != nil {
			if *filterRead {
				query += " AND read_at IS NOT NULL"
			} else {
				query += " AND read_at IS NULL"
			}
		}
		if cursorID != uuid.Nil {
			query += " AND (created_at,id) < (SELECT created_at,id FROM notifications WHERE user_id=$1 AND id = $" + strconv.Itoa(idx) + ")"
			args = append(args, cursorID)
		}
		query += " ORDER BY created_at DESC,id DESC LIMIT $2"

		rows, qErr := tx.Query(ctx, query, args...)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()

		items = make([]map[string]any, 0, limit+1)
		for rows.Next() {
			var id uuid.UUID
			var title, body, nType string
			var metaRaw pgtype.Text
			var readAt pgtype.Timestamptz
			var createdAt time.Time
			if sErr := rows.Scan(&id, &title, &body, &nType, &metaRaw, &readAt, &createdAt); sErr != nil {
				return sErr
			}
			var meta any
			if metaRaw.Valid && metaRaw.String != "" {
				_ = json.Unmarshal([]byte(metaRaw.String), &meta)
			}
			var ra any
			if readAt.Valid {
				ra = readAt.Time.UTC().Format(time.RFC3339Nano)
			}
			items = append(items, map[string]any{
				"id":         id.String(),
				"title":      title,
				"body":       body,
				"type":       nType,
				"metadata":   meta,
				"read_at":    ra,
				"created_at": createdAt.UTC().Format(time.RFC3339Nano),
				"createdAt":  createdAt.UTC().Format(time.RFC3339Nano),
				"readAt":     ra,
			})
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(items) > limit {
			hasMore = true
			nextCursor = items[limit-1]["id"]
			items = items[:limit]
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

func (h *Handler) unreadCount(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var count int64
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		c, qErr := q.GetUnreadNotificationCount(ctx, uid)
		if qErr != nil {
			return qErr
		}
		count = c
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"unread_count": count})
}

func (h *Handler) markAllRead(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		n, qErr := q.MarkAllNotificationsRead(ctx, uid)
		if qErr != nil {
			return qErr
		}
		if n > 0 {
			return q.NotifyPgChannel(ctx, sqlc.NotifyPgChannelParams{
				Column1: "user_" + uid.String() + "_notifications_live",
				Column2: `{"type":"NOTIFICATIONS_READ_ALL"}`,
			})
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) markRead(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	notifID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var readAt time.Time
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		existing, qErr := q.GetNotificationReadAt(ctx, sqlc.GetNotificationReadAtParams{ID: notifID, UserID: uid})
		if qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("Notification not found")
			}
			return qErr
		}
		if existing.Valid {
			readAt = existing.Time
			return nil
		}
		updated, uErr := q.MarkNotificationRead(ctx, sqlc.MarkNotificationReadParams{ID: notifID, UserID: uid})
		if uErr != nil {
			return uErr
		}
		readAt = updated.Time
		return q.NotifyPgChannel(ctx, sqlc.NotifyPgChannelParams{
			Column1: "user_" + uid.String() + "_notifications_live",
			Column2: `{"type":"NOTIFICATION_READ","notification_id":"` + notifID.String() + `"}`,
		})
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"read_at": readAt.UTC().Format(time.RFC3339Nano)})
}

func (h *Handler) getPreferences(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	resp := map[string]any{
		"push_enabled":       true,
		"event_reminders":    true,
		"club_announcements": true,
		"attendance_alerts":  true,
	}
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		prefs, qErr := q.GetNotificationPreferences(ctx, uid)
		if qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return nil
			}
			return qErr
		}
		resp["push_enabled"] = prefs.PushEnabled
		resp["event_reminders"] = prefs.EventReminders
		resp["club_announcements"] = prefs.ClubAnnouncements
		resp["attendance_alerts"] = prefs.AttendanceAlerts
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) updatePreferences(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		PushEnabled       *bool `json:"push_enabled"`
		EventReminders    *bool `json:"event_reminders"`
		ClubAnnouncements *bool `json:"club_announcements"`
		AttendanceAlerts  *bool `json:"attendance_alerts"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var push, rem, club, att bool
		uErr := tx.QueryRow(ctx, `
			INSERT INTO notification_preferences AS p (id,user_id,push_enabled,event_reminders,club_announcements,attendance_alerts)
			VALUES (gen_random_uuid(),$1,COALESCE($2::boolean,true),COALESCE($3::boolean,true),COALESCE($4::boolean,true),COALESCE($5::boolean,true))
			ON CONFLICT (user_id) DO UPDATE SET push_enabled=COALESCE($2,p.push_enabled),
				event_reminders=COALESCE($3,p.event_reminders),club_announcements=COALESCE($4,p.club_announcements),
				attendance_alerts=COALESCE($5,p.attendance_alerts)
			RETURNING push_enabled,event_reminders,club_announcements,attendance_alerts
		`, uid, body.PushEnabled, body.EventReminders, body.ClubAnnouncements, body.AttendanceAlerts).Scan(&push, &rem, &club, &att)
		if uErr != nil {
			return uErr
		}
		resp = map[string]any{
			"push_enabled": push, "event_reminders": rem, "club_announcements": club, "attendance_alerts": att,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}
