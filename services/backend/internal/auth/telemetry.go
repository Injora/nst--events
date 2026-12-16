package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
)

// EventInput describes an authentication telemetry event.
type EventInput struct {
	EventType     string
	UserID        uuid.UUID
	Platform      string
	AppVersion    string
	IP            string
	UserAgent     string
	FailureReason string
}

// TelemetryLogger persists auth_events asynchronously or synchronously with bounded concurrency.
type TelemetryLogger struct {
	pool        *database.AppPool
	ipPepper    string
	campusCIDRs []netip.Prefix
	logger      *slog.Logger
	sem         chan struct{}
	wg          sync.WaitGroup
}

// NewTelemetryLogger creates a bounded TelemetryLogger.
func NewTelemetryLogger(pool *database.AppPool, ipPepper, rawCampusCIDRs string, logger *slog.Logger) *TelemetryLogger {
	var prefixes []netip.Prefix
	for _, raw := range strings.Split(rawCampusCIDRs, ",") {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if p, err := netip.ParsePrefix(trimmed); err == nil {
			prefixes = append(prefixes, p)
		} else if addr, err := netip.ParseAddr(trimmed); err == nil {
			prefixes = append(prefixes, netip.PrefixFrom(addr, addr.BitLen()))
		}
	}
	return &TelemetryLogger{
		pool:        pool,
		ipPepper:    ipPepper,
		campusCIDRs: prefixes,
		logger:      logger,
		sem:         make(chan struct{}, 16),
	}
}

// NormalizeIP normalizes IPv4-mapped IPv6 addresses and trims whitespace.
func NormalizeIP(raw string) string {
	ip := strings.TrimSpace(raw)
	if ip == "" {
		return "unknown"
	}
	return strings.TrimPrefix(ip, "::ffff:")
}

// HashIP computes the HMAC-SHA256 hex digest of the normalized IP.
func (t *TelemetryLogger) HashIP(rawIP string) string {
	mac := hmac.New(sha256.New, []byte(t.ipPepper))
	_, _ = mac.Write([]byte(NormalizeIP(rawIP)))
	return hex.EncodeToString(mac.Sum(nil))
}

// ClassifyNetwork returns "campus", "off_campus", or "unknown".
func (t *TelemetryLogger) ClassifyNetwork(rawIP string) string {
	ipStr := NormalizeIP(rawIP)
	if ipStr == "unknown" || len(t.campusCIDRs) == 0 {
		return "unknown"
	}
	addr, err := netip.ParseAddr(ipStr)
	if err != nil {
		return "unknown"
	}
	addr = addr.Unmap()
	for _, p := range t.campusCIDRs {
		if p.Contains(addr) {
			return "campus"
		}
	}
	return "off_campus"
}

// ClassifyDevice returns a coarse device class and user-agent family.
func ClassifyDevice(ua string) (family string, deviceClass string) {
	lower := strings.ToLower(ua)
	switch {
	case lower == "":
		return "unknown", "unknown"
	case strings.Contains(lower, "bot") || strings.Contains(lower, "crawler") || strings.Contains(lower, "curl"):
		return "bot", "bot"
	case strings.Contains(lower, "ipad") || strings.Contains(lower, "tablet"):
		return "tablet", "tablet"
	case strings.Contains(lower, "expo") || strings.Contains(lower, "iphone") || strings.Contains(lower, "android"):
		return "mobile", "mobile"
	default:
		return "browser", "desktop"
	}
}

// LogAsync records an auth event in a bounded background goroutine (best-effort).
func (t *TelemetryLogger) LogAsync(ctx context.Context, in EventInput) {
	if t == nil || t.pool == nil {
		return
	}
	select {
	case t.sem <- struct{}{}:
		t.wg.Add(1)
		bgCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		go func() {
			defer t.wg.Done()
			defer func() { <-t.sem }()
			defer cancel()
			if err := t.LogSync(bgCtx, in); err != nil && t.logger != nil {
				t.logger.Warn("auth_event_log_failed", slog.String("event_type", in.EventType), slog.String("error", err.Error()))
			}
		}()
	default:
		if t.logger != nil {
			t.logger.Warn("auth_event_dropped_backpressure", slog.String("event_type", in.EventType))
		}
	}
}

// LogSync persists an auth event synchronously using a system transaction.
func (t *TelemetryLogger) LogSync(ctx context.Context, in EventInput) error {
	if t == nil || t.pool == nil {
		return nil
	}
	platform := in.Platform
	if platform != "mobile" {
		platform = "web"
	}
	family, deviceClass := ClassifyDevice(in.UserAgent)
	var uid pgtype.UUID
	if in.UserID != uuid.Nil {
		uid = pgtype.UUID{Bytes: in.UserID, Valid: true}
	}
	var appVer, rawIP, reason pgtype.Text
	if in.AppVersion != "" {
		appVer = pgtype.Text{String: in.AppVersion, Valid: true}
	}
	if norm := NormalizeIP(in.IP); norm != "unknown" {
		rawIP = pgtype.Text{String: norm, Valid: true}
	}
	if in.FailureReason != "" {
		reason = pgtype.Text{String: in.FailureReason, Valid: true}
	}

	return database.WithSystemTx(ctx, t.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
		return q.CreateAuthEvent(ctx, sqlc.CreateAuthEventParams{
			UserID:          uid,
			EventType:       in.EventType,
			Platform:        platform,
			AppVersion:      appVer,
			UserAgentFamily: pgtype.Text{String: family, Valid: true},
			DeviceClass:     pgtype.Text{String: deviceClass, Valid: true},
			IpHash:          t.HashIP(in.IP),
			RawIp:           rawIP,
			NetworkClass:    t.ClassifyNetwork(in.IP),
			FailureReason:   reason,
		})
	})
}

// Wait waits for all in-flight asynchronous telemetry writes to complete.
func (t *TelemetryLogger) Wait() {
	if t == nil {
		return
	}
	t.wg.Wait()
}
