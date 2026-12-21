package sse

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
	"github.com/nst-sdc/nst--events/services/backend/internal/realtime"
)

type mockAuth struct {
	allow atomic.Bool
	uid   uuid.UUID
}

func (m *mockAuth) Authenticate(_ context.Context, rawToken string) (uuid.UUID, error) {
	if !m.allow.Load() || rawToken != "valid-token" {
		return uuid.Nil, &auth.Error{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "invalid token"}
	}
	return m.uid, nil
}

type mockStore struct {
	eventAllowed atomic.Bool
	userDeleted  atomic.Bool
	userDBErr    atomic.Bool
	secVer       atomic.Int32
	regCount     int32
	cursorTime   time.Time
	cursorErr    error
	missed       []MissedNotification
}

func (m *mockStore) CheckUserActiveForSSE(_ context.Context, _ uuid.UUID) (int32, error) {
	if m.userDBErr.Load() {
		return 0, errors.New("db unavailable")
	}
	if m.userDeleted.Load() {
		return 0, pgx.ErrNoRows
	}
	return m.secVer.Load(), nil
}

func (m *mockStore) CheckEventReadForSSE(_ context.Context, _, _ uuid.UUID) (int32, error) {
	if !m.eventAllowed.Load() {
		return 0, pgx.ErrNoRows
	}
	return m.regCount, nil
}

func (m *mockStore) GetNotificationCursorForSSE(_ context.Context, _, _ uuid.UUID) (time.Time, error) {
	if m.cursorErr != nil {
		return time.Time{}, m.cursorErr
	}
	return m.cursorTime, nil
}

func (m *mockStore) ListMissedNotificationsForSSE(_ context.Context, _ uuid.UUID, _ time.Time, _ uuid.UUID) ([]MissedNotification, error) {
	return m.missed, nil
}

func newTestRouter(h *Handler, authn middleware.Authenticator) http.Handler {
	r := chi.NewRouter()
	r.With(middleware.AuthenticateSSE(authn, nil)).Get("/v1/events/{id}/live", h.EventsLive)
	r.With(middleware.AuthenticateSSE(authn, nil)).Get("/v1/notifications/live", h.NotificationsLive)
	return r
}

func TestSSEAuthValidationAndHeaders(t *testing.T) {
	userID := uuid.New()
	eventID := uuid.New()
	authn := &mockAuth{uid: userID}
	authn.allow.Store(true)
	store := &mockStore{regCount: 7}
	store.eventAllowed.Store(true)

	m := observability.NewMetrics()
	hub := realtime.NewHub(nil, 8, 100, m)
	h := NewHandler(hub, store, authn, Config{
		HeartbeatInterval:    40 * time.Millisecond,
		RevalidationInterval: 60 * time.Millisecond,
	}, nil, m)

	srv := httptest.NewServer(newTestRouter(h, authn))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer func() {
		cancel()
		hub.Shutdown()
		srv.Close()
	}()

	// 1. Unauthenticated -> 401
	reqUnauth, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/notifications/live", nil)
	resp, err := http.DefaultClient.Do(reqUnauth)
	if err != nil {
		t.Fatalf("get unauth: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}

	// 2. Invalid event UUID -> 422
	reqBadID, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/events/not-a-uuid/live?token=valid-token", nil)
	resp, err = http.DefaultClient.Do(reqBadID)
	if err != nil {
		t.Fatalf("get invalid uuid: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", resp.StatusCode)
	}

	// 3. Unauthorized draft/hidden event -> 404
	store.eventAllowed.Store(false)
	reqDraft, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/events/"+eventID.String()+"/live?token=valid-token", nil)
	resp, err = http.DefaultClient.Do(reqDraft)
	if err != nil {
		t.Fatalf("get unauthorized event: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
	store.eventAllowed.Store(true)

	// 4. Valid SSE stream via ?token= receives headers, published event, and heartbeat
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/events/"+eventID.String()+"/live?token=valid-token", nil)
	streamResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	defer func() { _ = streamResp.Body.Close() }()

	if streamResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", streamResp.StatusCode)
	}
	if ct := streamResp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("unexpected Content-Type: %q", ct)
	}
	if cc := streamResp.Header.Get("Cache-Control"); cc != "no-cache, no-transform" {
		t.Fatalf("unexpected Cache-Control: %q", cc)
	}
	if xb := streamResp.Header.Get("X-Accel-Buffering"); xb != "no" {
		t.Fatalf("unexpected X-Accel-Buffering: %q", xb)
	}

	hub.Publish(realtime.BuildEventChannel(eventID), realtime.Event{
		RawJSON: []byte(`{"type":"registration_count","payload":{"count":8}}`),
	})

	scanner := bufio.NewScanner(streamResp.Body)
	var sawData, sawHeartbeat bool
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, `"registration_count"`) {
			sawData = true
		}
		if strings.Contains(line, `"type":"heartbeat"`) {
			sawHeartbeat = true
		}
		if sawData && sawHeartbeat {
			break
		}
	}
	if !sawData || !sawHeartbeat {
		t.Fatalf("expected both data and heartbeat, sawData=%v sawHeartbeat=%v", sawData, sawHeartbeat)
	}
}

func TestFullReplayRequestsInboxResync(t *testing.T) {
	h := Handler{store: &mockStore{missed: make([]MissedNotification, 50)}}
	frames := h.buildNotificationCatchUp(t.Context(), uuid.New(), uuid.NewString())
	if len(frames) != 1 || !strings.Contains(string(frames[0].RawJSON), "RESYNC_REQUIRED") {
		t.Fatal("full replay must resync")
	}
}

func TestSSENotificationsLastEventIDReplayAndRevocation(t *testing.T) {
	userID := uuid.New()
	cursorID := uuid.New()
	missedID := uuid.New()

	authn := &mockAuth{uid: userID}
	authn.allow.Store(true)
	store := &mockStore{
		cursorTime: time.Now().Add(-time.Minute),
		missed: []MissedNotification{
			{
				ID:        missedID,
				UserID:    userID,
				Title:     "Missed",
				Body:      "Catch-up body",
				Type:      "SYSTEM_ALERT",
				Metadata:  json.RawMessage(`{"k":"v"}`),
				CreatedAt: time.Now(),
			},
		},
	}

	hub := realtime.NewHub(nil, 8, 100, observability.NewMetrics())
	h := NewHandler(hub, store, authn, Config{
		HeartbeatInterval:    time.Second,
		RevalidationInterval: 30 * time.Millisecond,
	}, nil, nil)

	srv := httptest.NewServer(newTestRouter(h, authn))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer func() {
		cancel()
		hub.Shutdown()
		srv.Close()
	}()

	// 1. Valid Last-Event-ID replays missed notifications with id: frame and closes when revoked
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/notifications/live", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	req.Header.Set("Last-Event-ID", cursorID.String())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("open notifications stream: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	scanner := bufio.NewScanner(resp.Body)
	var sawID, sawPayload bool
	for scanner.Scan() {
		line := scanner.Text()
		if line == "id: "+missedID.String() {
			sawID = true
		}
		if strings.Contains(line, `"Catch-up body"`) {
			sawPayload = true
			// Now revoke auth -> revalidation loop must terminate the long-lived stream cleanly!
			authn.allow.Store(false)
		}
	}
	if !sawID || !sawPayload {
		t.Fatalf("expected missed notification replay, sawID=%v sawPayload=%v", sawID, sawPayload)
	}

	// 2. Invalid/expired cursor emits RESYNC_REQUIRED
	authn.allow.Store(true)
	store.cursorErr = errors.New("not found")
	req2, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/notifications/live", nil)
	req2.Header.Set("Authorization", "Bearer valid-token")
	req2.Header.Set("Last-Event-ID", "not-a-valid-cursor")
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatalf("open resync stream: %v", err)
	}
	defer func() { _ = resp2.Body.Close() }()

	scanner2 := bufio.NewScanner(resp2.Body)
	var sawResync bool
	for scanner2.Scan() {
		if strings.Contains(scanner2.Text(), `"RESYNC_REQUIRED"`) {
			sawResync = true
			break
		}
	}
	if !sawResync {
		t.Fatalf("expected RESYNC_REQUIRED frame for invalid Last-Event-ID")
	}
}

func TestSSETicketMintingScopeAndExpiry(t *testing.T) {
	userID := uuid.New()
	eventA := uuid.New()
	eventB := uuid.New()
	authn := &mockAuth{uid: userID}
	authn.allow.Store(true)
	store := &mockStore{regCount: 3}
	store.eventAllowed.Store(true)

	signer := NewTicketSigner("test-sse-ticket-secret-32-chars-minimum")
	hub := realtime.NewHub(nil, 8, 100, observability.NewMetrics())
	h := NewHandler(hub, store, authn, Config{
		HeartbeatInterval:    time.Second,
		RevalidationInterval: time.Second,
		TicketSigner:         signer,
	}, nil, nil)

	r := chi.NewRouter()
	r.With(middleware.Authenticate(authn, nil)).Post("/v1/sse/ticket", h.IssueTicket)
	r.Method(http.MethodGet, "/v1/events/{id}/live", AuthenticateSSEOrTicket(authn, signer, http.HandlerFunc(h.EventsLive)))
	r.Method(http.MethodGet, "/v1/notifications/live", AuthenticateSSEOrTicket(authn, signer, http.HandlerFunc(h.NotificationsLive)))

	srv := httptest.NewServer(r)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer func() {
		cancel()
		hub.Shutdown()
		srv.Close()
	}()

	// 1. Mint ticket for eventA
	reqMint, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/v1/sse/ticket", strings.NewReader(`{"stream":"event_live","event_id":"`+eventA.String()+`"}`))
	reqMint.Header.Set("Authorization", "Bearer valid-token")
	reqMint.Header.Set("Content-Type", "application/json")
	mintResp, err := http.DefaultClient.Do(reqMint)
	if err != nil {
		t.Fatalf("mint ticket: %v", err)
	}
	var mintBody struct {
		Ticket    string `json:"ticket"`
		ExpiresIn int    `json:"expires_in"`
	}
	_ = json.NewDecoder(mintResp.Body).Decode(&mintBody)
	_ = mintResp.Body.Close()
	if mintResp.StatusCode != http.StatusOK || !strings.HasPrefix(mintBody.Ticket, "sse_v1.") {
		t.Fatalf("expected valid sse_v1 ticket, got status=%d body=%+v", mintResp.StatusCode, mintBody)
	}

	// 2. Ticket cannot authorize ordinary REST endpoints (/v1/sse/ticket requires JWT)
	reqRest, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/v1/sse/ticket", strings.NewReader(`{"stream":"notifications_live"}`))
	reqRest.Header.Set("Authorization", "Bearer "+mintBody.Ticket)
	restResp, err := http.DefaultClient.Do(reqRest)
	if err != nil {
		t.Fatalf("rest with ticket: %v", err)
	}
	_ = restResp.Body.Close()
	if restResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 when using SSE ticket on REST endpoint, got %d", restResp.StatusCode)
	}

	// 3. Ticket for eventA is rejected (403) on eventB and /v1/notifications/live
	reqWrongEvent, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/events/"+eventB.String()+"/live?ticket="+mintBody.Ticket, nil)
	wrongEvResp, err := http.DefaultClient.Do(reqWrongEvent)
	if err != nil {
		t.Fatalf("wrong event: %v", err)
	}
	_ = wrongEvResp.Body.Close()
	if wrongEvResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for wrong event ticket, got %d", wrongEvResp.StatusCode)
	}

	reqWrongStream, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/notifications/live?ticket="+mintBody.Ticket, nil)
	wrongStreamResp, err := http.DefaultClient.Do(reqWrongStream)
	if err != nil {
		t.Fatalf("wrong stream: %v", err)
	}
	_ = wrongStreamResp.Body.Close()
	if wrongStreamResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for event ticket on notifications stream, got %d", wrongStreamResp.StatusCode)
	}

	// 4. Ticket works on its bound eventA stream
	reqOK, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/events/"+eventA.String()+"/live?ticket="+mintBody.Ticket, nil)
	okResp, err := http.DefaultClient.Do(reqOK)
	if err != nil {
		t.Fatalf("valid ticket stream: %v", err)
	}
	_ = okResp.Body.Close()
	if okResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on bound stream, got %d", okResp.StatusCode)
	}

	// 5. Expired ticket is rejected (401)
	signer.now = func() time.Time { return time.Now().Add(-2 * time.Minute) }
	expiredTicket, _ := signer.Mint(userID, 0, realtime.StreamTypeNotificationsLive, nil)
	signer.now = time.Now
	reqExp, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/notifications/live?ticket="+expiredTicket, nil)
	expResp, err := http.DefaultClient.Do(reqExp)
	if err != nil {
		t.Fatalf("expired ticket: %v", err)
	}
	_ = expResp.Body.Close()
	if expResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for expired ticket, got %d", expResp.StatusCode)
	}

	// 6. Legacy ?token= query JWT fallback is rejected (P3-02)
	reqQueryTok, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/notifications/live?token=valid-token", nil)
	qResp, err := http.DefaultClient.Do(reqQueryTok)
	if err != nil {
		t.Fatalf("legacy query token: %v", err)
	}
	_ = qResp.Body.Close()
	if qResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for legacy ?token= query param, got %d", qResp.StatusCode)
	}
}

func TestSSETicketRevalidationDisconnectsRevokedDeletedAndDBError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(s *mockStore)
	}{
		{name: "soft-deleted user", mutate: func(s *mockStore) { s.userDeleted.Store(true) }},
		{name: "security_version incremented", mutate: func(s *mockStore) { s.secVer.Store(2) }},
		{name: "db error fails closed", mutate: func(s *mockStore) { s.userDBErr.Store(true) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			userID := uuid.New()
			authn := &mockAuth{uid: userID}
			authn.allow.Store(true)
			store := &mockStore{}
			store.secVer.Store(1)
			signer := NewTicketSigner("test-sse-ticket-secret-32-chars-minimum")
			hub := realtime.NewHub(nil, 8, 100, nil)
			h := NewHandler(hub, store, authn, Config{
				HeartbeatInterval:    20 * time.Millisecond,
				RevalidationInterval: 40 * time.Millisecond,
				TicketSigner:         signer,
			}, nil, nil)

			r := chi.NewRouter()
			r.Method(http.MethodGet, "/v1/notifications/live", AuthenticateSSEOrTicket(authn, signer, http.HandlerFunc(h.NotificationsLive)))
			srv := httptest.NewServer(r)
			defer func() {
				hub.Shutdown()
				srv.Close()
			}()

			ticket, err := signer.Mint(userID, 1, realtime.StreamTypeNotificationsLive, nil)
			if err != nil {
				t.Fatalf("Mint: %v", err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/notifications/live?ticket="+ticket, nil)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("connect SSE: %v", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("expected 200, got %d", resp.StatusCode)
			}

			// Mutate user state while stream is active; next 40ms revalidation tick must close stream.
			tc.mutate(store)
			buf := make([]byte, 512)
			closed := false
			for range 40 {
				_, rErr := resp.Body.Read(buf)
				if rErr != nil {
					closed = true
					break
				}
			}
			if !closed {
				t.Fatalf("expected SSE stream to terminate on %s", tc.name)
			}
		})
	}
}
