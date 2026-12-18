package database

import (
	"context"
	"errors"
	"testing"
)

type stubPinger struct {
	err error
}

func (s stubPinger) Ping(_ context.Context) error {
	return s.err
}

func TestHealthChecker(t *testing.T) {
	ctx := context.Background()

	hc := NewHealthChecker(stubPinger{}, stubPinger{})
	if err := hc.Liveness(); err != nil {
		t.Fatalf("Liveness() = %v, want nil", err)
	}
	if err := hc.ReadinessAppPool(ctx); err != nil {
		t.Fatalf("ReadinessAppPool() = %v, want nil", err)
	}
	if err := hc.ReadinessDirectConn(ctx); err != nil {
		t.Fatalf("ReadinessDirectConn() = %v, want nil", err)
	}

	uninit := NewHealthChecker(nil, nil)
	if err := uninit.ReadinessAppPool(ctx); err == nil {
		t.Fatal("expected error for nil AppPool")
	}
	if err := uninit.ReadinessDirectConn(ctx); err == nil {
		t.Fatal("expected error for nil DirectConn")
	}

	failing := NewHealthChecker(stubPinger{err: errors.New("down")}, stubPinger{err: errors.New("down")})
	if err := failing.ReadinessAppPool(ctx); err == nil {
		t.Fatal("expected error for failing AppPool")
	}
	if err := failing.ReadinessDirectConn(ctx); err == nil {
		t.Fatal("expected error for failing DirectConn")
	}
}
