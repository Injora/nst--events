package database

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AppPool manages pooled PostgreSQL connections routed through PgBouncer (transaction mode).
// Authenticated callers must access it exclusively via WithUserContext so every query runs
// inside a transaction with transaction-local app.user_id set.
type AppPool struct {
	pool          *pgxpool.Pool
	queryExecMode pgx.QueryExecMode
}

// SanitizeDatabaseURL strips Prisma-only query parameters (such as "schema")
// that PostgreSQL rejects as unrecognized startup configuration parameters in pgx.
func SanitizeDatabaseURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.RawQuery == "" {
		return raw
	}
	q := parsed.Query()
	if !q.Has("schema") {
		return raw
	}
	q.Del("schema")
	parsed.RawQuery = q.Encode()
	return parsed.String()
}

// NewAppPool validates cfg, creates a pgxpool.Pool configured for PgBouncer transaction pooling,
// and verifies startup connectivity with Ping.
func NewAppPool(ctx context.Context, cfg Config) (*AppPool, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	poolCfg, err := pgxpool.ParseConfig(SanitizeDatabaseURL(cfg.DatabaseURL))
	if err != nil {
		return nil, fmt.Errorf("database: parse DATABASE_URL (%s): %w", RedactedURL(cfg.DatabaseURL), err)
	}

	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns
	poolCfg.MaxConnLifetime = cfg.MaxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolCfg.ConnConfig.ConnectTimeout = cfg.ConnectTimeout
	poolCfg.ConnConfig.DefaultQueryExecMode = cfg.QueryExecMode
	// Both PgBouncer modes encode parameters without server-provided type OIDs.
	poolCfg.AfterConnect = func(_ context.Context, conn *pgx.Conn) error {
		conn.TypeMap().RegisterDefaultPgType([]uuid.UUID(nil), "_uuid")
		return nil
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("database: create AppPool (%s): %w", RedactedURL(cfg.DatabaseURL), err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database: ping AppPool (%s): %w", RedactedURL(cfg.DatabaseURL), err)
	}

	return &AppPool{
		pool:          pool,
		queryExecMode: cfg.QueryExecMode,
	}, nil
}

// Ping verifies AppPool connectivity to PostgreSQL/PgBouncer.
func (p *AppPool) Ping(ctx context.Context) error {
	if p == nil || p.pool == nil {
		return errors.New("database: AppPool is not initialized")
	}
	return p.pool.Ping(ctx)
}

// Stat returns the current pgxpool statistics, or nil if uninitialized.
func (p *AppPool) Stat() *pgxpool.Stat {
	if p == nil || p.pool == nil {
		return nil
	}
	return p.pool.Stat()
}

// QueryExecMode returns the active pgx.QueryExecMode configured on AppPool.
func (p *AppPool) QueryExecMode() pgx.QueryExecMode {
	return p.queryExecMode
}

// Close releases all pooled connections cleanly.
func (p *AppPool) Close() {
	if p != nil && p.pool != nil {
		p.pool.Close()
	}
}

// DirectConn manages a dedicated direct PostgreSQL connection bypassing PgBouncer.
// Reserved for session-level operations such as LISTEN/NOTIFY in Phase H (DEC-09).
type DirectConn struct {
	conn *pgx.Conn
}

// NewDirectConn opens a direct PostgreSQL connection using cfg.DirectDatabaseURL and verifies Ping.
func NewDirectConn(ctx context.Context, cfg Config) (*DirectConn, error) {
	if strings.TrimSpace(cfg.DirectDatabaseURL) == "" {
		return nil, errors.New("database: DIRECT_DATABASE_URL is required for DirectConn")
	}
	if cfg.ConnectTimeout <= 0 {
		cfg.ConnectTimeout = DefaultConnectTimeout
	}

	connCfg, err := pgx.ParseConfig(SanitizeDatabaseURL(cfg.DirectDatabaseURL))
	if err != nil {
		return nil, fmt.Errorf("database: parse DIRECT_DATABASE_URL (%s): %w", RedactedURL(cfg.DirectDatabaseURL), err)
	}
	connCfg.ConnectTimeout = cfg.ConnectTimeout

	connCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()

	conn, err := pgx.ConnectConfig(connCtx, connCfg)
	if err != nil {
		return nil, fmt.Errorf("database: connect DirectConn (%s): %w", RedactedURL(cfg.DirectDatabaseURL), err)
	}

	if err := conn.Ping(connCtx); err != nil {
		closeCtx, closeCancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer closeCancel()
		_ = conn.Close(closeCtx)
		return nil, fmt.Errorf("database: ping DirectConn (%s): %w", RedactedURL(cfg.DirectDatabaseURL), err)
	}

	return &DirectConn{conn: conn}, nil
}

// Ping verifies direct PostgreSQL connectivity.
func (d *DirectConn) Ping(ctx context.Context) error {
	if d == nil || d.conn == nil {
		return errors.New("database: DirectConn is not initialized")
	}
	return d.conn.Ping(ctx)
}

// Close closes the direct PostgreSQL connection cleanly.
func (d *DirectConn) Close(ctx context.Context) error {
	if d == nil || d.conn == nil {
		return nil
	}
	closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	return d.conn.Close(closeCtx)
}
