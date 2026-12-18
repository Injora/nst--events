package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
)

type stubHealth struct {
	readyErr error
}

func (s stubHealth) Liveness() error { return nil }
func (s stubHealth) ReadinessAppPool(context.Context) error {
	return s.readyErr
}

func testConfig(nodeEnv, metricsToken string) config.Config {
	return config.Config{
		NodeEnv:        nodeEnv,
		Port:           3001,
		AllowedOrigins: []string{"https://events.nstsdc.org"},
		MinAppVersion:  "1.0.0",
		MetricsToken:   metricsToken,
	}
}

func TestHealthAndReadyEndpoints(t *testing.T) {
	t.Parallel()
	logger := observability.NewLogger(io.Discard, slog.LevelError)
	metrics := observability.NewMetrics()

	// Healthy
	r := NewRouter(RouterDeps{
		Config:  testConfig("test", "metrics-secret-token"),
		Logger:  logger,
		Metrics: metrics,
		Health:  stubHealth{},
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected /health response: %d %s", rec.Code, rec.Body.String())
	}

	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/ready", nil))
	if rec2.Code != http.StatusOK || !strings.Contains(rec2.Body.String(), `"status":"ready"`) {
		t.Fatalf("unexpected /ready response: %d %s", rec2.Code, rec2.Body.String())
	}

	// Unhealthy DB
	rFail := NewRouter(RouterDeps{
		Config:  testConfig("test", "metrics-secret-token"),
		Logger:  logger,
		Metrics: metrics,
		Health:  stubHealth{readyErr: errors.New("connection refused")},
	})
	rec3 := httptest.NewRecorder()
	rFail.ServeHTTP(rec3, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/ready", nil))
	if rec3.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when DB is down, got %d", rec3.Code)
	}
}

func TestMetricsAuthEnforcement(t *testing.T) {
	t.Parallel()
	logger := observability.NewLogger(io.Discard, slog.LevelError)
	metrics := observability.NewMetrics()

	cache := middleware.NewRateLimitSettingsCache(nil, middleware.RateLimitDefaults{Replicas: 6}, logger)
	rl := middleware.NewMemoryRateLimiter("production", 15*time.Minute, cache, metrics, nil)

	r := NewRouter(RouterDeps{
		Config:      testConfig("production", "super-secret-metrics-token"),
		Logger:      logger,
		Metrics:     metrics,
		Health:      stubHealth{},
		RateLimiter: rl,
	})

	// Spoofed X-Forwarded-For without token must be rejected in production
	reqNoTok := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/metrics", nil)
	reqNoTok.RemoteAddr = "127.0.0.1:12345"
	reqNoTok.Header.Set("X-Forwarded-For", "127.0.0.1")
	recNoTok := httptest.NewRecorder()
	r.ServeHTTP(recNoTok, reqNoTok)
	if recNoTok.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token in production, got %d", recNoTok.Code)
	}

	// Valid Bearer token succeeds
	reqValid := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/metrics", nil)
	reqValid.Header.Set("Authorization", "Bearer super-secret-metrics-token")
	recValid := httptest.NewRecorder()
	r.ServeHTTP(recValid, reqValid)
	if recValid.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid Bearer token, got %d", recValid.Code)
	}
}

func TestNotFoundReturnsRFC7807(t *testing.T) {
	t.Parallel()
	r := NewRouter(RouterDeps{
		Config:  testConfig("test", "tok"),
		Logger:  observability.NewLogger(io.Discard, slog.LevelError),
		Metrics: observability.NewMetrics(),
		Health:  stubHealth{},
	})
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/missing", nil)
	req.Header.Set("X-App-Version", "1.0.0")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("expected JSON 404: %v", err)
	}
	if body["code"] != "NOT_FOUND" {
		t.Fatalf("expected code NOT_FOUND, got %v", body["code"])
	}
}

func TestConcurrentRequestsAndGracefulShutdown(t *testing.T) {
	t.Parallel()
	r := NewRouter(RouterDeps{
		Config:  testConfig("test", "tok"),
		Logger:  observability.NewLogger(io.Discard, slog.LevelError),
		Metrics: observability.NewMetrics(),
		Health:  stubHealth{},
	})

	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := NewHTTPServer(ln.Addr().String(), r)
	if srv.ReadTimeout != 0 || srv.WriteTimeout != 0 || srv.ReadHeaderTimeout != DefaultReadHeaderTimeout {
		t.Fatalf("unexpected server timeout configuration: %+v", srv)
	}

	ctx, cancel := context.WithCancel(context.Background())
	var cleaned atomic.Bool
	done := make(chan error, 1)
	go func() {
		done <- ServeWithGracefulShutdown(ctx, srv, ln, nil, func(context.Context) {
			cleaned.Store(true)
		})
	}()

	client := &http.Client{Timeout: 2 * time.Second}
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req, reqErr := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://"+ln.Addr().String()+"/health", nil)
			if reqErr != nil {
				t.Errorf("build health request failed: %v", reqErr)
				return
			}
			resp, err := client.Do(req)
			if err != nil {
				t.Errorf("health request failed: %v", err)
				return
			}
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Errorf("expected 200, got %d", resp.StatusCode)
			}
		}()
	}
	wg.Wait()

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("graceful shutdown failed: %v", err)
	}
	if !cleaned.Load() {
		t.Fatalf("expected cleanup callback to execute on shutdown")
	}
}

func TestProductionRejectsNoopRateLimiter(t *testing.T) {
	t.Parallel()
	deps := RouterDeps{
		Config:      testConfig("production", "tok"),
		RateLimiter: middleware.NoopRateLimiter{},
	}
	if err := ValidateRouterDeps(deps); err == nil {
		t.Fatalf("expected ValidateRouterDeps to reject NoopRateLimiter in production")
	}
	if err := ValidateRouterDeps(RouterDeps{Config: testConfig("production", "tok"), RateLimiter: nil}); err == nil {
		t.Fatalf("expected ValidateRouterDeps to reject nil RateLimiter in production")
	}
}

func TestRateLimiterExecutesOncePerRequest(t *testing.T) {
	t.Parallel()
	cfg := testConfig("production", "tok")
	cfg.JWTSecret = "test-jwt-secret-at-least-32-chars!!"
	cfg.GoogleClientID = "test-client-id"
	cfg.GoogleClientSecret = "test-client-secret"
	cfg.GoogleCallbackURL = "http://localhost:3001/auth/google/callback"
	cfg.RateLimitReplicas = 1

	metrics := observability.NewMetrics()
	logger := observability.NewLogger(io.Discard, slog.LevelError)
	cache := middleware.NewRateLimitSettingsCache(nil, middleware.RateLimitDefaults{
		Replicas:         1,
		UserMax:          3,
		UnauthMax:        3,
		AttendanceMax:    3,
		AuthIPCeilingMax: 3,
		AuthTokenMax:     3,
		AuthOAuthFailed:  3,
	}, logger)
	rl := middleware.NewMemoryRateLimiter("production", 15*time.Minute, cache, metrics, nil)

	jwtSvc, err := auth.NewJWTService(cfg.JWTSecret)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	authSvc := auth.NewService(cfg, nil, jwtSvc, nil, nil, nil)
	r := NewRouter(RouterDeps{
		Config:      cfg,
		Logger:      observability.NewLogger(io.Discard, slog.LevelError),
		Metrics:     metrics,
		Health:      stubHealth{},
		RateLimiter: rl,
		AuthService: authSvc,
	})

	doReq := func(method, path, ip string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(context.Background(), method, path, nil)
		req.RemoteAddr = ip + ":12345"
		req.Header.Set("X-Client-Platform", "web")
		req.Header.Set("X-App-Version", "1.0.0")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	// 1. POST /auth/refresh consumes exactly 1 slot per request (hits 429 on 4th request, not 2nd/3rd).
	for i := range 3 {
		rec := doReq(http.MethodPost, "/auth/refresh", "198.51.100.10")
		if rec.Code == http.StatusTooManyRequests {
			t.Fatalf("POST /auth/refresh attempt %d unexpectedly rate-limited (double execution?)", i+1)
		}
		wantRem := strconv.Itoa(2 - i)
		if got := rec.Header().Get("RateLimit-Remaining"); got != wantRem {
			t.Fatalf("POST /auth/refresh attempt %d RateLimit-Remaining = %q, want %q", i+1, got, wantRem)
		}
	}
	if rec := doReq(http.MethodPost, "/auth/refresh", "198.51.100.10"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("POST /auth/refresh 4th attempt: got %d want 429", rec.Code)
	}

	// 2. Failed auth requests (/auth/nonexistent returning 404 >= 400) consume exactly 1 slot per request.
	for i := range 3 {
		rec := doReq(http.MethodPost, "/auth/unknown-failed-route", "198.51.100.11")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("failed auth attempt %d: got %d want 404", i+1, rec.Code)
		}
	}
	if rec := doReq(http.MethodPost, "/auth/unknown-failed-route", "198.51.100.11"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("failed auth 4th attempt: got %d want 429", rec.Code)
	}

	// 3. Attendance endpoints consume exactly 1 slot per request across /mark, /generate-qr, /sync-offline.
	for i, path := range []string{"/v1/attendance/mark", "/v1/attendance/generate-qr", "/v1/attendance/sync-offline"} {
		rec := doReq(http.MethodPost, path, "198.51.100.12")
		if rec.Code == http.StatusTooManyRequests {
			t.Fatalf("attendance %s attempt %d unexpectedly rate-limited", path, i+1)
		}
		wantRem := strconv.Itoa(2 - i)
		if got := rec.Header().Get("RateLimit-Remaining"); got != wantRem {
			t.Fatalf("attendance %s RateLimit-Remaining = %q, want %q", path, got, wantRem)
		}
	}
	if rec := doReq(http.MethodPost, "/v1/attendance/mark", "198.51.100.12"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("attendance 4th attempt: got %d want 429", rec.Code)
	}

	// 4. General bucket consumes exactly 1 slot per request.
	for i := range 3 {
		rec := doReq(http.MethodGet, "/v1/events", "198.51.100.13")
		if rec.Code == http.StatusTooManyRequests {
			t.Fatalf("general GET /v1/events attempt %d unexpectedly rate-limited", i+1)
		}
		wantRem := strconv.Itoa(2 - i)
		if got := rec.Header().Get("RateLimit-Remaining"); got != wantRem {
			t.Fatalf("general GET /v1/events attempt %d RateLimit-Remaining = %q, want %q", i+1, got, wantRem)
		}
	}
	if rec := doReq(http.MethodGet, "/v1/events", "198.51.100.13"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("general GET /v1/events 4th attempt: got %d want 429", rec.Code)
	}
}
