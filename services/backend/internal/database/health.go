package database

import (
	"context"
	"errors"
)

// Pinger abstracts database readiness checks so health helpers are testable without live sockets.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthChecker separates process liveness from AppPool and DirectConn readiness.
type HealthChecker struct {
	appPool    Pinger
	directConn Pinger
}

// NewHealthChecker constructs a HealthChecker for database readiness probes.
func NewHealthChecker(appPool, directConn Pinger) *HealthChecker {
	return &HealthChecker{
		appPool:    appPool,
		directConn: directConn,
	}
}

// Liveness reports process health without executing a database query.
func (h *HealthChecker) Liveness() error {
	return nil
}

// ReadinessAppPool verifies pooled PgBouncer connectivity.
func (h *HealthChecker) ReadinessAppPool(ctx context.Context) error {
	if h == nil || h.appPool == nil {
		return errors.New("database: AppPool is not configured")
	}
	return h.appPool.Ping(ctx)
}

// ReadinessDirectConn verifies direct PostgreSQL connectivity (when configured).
func (h *HealthChecker) ReadinessDirectConn(ctx context.Context) error {
	if h == nil || h.directConn == nil {
		return errors.New("database: DirectConn is not configured")
	}
	return h.directConn.Ping(ctx)
}
