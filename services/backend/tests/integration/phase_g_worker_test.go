//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/worker"
)

func openWorkerPool(t *testing.T, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	workerURL := os.Getenv("WORKER_DATABASE_URL")
	if workerURL == "" {
		t.Fatal("WORKER_DATABASE_URL is required")
	}
	poolCfg, err := pgxpool.ParseConfig(workerURL)
	if err != nil {
		t.Fatalf("parse WORKER_DATABASE_URL: %v", err)
	}
	if os.Getenv("DB_QUERY_EXEC_MODE") == "simple_protocol" {
		poolCfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	} else {
		poolCfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeExec
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		t.Fatalf("open worker pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestPhaseGWorkerSkipLockedPushReceiptsAndSweeps(t *testing.T) {
	ctx, _, adminPool, _, _, _ := setupPhaseDTestEnv(t)
	workerPool := openWorkerPool(t, ctx)

	// Verify nst_worker cannot execute revoked offline attendance RPC (DEC-04).
	var rpcErr error
	_, rpcErr = workerPool.Exec(ctx, `SELECT sync_offline_attendance_v9('[]'::jsonb)`)
	var pgErr *pgconn.PgError
	if !errors.As(rpcErr, &pgErr) || pgErr.Code != "42501" {
		t.Fatalf("expected SQLSTATE 42501 for nst_worker on sync_offline_attendance_v9, got %v", rpcErr)
	}

	// Mock Expo Push API v2 server.
	var sendMode atomic.Int32 // 0 = ok + DeviceNotRegistered, 1 = 503 transient
	var sentTicketCalls, partialAccepted atomic.Int32
	expoSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/push/send":
			if sendMode.Load() == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			var msgs []struct {
				To   string `json:"to"`
				Data struct {
					Type     string         `json:"notification_type"`
					Metadata map[string]any `json:"metadata"`
				} `json:"data"`
			}
			_ = json.NewDecoder(r.Body).Decode(&msgs)
			tickets := make([]map[string]any, len(msgs))
			for i, m := range msgs {
				if sendMode.Load() >= 2 {
					if m.Data.Type != "SYSTEM_ALERT" || m.Data.Metadata == nil {
						t.Error("missing push routing envelope")
					}
					if sendMode.Load() == 2 && m.To == "ExponentPushToken[retry]" {
						tickets[i] = map[string]any{"status": "error", "details": map[string]string{"error": "MessageRateExceeded"}}
						continue
					}
					partialAccepted.Add(1)
				}
				if m.To == "ExponentPushToken[dead]" {
					tickets[i] = map[string]any{
						"status":  "error",
						"message": "not registered",
						"details": map[string]string{"error": "DeviceNotRegistered"},
					}
				} else {
					n := sentTicketCalls.Add(1)
					tickets[i] = map[string]any{
						"status": "ok",
						"id":     fmt.Sprintf("ticket-%d", n),
					}
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": tickets})
		case "/push/getReceipts":
			var req struct {
				IDs []string `json:"ids"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			data := make(map[string]any, len(req.IDs))
			for _, id := range req.IDs {
				data[id] = map[string]any{"status": "ok"}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		}
	}))
	defer expoSrv.Close()

	userID := uuid.New()
	clubID := uuid.New()
	eventID := uuid.New()
	formID := uuid.New()
	notifID := uuid.New()
	staleJobID := uuid.New()
	retryJobID := uuid.New()
	oldCompletedJobID := uuid.New()
	oldFailedJobID := uuid.New()
	oldAuthEventID := uuid.New()
	expiredRLKey := "expired-rl-" + uuid.New().String()[:8]
	activeRLKey := "active-rl-" + uuid.New().String()[:8]
	concurrentJobIDs := make([]uuid.UUID, 6)
	for i := range concurrentJobIDs {
		concurrentJobIDs[i] = uuid.New()
	}

	defer func() {
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM notification_jobs WHERE payload->>'user_id' = $1 OR id = ANY($2::uuid[])`, userID.String(), []uuid.UUID{staleJobID, retryJobID, oldCompletedJobID, oldFailedJobID})
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM notifications WHERE user_id = $1`, userID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM push_tokens WHERE user_id = $1`, userID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM event_forms WHERE id = $1`, formID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM event_registrations WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM events WHERE id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM clubs WHERE id = $1`, clubID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM auth_events WHERE id = $1`, oldAuthEventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM rate_limit_overrides WHERE target_key IN ($1, $2)`, expiredRLKey, activeRLKey)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, userID)
	}()

	if _, err := adminPool.Exec(ctx, `INSERT INTO users (id, google_sub, email, full_name, global_role, updated_at) VALUES ($1, $2, $3, 'Worker Stu', 'STUDENT', now())`, userID, "sub-"+userID.String(), "wstu-"+userID.String()[:8]+"@adypu.edu.in"); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO push_tokens (id, user_id, expo_token, device_id, platform, updated_at) VALUES (gen_random_uuid(), $1, 'ExponentPushToken[live]', 'dev-live', 'ios', now()), (gen_random_uuid(), $1, 'ExponentPushToken[dead]', 'dev-dead', 'android', now())`, userID); err != nil {
		t.Fatalf("seed push_tokens: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO notifications (id, user_id, type, title, body, metadata) VALUES ($1, $2, 'SYSTEM_ALERT', 'Hello', 'World', '{}'::jsonb)`, notifID, userID); err != nil {
		t.Fatalf("seed notification: %v", err)
	}

	// 1. Concurrent SKIP LOCKED test across 2 workers on 6 PENDING jobs.
	payloadJSON := fmt.Sprintf(`{"job_type":"SEND_PUSH","user_id":"%s","notification_id":"%s","title":"Hi","body":"Go"}`, userID.String(), notifID.String())
	for _, jid := range concurrentJobIDs {
		if _, err := adminPool.Exec(ctx, `INSERT INTO notification_jobs (id, status, payload, idempotency_key) VALUES ($1, 'PENDING', $2::jsonb, $3)`, jid, payloadJSON, "conc-"+jid.String()); err != nil {
			t.Fatalf("seed concurrent job: %v", err)
		}
	}

	cfg := config.WorkerConfig{
		NodeEnv:                        "test",
		Port:                           3002,
		ExpoAccessToken:                "test-expo-token",
		ExpoBaseURL:                    expoSrv.URL,
		ExpoRequestTimeout:             5 * time.Second,
		ExpoReceiptDelayMinutes:        15,
		ExpoMaxBatchSize:               100,
		WorkerConcurrency:              5,
		WorkerPollInterval:             50 * time.Millisecond,
		WorkerBatchSize:                3,
		WorkerMaxRetries:               4,
		WorkerShutdownTimeout:          5 * time.Second,
		AuthEventsRetentionDays:        90,
		NotificationJobsRetentionDays:  7,
		NotificationJobsPurgeBatchSize: 500,
	}

	w1 := worker.New(cfg, workerPool, nil)
	w2 := worker.New(cfg, workerPool, nil)
	var wg sync.WaitGroup
	var err1, err2 error
	wg.Add(2)
	go func() { defer wg.Done(); err1 = w1.ProcessBatch(ctx) }()
	go func() { defer wg.Done(); err2 = w2.ProcessBatch(ctx) }()
	wg.Wait()
	if err1 != nil || err2 != nil {
		t.Fatalf("concurrent ProcessBatch errors: err1=%v err2=%v", err1, err2)
	}

	var waitingCnt int
	if err := adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM notification_jobs WHERE id = ANY($1::uuid[]) AND status = 'WAITING_FOR_RECEIPTS'`, concurrentJobIDs).Scan(&waitingCnt); err != nil {
		t.Fatalf("count waiting jobs: %v", err)
	}
	if waitingCnt != 6 {
		var st, le string
		_ = adminPool.QueryRow(ctx, `SELECT status::text, COALESCE(last_error, '') FROM notification_jobs WHERE id = $1`, concurrentJobIDs[0]).Scan(&st, &le)
		t.Fatalf("expected all 6 concurrent jobs in WAITING_FOR_RECEIPTS, got %d (sample: status=%s last_error=%q)", waitingCnt, st, le)
	}
	// Dead token purged, live token retained.
	var liveCnt, deadCnt int
	_ = adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM push_tokens WHERE user_id = $1 AND expo_token = 'ExponentPushToken[live]'`, userID).Scan(&liveCnt)
	_ = adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM push_tokens WHERE user_id = $1 AND expo_token = 'ExponentPushToken[dead]'`, userID).Scan(&deadCnt)
	if liveCnt != 1 || deadCnt != 0 {
		t.Fatalf("expected live=1 dead=0 after DeviceNotRegistered cleanup, got live=%d dead=%d", liveCnt, deadCnt)
	}

	// Legacy ID-only jobs must hydrate their envelope and retry only failed recipients.
	sendMode.Store(2)
	partialID := uuid.New()
	if _, err := adminPool.Exec(ctx, `INSERT INTO push_tokens (id,user_id,expo_token,device_id,platform,updated_at)
	 VALUES(gen_random_uuid(),$1,'ExponentPushToken[retry]','retry','ios',now())`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO notification_jobs(id,status,payload,idempotency_key)
	 VALUES($1,'PENDING',jsonb_build_object('user_id',$2::text,'notification_id',$3::text),$4)`, partialID, userID.String(), notifID.String(), partialID.String()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"RETRY_PENDING", "WAITING_FOR_RECEIPTS"} {
		if err := w1.ProcessBatch(ctx); err != nil {
			t.Fatal(err)
		}
		var status string
		var count int
		if err := adminPool.QueryRow(ctx, `SELECT status::text,(SELECT count(*) FROM jsonb_object_keys(COALESCE(ticket_ids->'tickets',ticket_ids))) FROM notification_jobs WHERE id=$1`, partialID).Scan(&status, &count); err != nil {
			t.Fatal(err)
		}
		if status != want || count != int(partialAccepted.Load()) {
			t.Fatalf("partial delivery: %s tickets=%d accepted=%d", status, count, partialAccepted.Load())
		}
		if want == "RETRY_PENDING" {
			if _, err := adminPool.Exec(ctx, "UPDATE notification_jobs SET available_at=now() WHERE id=$1", partialID); err != nil {
				t.Fatal(err)
			}
			sendMode.Store(3)
		}
	}
	if partialAccepted.Load() != 2 {
		t.Fatalf("expected two deliveries, got %d", partialAccepted.Load())
	}
	sendMode.Store(0)
	if _, err := adminPool.Exec(ctx, "DELETE FROM push_tokens WHERE user_id=$1 AND device_id='retry'", userID); err != nil {
		t.Fatal(err)
	}
	// Make those 6 jobs due for receipt polling and verify COMPLETED + delivered_at stamped.
	if _, err := adminPool.Exec(ctx, `UPDATE notification_jobs SET available_at = now() - interval '1 minute' WHERE id = ANY($1::uuid[])`, concurrentJobIDs); err != nil {
		t.Fatalf("make receipts due: %v", err)
	}
	if err := w1.ProcessBatch(ctx); err != nil {
		t.Fatalf("receipt poll batch 1: %v", err)
	}
	if err := w1.ProcessBatch(ctx); err != nil {
		t.Fatalf("receipt poll batch 2: %v", err)
	}
	var completedCnt int
	_ = adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM notification_jobs WHERE id = ANY($1::uuid[]) AND status = 'COMPLETED'`, concurrentJobIDs).Scan(&completedCnt)
	if completedCnt != 6 {
		t.Fatalf("expected 6 COMPLETED after receipt polling, got %d", completedCnt)
	}
	var delivered bool
	_ = adminPool.QueryRow(ctx, `SELECT delivered_at IS NOT NULL FROM notifications WHERE id = $1`, notifID).Scan(&delivered)
	if !delivered {
		t.Fatalf("expected notifications.delivered_at to be stamped")
	}

	// 2. Stale PROCESSING (>5m) crash recovery.
	if _, err := adminPool.Exec(ctx, `INSERT INTO notification_jobs (id, status, payload, idempotency_key, locked_at) VALUES ($1, 'PROCESSING', $2::jsonb, $3, now() - interval '6 minutes')`, staleJobID, payloadJSON, "stale-"+staleJobID.String()); err != nil {
		t.Fatalf("seed stale job: %v", err)
	}
	if err := w1.ProcessBatch(ctx); err != nil {
		t.Fatalf("stale recovery ProcessBatch: %v", err)
	}
	var staleStatus string
	_ = adminPool.QueryRow(ctx, `SELECT status::text FROM notification_jobs WHERE id = $1`, staleJobID).Scan(&staleStatus)
	if staleStatus != "WAITING_FOR_RECEIPTS" {
		t.Fatalf("expected stale job recovered to WAITING_FOR_RECEIPTS, got %q", staleStatus)
	}

	// 3. Transient 503 -> DEAD_LETTER when attempt_count reaches WORKER_MAX_RETRIES (4).
	sendMode.Store(1)
	if _, err := adminPool.Exec(ctx, `INSERT INTO notification_jobs (id, status, payload, idempotency_key, attempt_count) VALUES ($1, 'RETRY_PENDING', $2::jsonb, $3, 4)`, retryJobID, payloadJSON, "dlq-"+retryJobID.String()); err != nil {
		t.Fatalf("seed dlq job: %v", err)
	}
	if err := w1.ProcessBatch(ctx); err != nil {
		t.Fatalf("dlq ProcessBatch: %v", err)
	}
	var dlqStatus string
	_ = adminPool.QueryRow(ctx, `SELECT status::text FROM notification_jobs WHERE id = $1`, retryJobID).Scan(&dlqStatus)
	if dlqStatus != "DEAD_LETTER" {
		t.Fatalf("expected DEAD_LETTER on retry exhaustion, got %q", dlqStatus)
	}

	// 4. Maintenance sweeps under nst_worker.
	// 4a. Form-release sweep + idempotency.
	if _, err := adminPool.Exec(ctx, `INSERT INTO clubs (id, name, description, updated_at) VALUES ($1, $2, 'Club', now())`, clubID, "WClub "+clubID.String()[:6]); err != nil {
		t.Fatalf("seed club: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO events (id, title, slug, state, visibility, event_type, registration_type, registration_mode, audience, start_time, end_time, created_by, updated_at) VALUES ($1, 'Sweep Ev', $2, 'PUBLISHED', 'PUBLIC', 'WORKSHOP', 'INDIVIDUAL', 'REQUIRED', 'ALL_STUDENTS', now() + interval '1 day', now() + interval '2 days', $3, now())`, eventID, "sweep-"+eventID.String()[:8], userID); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO event_registrations (id, event_id, user_id, registration_status) VALUES (gen_random_uuid(), $1, $2, 'REGISTERED')`, eventID, userID); err != nil {
		t.Fatalf("seed reg: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO event_forms (id, event_id, purpose, title, published_at, release_at) VALUES ($1, $2, 'FEEDBACK', 'Feedback Form', now() - interval '1 hour', now() - interval '5 minutes')`, formID, eventID); err != nil {
		t.Fatalf("seed form: %v", err)
	}
	enq1, err := worker.RunFormReleaseSweep(ctx, func(c context.Context, fn func(pgx.Tx, *sqlc.Queries) error) error {
		tx, tErr := workerPool.Begin(c)
		if tErr != nil {
			return tErr
		}
		defer func() { _ = tx.Rollback(c) }()
		if fErr := fn(tx, sqlc.New(tx)); fErr != nil {
			return fErr
		}
		return tx.Commit(c)
	}, nil)
	if err != nil || enq1 != 1 {
		t.Fatalf("expected RunFormReleaseSweep enq=1, got enq=%d err=%v", enq1, err)
	}

	// 4b. Rate-limit overrides purge.
	if _, err := adminPool.Exec(ctx, `INSERT INTO rate_limit_overrides (id, subject_type, subject, mode, custom_max, expires_at, reason, created_by) VALUES (gen_random_uuid(), 'ip', $1, 'custom_max', 5, now() - interval '1 hour', 'test expired', $3), (gen_random_uuid(), 'ip', $2, 'custom_max', 5, now() + interval '1 hour', 'test active', $3)`, expiredRLKey, activeRLKey, userID); err != nil {
		t.Fatalf("seed rate_limit_overrides: %v", err)
	}
	if _, err := worker.RunRateLimitOverridesPurge(ctx, sqlc.New(workerPool)); err != nil {
		t.Fatalf("RunRateLimitOverridesPurge: %v", err)
	}
	var expRL, actRL int
	_ = adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM rate_limit_overrides WHERE subject = $1`, expiredRLKey).Scan(&expRL)
	_ = adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM rate_limit_overrides WHERE subject = $1`, activeRLKey).Scan(&actRL)
	if expRL != 0 || actRL != 1 {
		t.Fatalf("expected expired RL deleted and active preserved, got exp=%d act=%d", expRL, actRL)
	}

	// 4c. Auth events 90-day retention.
	if _, err := adminPool.Exec(ctx, `INSERT INTO auth_events (id, event_type, platform, ip_hash, network_class, created_at) VALUES ($1, 'LOGIN_SUCCESS', 'web', 'hash-test', 'unknown', now() - interval '91 days')`, oldAuthEventID); err != nil {
		t.Fatalf("seed auth_events: %v", err)
	}
	if _, err := worker.RunAuthEventsRetention(ctx, sqlc.New(workerPool), 90); err != nil {
		t.Fatalf("RunAuthEventsRetention: %v", err)
	}
	var authRem int
	_ = adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM auth_events WHERE id = $1`, oldAuthEventID).Scan(&authRem)
	if authRem != 0 {
		t.Fatalf("expected old auth_event purged, got %d", authRem)
	}

	// 4d. Notification jobs 7-day retention (deletes COMPLETED, preserves FAILED).
	if _, err := adminPool.Exec(ctx, `INSERT INTO notification_jobs (id, status, payload, idempotency_key, updated_at) VALUES ($1, 'COMPLETED', '{}'::jsonb, $3, now() - interval '8 days'), ($2, 'FAILED', '{}'::jsonb, $4, now() - interval '8 days')`, oldCompletedJobID, oldFailedJobID, "oldc-"+oldCompletedJobID.String(), "oldf-"+oldFailedJobID.String()); err != nil {
		t.Fatalf("seed notification_jobs retention: %v", err)
	}
	if _, err := worker.RunNotificationJobsRetention(ctx, sqlc.New(workerPool), 7, 500); err != nil {
		t.Fatalf("RunNotificationJobsRetention: %v", err)
	}
	var oldCompCnt, oldFailCnt int
	_ = adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM notification_jobs WHERE id = $1`, oldCompletedJobID).Scan(&oldCompCnt)
	_ = adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM notification_jobs WHERE id = $1`, oldFailedJobID).Scan(&oldFailCnt)
	if oldCompCnt != 0 || oldFailCnt != 1 {
		t.Fatalf("expected old COMPLETED deleted and old FAILED preserved, got comp=%d fail=%d", oldCompCnt, oldFailCnt)
	}
}
