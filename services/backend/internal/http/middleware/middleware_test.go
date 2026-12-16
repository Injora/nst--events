package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nst-sdc/nst--events/services/backend/internal/http/problem"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
)

func TestRequestIDMiddleware(t *testing.T) {
	t.Parallel()
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(GetRequestID(r.Context())))
	}))

	// Generates UUID when missing
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/test", nil)
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get(RequestIDHeader); got == "" || got != rec.Body.String() {
		t.Fatalf("expected generated request ID in header and context, got header=%q body=%q", got, rec.Body.String())
	}

	// Preserves valid incoming ID
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/test", nil)
	req2.Header.Set(RequestIDHeader, "req-12345")
	h.ServeHTTP(rec2, req2)
	if rec2.Header().Get(RequestIDHeader) != "req-12345" {
		t.Fatalf("expected preserved req-12345, got %q", rec2.Header().Get(RequestIDHeader))
	}

	// Rejects oversized (>100 char) incoming ID
	rec3 := httptest.NewRecorder()
	req3 := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/test", nil)
	oversized := strings.Repeat("a", 101)
	req3.Header.Set(RequestIDHeader, oversized)
	h.ServeHTTP(rec3, req3)
	if rec3.Header().Get(RequestIDHeader) == oversized {
		t.Fatalf("expected oversized request ID to be replaced")
	}
}

func TestRecoverMiddleware(t *testing.T) {
	t.Parallel()
	var logBuf bytes.Buffer
	logger := observability.NewLogger(&logBuf, slog.LevelError)
	h := Recover(logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("sensitive-db-dsn-should-not-leak")
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/boom", nil)
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "sensitive-db-dsn-should-not-leak") {
		t.Fatalf("panic detail leaked in response body: %s", rec.Body.String())
	}
	var pd problem.Details
	if err := json.Unmarshal(rec.Body.Bytes(), &pd); err != nil {
		t.Fatalf("expected valid RFC 7807 JSON: %v", err)
	}
	if pd.Code != "INTERNAL_ERROR" || pd.Status != 500 {
		t.Fatalf("unexpected problem details: %+v", pd)
	}
}

func TestSecurityHeadersAndCORS(t *testing.T) {
	t.Parallel()
	h := SecurityHeaders(CORS([]string{"https://events.nstsdc.org"})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	// Allowed origin preflight
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodOptions, "/v1/events", nil)
	req.Header.Set("Origin", "https://events.nstsdc.org")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 preflight, got %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://events.nstsdc.org" {
		t.Fatalf("expected CORS origin header, got %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected nosniff header")
	}

	// Disallowed origin
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/events", nil)
	req2.Header.Set("Origin", "https://evil.example.com")
	h.ServeHTTP(rec2, req2)
	if rec2.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("disallowed origin received ACAO header")
	}
}

func TestAppVersionMiddleware(t *testing.T) {
	t.Parallel()
	h := AppVersion("1.2.0", []string{"https://events.nstsdc.org"})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	cases := []struct {
		name     string
		path     string
		headers  map[string]string
		wantCode int
	}{
		{"missing version rejected", "/v1/events", nil, http.StatusUpgradeRequired},
		{"old version rejected", "/v1/events", map[string]string{"X-App-Version": "1.1.9"}, http.StatusUpgradeRequired},
		{"supported version allowed", "/v1/events", map[string]string{"X-App-Version": "1.2.0"}, http.StatusOK},
		{"web client allowed", "/v1/events", map[string]string{"X-Client-Platform": "web"}, http.StatusOK},
		{"health excluded", "/health", nil, http.StatusOK},
		{"sse excluded", "/v1/notifications/live", nil, http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, tc.path, nil)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			h.ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Fatalf("want %d, got %d (%s)", tc.wantCode, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestRouteLimits(t *testing.T) {
	t.Parallel()
	h := RouteLimits(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))

	// Default >100KiB rejected
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/events", bytes.NewReader(make([]byte, 120*1024)))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 for >100KiB on default route, got %d", rec.Code)
	}

	// /v1/admin/policies allows 200KiB
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/admin/policies", bytes.NewReader(make([]byte, 200*1024)))
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 for 200KiB on /v1/admin/policies, got %d", rec2.Code)
	}

	// /v1/admin/students/import allows 1MiB
	rec3 := httptest.NewRecorder()
	req3 := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/admin/students/import", bytes.NewReader(make([]byte, 1024*1024)))
	h.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK {
		t.Fatalf("expected 200 for 1MiB on /v1/admin/students/import, got %d", rec3.Code)
	}
}

func TestRequestLoggerAndMetrics(t *testing.T) {
	t.Parallel()
	var logBuf bytes.Buffer
	logger := observability.NewLogger(&logBuf, slog.LevelInfo)
	metrics := observability.NewMetrics()
	h := RequestID(RequestLoggerAndMetrics(logger, metrics)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})))

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/unknown/path", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	if !strings.Contains(logBuf.String(), `"route":"unmatched"`) {
		t.Fatalf("expected unmatched route in log: %s", logBuf.String())
	}
}
