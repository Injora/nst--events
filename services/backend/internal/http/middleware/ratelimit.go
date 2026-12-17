package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"hash/fnv"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nst-sdc/nst--events/services/backend/internal/http/problem"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
)

const rateLimitShards = 64

// RateLimiter abstracts per-replica HTTP rate limiting.
//
// DEC-05 (APPROVED for V1): Per-replica sharded in-memory fixed-window counters
// partitioned by RATE_LIMIT_REPLICAS=6 across the fixed 6-replica K3s deployment.
// This is a fixed-topology approximation, NOT globally shared rate limiting.
type RateLimiter interface {
	Middleware(bucket string) func(http.Handler) http.Handler
}

// RateLimitSettingsStore abstracts startup loading and reconnect reloading of
// rate_limit_settings from PostgreSQL.
type RateLimitSettingsStore interface {
	Reload(ctx context.Context) error
}

// NoopRateLimiter is a pass-through placeholder allowed ONLY in non-production
// tests/scaffolding. Production startup must reject it via IsNoopRateLimiter.
type NoopRateLimiter struct{}

// Middleware returns a pass-through handler for non-production test scaffolding.
func (NoopRateLimiter) Middleware(_ string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return next
	}
}

// IsNoopRateLimiter reports whether rl is nil or a NoopRateLimiter.
func IsNoopRateLimiter(rl RateLimiter) bool {
	if rl == nil {
		return true
	}
	_, ok := rl.(NoopRateLimiter)
	return ok
}

// UserIDExtractor extracts an authenticated user ID (JWT sub) when available.
type UserIDExtractor func(r *http.Request) string

// RequestUserExtractor extracts an authenticated user ID and may attach trusted verified claims to r.Context().
type RequestUserExtractor func(r *http.Request) (*http.Request, string)

type fixedWindowEntry struct {
	count     int
	resetTime time.Time
}

type counterShard struct {
	mu      sync.Mutex
	entries map[string]fixedWindowEntry
}

// MemoryRateLimiter implements DEC-05 per-replica sharded fixed-window rate limiting
// matching express-rate-limit semantics, headers, and RFC 7807 429 responses.
type MemoryRateLimiter struct {
	nodeEnv            string
	window             time.Duration
	cache              *RateLimitSettingsCache
	metrics            *observability.Metrics
	extractUser        UserIDExtractor
	extractRequestUser RequestUserExtractor
	shards             [rateLimitShards]counterShard
	nowFn              func() time.Time
}

// NewMemoryRateLimiter constructs a sharded in-memory rate limiter.
func NewMemoryRateLimiter(
	nodeEnv string,
	window time.Duration,
	cache *RateLimitSettingsCache,
	metrics *observability.Metrics,
	extractUser UserIDExtractor,
) *MemoryRateLimiter {
	if window <= 0 {
		window = 15 * time.Minute
	}
	rl := &MemoryRateLimiter{
		nodeEnv:     nodeEnv,
		window:      window,
		cache:       cache,
		metrics:     metrics,
		extractUser: extractUser,
		nowFn:       time.Now,
	}
	for i := range rl.shards {
		rl.shards[i].entries = make(map[string]fixedWindowEntry)
	}
	return rl
}

// SetRequestUserExtractor configures a context-enriching user extractor for single-pass JWT verification.
func (m *MemoryRateLimiter) SetRequestUserExtractor(fn RequestUserExtractor) {
	m.extractRequestUser = fn
}

// StartEvictionLoop periodically purges expired window entries until ctx is cancelled.
func (m *MemoryRateLimiter) StartEvictionLoop(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.evictExpired()
			}
		}
	}()
}

func (m *MemoryRateLimiter) evictExpired() {
	now := m.nowFn()
	for i := range m.shards {
		sh := &m.shards[i]
		sh.mu.Lock()
		for k, entry := range sh.entries {
			if !entry.resetTime.After(now) {
				delete(sh.entries, k)
			}
		}
		sh.mu.Unlock()
	}
}

// Middleware dispatches incoming requests to the matching Node.js rate-limit bucket(s):
//   - Exempt routes & development mode -> skipped
//   - /auth/refresh & /auth/logout -> dual auth_ip_ceiling + auth_token (SHA-256) / unauth
//   - /auth/* -> auth_oauth_failed (skipSuccessfulRequests: true, HTTP >= 400 only)
//   - /v1/attendance/{mark,sync-offline,generate-qr} -> attendance
//   - All other routes -> general (user or unauth)
func (m *MemoryRateLimiter) Middleware(_ string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if m.nodeEnv == "development" || isRateLimitExemptRoute(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			ip := ClientIP(r)
			userID := ""
			if m.extractRequestUser != nil {
				r, userID = m.extractRequestUser(r)
			} else if m.extractUser != nil {
				userID = m.extractUser(r)
			}

			path := r.URL.Path
			switch {
			case isAuthTokenEndpoint(path):
				m.handleAuthToken(w, r, next, ip)
			case strings.HasPrefix(path, "/auth/") || path == "/auth":
				m.handleAuthOAuthFailed(w, r, next, ip)
			case isAttendanceCheckInOrSync(path):
				m.handleSingleBucket(w, r, next, BucketAttendance, userID, ip,
					keyAttendance(userID, ip),
					"Too many attendance operations, please try again later.",
				)
			default:
				bucket := BucketUnauth
				key := "ip:" + ip
				if userID != "" {
					bucket = BucketUser
					key = "user:" + userID
				}
				m.handleSingleBucket(w, r, next, bucket, userID, ip, key,
					"Too many requests, please try again later.",
				)
			}
		})
	}
}

func (m *MemoryRateLimiter) handleAuthToken(w http.ResponseWriter, r *http.Request, next http.Handler, ip string) {
	// 1. Per-IP ceiling applied regardless of token presence.
	ceilQuota := m.cache.ResolveQuota(BucketAuthIPCeiling, "", ip)
	if !ceilQuota.Skip {
		allowed, remaining, resetSec := m.consume("auth:token:ip-ceiling:"+ip, ceilQuota.Max)
		writeStandardRateLimitHeaders(w, ceilQuota.Max, remaining, resetSec)
		if !allowed {
			m.reject429(w, r, string(BucketAuthIPCeiling), "Too many refresh/logout attempts from this IP, please try again later.")
			return
		}
	}

	// 2. Per-refresh-token SHA-256 (or unauth IP fallback).
	token := extractRefreshToken(r)
	bucket := BucketUnauth
	key := "auth:token:ip:" + ip
	if token != "" {
		bucket = BucketAuthToken
		key = "auth:token:" + hashTokenSHA256(token)
	}
	m.handleSingleBucket(w, r, next, bucket, "", ip, key,
		"Too many refresh/logout attempts, please try again later.",
	)
}

func (m *MemoryRateLimiter) handleAuthOAuthFailed(w http.ResponseWriter, r *http.Request, next http.Handler, ip string) {
	quota := m.cache.ResolveQuota(BucketAuthOAuthFailed, "", ip)
	if quota.Skip {
		next.ServeHTTP(w, r)
		return
	}

	key := "auth:oauth:ip:" + ip
	allowed, remaining, resetSec := m.peek(key, quota.Max)
	writeStandardRateLimitHeaders(w, quota.Max, remaining, resetSec)
	if !allowed {
		m.reject429(w, r, string(BucketAuthOAuthFailed), "Too many failed authentication attempts, please try again later.")
		return
	}

	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	next.ServeHTTP(rec, r)

	// skipSuccessfulRequests: only HTTP >= 400 consumes quota.
	if rec.status >= http.StatusBadRequest {
		_, _, _ = m.consume(key, quota.Max)
	}
}

func (m *MemoryRateLimiter) handleSingleBucket(
	w http.ResponseWriter,
	r *http.Request,
	next http.Handler,
	bucket RateLimitBucket,
	userID, ip, key, detail string,
) {
	quota := m.cache.ResolveQuota(bucket, userID, ip)
	if quota.Skip {
		next.ServeHTTP(w, r)
		return
	}
	allowed, remaining, resetSec := m.consume(key, quota.Max)
	writeStandardRateLimitHeaders(w, quota.Max, remaining, resetSec)
	if !allowed {
		m.reject429(w, r, string(bucket), detail)
		return
	}
	next.ServeHTTP(w, r)
}

// consume increments the per-key fixed window counter (matching express-rate-limit MemoryStore).
func (m *MemoryRateLimiter) consume(key string, limit int) (allowed bool, remaining int, resetSeconds int) {
	if limit <= 0 {
		return false, 0, int(math.Ceil(m.window.Seconds()))
	}
	now := m.nowFn()
	sh := m.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	entry, ok := sh.entries[key]
	if !ok || !entry.resetTime.After(now) {
		entry = fixedWindowEntry{
			count:     0,
			resetTime: now.Add(m.window),
		}
	}
	entry.count++
	sh.entries[key] = entry

	resetSeconds = max(1, int(math.Ceil(entry.resetTime.Sub(now).Seconds())))
	if entry.count > limit {
		return false, 0, resetSeconds
	}
	return true, limit - entry.count, resetSeconds
}

func (m *MemoryRateLimiter) peek(key string, limit int) (allowed bool, remaining int, resetSeconds int) {
	if limit <= 0 {
		return false, 0, int(math.Ceil(m.window.Seconds()))
	}
	now := m.nowFn()
	sh := m.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	entry, ok := sh.entries[key]
	if !ok || !entry.resetTime.After(now) {
		return true, limit, int(math.Ceil(m.window.Seconds()))
	}
	resetSeconds = max(1, int(math.Ceil(entry.resetTime.Sub(now).Seconds())))
	if entry.count >= limit {
		return false, 0, resetSeconds
	}
	return true, limit - entry.count, resetSeconds
}

func (m *MemoryRateLimiter) shardFor(key string) *counterShard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return &m.shards[h.Sum32()%rateLimitShards]
}

func (m *MemoryRateLimiter) reject429(w http.ResponseWriter, r *http.Request, bucket, detail string) {
	if m.metrics != nil {
		m.metrics.RateLimitExceeded.WithLabelValues(bucket).Inc()
	}
	retryAfter := strconv.Itoa(int(math.Ceil(m.window.Seconds())))
	if w.Header().Get("Retry-After") == "" {
		w.Header().Set("Retry-After", retryAfter)
	}
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.WriteHeader(http.StatusTooManyRequests)
	_ = json.NewEncoder(w).Encode(struct {
		problem.Details
		Instance  string `json:"instance,omitempty"`
		RequestID string `json:"request_id,omitempty"`
	}{
		Details: problem.Details{
			Type:   "https://api.nstsdc.org/errors/too-many-requests",
			Title:  "Too Many Requests",
			Status: http.StatusTooManyRequests,
			Detail: detail,
			Code:   "TOO_MANY_REQUESTS",
		},
		Instance:  r.RequestURI,
		RequestID: GetRequestID(r.Context()),
	})
}

func writeStandardRateLimitHeaders(w http.ResponseWriter, limit, remaining, resetSeconds int) {
	w.Header().Set("RateLimit-Limit", strconv.Itoa(limit))
	w.Header().Set("RateLimit-Remaining", strconv.Itoa(max(0, remaining)))
	w.Header().Set("RateLimit-Reset", strconv.Itoa(max(1, resetSeconds)))
}

func isRateLimitExemptRoute(path string) bool {
	if path == "/health" || path == "/ready" || path == "/metrics" {
		return true
	}
	if path == "/v1/notifications/live" {
		return true
	}
	return strings.HasPrefix(path, "/v1/events/") && strings.HasSuffix(path, "/live")
}

func isAuthTokenEndpoint(path string) bool {
	return path == "/refresh" ||
		path == "/logout" ||
		path == "/auth/refresh" ||
		path == "/auth/logout" ||
		strings.HasPrefix(path, "/auth/refresh") ||
		strings.HasPrefix(path, "/auth/logout")
}

func isAttendanceCheckInOrSync(path string) bool {
	switch path {
	case "/v1/attendance/mark",
		"/v1/attendance/sync-offline",
		"/v1/attendance/generate-qr",
		"/attendance/mark",
		"/attendance/sync-offline",
		"/attendance/generate-qr":
		return true
	default:
		return false
	}
}

func keyAttendance(userID, ip string) string {
	if userID != "" {
		return "attendance:user:" + userID
	}
	return "attendance:ip:" + ip
}

func extractRefreshToken(r *http.Request) string {
	for _, name := range []string{"refreshToken", "refresh_token", "nst_refresh_token"} {
		if c, err := r.Cookie(name); err == nil && strings.TrimSpace(c.Value) != "" {
			return strings.TrimSpace(c.Value)
		}
	}
	return ""
}

func hashTokenSHA256(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
