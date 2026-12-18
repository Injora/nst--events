//go:build integration

package integration

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
)

func TestPhaseJ_SixReplicaTopologyAndDEC05RateLimiter(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	directURL := os.Getenv("DIRECT_DATABASE_URL")
	adminURL := os.Getenv("ADMIN_DATABASE_URL")
	if dbURL == "" || directURL == "" || adminURL == "" {
		t.Skip("DATABASE_URL, DIRECT_DATABASE_URL, and ADMIN_DATABASE_URL must be set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	// 1. Build real cmd/api binary once in TempDir.
	binPath := filepath.Join(t.TempDir(), "nst-go-api")
	buildCmd := exec.CommandContext(ctx, "go", "build", "-o", binPath, "../../cmd/api")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("build cmd/api: %v\n%s", err, string(out))
	}

	jwtSecret := "phase-j-six-replica-jwt-secret-32chars!!"
	metricsToken := "phase-j-six-replica-metrics-token"
	adminConn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("admin pgx.Connect: %v", err)
	}
	defer func() { _ = adminConn.Close(context.Background()) }()

	// Clean up rate_limit_settings after test.
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		_, _ = adminConn.Exec(cleanCtx, `DELETE FROM rate_limit_settings WHERE bucket IN ('user', 'unauth')`)
	})

	const replicaCount = 6
	type replicaProc struct {
		idx  int
		port int
		cmd  *exec.Cmd
		mu   sync.Mutex
		dead bool
	}
	replicas := make([]*replicaProc, replicaCount)

	startReplica := func(idx, port int) *exec.Cmd {
		cmd := exec.Command(binPath)
		cmd.Env = append(os.Environ(),
			"NODE_ENV=production",
			fmt.Sprintf("PORT=%d", port),
			"DATABASE_URL="+dbURL,
			"DIRECT_DATABASE_URL="+directURL,
			"PGX_EXEC_MODE=exec",
			"RATE_LIMIT_REPLICAS=6",
			"METRICS_TOKEN="+metricsToken,
			"JWT_SECRET="+jwtSecret,
			"COOKIE_SECRET=phase-j-six-replica-cookie-secret-32c!!",
			"GOOGLE_CLIENT_ID=phase-j-client",
			"GOOGLE_CLIENT_SECRET=phase-j-secret",
			fmt.Sprintf("GOOGLE_CALLBACK_URL=http://127.0.0.1:%d/auth/google/callback", port),
			"WEB_APP_URL=http://127.0.0.1:3000",
			"ALLOWED_ORIGINS=https://events.nstsdc.org",
			"DB_MAX_CONNS=5",
			"AUTH_EVENTS_IP_PEPPER=phase-j-pepper",
		)
		if err := cmd.Start(); err != nil {
			t.Fatalf("start replica %d: %v", idx, err)
		}
		return cmd
	}

	// Reserve 6 free local ports and start 6 independent processes.
	for i := range replicaCount {
		ln, lErr := net.Listen("tcp", "127.0.0.1:0")
		if lErr != nil {
			t.Fatalf("allocate port: %v", lErr)
		}
		port := ln.Addr().(*net.TCPAddr).Port
		_ = ln.Close()

		rp := &replicaProc{idx: i, port: port, cmd: startReplica(i, port)}
		replicas[i] = rp
	}
	t.Cleanup(func() {
		for _, rp := range replicas {
			rp.mu.Lock()
			if rp.cmd != nil && rp.cmd.Process != nil {
				_ = rp.cmd.Process.Kill()
				_ = rp.cmd.Wait()
			}
			rp.mu.Unlock()
		}
	})

	client := &http.Client{Timeout: 3 * time.Second}
	waitReady := func(port int) {
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/ready", port), nil)
			resp, rErr := client.Do(req)
			if rErr == nil {
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					return
				}
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatalf("replica on port %d did not become ready", port)
	}
	for _, rp := range replicas {
		waitReady(rp.port)
	}

	// 2. Round-robin reverse proxy (simulating K3s/Traefik ingress).
	var rrCounter atomic.Uint64
	var perReplicaServed [replicaCount]atomic.Int64
	proxies := make([]*httputil.ReverseProxy, replicaCount)
	for i, rp := range replicas {
		target, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", rp.port))
		proxies[i] = httputil.NewSingleHostReverseProxy(target)
	}

	lb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Pick next live replica round-robin.
		start := int(rrCounter.Add(1)-1) % replicaCount
		for offset := range replicaCount {
			idx := (start + offset) % replicaCount
			replicas[idx].mu.Lock()
			dead := replicas[idx].dead
			replicas[idx].mu.Unlock()
			if !dead {
				perReplicaServed[idx].Add(1)
				proxies[idx].ServeHTTP(w, r)
				return
			}
		}
		http.Error(w, "no healthy replicas", http.StatusServiceUnavailable)
	}))
	defer lb.Close()

	// 3. Configure tight DEC-05 rate limits via PostgreSQL (LISTEN/NOTIFY triggers automatically).
	// user: max_total=30 -> 5 per replica; unauth: max_total=24 -> 4 per replica.
	propStart := time.Now()
	if _, err := adminConn.Exec(ctx, `
		INSERT INTO rate_limit_settings (bucket, max_total, enabled)
		VALUES ('user', 30, true), ('unauth', 24, true)
		ON CONFLICT (bucket) DO UPDATE SET max_total = EXCLUDED.max_total, enabled = EXCLUDED.enabled, updated_at = now()
	`); err != nil {
		t.Fatalf("update rate_limit_settings: %v", err)
	}

	// Wait until all 6 replicas reflect RateLimit-Limit: 4 on unauth probe.
	deadline := time.Now().Add(5 * time.Second)
	for i, rp := range replicas {
		synced := false
		var lastHeader string
		var lastStatus int
		for time.Now().Before(deadline) {
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/v1/events/public", rp.port), nil)
			req.Header.Set("X-Client-Platform", "web")
			req.Header.Set("X-App-Version", "1.0.0")
			req.Header.Set("X-Forwarded-For", fmt.Sprintf("198.51.100.%d", 200+i))
			resp, rErr := client.Do(req)
			if rErr == nil {
				lastStatus = resp.StatusCode
				lastHeader = resp.Header.Get("RateLimit-Limit")
				_ = resp.Body.Close()
				if lastHeader == "4" {
					synced = true
					break
				}
			}
			time.Sleep(50 * time.Millisecond)
		}
		if !synced {
			t.Fatalf("replica %d did not receive LISTEN/NOTIFY rate_limit_settings update within 5s (lastStatus=%d lastRateLimitHeader=%q)", i, lastStatus, lastHeader)
		}
	}
	propLatency := time.Since(propStart)

	// 4. Measure even distribution across 6 replicas (600 requests) & latency.
	latencies := make([]time.Duration, 0, 600)
	for i := range 600 {
		reqStart := time.Now()
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, lb.URL+"/health", nil)
		resp, rErr := client.Do(req)
		if rErr != nil {
			t.Fatalf("LB health request %d failed: %v", i, rErr)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("LB health request %d status=%d", i, resp.StatusCode)
		}
		latencies = append(latencies, time.Since(reqStart))
	}
	for i := range replicaCount {
		if perReplicaServed[i].Load() != 100 {
			t.Fatalf("expected replica %d to serve 100/600 requests, got %d", i, perReplicaServed[i].Load())
		}
	}
	slices.Sort(latencies)
	p50 := latencies[len(latencies)*50/100]
	p95 := latencies[len(latencies)*95/100]
	p99 := latencies[len(latencies)*99/100]

	// 5. Authenticated per-user distributed enforcement (30 total -> 5 per replica * 6 = 30 OK, 12 -> 429).
	jwtSvc, err := auth.NewJWTService(jwtSecret)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	userID := uuid.New()
	tok, err := jwtSvc.Sign(userID, 1)
	if err != nil {
		t.Fatalf("Sign JWT: %v", err)
	}
	authOK, auth429 := 0, 0
	for i := range 42 {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, lb.URL+"/v1/events/public", nil)
		req.Header.Set("X-Client-Platform", "web")
		req.Header.Set("X-App-Version", "1.0.0")
		req.Header.Set("Authorization", "Bearer "+tok)
		// Share a single campus NAT IP across requests; user bucket must still isolate per userID.
		req.Header.Set("X-Forwarded-For", "198.51.100.10")
		resp, rErr := client.Do(req)
		if rErr != nil {
			t.Fatalf("auth request %d failed: %v", i, rErr)
		}
		_ = resp.Body.Close()
		switch resp.StatusCode {
		case http.StatusOK:
			authOK++
		case http.StatusTooManyRequests:
			auth429++
		default:
			t.Fatalf("unexpected status %d on auth request %d", resp.StatusCode, i)
		}
	}
	if authOK != 30 || auth429 != 12 {
		t.Fatalf("expected 30 OK / 12 429 across 6 replicas (5/replica), got %d OK / %d 429", authOK, auth429)
	}

	// 6. Unauthenticated per-IP enforcement (24 total -> 4 per replica * 6 = 24 OK, 6 -> 429).
	ipOK, ip429 := 0, 0
	for i := range 30 {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, lb.URL+"/v1/events/public", nil)
		req.Header.Set("X-Client-Platform", "web")
		req.Header.Set("X-App-Version", "1.0.0")
		req.Header.Set("X-Forwarded-For", "203.0.113.77, 10.42.0.9")
		resp, rErr := client.Do(req)
		if rErr != nil {
			t.Fatalf("unauth request %d failed: %v", i, rErr)
		}
		_ = resp.Body.Close()
		switch resp.StatusCode {
		case http.StatusOK:
			ipOK++
		case http.StatusTooManyRequests:
			ip429++
		default:
			t.Fatalf("unexpected status %d on unauth request %d", resp.StatusCode, i)
		}
	}
	if ipOK != 24 || ip429 != 6 {
		t.Fatalf("expected 24 OK / 6 429 across 6 replicas (4/replica), got %d OK / %d 429", ipOK, ip429)
	}

	// 7. Uneven/sticky traffic to replica 0 proves per-replica memory (not globally shared).
	stickyUserTok, err := jwtSvc.Sign(uuid.New(), 1)
	if err != nil {
		t.Fatalf("Sign sticky JWT: %v", err)
	}
	stickyOK, sticky429 := 0, 0
	for i := range 10 {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/v1/events/public", replicas[0].port), nil)
		req.Header.Set("X-Client-Platform", "web")
		req.Header.Set("X-App-Version", "1.0.0")
		req.Header.Set("Authorization", "Bearer "+stickyUserTok)
		resp, rErr := client.Do(req)
		if rErr != nil {
			t.Fatalf("sticky request %d failed: %v", i, rErr)
		}
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			stickyOK++
		} else if resp.StatusCode == http.StatusTooManyRequests {
			sticky429++
		}
	}
	if stickyOK != 5 || sticky429 != 5 {
		t.Fatalf("expected sticky single-replica cap of 5 OK / 5 429, got %d OK / %d 429", stickyOK, sticky429)
	}

	// 8. Replica unavailability & restart: kill replica 2, verify LB routes around, restart & verify counter reset.
	replicas[2].mu.Lock()
	replicas[2].dead = true
	_ = replicas[2].cmd.Process.Kill()
	_ = replicas[2].cmd.Wait()
	replicas[2].mu.Unlock()

	for i := range 10 {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, lb.URL+"/health", nil)
		resp, rErr := client.Do(req)
		if rErr != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("degraded 5-replica LB health check %d failed: err=%v resp=%v", i, rErr, resp)
		}
		_ = resp.Body.Close()
	}

	replicas[2].mu.Lock()
	replicas[2].cmd = startReplica(2, replicas[2].port)
	replicas[2].dead = false
	replicas[2].mu.Unlock()
	waitReady(replicas[2].port)

	// After restart, replica 2's in-memory counter for userID is reset (allows requests again).
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/v1/events/public", replicas[2].port), nil)
	req.Header.Set("X-Client-Platform", "web")
	req.Header.Set("X-App-Version", "1.0.0")
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("post-restart request to replica 2 failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 after replica 2 counter reset, got %d", resp.StatusCode)
	}

	// Collect per-process RSS (KB) for reporting.
	rssList := make([]string, 0, replicaCount)
	for i, rp := range replicas {
		out, psErr := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(rp.cmd.Process.Pid)).Output()
		if psErr == nil {
			rssList = append(rssList, fmt.Sprintf("r%d=%sKB", i, strings.TrimSpace(string(out))))
		}
	}
	t.Logf("Six-replica measurements: propLatency=%s p50=%s p95=%s p99=%s auth=(%d/%d) ip=(%d/%d) sticky=(%d/%d) rss=[%s]",
		propLatency, p50, p95, p99, authOK, auth429, ipOK, ip429, stickyOK, sticky429, strings.Join(rssList, ", "))
}
