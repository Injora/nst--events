package database

import (
	"context"
	"fmt"
	"time"
)

// RateLimitSettingRow mirrors the row shape returned by get_rate_limit_settings().
type RateLimitSettingRow struct {
	Bucket   string
	MaxTotal int
	Enabled  bool
}

// RateLimitOverrideRow mirrors the row shape returned by get_active_rate_limit_overrides().
type RateLimitOverrideRow struct {
	SubjectType string
	Subject     string
	Mode        string
	CustomMax   *int
	ExpiresAt   time.Time
	Reason      string
}

// LoadRateLimitSettings queries the SECURITY DEFINER get_rate_limit_settings() function via AppPool.
func (p *AppPool) LoadRateLimitSettings(ctx context.Context) ([]RateLimitSettingRow, error) {
	if p == nil || p.pool == nil {
		return nil, fmt.Errorf("database: AppPool is not initialized")
	}
	rows, err := p.pool.Query(ctx, `SELECT bucket, max_total, enabled FROM get_rate_limit_settings()`)
	if err != nil {
		return nil, fmt.Errorf("database: query get_rate_limit_settings: %w", err)
	}
	defer rows.Close()

	var out []RateLimitSettingRow
	for rows.Next() {
		var r RateLimitSettingRow
		if scanErr := rows.Scan(&r.Bucket, &r.MaxTotal, &r.Enabled); scanErr != nil {
			return nil, fmt.Errorf("database: scan get_rate_limit_settings: %w", scanErr)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("database: iterate get_rate_limit_settings: %w", err)
	}
	return out, nil
}

// LoadActiveRateLimitOverrides queries get_active_rate_limit_overrides() via AppPool.
func (p *AppPool) LoadActiveRateLimitOverrides(ctx context.Context) ([]RateLimitOverrideRow, error) {
	if p == nil || p.pool == nil {
		return nil, fmt.Errorf("database: AppPool is not initialized")
	}
	rows, err := p.pool.Query(ctx, `SELECT subject_type, subject, mode, custom_max, expires_at, reason FROM get_active_rate_limit_overrides()`)
	if err != nil {
		return nil, fmt.Errorf("database: query get_active_rate_limit_overrides: %w", err)
	}
	defer rows.Close()

	var out []RateLimitOverrideRow
	for rows.Next() {
		var r RateLimitOverrideRow
		if scanErr := rows.Scan(&r.SubjectType, &r.Subject, &r.Mode, &r.CustomMax, &r.ExpiresAt, &r.Reason); scanErr != nil {
			return nil, fmt.Errorf("database: scan get_active_rate_limit_overrides: %w", scanErr)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("database: iterate get_active_rate_limit_overrides: %w", err)
	}
	return out, nil
}
