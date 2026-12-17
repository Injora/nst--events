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
