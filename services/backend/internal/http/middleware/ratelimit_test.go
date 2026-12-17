package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
)

type stubSettingsRepo struct {
	mu        sync.Mutex
	settings  []RateLimitSettingRow
	overrides []RateLimitOverrideRow
	err       error
}

func (s *stubSettingsRepo) LoadSettings(context.Context) ([]RateLimitSettingRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return nil, s.err
	}
	out := make([]RateLimitSettingRow, len(s.settings))
	copy(out, s.settings)
	return out, nil
}

func (s *stubSettingsRepo) LoadActiveOverrides(context.Context) ([]RateLimitOverrideRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return nil, s.err
	}
	out := make([]RateLimitOverrideRow, len(s.overrides))
	copy(out, s.overrides)
	return out, nil
}

func TestClientIPTrustedProxyStripping(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		remoteAddr string
		xff        string
		want       string
	}{
		{
			name:       "untrusted direct peer ignores spoofed X-Forwarded-For",
			remoteAddr: "203.0.113.50:44321",
			xff:        "198.51.100.99, 10.0.0.1",
			want:       "203.0.113.50",
		},
		{
			name:       "trusted proxy strips internal hops right-to-left",
			remoteAddr: "10.42.0.15:39120",
			xff:        "198.51.100.10, 172.16.1.5, 10.42.0.1",
			want:       "198.51.100.10",
		},
		{
			name:       "spoofed leftmost XFF ignored behind trusted proxy",
			remoteAddr: "10.42.0.15:39120",
			xff:        "1.2.3.4, 203.0.113.77, 192.168.1.10",
			want:       "203.0.113.77",
		},
		{
			name:       "ipv4-mapped ipv6 remote addr unwrapped",
			remoteAddr: "[::ffff:127.0.0.1]:8080",
			xff:        "198.51.100.25",
			want:       "198.51.100.25",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/events", nil)
			req.RemoteAddr = tc.remoteAddr
			if tc.xff != "" {
				req.Header.Set("X-Forwarded-For", tc.xff)
			}
			if got := ClientIP(req); got != tc.want {
				t.Fatalf("want %q, got %q", tc.want, got)
			}
		})
	}
}

func TestRateLimitPerReplicaMathAndFixedWindowReset(t *testing.T) {
	t.Parallel()
	now := time.Unix(1700000000, 0)
	cache := NewRateLimitSettingsCache(nil, RateLimitDefaults{
		Replicas:  6,
		UnauthMax: 13, // ceil(13/6) = 3 per replica
	}, observability.NewLogger(io.Discard, slog.LevelError))
	cache.nowFn = func() time.Time { return now }

	metrics := observability.NewMetrics()
	rl := NewMemoryRateLimiter("production", 15*time.Minute, cache, metrics, nil)
	rl.nowFn = func() time.Time { return now }

	h := RequestID(rl.Middleware("general")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	for i := range 3 {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/events", nil)
		req.RemoteAddr = "198.51.100.10:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("hit %d expected 200, got %d", i+1, rec.Code)
		}
		if rec.Header().Get("RateLimit-Limit") != "3" {
			t.Fatalf("expected RateLimit-Limit=3, got %q", rec.Header().Get("RateLimit-Limit"))
		}
		if rec.Header().Get("X-RateLimit-Limit") != "" {
			t.Fatalf("legacy X-RateLimit-* headers must not be emitted")
		}
	}

	// 4th hit triggers 429 RFC 7807 + Retry-After
	req4 := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/events", nil)
	req4.RemoteAddr = "198.51.100.10:1234"
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on 4th hit, got %d", rec4.Code)
	}
	if rec4.Header().Get("Retry-After") != "900" {
		t.Fatalf("expected Retry-After=900, got %q", rec4.Header().Get("Retry-After"))
	}
	var body map[string]any
	if err := json.Unmarshal(rec4.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid 429 JSON: %v", err)
	}
	if body["type"] != "https://api.nstsdc.org/errors/too-many-requests" || body["status"] != float64(429) {
		t.Fatalf("unexpected 429 RFC 7807 body: %+v", body)
	}

	// Advance past fixed window -> resets cleanly
	now = now.Add(15*time.Minute + time.Second)
	req5 := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/events", nil)
	req5.RemoteAddr = "198.51.100.10:1234"
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)
	if rec5.Code != http.StatusOK {
		t.Fatalf("expected 200 after window reset, got %d", rec5.Code)
	}
}

func TestAuthOAuthSkipSuccessfulRequestsAndAuthTokenSHA256(t *testing.T) {
	t.Parallel()
	cache := NewRateLimitSettingsCache(nil, RateLimitDefaults{
		Replicas:         6,
		AuthOAuthFailed:  12, // 2 per replica
		AuthTokenMax:     6,  // 1 per replica
		AuthIPCeilingMax: 60, // 10 per replica
	}, observability.NewLogger(io.Discard, slog.LevelError))

	rl := NewMemoryRateLimiter("production", 15*time.Minute, cache, observability.NewMetrics(), nil)

	// 1. OAuth route: 302 success must NOT consume quota; 401 failures DO consume quota
	oauthHandler := rl.Middleware("auth")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("fail") == "1" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusFound)
	}))

	for range 5 {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/google", nil)
		req.RemoteAddr = "198.51.100.40:1000"
		rec := httptest.NewRecorder()
		oauthHandler.ServeHTTP(rec, req)
		if rec.Code != http.StatusFound {
			t.Fatalf("successful OAuth redirect should never be throttled, got %d", rec.Code)
		}
	}

	for i := range 2 {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/google?fail=1", nil)
		req.RemoteAddr = "198.51.100.40:1000"
		rec := httptest.NewRecorder()
		oauthHandler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("failure %d expected 401, got %d", i+1, rec.Code)
		}
	}
	reqBlocked := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/google?fail=1", nil)
	reqBlocked.RemoteAddr = "198.51.100.40:1000"
	recBlocked := httptest.NewRecorder()
	oauthHandler.ServeHTTP(recBlocked, reqBlocked)
	if recBlocked.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on 3rd failed OAuth attempt, got %d", recBlocked.Code)
	}

	// 2. Refresh token: SHA-256 keyed per token; raw token must not appear in internal key
	if got := hashTokenSHA256("raw-secret-refresh-token"); strings.Contains(got, "raw-secret-refresh-token") || len(got) != 64 {
		t.Fatalf("expected 64-hex SHA-256 digest, got %q", got)
	}
	refreshHandler := rl.Middleware("auth")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	reqTok1 := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/auth/refresh", nil)
	reqTok1.RemoteAddr = "198.51.100.55:1000"
	reqTok1.AddCookie(&http.Cookie{Name: "refreshToken", Value: "secret-tok-1"})
	recTok1 := httptest.NewRecorder()
	refreshHandler.ServeHTTP(recTok1, reqTok1)
	if recTok1.Code != http.StatusOK {
		t.Fatalf("expected 200 on first token hit, got %d", recTok1.Code)
	}
	reqTok2 := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/auth/refresh", nil)
	reqTok2.RemoteAddr = "198.51.100.55:1000"
	reqTok2.AddCookie(&http.Cookie{Name: "refreshToken", Value: "secret-tok-1"})
	recTok2 := httptest.NewRecorder()
	refreshHandler.ServeHTTP(recTok2, reqTok2)
	if recTok2.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on second hit for same refresh token, got %d", recTok2.Code)
	}
}

func TestOverridePrecedenceExpiryWithoutNotifyAndOutageRetention(t *testing.T) {
	t.Parallel()
	now := time.Unix(1700000000, 0)
	customMax := 18 // ceil(18/6) = 3
	repo := &stubSettingsRepo{
		settings: []RateLimitSettingRow{
			{Bucket: "user", MaxTotal: 600, Enabled: true},
		},
		overrides: []RateLimitOverrideRow{
			{SubjectType: "user", Subject: "u-1", Mode: "custom_max", CustomMax: &customMax, ExpiresAt: now.Add(30 * time.Second), Reason: "burst"},
			{SubjectType: "ip", Subject: "198.51.100.9", Mode: "block", ExpiresAt: now.Add(30 * time.Second), Reason: "abuse"},
		},
	}

	cache := NewRateLimitSettingsCache(repo, RateLimitDefaults{Replicas: 6, UserMax: 2000}, nil)
	cache.nowFn = func() time.Time { return now }
	if err := cache.Reload(context.Background()); err != nil {
		t.Fatalf("reload failed: %v", err)
	}

	// User override takes precedence over IP block
	q := cache.ResolveQuota(BucketUser, "u-1", "198.51.100.9")
	if q.Mode != QuotaCustomMax || q.Max != 3 {
		t.Fatalf("expected user custom_max=3, got %+v", q)
	}

	// Database outage retains last-known-good values
	repo.mu.Lock()
	repo.err = errors.New("connection refused")
	repo.mu.Unlock()
	if err := cache.Reload(context.Background()); err == nil {
		t.Fatalf("expected reload error on DB outage")
	}
	if qAfter := cache.ResolveQuota(BucketUser, "u-1", "198.51.100.9"); qAfter.Max != 3 {
		t.Fatalf("expected last-known-good max=3 during DB outage, got %+v", qAfter)
	}

	// Expired override stops applying immediately without a NOTIFY
	now = now.Add(31 * time.Second)
	qExpired := cache.ResolveQuota(BucketUser, "u-1", "198.51.100.9")
	if qExpired.Mode != QuotaNormal || qExpired.Max != 100 {
		t.Fatalf("expected fallback to DB user setting (600/6=100) after override expiry, got %+v", qExpired)
	}
}

func TestConcurrentRateLimitAndPodRestartCounterReset(t *testing.T) {
	t.Parallel()
	cache := NewRateLimitSettingsCache(nil, RateLimitDefaults{
		Replicas:  6,
		UnauthMax: 60, // 10 per replica
	}, nil)

	// Pod 1
	rl := NewMemoryRateLimiter("production", 15*time.Minute, cache, nil, nil)
	h := rl.Middleware("general")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	var okCount atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/events", nil)
			req.RemoteAddr = "198.51.100.77:9000"
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code == http.StatusOK {
				okCount.Add(1)
			}
		}()
	}
	wg.Wait()
	if okCount.Load() != 10 {
		t.Fatalf("expected exactly 10 allowed out of 20 concurrent hits, got %d", okCount.Load())
	}

	// Simulated pod restart (fresh MemoryRateLimiter instance) resets in-memory counters
	rlRestarted := NewMemoryRateLimiter("production", 15*time.Minute, cache, nil, nil)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/events", nil)
	req.RemoteAddr = "198.51.100.77:9000"
	rec := httptest.NewRecorder()
	rlRestarted.Middleware("general")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 after pod restart counter reset, got %d", rec.Code)
	}
}

func BenchmarkMemoryRateLimiterConsume(b *testing.B) {
	cache := NewRateLimitSettingsCache(nil, RateLimitDefaults{Replicas: 6, UserMax: 1000000}, nil)
	rl := NewMemoryRateLimiter("production", 15*time.Minute, cache, nil, nil)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _, _ = rl.consume("user:bench-user-id", 1000000)
		}
	})
}
