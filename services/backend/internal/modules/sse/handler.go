// Package sse implements the HTTP Server-Sent Events (SSE) handlers for
// /v1/events/{id}/live and /v1/notifications/live.
package sse

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/problem"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
	"github.com/nst-sdc/nst--events/services/backend/internal/realtime"
)

// Store defines the database operations required by the SSE handler.
type Store interface {
	CheckUserActiveForSSE(ctx context.Context, userID uuid.UUID) (int32, error)
	CheckEventReadForSSE(ctx context.Context, userID, eventID uuid.UUID) (int32, error)
	GetNotificationCursorForSSE(ctx context.Context, userID, notificationID uuid.UUID) (time.Time, error)
	ListMissedNotificationsForSSE(ctx context.Context, userID uuid.UUID, afterCreatedAt time.Time, afterID uuid.UUID) ([]MissedNotification, error)
}

// MissedNotification represents a durable notification row replayed during Last-Event-ID recovery.
type MissedNotification struct {
	ID        uuid.UUID       `json:"id"`
	UserID    uuid.UUID       `json:"user_id"`
	Title     string          `json:"title"`
	Body      string          `json:"body"`
	Type      string          `json:"type"`
	Metadata  json.RawMessage `json:"metadata"`
	ReadAt    *time.Time      `json:"read_at"`
	CreatedAt time.Time       `json:"created_at"`
}

// SubscriberHub abstracts channel subscription management for SSE streams.
type SubscriberHub interface {
	Subscribe(ctx context.Context, channel string) (*realtime.Subscriber, error)
	Unsubscribe(sub *realtime.Subscriber)
}

// UserSubscriberHub extends SubscriberHub with per-user connection cap enforcement.
type UserSubscriberHub interface {
	SubscriberHub
	SubscribeForUser(ctx context.Context, channel string, userID uuid.UUID) (*realtime.Subscriber, error)
}

// AppPoolStore adapts *database.AppPool using transaction-scoped RLS (WithUserContext).
type AppPoolStore struct {
	pool *database.AppPool
}

// NewAppPoolStore wraps *database.AppPool for RLS-enforced SSE queries.
func NewAppPoolStore(pool *database.AppPool) *AppPoolStore {
	return &AppPoolStore{pool: pool}
}

// CheckUserActiveForSSE verifies the user exists, is not soft-deleted, and returns security_version.
func (s *AppPoolStore) CheckUserActiveForSSE(ctx context.Context, userID uuid.UUID) (int32, error) {
	var secVer int32
	err := database.WithUserContext(ctx, s.pool, userID, func(q *sqlc.Queries) error {
		user, qErr := q.GetUserByID(ctx, userID)
		if qErr != nil {
			return qErr
		}
		if user.DeletedAt.Valid {
			return pgx.ErrNoRows
		}
		secVer = user.SecurityVersion
		return nil
	})
	return secVer, err
}

// CheckEventReadForSSE verifies event read access under RLS and returns registration_count.
func (s *AppPoolStore) CheckEventReadForSSE(ctx context.Context, userID, eventID uuid.UUID) (int32, error) {
	var count int32
	err := database.WithUserContext(ctx, s.pool, userID, func(q *sqlc.Queries) error {
		row, qErr := q.CheckEventReadForSSE(ctx, eventID)
		if qErr != nil {
			return qErr
		}
		count = row.RegistrationCount
		return nil
	})
	return count, err
}

// GetNotificationCursorForSSE looks up a notification cursor timestamp for Last-Event-ID replay.
func (s *AppPoolStore) GetNotificationCursorForSSE(ctx context.Context, userID, notificationID uuid.UUID) (time.Time, error) {
	var createdAt time.Time
	err := database.WithUserContext(ctx, s.pool, userID, func(q *sqlc.Queries) error {
		row, qErr := q.GetNotificationCursorForSSE(ctx, sqlc.GetNotificationCursorForSSEParams{
			NotificationID: notificationID,
			UserID:         userID,
		})
		if qErr != nil {
			return qErr
		}
		createdAt = row.CreatedAt
		return nil
	})
	return createdAt, err
}

// ListMissedNotificationsForSSE returns missed notifications after the given cursor under RLS.
func (s *AppPoolStore) ListMissedNotificationsForSSE(ctx context.Context, userID uuid.UUID, afterCreatedAt time.Time, afterID uuid.UUID) ([]MissedNotification, error) {
	var out []MissedNotification
	err := database.WithUserContext(ctx, s.pool, userID, func(q *sqlc.Queries) error {
		rows, qErr := q.ListMissedNotificationsForSSE(ctx, sqlc.ListMissedNotificationsForSSEParams{
			UserID:         userID,
			AfterCreatedAt: afterCreatedAt,
			AfterID:        afterID,
		})
		if qErr != nil {
			return qErr
		}
		out = make([]MissedNotification, len(rows))
		for i, r := range rows {
			meta := json.RawMessage(r.Metadata)
			if len(meta) == 0 {
				meta = json.RawMessage(`{}`)
			}
			var readAt *time.Time
			if r.ReadAt.Valid {
				t := r.ReadAt.Time
				readAt = &t
			}
			out[i] = MissedNotification{
				ID:        r.ID,
				UserID:    r.UserID,
				Title:     r.Title,
				Body:      r.Body,
				Type:      r.Type,
				Metadata:  meta,
				ReadAt:    readAt,
				CreatedAt: r.CreatedAt,
			}
		}
		return nil
	})
	return out, err
}

const defaultWriteTimeout = 10 * time.Second

// Handler serves /v1/events/{id}/live, /v1/notifications/live, and /v1/sse/ticket.
type Handler struct {
	hub                  SubscriberHub
	store                Store
	authn                middleware.Authenticator
	signer               *TicketSigner
	heartbeatInterval    time.Duration
	revalidationInterval time.Duration
	writeTimeout         time.Duration
	logger               *slog.Logger
	metrics              *observability.Metrics
}

// Config configures SSE stream behavior.
type Config struct {
	HeartbeatInterval    time.Duration
	RevalidationInterval time.Duration
	WriteTimeout         time.Duration
	TicketSigner         *TicketSigner
}

// NewHandler constructs an SSE Handler.
func NewHandler(
	hub SubscriberHub,
	store Store,
	authn middleware.Authenticator,
	cfg Config,
	logger *slog.Logger,
	metrics *observability.Metrics,
) *Handler {
	hb := cfg.HeartbeatInterval
	if hb <= 0 {
		hb = 30 * time.Second
	}
	reval := cfg.RevalidationInterval
	if reval <= 0 {
		reval = 60 * time.Second
	}
	wt := cfg.WriteTimeout
	if wt <= 0 {
		wt = defaultWriteTimeout
	}
	return &Handler{
		hub:                  hub,
		store:                store,
		authn:                authn,
		signer:               cfg.TicketSigner,
		heartbeatInterval:    hb,
		revalidationInterval: reval,
		writeTimeout:         wt,
		logger:               logger,
		metrics:              metrics,
	}
}

// EventsLive streams real-time updates for a single event (/v1/events/{id}/live).
func (h *Handler) EventsLive(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	rawID := strings.TrimSpace(chi.URLParam(r, "id"))
	eventID, err := uuid.Parse(rawID)
	if err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", "Invalid event ID format")
		return
	}

	scope, hasTicket := TicketScopeFromContext(r.Context())
	if hasTicket {
		if scope.Stream != realtime.StreamTypeEventLive || !strings.EqualFold(scope.EventID, eventID.String()) {
			writeProblem(w, http.StatusForbidden, "FORBIDDEN", "SSE ticket is not scoped to this event stream")
			return
		}
	}

	secVer, uErr := h.store.CheckUserActiveForSSE(r.Context(), userID)
	if uErr != nil {
		if errors.Is(uErr, pgx.ErrNoRows) {
			writeProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Account deactivated or not found")
			return
		}
		writeProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Failed to verify user status")
		return
	}
	if hasTicket && scope.SecVer != secVer {
		writeProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Session revoked")
		return
	}

	regCount, err := h.store.CheckEventReadForSSE(r.Context(), userID, eventID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeProblem(w, http.StatusNotFound, "NOT_FOUND", "Event not found")
			return
		}
		if h.logger != nil {
			h.logger.ErrorContext(r.Context(), "sse event read authorization failed", slog.String("error", err.Error()))
		}
		writeProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Failed to verify event access")
		return
	}

	channel := realtime.BuildEventChannel(eventID)
	sub, err := h.subscribe(r.Context(), channel, userID)
	if err != nil {
		h.writeSubscribeError(w, realtime.StreamTypeEventLive, err)
		return
	}
	defer h.hub.Unsubscribe(sub)

	var initialFrames []realtime.Event
	if lastID := lastEventIDFromRequest(r); lastID != "" {
		payload, _ := json.Marshal(map[string]any{
			"type":    "registration_count",
			"payload": map[string]any{"count": regCount},
			"resync":  true,
		})
		initialFrames = append(initialFrames, realtime.Event{RawJSON: payload})
		if h.metrics != nil {
			h.metrics.SSEResyncTotal.WithLabelValues(realtime.StreamTypeEventLive, "snapshot").Inc()
		}
	}

	token := middleware.TokenFromRequest(r, false)
	revalidate := func(ctx context.Context) bool {
		if h.authn != nil && token != "" {
			if _, authErr := h.authn.Authenticate(ctx, token); authErr != nil {
				return false
			}
		} else {
			curVer, curErr := h.store.CheckUserActiveForSSE(ctx, userID)
			if curErr != nil || (hasTicket && scope.SecVer != curVer) {
				return false
			}
		}
		if _, evErr := h.store.CheckEventReadForSSE(ctx, userID, eventID); evErr != nil {
			return false
		}
		return true
	}

	h.serveStream(w, r, sub, initialFrames, revalidate)
}

// NotificationsLive streams real-time notifications for the authenticated user (/v1/notifications/live).
func (h *Handler) NotificationsLive(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	scope, hasTicket := TicketScopeFromContext(r.Context())
	if hasTicket {
		if scope.Stream != realtime.StreamTypeNotificationsLive {
			writeProblem(w, http.StatusForbidden, "FORBIDDEN", "SSE ticket is not scoped to notifications stream")
			return
		}
	}

	secVer, uErr := h.store.CheckUserActiveForSSE(r.Context(), userID)
	if uErr != nil {
		if errors.Is(uErr, pgx.ErrNoRows) {
			writeProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Account deactivated or not found")
			return
		}
		writeProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Failed to verify user status")
		return
	}
	if hasTicket && scope.SecVer != secVer {
		writeProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Session revoked")
		return
	}

	channel := realtime.BuildUserNotificationChannel(userID)
	sub, err := h.subscribe(r.Context(), channel, userID)
	if err != nil {
		h.writeSubscribeError(w, realtime.StreamTypeNotificationsLive, err)
		return
	}
	defer h.hub.Unsubscribe(sub)

	initialFrames := h.buildNotificationCatchUp(r.Context(), userID, lastEventIDFromRequest(r))

	token := middleware.TokenFromRequest(r, false)
	revalidate := func(ctx context.Context) bool {
		if h.authn != nil && token != "" {
			if _, authErr := h.authn.Authenticate(ctx, token); authErr != nil {
				return false
			}
			return true
		}
		curVer, curErr := h.store.CheckUserActiveForSSE(ctx, userID)
		if curErr != nil || (hasTicket && scope.SecVer != curVer) {
			return false
		}
		return true
	}

	h.serveStream(w, r, sub, initialFrames, revalidate)
}

func (h *Handler) buildNotificationCatchUp(ctx context.Context, userID uuid.UUID, lastID string) []realtime.Event {
	if lastID == "" {
		return nil
	}
	cursorID, err := uuid.Parse(lastID)
	if err != nil {
		return h.resyncRequiredFrame("cursor_invalid")
	}
	createdAt, err := h.store.GetNotificationCursorForSSE(ctx, userID, cursorID)
	if err != nil {
		return h.resyncRequiredFrame("cursor_not_found")
	}
	missed, err := h.store.ListMissedNotificationsForSSE(ctx, userID, createdAt, cursorID)
	if err != nil {
		return h.resyncRequiredFrame("replay_query_failed")
	}
	if len(missed) >= 50 {
		return h.resyncRequiredFrame("replay_limit")
	}
	if h.metrics != nil {
		h.metrics.SSEResyncTotal.WithLabelValues(realtime.StreamTypeNotificationsLive, "replayed").Inc()
	}
	frames := make([]realtime.Event, 0, len(missed))
	for _, n := range missed {
		payload, _ := json.Marshal(map[string]any{
			"type":         "NOTIFICATION_CREATED",
			"notification": n,
		})
		frames = append(frames, realtime.Event{
			ID:      n.ID.String(),
			RawJSON: payload,
		})
	}
	return frames
}

func (h *Handler) resyncRequiredFrame(reason string) []realtime.Event {
	if h.metrics != nil {
		h.metrics.SSEResyncTotal.WithLabelValues(realtime.StreamTypeNotificationsLive, "resync_required").Inc()
	}
	payload, _ := json.Marshal(map[string]any{
		"type":   "RESYNC_REQUIRED",
		"reason": reason,
	})
	return []realtime.Event{{RawJSON: payload}}
}

func (h *Handler) subscribe(ctx context.Context, channel string, userID uuid.UUID) (*realtime.Subscriber, error) {
	if uh, ok := h.hub.(UserSubscriberHub); ok {
		return uh.SubscribeForUser(ctx, channel, userID)
	}
	return h.hub.Subscribe(ctx, channel)
}

func (h *Handler) writeSubscribeError(w http.ResponseWriter, streamType string, err error) {
	if h.metrics != nil {
		h.metrics.SSEConnectionsTotal.WithLabelValues(streamType, "rejected").Inc()
	}
	switch {
	case errors.Is(err, realtime.ErrShuttingDown), errors.Is(err, realtime.ErrListenerUnavailable):
		writeProblem(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Real-time stream temporarily unavailable")
	case errors.Is(err, realtime.ErrTooManyUserConnections):
		writeProblem(w, http.StatusTooManyRequests, "TOO_MANY_USER_CONNECTIONS", "Too many concurrent real-time connections for user")
	case errors.Is(err, realtime.ErrTooManyConnections):
		writeProblem(w, http.StatusServiceUnavailable, "TOO_MANY_CONNECTIONS", "Too many concurrent real-time connections")
	default:
		writeProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Failed to subscribe to real-time stream")
	}
}

func (h *Handler) serveStream(
	w http.ResponseWriter,
	r *http.Request,
	sub *realtime.Subscriber,
	initialFrames []realtime.Event,
	revalidate func(context.Context) bool,
) {
	rc := http.NewResponseController(w)
	// Ensure long-lived SSE stream has no per-request read/write deadline.
	_ = rc.SetReadDeadline(time.Time{})
	_ = rc.SetWriteDeadline(time.Time{})

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	if err := rc.Flush(); err != nil && !errors.Is(err, http.ErrNotSupported) {
		h.recordWriteError(sub.StreamType)
		return
	}

	for _, frame := range initialFrames {
		if err := h.writeFrame(w, rc, sub.StreamType, frame.ID, frame.RawJSON); err != nil {
			return
		}
	}

	hbTicker := time.NewTicker(h.heartbeatInterval)
	defer hbTicker.Stop()

	revalTicker := time.NewTicker(h.revalidationInterval)
	defer revalTicker.Stop()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case <-sub.Done():
			return
		case ev, ok := <-sub.Events():
			if !ok {
				return
			}
			if err := h.writeFrame(w, rc, sub.StreamType, ev.ID, ev.RawJSON); err != nil {
				return
			}
		case <-hbTicker.C:
			// Skip redundant heartbeats while real events are queued (matches Node backpressure policy).
			if len(sub.Events()) > 0 {
				continue
			}
			hb, _ := json.Marshal(map[string]any{
				"type":    "heartbeat",
				"payload": map[string]string{"timestamp": time.Now().UTC().Format(time.RFC3339Nano)},
			})
			if err := h.writeFrame(w, rc, sub.StreamType, "", hb); err != nil {
				return
			}
		case <-revalTicker.C:
			if revalidate != nil {
				rCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				allowed := revalidate(rCtx)
				cancel()
				if !allowed {
					return
				}
			}
		}
	}
}

func (h *Handler) writeFrame(w http.ResponseWriter, rc *http.ResponseController, streamType, id string, rawJSON []byte) error {
	if h.writeTimeout > 0 {
		_ = rc.SetWriteDeadline(time.Now().Add(h.writeTimeout))
		defer func() { _ = rc.SetWriteDeadline(time.Time{}) }()
	}
	if id != "" {
		if _, err := fmt.Fprintf(w, "id: %s\n", id); err != nil {
			h.recordWriteError(streamType)
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "data: %s\n\n", rawJSON); err != nil {
		h.recordWriteError(streamType)
		return err
	}
	if err := rc.Flush(); err != nil && !errors.Is(err, http.ErrNotSupported) {
		h.recordWriteError(streamType)
		return err
	}
	if h.metrics != nil {
		h.metrics.SSEEventsDelivered.WithLabelValues(streamType).Inc()
	}
	return nil
}

func (h *Handler) recordWriteError(streamType string) {
	if h.metrics != nil {
		h.metrics.SSEWriteErrors.WithLabelValues(streamType).Inc()
	}
}

func lastEventIDFromRequest(r *http.Request) string {
	if v := strings.TrimSpace(r.Header.Get("Last-Event-ID")); v != "" {
		return v
	}
	return strings.TrimSpace(r.URL.Query().Get("lastEventId"))
}

func writeProblem(w http.ResponseWriter, status int, code, detail string) {
	title := http.StatusText(status)
	if title == "" {
		title = "Error"
	}
	typeURI := "https://api.nstsdc.org/errors/internal-error"
	switch status {
	case http.StatusBadRequest:
		typeURI = "https://api.nstsdc.org/errors/bad-request"
	case http.StatusUnauthorized:
		typeURI = "https://api.nstsdc.org/errors/unauthorized"
	case http.StatusForbidden:
		typeURI = "https://api.nstsdc.org/errors/forbidden"
	case http.StatusNotFound:
		typeURI = "https://api.nstsdc.org/errors/not-found"
	case http.StatusUnprocessableEntity:
		typeURI = "https://api.nstsdc.org/errors/unprocessable-entity"
	case http.StatusServiceUnavailable:
		typeURI = "https://api.nstsdc.org/errors/service-unavailable"
	}
	problem.Write(w, problem.Details{
		Type:   typeURI,
		Title:  title,
		Status: status,
		Detail: detail,
		Code:   code,
	})
}
