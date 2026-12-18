package database

import (
	"context"
	"testing"
	"time"
)

func TestPoolInitializationErrorsAndNilShutdown(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Invalid config must fail before opening network connections.
	if _, err := NewAppPool(ctx, Config{}); err == nil {
		t.Fatal("expected NewAppPool error for empty config")
	}

	// Unreachable endpoint must fail with connect timeout and not leak.
	badCfg := DefaultConfig("postgresql://nst_app:wrong@127.0.0.1:1/nst_events?sslmode=disable", "")
	badCfg.ConnectTimeout = 200 * time.Millisecond
	if _, err := NewAppPool(ctx, badCfg); err == nil {
		t.Fatal("expected NewAppPool error for unreachable endpoint")
	}

	// Missing DirectDatabaseURL must fail cleanly.
	if _, err := NewDirectConn(ctx, DefaultConfig("postgresql://nst_app:pw@localhost:6432/nst_events", "")); err == nil {
		t.Fatal("expected NewDirectConn error when DirectDatabaseURL is empty")
	}

	// Unreachable DirectConn must fail cleanly.
	badDirect := DefaultConfig("postgresql://nst_app:pw@localhost:6432/nst_events", "postgresql://nst_app:pw@127.0.0.1:1/nst_events?sslmode=disable")
	badDirect.ConnectTimeout = 200 * time.Millisecond
	if _, err := NewDirectConn(ctx, badDirect); err == nil {
		t.Fatal("expected NewDirectConn error for unreachable endpoint")
	}

	// Nil Close must be safe.
	var nilPool *AppPool
	nilPool.Close()

	var nilDirect *DirectConn
	if err := nilDirect.Close(ctx); err != nil {
		t.Fatalf("nil DirectConn.Close() = %v, want nil", err)
	}
}
