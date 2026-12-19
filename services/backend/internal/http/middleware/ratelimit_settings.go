package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
)

// RateLimitBucket identifies one of the 6 canonical NST-Events rate-limit buckets.
type RateLimitBucket string

// Canonical rate-limit bucket identifiers matching Node.js RATE_LIMIT_BUCKETS.
const (
	BucketUser            RateLimitBucket = "user"
	BucketUnauth          RateLimitBucket = "unauth"
	BucketAuthToken       RateLimitBucket = "auth_token"
	BucketAuthOAuthFailed RateLimitBucket = "auth_oauth_failed"
	BucketAuthIPCeiling   RateLimitBucket = "auth_ip_ceiling"
	BucketAttendance      RateLimitBucket = "attendance"
)

// RateLimitSettingRow represents a row returned by get_rate_limit_settings().
type RateLimitSettingRow struct {
	Bucket   string
	MaxTotal int
	Enabled  bool
}

// RateLimitOverrideRow represents a row returned by get_active_rate_limit_overrides().
type RateLimitOverrideRow struct {
	SubjectType string
	Subject     string
	Mode        string
	CustomMax   *int
	ExpiresAt   time.Time
	Reason      string
}

// SettingsRepository loads authoritative rate-limit settings and overrides from PostgreSQL.
type SettingsRepository interface {
	LoadSettings(ctx context.Context) ([]RateLimitSettingRow, error)
	LoadActiveOverrides(ctx context.Context) ([]RateLimitOverrideRow, error)
}

// QuotaMode describes the resolved enforcement mode for a request.
type QuotaMode string

// Effective quota enforcement modes returned by ResolveQuota.
const (
	QuotaNormal    QuotaMode = "normal"
	QuotaAllow     QuotaMode = "allow"
	QuotaBlock     QuotaMode = "block"
	QuotaCustomMax QuotaMode = "custom_max"
)

// ResolvedQuota is the per-replica limit and skip/block decision for a single request.
type ResolvedQuota struct {
	Max  int
	Skip bool
	Mode QuotaMode
}

type bucketSetting struct {
	maxTotal   int
	perReplica int
	enabled    bool
}

type cachedOverride struct {
	subjectType string
	subject     string
	mode        QuotaMode
	customMax   *int
	expiresAt   time.Time
	reason      string
}

type settingsSnapshot struct {
	settings  map[RateLimitBucket]bucketSetting
	overrides map[string]cachedOverride
}

// RateLimitDefaults configures fallback per-bucket limits from environment variables.
type RateLimitDefaults struct {
	Replicas          int
	UserMax           int
	UnauthMax         int
	AuthTokenMax      int
	AuthOAuthFailed   int
	AuthIPCeilingMax  int
	AttendanceMax     int
	FallbackPollEvery time.Duration
}

// RateLimitSettingsCache caches rate_limit_settings and rate_limit_overrides in memory,
// updated via LISTEN rate_limit_changed, immediate reload on reconnect, and 60s fallback polling.
type RateLimitSettingsCache struct {
	repo     SettingsRepository
	defaults RateLimitDefaults
	logger   *slog.Logger
	snapshot atomic.Pointer[settingsSnapshot]
	nowFn    func() time.Time
}

// NewRateLimitSettingsCache initializes the cache seeded with environment defaults.
func NewRateLimitSettingsCache(
	repo SettingsRepository,
	defaults RateLimitDefaults,
	logger *slog.Logger,
) *RateLimitSettingsCache {
	if defaults.Replicas < 1 {
		defaults.Replicas = 1
	}
	if defaults.FallbackPollEvery <= 0 {
		defaults.FallbackPollEvery = 60 * time.Second
	}
	c := &RateLimitSettingsCache{
		repo:     repo,
		defaults: defaults,
		logger:   logger,
		nowFn:    time.Now,
	}
	c.snapshot.Store(c.seedDefaultSnapshot())
	return c
}

func (c *RateLimitSettingsCache) seedDefaultSnapshot() *settingsSnapshot {
	envTotals := c.defaultTotals()
	m := make(map[RateLimitBucket]bucketSetting, len(envTotals))
	for b, total := range envTotals {
		m[b] = bucketSetting{
			maxTotal:   total,
			perReplica: perReplicaLimit(total, c.defaults.Replicas),
			enabled:    true,
		}
	}
	return &settingsSnapshot{
		settings:  m,
		overrides: make(map[string]cachedOverride),
	}
}

func (c *RateLimitSettingsCache) defaultTotals() map[RateLimitBucket]int {
	return map[RateLimitBucket]int{
		BucketUser:            positiveOrDefault(c.defaults.UserMax, 2000),
		BucketUnauth:          positiveOrDefault(c.defaults.UnauthMax, 2000),
		BucketAuthToken:       positiveOrDefault(c.defaults.AuthTokenMax, 60),
		BucketAuthOAuthFailed: positiveOrDefault(c.defaults.AuthOAuthFailed, 600),
		BucketAuthIPCeiling:   positiveOrDefault(c.defaults.AuthIPCeilingMax, 5000),
		BucketAttendance:      positiveOrDefault(c.defaults.AttendanceMax, 500),
	}
}

// Reload fetches authoritative settings and active overrides from PostgreSQL,
// retaining last-known-good values on database error.
func (c *RateLimitSettingsCache) Reload(ctx context.Context) error {
	if c.repo == nil {
		return nil
	}
	prev := c.snapshot.Load()
	nextSettings := make(map[RateLimitBucket]bucketSetting, len(prev.settings))
	for k, v := range prev.settings {
		nextSettings[k] = v
	}
	nextOverrides := prev.overrides

	var firstErr error
	rows, err := c.repo.LoadSettings(ctx)
	if err != nil {
		firstErr = fmt.Errorf("reload rate_limit_settings: %w", err)
		if c.logger != nil {
			c.logger.WarnContext(ctx, "failed to load rate_limit_settings, retaining last good values", slog.String("error", err.Error()))
		}
	} else {
		dbMap := make(map[string]RateLimitSettingRow, len(rows))
		for _, r := range rows {
			dbMap[r.Bucket] = r
		}
		for bucket, envTotal := range c.defaultTotals() {
			if row, ok := dbMap[string(bucket)]; ok {
				nextSettings[bucket] = bucketSetting{
					maxTotal:   row.MaxTotal,
					perReplica: perReplicaLimit(row.MaxTotal, c.defaults.Replicas),
					enabled:    row.Enabled,
				}
			} else {
				nextSettings[bucket] = bucketSetting{
					maxTotal:   envTotal,
					perReplica: perReplicaLimit(envTotal, c.defaults.Replicas),
					enabled:    true,
				}
			}
		}
	}

	ovRows, ovErr := c.repo.LoadActiveOverrides(ctx)
	if ovErr != nil {
		if firstErr == nil {
			firstErr = fmt.Errorf("reload rate_limit_overrides: %w", ovErr)
		}
		if c.logger != nil {
			c.logger.WarnContext(ctx, "failed to load rate_limit_overrides, retaining last good values", slog.String("error", ovErr.Error()))
		}
	} else {
		now := c.nowFn()
		fresh := make(map[string]cachedOverride, len(ovRows))
		for _, r := range ovRows {
			if !r.ExpiresAt.After(now) {
				continue
			}
			key := r.SubjectType + ":" + r.Subject
			fresh[key] = cachedOverride{
				subjectType: r.SubjectType,
				subject:     r.Subject,
				mode:        QuotaMode(r.Mode),
				customMax:   r.CustomMax,
				expiresAt:   r.ExpiresAt,
				reason:      r.Reason,
			}
		}
		nextOverrides = fresh
	}

	c.snapshot.Store(&settingsSnapshot{
		settings:  nextSettings,
		overrides: nextOverrides,
	})
	return firstErr
}

// ResolveQuota resolves the effective per-replica quota matching Node.js resolveQuota()
// precedence: bucket disabled -> user override -> IP override -> bucket setting.
// Expired overrides are ignored immediately even if a notification was missed.
func (c *RateLimitSettingsCache) ResolveQuota(bucket RateLimitBucket, userID, ip string) ResolvedQuota {
	snap := c.snapshot.Load()
	setting, ok := snap.settings[bucket]
	if !ok {
		setting = bucketSetting{enabled: true, perReplica: 1}
	}
	if !setting.enabled {
		return ResolvedQuota{Max: math.MaxInt, Skip: true, Mode: QuotaAllow}
	}

	now := c.nowFn()
	if userID != "" {
		if ov, exists := snap.overrides["user:"+userID]; exists && ov.expiresAt.After(now) {
			return c.quotaFromOverride(ov)
		}
	}
	if ip != "" {
		if ov, exists := snap.overrides["ip:"+ip]; exists && ov.expiresAt.After(now) {
			return c.quotaFromOverride(ov)
		}
	}

	return ResolvedQuota{
		Max:  setting.perReplica,
		Skip: false,
		Mode: QuotaNormal,
	}
}

func (c *RateLimitSettingsCache) quotaFromOverride(ov cachedOverride) ResolvedQuota {
	switch ov.mode {
	case QuotaAllow:
		return ResolvedQuota{Max: math.MaxInt, Skip: true, Mode: QuotaAllow}
	case QuotaBlock:
		return ResolvedQuota{Max: 0, Skip: false, Mode: QuotaBlock}
	case QuotaCustomMax:
		if ov.customMax != nil {
			return ResolvedQuota{
				Max:  perReplicaLimit(*ov.customMax, c.defaults.Replicas),
				Skip: false,
				Mode: QuotaCustomMax,
			}
		}
	}
	return ResolvedQuota{Max: 0, Skip: false, Mode: QuotaBlock}
}

// RunSyncLoop maintains live LISTEN rate_limit_changed synchronization over a direct
// PostgreSQL connection (triggering immediate Reload on connect/reconnect) alongside a
// 60-second fallback poll until ctx is cancelled.
func (c *RateLimitSettingsCache) RunSyncLoop(ctx context.Context, directDSN string) {
	pollTicker := time.NewTicker(c.defaults.FallbackPollEvery)
	defer pollTicker.Stop()

	// Fallback poll goroutine exits deterministically on ctx.Done().
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case <-pollTicker.C:
				_ = c.Reload(ctx)
			}
		}
	}()

	if directDSN != "" {
		backoff := 500 * time.Millisecond
		for ctx.Err() == nil {
			if err := c.listenOnce(ctx, directDSN); err != nil && ctx.Err() == nil {
				if c.logger != nil {
					c.logger.WarnContext(ctx, "rate-limit pg listener disconnected; will reconnect and reload", slog.String("error", err.Error()))
				}
			}
			if ctx.Err() != nil {
				break
			}
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
			case <-timer.C:
			}
			if backoff < 10*time.Second {
				backoff *= 2
			}
		}
	}

	<-done
}

func (c *RateLimitSettingsCache) listenOnce(ctx context.Context, directDSN string) error {
	conn, err := pgx.Connect(ctx, database.SanitizeDatabaseURL(directDSN))
	if err != nil {
		return err
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		_ = conn.Close(closeCtx)
	}()

	if _, err := conn.Exec(ctx, "LISTEN rate_limit_changed"); err != nil {
		return fmt.Errorf("LISTEN rate_limit_changed: %w", err)
	}

	// Immediate authoritative reload on connect/reconnect so missed notifications never leave stale settings.
	_ = c.Reload(ctx)

	for {
		if _, err := conn.WaitForNotification(ctx); err != nil {
			return err
		}
		_ = c.Reload(ctx)
	}
}

func perReplicaLimit(total, replicas int) int {
	if total <= 0 {
		return 0
	}
	if replicas <= 1 {
		return total
	}
	return (total + replicas - 1) / replicas
}

func positiveOrDefault(v, fallback int) int {
	if v > 0 {
		return v
	}
	return fallback
}
