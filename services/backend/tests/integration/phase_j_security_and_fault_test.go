//go:build integration

package integration

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"

	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/attendance"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/sse"
	"github.com/nst-sdc/nst--events/services/backend/internal/realtime"
	"github.com/nst-sdc/nst--events/services/backend/internal/worker/expo"
)

func TestPhaseJ_RateLimitXFFSpoofingAndReplicaMath(t *testing.T) {
	// 1. Untrusted direct peer must never be able to spoof X-Forwarded-For.
	untrustedReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/events", nil)
	untrustedReq.RemoteAddr = "203.0.113.50:4321"
	untrustedReq.Header.Set("X-Forwarded-For", "10.0.0.1, 198.51.100.1")
	if got := middleware.ClientIP(untrustedReq); got != "203.0.113.50" {
		t.Fatalf("expected untrusted peer IP 203.0.113.50, got %q", got)
	}

	// 2. Trusted K3s/Cloudflare proxy peels trusted hops right-to-left and stops at first untrusted hop.
	proxiedReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/events", nil)
	proxiedReq.RemoteAddr = "10.42.0.15:8443"
	proxiedReq.Header.Set("X-Forwarded-For", "192.0.2.9, 198.51.100.99, 10.42.0.2")
	if got := middleware.ClientIP(proxiedReq); got != "198.51.100.99" {
		t.Fatalf("expected rightmost untrusted client IP 198.51.100.99, got %q", got)
	}

	// 3. NoopRateLimiter must be detected so production startup refuses it.
	if !middleware.IsNoopRateLimiter(middleware.NoopRateLimiter{}) {
		t.Fatal("expected IsNoopRateLimiter to detect NoopRateLimiter")
	}
	if !middleware.IsNoopRateLimiter(nil) {
		t.Fatal("expected IsNoopRateLimiter to detect nil")
	}

	// 4. DEC-05 6-replica per-pod quota division.
	cache := middleware.NewRateLimitSettingsCache(nil, middleware.RateLimitDefaults{
		Replicas: 6,
		UserMax:  120,
	}, nil)
	q := cache.ResolveQuota(middleware.BucketUser, "user-1", "198.51.100.99")
	if q.Max != 20 {
		t.Fatalf("expected per-replica quota 20 (120/6), got %d", q.Max)
	}
}

func TestPhaseJ_JWTAndTOTPAndSSETicketSecurityNegatives(t *testing.T) {
	jwtSvc, err := auth.NewJWTService("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	otherJWTSvc, err := auth.NewJWTService("fedcba9876543210fedcba9876543210")
	if err != nil {
		t.Fatalf("NewJWTService(other): %v", err)
	}

	// alg=none unsigned JWT must be rejected.
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"11111111-1111-4111-8111-111111111111","secVer":1,"exp":4102444800}`))
	if _, vErr := jwtSvc.Verify(header + "." + payload + "."); vErr == nil {
		t.Fatal("expected alg=none JWT to be rejected")
	}

	// Token signed with a different secret must be rejected.
	uid := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	wrongSigTok, err := otherJWTSvc.Sign(uid, 1)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if _, vErr := jwtSvc.Verify(wrongSigTok); vErr == nil {
		t.Fatal("expected wrong-secret JWT to be rejected")
	}

	// TOTP DEC-04: future epoch and epoch - 2 must be rejected; only [current, current-1] accepted.
	sid := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	secret := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	now := time.Unix(1700000010, 0).UTC()
	futurePayload, _ := attendance.GenerateQRPayload(sid, secret, now.Add(30*time.Second), 30)
	if attendance.VerifyQRPayload(sid, futurePayload, secret, now, 30) {
		t.Fatal("expected future-epoch QR payload to be rejected")
	}
	stalePayload, _ := attendance.GenerateQRPayload(sid, secret, now.Add(-60*time.Second), 30)
	if attendance.VerifyQRPayload(sid, stalePayload, secret, now, 30) {
		t.Fatal("expected epoch-2 QR payload to be rejected")
	}
	validPrev, _ := attendance.GenerateQRPayload(sid, secret, now.Add(-30*time.Second), 30)
	if !attendance.VerifyQRPayload(sid, validPrev, secret, now, 30) {
		t.Fatal("expected epoch-1 QR payload to be accepted")
	}

	// SSE ticket tampering & scope binding.
	signer := sse.NewTicketSigner("0123456789abcdef0123456789abcdef")
	ticket, err := signer.Mint(uid, 1, realtime.StreamTypeNotificationsLive, nil)
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}
	claims, err := signer.Verify(ticket)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if claims.Stream != realtime.StreamTypeNotificationsLive || claims.EventID != "" {
		t.Fatalf("unexpected ticket claims: %+v", claims)
	}
	if _, err := signer.Verify(ticket + "tampered"); err == nil {
		t.Fatal("expected tampered SSE ticket to be rejected")
	}
}

func TestPhaseJ_DBPoolTimeoutAndPgBouncerConcurrency(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Fatal("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cfg := database.DefaultConfig(dbURL, dbURL)
	cfg.QueryExecMode = pgx.QueryExecModeExec
	pool, err := database.NewAppPool(ctx, cfg)
	if err != nil {
		t.Fatalf("NewAppPool: %v", err)
	}
	defer pool.Close()

	// 1. Fault injection: tight 1ns deadline must fail cleanly without poisoning pool.
	shortCtx, shortCancel := context.WithTimeout(ctx, 1*time.Nanosecond)
	defer shortCancel()
	time.Sleep(2 * time.Millisecond)
	if pingErr := database.WithUserContext(shortCtx, pool, uuid.New(), func(q *sqlc.Queries) error {
		_, err := q.ListAcademicBatchesByAdmissionYear(shortCtx, 2025)
		return err
	}); pingErr == nil {
		t.Fatal("expected deadline error on expired context")
	}

	// 2. Concurrent PgBouncer transaction-pooled RLS queries after timeout fault.
	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(12)
	for i := range 24 {
		uid := uuid.NewSHA1(uuid.NameSpaceOID, []byte{byte(i)})
		g.Go(func() error {
			return database.WithUserContext(gCtx, pool, uid, func(q *sqlc.Queries) error {
				_, err := q.ListAcademicBatchesByAdmissionYear(gCtx, 2025)
				return err
			})
		})
	}
	if err := g.Wait(); err != nil {
		t.Fatalf("concurrent PgBouncer WithUserContext queries failed: %v", err)
	}
}

func TestPhaseJ_ExpoClientTransientAndAuthFaultInjection(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("Authorization") {
		case "Bearer valid-503":
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"errors":[{"code":"SERVICE_UNAVAILABLE"}]}`))
		case "Bearer bad-token":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"errors":[{"code":"UNAUTHORIZED"}]}`))
		default:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"status": "ok", "id": "ticket-1"}},
			})
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	msgs := []expo.PushMessage{{To: "ExponentPushToken[test]", Title: "Hi", Body: "Test"}}

	c503 := expo.NewClient(srv.URL, "valid-503", 2*time.Second, 100)
	_, err := c503.SendChunk(ctx, msgs)
	var tErr *expo.TransientError
	if !errors.As(err, &tErr) || tErr.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected TransientError(503), got %v", err)
	}

	c401 := expo.NewClient(srv.URL, "bad-token", 2*time.Second, 100)
	_, err = c401.SendChunk(ctx, msgs)
	if !errors.Is(err, expo.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestPhaseJ_SSESlowClientBoundedEviction(t *testing.T) {
	hub := realtime.NewHub(nil, 2, 10, nil)
	ctx := context.Background()
	ch := "event_phasej_test_live"

	slow, err := hub.Subscribe(ctx, ch)
	if err != nil {
		t.Fatalf("Subscribe slow: %v", err)
	}
	fast, err := hub.Subscribe(ctx, ch)
	if err != nil {
		t.Fatalf("Subscribe fast: %v", err)
	}
	defer hub.Unsubscribe(slow)
	defer hub.Unsubscribe(fast)

	for i := range 5 {
		hub.Publish(ch, realtime.Event{ID: string(rune('a' + i)), RawJSON: []byte(`{"ok":true}`)})
		select {
		case <-fast.Events():
		case <-time.After(time.Second):
			t.Fatalf("fast subscriber timed out on event %d", i)
		}
	}

	select {
	case <-slow.Done():
		if !slow.WasEvicted() {
			t.Fatal("expected slow subscriber to report WasEvicted() == true")
		}
	case <-time.After(time.Second):
		t.Fatal("expected slow subscriber to be evicted on bounded buffer overflow")
	}
	hub.Shutdown()
}
