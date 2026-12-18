// Package database provides PostgreSQL 16 + PostGIS connectivity, PgBouncer-safe
// pooling, transaction-scoped RLS helpers, SQLSTATE mapping, and health checks.
package database

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Default pool and timeout values aligned with PgBouncer transaction pooling.
const (
	DefaultMaxConns        int32         = 25
	DefaultMinConns        int32         = 2
	DefaultMaxConnLifetime time.Duration = 30 * time.Minute
	DefaultMaxConnIdleTime time.Duration = 5 * time.Minute
	DefaultConnectTimeout  time.Duration = 5 * time.Second
)

// Config defines connection settings for AppPool (PgBouncer) and DirectConn (PostgreSQL).
type Config struct {
	// DatabaseURL routes pooled application queries through PgBouncer (transaction mode).
	DatabaseURL string
	// DirectDatabaseURL connects directly to PostgreSQL for session-scoped features (Phase H LISTEN/NOTIFY).
	DirectDatabaseURL string

	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
	ConnectTimeout  time.Duration

	// QueryExecMode selects pgx's wire-protocol mode. DEC-08 (APPROVED):
	// pgx.QueryExecModeExec is the production default for PgBouncer transaction pooling
	// with max_prepared_statements disabled; SimpleProtocol is retained as a tested fallback.
	QueryExecMode pgx.QueryExecMode
}

// DefaultConfig returns a Config with safe defaults and pgx.QueryExecModeExec (DEC-08).
func DefaultConfig(databaseURL, directDatabaseURL string) Config {
	return Config{
		DatabaseURL:       databaseURL,
		DirectDatabaseURL: directDatabaseURL,
		MaxConns:          DefaultMaxConns,
		MinConns:          DefaultMinConns,
		MaxConnLifetime:   DefaultMaxConnLifetime,
		MaxConnIdleTime:   DefaultMaxConnIdleTime,
		ConnectTimeout:    DefaultConnectTimeout,
		QueryExecMode:     pgx.QueryExecModeExec,
	}
}

// ParseQueryExecMode parses a string mode name for testing and configuration.
func ParseQueryExecMode(raw string) (pgx.QueryExecMode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "exec":
		return pgx.QueryExecModeExec, nil
	case "simple_protocol", "simple":
		return pgx.QueryExecModeSimpleProtocol, nil
	case "cache_statement":
		return pgx.QueryExecModeCacheStatement, nil
	case "cache_describe":
		return pgx.QueryExecModeCacheDescribe, nil
	case "describe_exec":
		return pgx.QueryExecModeDescribeExec, nil
	default:
		return 0, fmt.Errorf("unsupported pgx query exec mode %q", raw)
	}
}

// Validate checks configuration invariants without exposing secret credentials.
func (c Config) Validate() error {
	if strings.TrimSpace(c.DatabaseURL) == "" {
		return errors.New("database: DATABASE_URL is required")
	}
	if _, err := url.Parse(c.DatabaseURL); err != nil {
		return fmt.Errorf("database: invalid DATABASE_URL: %w", err)
	}
	if c.DirectDatabaseURL != "" {
		if _, err := url.Parse(c.DirectDatabaseURL); err != nil {
			return fmt.Errorf("database: invalid DIRECT_DATABASE_URL: %w", err)
		}
	}
	if c.MaxConns <= 0 {
		return errors.New("database: MaxConns must be positive")
	}
	if c.MinConns < 0 {
		return errors.New("database: MinConns cannot be negative")
	}
	if c.MinConns > c.MaxConns {
		return errors.New("database: MinConns cannot exceed MaxConns")
	}
	if c.MaxConnLifetime <= 0 {
		return errors.New("database: MaxConnLifetime must be positive")
	}
	if c.MaxConnIdleTime <= 0 {
		return errors.New("database: MaxConnIdleTime must be positive")
	}
	if c.ConnectTimeout <= 0 {
		return errors.New("database: ConnectTimeout must be positive")
	}
	return nil
}

// RedactedURL strips userinfo credentials from a PostgreSQL DSN for safe logging.
func RedactedURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "<invalid-url>"
	}
	if u.User != nil {
		u.User = url.UserPassword(u.User.Username(), "REDACTED")
	}
	return u.String()
}
