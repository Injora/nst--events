package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCanonicalRateLimitIPIPv6PrefixAndIPv4Mapped(t *testing.T) {
	t.Parallel()

	// Rotating host bits inside the same IPv6 /64 must map to the exact same key.
	k1 := CanonicalRateLimitIP("2001:db8:1:2::1")
	k2 := CanonicalRateLimitIP("2001:db8:1:2:abcd:ef01:2345:6789")
	if k1 != "2001:db8:1:2::/64" || k1 != k2 {
		t.Fatalf("expected identical /64 prefix, got %q and %q", k1, k2)
	}

	// Different /64s must map to distinct keys.
	k3 := CanonicalRateLimitIP("2001:db8:1:3::1")
	if k3 == k1 {
		t.Fatalf("expected distinct /64 prefix, got %q", k3)
	}

	// IPv4-mapped IPv6 must unwrap to exact IPv4.
	if got := CanonicalRateLimitIP("::ffff:192.0.2.55"); got != "192.0.2.55" {
		t.Fatalf("expected 192.0.2.55, got %q", got)
	}

	// Invalid IPs must collapse to "invalid" to prevent cardinality attacks.
	if got := CanonicalRateLimitIP("not-an-ip"); got != "invalid" {
		t.Fatalf("expected invalid, got %q", got)
	}
}

func TestMemoryRateLimiterIPv6RotationAndBoundedMemory(t *testing.T) {
	t.Parallel()

	cache := NewRateLimitSettingsCache(nil, RateLimitDefaults{
		Replicas:  1,
		UserMax:   100,
		UnauthMax: 2,
	}, nil)
	rl := NewMemoryRateLimiter("production", time.Minute, cache, nil, nil)
	rl.SetMaxEntriesPerShard(4)

	handler := rl.Middleware("general")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Rotate 5 different IPv6 addresses in the same /64 -> quota of 2 must block 3rd request.
	for i := 1; i <= 3; i++ {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/events", nil)
		req.RemoteAddr = "[2001:db8:aaaa:bbbb::" + string(rune('0'+i)) + "]:12345"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if i <= 2 && rec.Code != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i, rec.Code)
		}
		if i == 3 && rec.Code != http.StatusTooManyRequests {
			t.Fatalf("request %d: expected 429 on /64 rotation, got %d", i, rec.Code)
		}
	}

	// Verify SSE endpoints are NOT exempt from rate limiting (M3/M8).
	for i := 1; i <= 3; i++ {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/notifications/live", nil)
		req.RemoteAddr = "198.51.100.10:4444"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if i == 3 && rec.Code != http.StatusTooManyRequests {
			t.Fatalf("SSE request %d: expected 429, got %d", i, rec.Code)
		}
	}

	// Verify hard per-shard entry cap under high-cardinality IPv6 /64 prefixes.
	for i := 0; i < 500; i++ {
		key := "ip:" + CanonicalRateLimitIP("2001:db8:"+strings.Repeat("1", 0)+string(rune('a'+i%26))+":"+string(rune('a'+(i/26)%26))+"::1")
		_, _, _ = rl.consume(key, 10)
	}
	for i := range rl.shards {
		rl.shards[i].mu.Lock()
		n := len(rl.shards[i].entries)
		rl.shards[i].mu.Unlock()
		if n > 4 {
			t.Fatalf("shard %d exceeded maxEntriesPerShard=4: got %d", i, n)
		}
	}
}

func TestSecurityHeadersHSTSAndCSPAndRecoverRedaction(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	h := Recover(logger)(SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/panic" {
			panic("boom bearer secret_jwt_token_here ticket=sse_v1.abc.def")
		}
		w.WriteHeader(http.StatusOK)
	})))

	// HTTP request: CSP set, no HSTS.
	recHTTP := httptest.NewRecorder()
	h.ServeHTTP(recHTTP, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/ok", nil))
	if recHTTP.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("expected Content-Security-Policy header")
	}
	if recHTTP.Header().Get("Strict-Transport-Security") != "" {
		t.Fatal("did not expect HSTS on plain HTTP request")
	}

	// HTTPS (X-Forwarded-Proto: https): HSTS set.
	reqHTTPS := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/ok", nil)
	reqHTTPS.Header.Set("X-Forwarded-Proto", "https")
	recHTTPS := httptest.NewRecorder()
	h.ServeHTTP(recHTTPS, reqHTTPS)
	if recHTTPS.Header().Get("Strict-Transport-Security") == "" {
		t.Fatal("expected Strict-Transport-Security header on HTTPS request")
	}

	// Panic: client gets generic 500, server log has stack & redacted secret.
	recPanic := httptest.NewRecorder()
	h.ServeHTTP(recPanic, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/panic", nil))
	if recPanic.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on panic, got %d", recPanic.Code)
	}
	if strings.Contains(recPanic.Body.String(), "secret_jwt_token_here") || strings.Contains(recPanic.Body.String(), "boom") {
		t.Fatalf("panic details leaked to client: %s", recPanic.Body.String())
	}
	logOut := logBuf.String()
	if strings.Contains(logOut, "secret_jwt_token_here") || strings.Contains(logOut, "sse_v1.abc.def") {
		t.Fatalf("sensitive token leaked in panic log: %s", logOut)
	}
	if !strings.Contains(logOut, "http handler panic recovered") || !strings.Contains(logOut, `"stack"`) {
		t.Fatalf("expected structured panic & stack log, got: %s", logOut)
	}
}

func TestRequestLoggerRedactsSSETicketQueryParam(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	mw := RequestLoggerAndMetrics(logger, nil)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/notifications/live?ticket=sse_v1.supersecret.ticketvalue&token=jwt_abc", nil)
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	logOut := logBuf.String()
	if strings.Contains(logOut, "supersecret") || strings.Contains(logOut, "sse_v1.") || strings.Contains(logOut, "jwt_abc") || strings.Contains(logOut, "ticket=") {
		t.Fatalf("sensitive query parameter leaked into HTTP request log: %s", logOut)
	}
	if !strings.Contains(logOut, "http request completed") {
		t.Fatalf("expected request completion log, got: %s", logOut)
	}
}
