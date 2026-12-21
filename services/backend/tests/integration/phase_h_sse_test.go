//go:build integration

package integration

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/server"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/notifications"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
	"github.com/nst-sdc/nst--events/services/backend/internal/realtime"
)

func dsnWithAppName(rawDSN, appName string) string {
	u, err := url.Parse(rawDSN)
	if err != nil {
		return rawDSN
	}
	q := u.Query()
	q.Set("application_name", appName)
	u.RawQuery = q.Encode()
	return u.String()
}

func waitForCondition(t *testing.T, timeout time.Duration, fn func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("condition timed out (%s): %s", timeout, msg)
}

func waitForSSELine(t *testing.T, lines <-chan string, substr string, timeout time.Duration) string {
	t.Helper()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatalf("SSE stream closed before receiving %q", substr)
			}
			if strings.Contains(line, substr) {
				return line
			}
		case <-timer.C:
			t.Fatalf("timed out waiting for SSE line containing %q", substr)
		}
	}
}

func openSSEClient(t *testing.T, ctx context.Context, rawURL, bearerToken string, headers map[string]string) (*http.Response, <-chan string, <-chan struct{}) {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		t.Fatalf("new sse request: %v", err)
	}
	req.Header.Set("X-App-Version", "1.0.0")
	req.Header.Set("Accept", "text/event-stream")
	if bearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+bearerToken)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do sse request %s: %v", rawURL, err)
	}
	lines := make(chan string, 64)
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		defer close(lines)
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()
	return resp, lines, closed
}

func TestPhaseHSSEMultiReplicaDirectConnAuthAndRecovery(t *testing.T) {
	ctx, appPool, adminPool, cfg, _, authSvc := setupPhaseDTestEnv(t)

	userA := uuid.New()
	userB := uuid.New()
	publicEventID := uuid.New()
	draftEventID := uuid.New()
	notif1ID := uuid.New()
	notif2ID := uuid.New()
	runTag := uuid.New().String()[:8]

	t.Cleanup(func() {
		cleanCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM notifications WHERE user_id = ANY($1::uuid[])`, []uuid.UUID{userA, userB})
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM events WHERE id = ANY($1::uuid[])`, []uuid.UUID{publicEventID, draftEventID})
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM users WHERE id = ANY($1::uuid[])`, []uuid.UUID{userA, userB})
	})

	if _, err := adminPool.Exec(ctx, `
		INSERT INTO users (id, email, full_name, global_role, google_sub, security_version)
		VALUES
		  ($1, $3, 'SSE User A', 'STUDENT', $5, 1),
		  ($2, $4, 'SSE User B', 'STUDENT', $6, 1)
	`, userA, userB, "sse-a-"+runTag+"@adypu.edu.in", "sse-b-"+runTag+"@adypu.edu.in", "sub-a-"+runTag, "sub-b-"+runTag); err != nil {
		t.Fatalf("seed users: %v", err)
	}

	if _, err := adminPool.Exec(ctx, `
		INSERT INTO events (id, title, slug, state, visibility, event_type, registration_type, registration_mode, audience, registration_count, start_time, end_time, created_by, updated_at)
		VALUES
		  ($1, 'SSE Public Event', $3, 'PUBLISHED', 'PUBLIC', 'WORKSHOP', 'INDIVIDUAL', 'REQUIRED', 'ALL_STUDENTS', 14, now() + interval '1 day', now() + interval '2 days', $5, now()),
		  ($2, 'SSE Draft Event', $4, 'DRAFT', 'RESTRICTED', 'WORKSHOP', 'INDIVIDUAL', 'REQUIRED', 'ALL_STUDENTS', 0, now() + interval '1 day', now() + interval '2 days', $6, now())
	`, publicEventID, draftEventID, "sse-pub-"+runTag, "sse-draft-"+runTag, userA, userB); err != nil {
		t.Fatalf("seed events: %v", err)
	}

	if _, err := adminPool.Exec(ctx, `
		INSERT INTO notifications (id, user_id, title, body, type, metadata, created_at)
		VALUES
		  ($1, $3, 'First', 'First body', 'SYSTEM_ALERT', '{}'::jsonb, now() - interval '2 minutes'),
		  ($2, $3, 'Second', 'Missed catchup body', 'SYSTEM_ALERT', '{}'::jsonb, now() - interval '1 minute')
	`, notif1ID, notif2ID, userA); err != nil {
		t.Fatalf("seed notifications: %v", err)
	}

	tokenA, err := authSvc.JWT().Sign(userA, 1)
	if err != nil {
		t.Fatalf("sign tokenA: %v", err)
	}
	tokenB, err := authSvc.JWT().Sign(userB, 1)
	if err != nil {
		t.Fatalf("sign tokenB: %v", err)
	}

	// Spin up two independent Go API replicas with separate DirectConn PGListeners and Hubs.
	directURL := os.Getenv("DIRECT_DATABASE_URL")
	if directURL == "" {
		t.Fatal("DIRECT_DATABASE_URL must be set for Phase H integration test")
	}
	cfg.DirectDatabaseURL = directURL

	listenerCtx, cancelListeners := context.WithCancel(ctx)
	defer cancelListeners()

	cfg.SSEHeartbeatInterval = 300 * time.Millisecond
	cfg.SSERevalidationInterval = 30 * time.Second
	cfg.SSEReconnectMaxBackoff = 500 * time.Millisecond

	metricsA := observability.NewMetrics()
	hubA := realtime.NewHub(nil, 32, 100, metricsA)
	listenerA := realtime.NewPGListener(dsnWithAppName(cfg.DirectDatabaseURL, "nst_sse_replica_a_"+runTag), hubA, cfg.SSEReconnectMaxBackoff, nil, metricsA)
	hubA.SetListener(listenerA)

	metricsB := observability.NewMetrics()
	hubB := realtime.NewHub(nil, 32, 100, metricsB)
	listenerB := realtime.NewPGListener(dsnWithAppName(cfg.DirectDatabaseURL, "nst_sse_replica_b_"+runTag), hubB, cfg.SSEReconnectMaxBackoff, nil, metricsB)
	hubB.SetListener(listenerB)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); listenerA.Run(listenerCtx) }()
	go func() { defer wg.Done(); listenerB.Run(listenerCtx) }()
	t.Cleanup(func() {
		hubA.Shutdown()
		hubB.Shutdown()
		cancelListeners()
		wg.Wait()
	})

	waitForCondition(t, 5*time.Second, func() bool {
		return listenerA.IsConnected() && listenerB.IsConnected()
	}, "both PGListeners should connect via DIRECT_DATABASE_URL")

	health := database.NewHealthChecker(appPool, nil)
	routerA := server.NewRouter(server.RouterDeps{
		Config:      cfg,
		Metrics:     metricsA,
		Health:      health,
		RateLimiter: middleware.NoopRateLimiter{},
		Pool:        appPool,
		AuthService: authSvc,
		SSEHub:      hubA,
	})
	routerB := server.NewRouter(server.RouterDeps{
		Config:      cfg,
		Metrics:     metricsB,
		Health:      health,
		RateLimiter: middleware.NoopRateLimiter{},
		Pool:        appPool,
		AuthService: authSvc,
		SSEHub:      hubB,
	})

	srvA := httptest.NewServer(routerA)
	srvB := httptest.NewServer(routerB)
	defer func() {
		hubA.Shutdown()
		hubB.Shutdown()
		srvA.Close()
		srvB.Close()
	}()

	// 1. Auth & RLS checks: 401 unauthenticated, 404 draft event.
	reqUnauth, _ := http.NewRequestWithContext(ctx, http.MethodGet, srvA.URL+"/v1/notifications/live", nil)
	reqUnauth.Header.Set("X-App-Version", "1.0.0")
	unauthResp, err := http.DefaultClient.Do(reqUnauth)
	if err != nil {
		t.Fatalf("unauth req: %v", err)
	}
	_ = unauthResp.Body.Close()
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated SSE, got %d", unauthResp.StatusCode)
	}

	// Legacy ?token= query fallback must be rejected (P3-02).
	reqLegacyToken, _ := http.NewRequestWithContext(ctx, http.MethodGet, srvA.URL+"/v1/events/"+publicEventID.String()+"/live?token="+tokenA, nil)
	reqLegacyToken.Header.Set("X-App-Version", "1.0.0")
	legacyResp, err := http.DefaultClient.Do(reqLegacyToken)
	if err != nil {
		t.Fatalf("legacy token req: %v", err)
	}
	_ = legacyResp.Body.Close()
	if legacyResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for legacy ?token= query param, got %d", legacyResp.StatusCode)
	}

	reqDraft, _ := http.NewRequestWithContext(ctx, http.MethodGet, srvA.URL+"/v1/events/"+draftEventID.String()+"/live", nil)
	reqDraft.Header.Set("Authorization", "Bearer "+tokenA)
	reqDraft.Header.Set("X-App-Version", "1.0.0")
	draftResp, err := http.DefaultClient.Do(reqDraft)
	if err != nil {
		t.Fatalf("draft req: %v", err)
	}
	_ = draftResp.Body.Close()
	if draftResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unauthorized draft event, got %d", draftResp.StatusCode)
	}

	// 2. Cross-replica delivery + private notification isolation + heartbeat + headers.
	sCtx, sCancel := context.WithTimeout(ctx, 15*time.Second)
	defer sCancel()

	evRespA, evLinesA, evClosedA := openSSEClient(t, sCtx, srvA.URL+"/v1/events/"+publicEventID.String()+"/live", tokenA, nil)
	defer func() { _ = evRespA.Body.Close() }()
	evRespB, evLinesB, _ := openSSEClient(t, sCtx, srvB.URL+"/v1/events/"+publicEventID.String()+"/live", tokenB, nil)
	defer func() { _ = evRespB.Body.Close() }()

	notifRespA, notifLinesA, _ := openSSEClient(t, sCtx, srvA.URL+"/v1/notifications/live", tokenA, map[string]string{
		"Last-Event-ID": notif1ID.String(),
	})
	defer func() { _ = notifRespA.Body.Close() }()
	notifRespB, notifLinesB, _ := openSSEClient(t, sCtx, srvB.URL+"/v1/notifications/live", tokenB, nil)
	defer func() { _ = notifRespB.Body.Close() }()

	for _, r := range []*http.Response{evRespA, evRespB, notifRespA, notifRespB} {
		if r.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 SSE, got %d", r.StatusCode)
		}
		if r.Header.Get("Content-Type") != "text/event-stream" {
			t.Fatalf("unexpected Content-Type: %q", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("Cache-Control") != "no-cache, no-transform" {
			t.Fatalf("unexpected Cache-Control: %q", r.Header.Get("Cache-Control"))
		}
		if r.Header.Get("X-Accel-Buffering") != "no" {
			t.Fatalf("unexpected X-Accel-Buffering: %q", r.Header.Get("X-Accel-Buffering"))
		}
	}

	// Verify Last-Event-ID catch-up replayed notif2 to User A.
	waitForSSELine(t, notifLinesA, "id: "+notif2ID.String(), 3*time.Second)
	waitForSSELine(t, notifLinesA, "Missed catchup body", 3*time.Second)

	// Emit pg_notify on event channel -> BOTH replicas A and B must deliver it.
	evCh := realtime.BuildEventChannel(publicEventID)
	evPayload, _ := json.Marshal(map[string]any{"type": "registration_count", "payload": map[string]any{"count": 15}})
	if _, err := adminPool.Exec(ctx, `SELECT pg_notify($1, $2)`, evCh, string(evPayload)); err != nil {
		t.Fatalf("pg_notify event: %v", err)
	}
	waitForSSELine(t, evLinesA, `"count":15`, 3*time.Second)
	waitForSSELine(t, evLinesB, `"count":15`, 3*time.Second)

	// Verify heartbeat arrives on evLinesA.
	waitForSSELine(t, evLinesA, `"type":"heartbeat"`, 2*time.Second)

	// Emit pg_notify inside a rolled-back transaction -> MUST NOT be delivered.
	tx, err := adminPool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin rollback tx: %v", err)
	}
	rbPayload := `{"type":"registration_count","payload":{"count":999}}`
	if _, err := tx.Exec(ctx, `SELECT pg_notify($1, $2)`, evCh, rbPayload); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("pg_notify in tx: %v", err)
	}
	_ = tx.Rollback(ctx)

	// A real producer should emit one private event and one worker-ready job on commit.
	if err := database.WithUserContextTx(ctx, appPool, userB, func(tx pgx.Tx, _ *sqlc.Queries) error {
		for range 2 {
			if err := notifications.Enqueue(ctx, tx, notifications.EnqueueParams{UserID: userA, Type: "SYSTEM_ALERT", Title: "Created", Body: "Test", IdempotencyString: runTag}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	waitForSSELine(t, notifLinesA, "NOTIFICATION_CREATED", 3*time.Second)
	var jobCount int
	if err := adminPool.QueryRow(ctx, `SELECT count(*) FROM notification_jobs WHERE payload->>'user_id'=$1 AND payload->>'job_type'='SEND_PUSH' AND payload->>'notification_type'='SYSTEM_ALERT'`, userA.String()).Scan(&jobCount); err != nil || jobCount != 1 {
		t.Fatalf("push jobs %d: %v", jobCount, err)
	}
	if _, err := adminPool.Exec(ctx, "DELETE FROM notification_jobs WHERE payload->>'user_id'=$1", userA.String()); err != nil {
		t.Fatal(err)
	}
	// Emit private notification for User A -> User A receives it, User B on Replica B must NOT.
	notifChA := realtime.BuildUserNotificationChannel(userA)
	privPayload, _ := json.Marshal(map[string]any{"type": "NOTIFICATION_READ", "notification_id": notif2ID.String(), "tag": runTag})
	if _, err := adminPool.Exec(ctx, `SELECT pg_notify($1, $2)`, notifChA, string(privPayload)); err != nil {
		t.Fatalf("pg_notify userA: %v", err)
	}
	waitForSSELine(t, notifLinesA, runTag, 3*time.Second)

	select {
	case unexpected := <-notifLinesB:
		if strings.Contains(unexpected, runTag) || strings.Contains(unexpected, "999") {
			t.Fatalf("unexpected private/rolled-back leak to User B: %s", unexpected)
		}
	case <-time.After(150 * time.Millisecond):
	}

	// Verify rolled-back 999 never reached evLinesA either.
	drainDone := false
	for !drainDone {
		select {
		case line := <-evLinesA:
			if strings.Contains(line, `"count":999`) {
				t.Fatalf("rolled-back pg_notify was delivered: %s", line)
			}
		default:
			drainDone = true
		}
	}

	// 3. DirectConn disconnect -> stream closes cleanly, PGListener reconnects and restores LISTEN.
	_ = evRespB.Body.Close()
	_ = notifRespA.Body.Close()
	_ = notifRespB.Body.Close()

	appNameA := "nst_sse_replica_a_" + runTag
	if _, err := adminPool.Exec(ctx, `SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE application_name = $1 AND pid <> pg_backend_pid()`, appNameA); err != nil {
		t.Fatalf("terminate listenerA backend: %v", err)
	}

	// Wait for the old stream to close via DisconnectAll() before checking reconnection,
	// so we observe the new DirectConn rather than the pre-EOF state.
	select {
	case <-evClosedA:
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for evRespA to close on PGListener disconnect")
	}

	waitForCondition(t, 5*time.Second, func() bool {
		return listenerA.IsConnected()
	}, "listenerA should reconnect after DirectConn termination")

	// Reconnect to Replica A with Last-Event-ID and confirm authoritative snapshot + live pg_notify.
	reconnResp, reconnLines, _ := openSSEClient(t, sCtx, srvA.URL+"/v1/events/"+publicEventID.String()+"/live", tokenA, map[string]string{
		"Last-Event-ID": "1",
	})
	defer func() { _ = reconnResp.Body.Close() }()
	if reconnResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on reconnect, got %d", reconnResp.StatusCode)
	}
	waitForSSELine(t, reconnLines, `"resync":true`, 3*time.Second)

	afterPayload, _ := json.Marshal(map[string]any{"type": "registration_count", "payload": map[string]any{"count": 16}})
	if _, err := adminPool.Exec(ctx, `SELECT pg_notify($1, $2)`, evCh, string(afterPayload)); err != nil {
		t.Fatalf("pg_notify post-reconnect: %v", err)
	}
	waitForSSELine(t, reconnLines, `"count":16`, 3*time.Second)

	// 4. Graceful Hub Shutdown closes active stream and rejects new subscriptions with 503.
	hubA.Shutdown()
	reqPostShutdown, _ := http.NewRequestWithContext(ctx, http.MethodGet, srvA.URL+"/v1/notifications/live", nil)
	reqPostShutdown.Header.Set("Authorization", "Bearer "+tokenA)
	reqPostShutdown.Header.Set("X-App-Version", "1.0.0")
	postResp, err := http.DefaultClient.Do(reqPostShutdown)
	if err != nil {
		t.Fatalf("post-shutdown req: %v", err)
	}
	_ = postResp.Body.Close()
	if postResp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 after Hub.Shutdown, got %d", postResp.StatusCode)
	}
}
