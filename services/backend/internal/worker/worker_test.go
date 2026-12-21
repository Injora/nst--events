package worker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
)

func BenchmarkDecodePartialDelivery(b *testing.B) {
	row := sqlc.ClaimNotificationJobsRow{ID: uuid.New(), Payload: `{"job_type":"SEND_PUSH","user_id":"` + uuid.NewString() + `"}`, TicketIds: `{"tickets":{"ticket":"accepted"},"retry_tokens":["failed"]}`}
	b.ReportAllocs()
	for b.Loop() {
		job, err := decodeClaimedJob(row)
		if err != nil || len(job.RetryTokens) != 1 || len(job.TicketIDs) != 1 {
			b.Fatal("invalid checkpoint", err)
		}
	}
}

func TestCalculateBackoffSchedule(t *testing.T) {
	if got := CalculateBackoff(1); got != 30*time.Second {
		t.Fatalf("attempt 1 = %v, want 30s", got)
	}
	if got := CalculateBackoff(2); got != 2*time.Minute {
		t.Fatalf("attempt 2 = %v, want 2m", got)
	}
	if got := CalculateBackoff(3); got != 10*time.Minute {
		t.Fatalf("attempt 3 = %v, want 10m", got)
	}
	if got := CalculateBackoff(4); got != 10*time.Minute {
		t.Fatalf("attempt 4 = %v, want 10m cap", got)
	}
}

func TestDecodeClaimedJobValidation(t *testing.T) {
	id := uuid.New()
	uid := uuid.New()
	nid := uuid.New()
	job, err := decodeClaimedJob(sqlc.ClaimNotificationJobsRow{
		ID:        id,
		Status:    "PENDING",
		Payload:   `{"job_type":"SEND_PUSH","user_id":"` + uid.String() + `","notification_id":"` + nid.String() + `","title":"Hi","body":"There"}`,
		TicketIds: `{"t1":"ExponentPushToken[abc]"}`,
	})
	if err != nil {
		t.Fatalf("decode valid job: %v", err)
	}
	if job.UserUUID != uid || job.NotificationID == nil || *job.NotificationID != nid || job.TicketIDs["t1"] != "ExponentPushToken[abc]" {
		t.Fatalf("unexpected decoded job: %+v", job)
	}

	if _, err := decodeClaimedJob(sqlc.ClaimNotificationJobsRow{ID: id, Payload: `{bad`}); err == nil {
		t.Fatalf("expected error for malformed JSON payload")
	}
	if _, err := decodeClaimedJob(sqlc.ClaimNotificationJobsRow{ID: id, Payload: `{"job_type":"SEND_PUSH","user_id":"not-uuid"}`}); err == nil {
		t.Fatalf("expected error for invalid user_id UUID")
	}
}

func TestWorkerHTTPHealthReadyAndMetricsAuth(t *testing.T) {
	cfg := config.WorkerConfig{
		NodeEnv:      "production",
		Port:         3002,
		MetricsToken: "secret-metrics-token",
	}
	w := New(cfg, nil, nil)
	h := w.Handler()

	// /health -> 200
	reqH := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/health", nil)
	recH := httptest.NewRecorder()
	h.ServeHTTP(recH, reqH)
	if recH.Code != http.StatusOK {
		t.Fatalf("/health expected 200, got %d", recH.Code)
	}

	// /ready -> 503 when pool is nil / uninitialized
	reqR := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/ready", nil)
	recR := httptest.NewRecorder()
	h.ServeHTTP(recR, reqR)
	if recR.Code != http.StatusServiceUnavailable {
		t.Fatalf("/ready expected 503, got %d", recR.Code)
	}

	// /metrics -> 401 without bearer, 200 with bearer
	reqMNoAuth := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/metrics", nil)
	recMNoAuth := httptest.NewRecorder()
	h.ServeHTTP(recMNoAuth, reqMNoAuth)
	if recMNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("/metrics without token expected 401, got %d", recMNoAuth.Code)
	}

	w.metrics.JobsProcessedTotal.WithLabelValues("COMPLETED", "SEND_PUSH").Inc()
	reqMAuth := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/metrics", nil)
	reqMAuth.Header.Set("Authorization", "Bearer secret-metrics-token")
	recMAuth := httptest.NewRecorder()
	h.ServeHTTP(recMAuth, reqMAuth)
	if recMAuth.Code != http.StatusOK || !strings.Contains(recMAuth.Body.String(), "nst_jobs_processed_total") {
		t.Fatalf("/metrics expected 200 with nst_jobs_processed_total, got %d", recMAuth.Code)
	}

	// Production with empty METRICS_TOKEN -> 503
	wNoTok := New(config.WorkerConfig{NodeEnv: "production"}, nil, nil)
	recNoTok := httptest.NewRecorder()
	wNoTok.Handler().ServeHTTP(recNoTok, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/metrics", nil))
	if recNoTok.Code != http.StatusServiceUnavailable {
		t.Fatalf("/metrics production without token expected 503, got %d", recNoTok.Code)
	}
}

func TestWorkerShutdownDrainsAndTimesOut(t *testing.T) {
	w := New(config.WorkerConfig{}, nil, nil)
	w.batchWg.Add(1)
	if w.Shutdown(20 * time.Millisecond) {
		t.Fatalf("expected Shutdown to return false when active batch exceeds timeout")
	}
	w.batchWg.Done()
	if !w.Shutdown(100 * time.Millisecond) {
		t.Fatalf("expected Shutdown to return true after active batch completes")
	}
}

func TestWorkerLifecycleAndErrorHandlingWithNilPool(t *testing.T) {
	t.Parallel()
	w := New(config.WorkerConfig{
		WorkerMaxRetries:   3,
		WorkerBatchSize:    5,
		WorkerPollInterval: 10 * time.Millisecond,
	}, nil, nil)

	t.Run("ProcessBatch fails cleanly when pool is nil", func(t *testing.T) {
		if err := w.ProcessBatch(t.Context()); err == nil {
			t.Fatal("expected error when pool is nil")
		}
	})

	t.Run("error handlers fail cleanly without panic when pool is nil", func(t *testing.T) {
		nid := uuid.New()
		job := claimedJob{
			ID:             uuid.New(),
			Status:         "PROCESSING",
			UserUUID:       uuid.New(),
			NotificationID: &nid,
			AttemptCount:   0,
			MaxAttempts:    3,
			Payload:        jobPayload{JobType: "SEND_PUSH"},
		}
		if err := w.handleTransientError(t.Context(), job, "timeout"); err == nil {
			t.Fatal("expected error from handleTransientError with nil pool")
		}
		job.AttemptCount = 3 // exceeds WorkerMaxRetries -> dead letter
		if err := w.handleTransientError(t.Context(), job, "timeout"); err == nil {
			t.Fatal("expected error from handleTransientError -> dead letter with nil pool")
		}
		if err := w.handlePermanentError(t.Context(), job, "invalid token"); err == nil {
			t.Fatal("expected error from handlePermanentError with nil pool")
		}
		if err := w.handleArchived(t.Context(), job, "stale"); err == nil {
			t.Fatal("expected error from handleArchived with nil pool")
		}
		if err := w.handleDeadLetter(t.Context(), job, "exhausted"); err == nil {
			t.Fatal("expected error from handleDeadLetter with nil pool")
		}
		if err := w.executeReceiptPolling(t.Context(), job); err == nil {
			t.Fatal("expected error from executeReceiptPolling with empty TicketIDs and nil pool")
		}
	})

	t.Run("Run exits promptly on context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		done := make(chan struct{})
		go func() {
			w.Run(ctx)
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(1 * time.Second):
			t.Fatal("Worker.Run did not exit on cancelled context")
		}
	})
}
