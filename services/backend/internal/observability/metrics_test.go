package observability

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMetricsObserveAndScrape(t *testing.T) {
	t.Parallel()
	m := NewMetrics()
	m.ObserveRequest(http.MethodGet, "/health", http.StatusOK, 15*time.Millisecond)
	m.ObserveRequest(http.MethodGet, "unmatched", http.StatusNotFound, 2*time.Millisecond)
	m.RateLimitExceeded.WithLabelValues("user").Inc()
	m.SSEActiveConns.WithLabelValues("notifications").Set(3)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/metrics", nil)
	m.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from metrics handler, got %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`nst_api_http_requests_total{method="GET",route="/health",status_class="2xx",status_code="200"} 1`,
		`nst_api_http_requests_total{method="GET",route="unmatched",status_class="4xx",status_code="404"} 1`,
		`nst_api_http_request_duration_seconds_count{method="GET",route="/health",status_class="2xx"} 1`,
		`nst_api_rate_limit_exceeded_total{bucket="user"} 1`,
		`nst_api_sse_active_connections{stream_type="notifications"} 3`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected %q in metrics output:\n%s", want, body)
		}
	}
}

func TestNormalizeRouteCollapsesUnmatched(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/does-not-exist/12345", nil)
	if got := NormalizeRoute(req, http.StatusNotFound); got != "unmatched" {
		t.Fatalf("expected unmatched, got %q", got)
	}
}
