package realtime

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

// TestPGListener450ConcurrentSubscriptionsNoDeadlock reproduces the original H1
// deadlock where holding l.mu while sending to cmdCh (cap 64) permanently
// deadlocked when >64 concurrent subscriptions arrived and the consumer needed l.mu.
func TestPGListener450ConcurrentSubscriptionsNoDeadlock(t *testing.T) {
	l := NewPGListener("postgres://unused", nil, time.Second, nil, nil)
	l.connected.Store(true)
	l.SetCommandTimeout(3 * time.Second)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Simulate runOnce draining cmdCh and acquiring l.mu (which deadlocked in the original code).
	var consumerWG sync.WaitGroup
	consumerWG.Add(1)
	go func() {
		defer consumerWG.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case cmd := <-l.cmdCh:
				// Simulate what drainCommands does: briefly acquire l.mu!
				l.mu.Lock()
				_ = l.desiredChannels[cmd.channel]
				l.mu.Unlock()
				// Small delay to ensure cmdCh fills past capacity 64 under 450 goroutines.
				time.Sleep(100 * time.Microsecond)
				cmd.done <- nil
			}
		}
	}()

	const total = 450
	var wg sync.WaitGroup
	errs := make(chan error, total)

	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			subCtx, subCancel := context.WithTimeout(ctx, 5*time.Second)
			defer subCancel()
			ch := fmt.Sprintf("user_notifications_%d", idx)
			if err := l.Listen(subCtx, ch); err != nil {
				errs <- err
				return
			}
			if err := l.Unlisten(subCtx, ch); err != nil {
				errs <- err
			}
		}(i)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("deadlock detected: 450 concurrent Listen/Unlisten calls did not finish")
	}

	close(errs)
	for err := range errs {
		t.Fatalf("unexpected error during 450 concurrent subscriptions: %v", err)
	}

	if got := l.DesiredChannelCount(); got != 0 {
		t.Fatalf("expected 0 desired channels after unlisten, got %d", got)
	}

	cancel()
	consumerWG.Wait()
}

func TestPGListenerDuplicateChannelRefCounting(t *testing.T) {
	l := NewPGListener("postgres://unused", nil, time.Second, nil, nil)
	l.connected.Store(true)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var cmds []listenCmd
	var cmdMu sync.Mutex
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case cmd := <-l.cmdCh:
				cmdMu.Lock()
				cmds = append(cmds, cmd)
				cmdMu.Unlock()
				cmd.done <- nil
			}
		}
	}()

	if err := l.Listen(ctx, "events_live_1"); err != nil {
		t.Fatalf("first Listen: %v", err)
	}
	if err := l.Listen(ctx, "events_live_1"); err != nil {
		t.Fatalf("second Listen: %v", err)
	}

	// First Unlisten decrements refcount 2 -> 1 and must NOT unlisten.
	if err := l.Unlisten(ctx, "events_live_1"); err != nil {
		t.Fatalf("first Unlisten: %v", err)
	}
	if got := l.DesiredChannelCount(); got != 1 {
		t.Fatalf("expected channel to remain desired while 2nd subscriber active, got %d", got)
	}

	// Second Unlisten decrements refcount 1 -> 0 and removes channel.
	if err := l.Unlisten(ctx, "events_live_1"); err != nil {
		t.Fatalf("second Unlisten: %v", err)
	}
	if got := l.DesiredChannelCount(); got != 0 {
		t.Fatalf("expected 0 desired channels after last Unlisten, got %d", got)
	}
}

func TestPGListenerCommandTimeoutAndContextCancelAndRecovery(t *testing.T) {
	l := NewPGListener("postgres://unused", nil, time.Second, nil, nil)
	l.connected.Store(true)
	l.SetCommandTimeout(30 * time.Millisecond)

	// Fill cmdCh to capacity without a consumer to trigger timeout.
	for i := 0; i < cap(l.cmdCh); i++ {
		l.cmdCh <- listenCmd{channel: "fill", listen: true, done: make(chan error, 1)}
	}

	err := l.Listen(context.Background(), "timeout_chan")
	if !errors.Is(err, ErrListenerCommandTimeout) {
		t.Fatalf("expected ErrListenerCommandTimeout, got %v", err)
	}
	if got := l.DesiredChannelCount(); got != 0 {
		t.Fatalf("expected desiredChannels rollback on timeout, got %d", got)
	}

	// Context cancellation while cmdCh is full.
	cctx, ccancel := context.WithCancel(context.Background())
	ccancel()
	err = l.Listen(cctx, "cancel_chan")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	// Drain cmdCh and verify subsequent Listen recovers cleanly.
	for len(l.cmdCh) > 0 {
		<-l.cmdCh
	}
	go func() {
		cmd := <-l.cmdCh
		cmd.done <- nil
	}()
	if err := l.Listen(context.Background(), "recovered_chan"); err != nil {
		t.Fatalf("expected recovery Listen to succeed, got %v", err)
	}
}

func TestPGListenerHealthAndShutdown(t *testing.T) {
	l := NewPGListener("postgres://unused", nil, time.Second, nil, nil)
	if l.IsHealthy() {
		t.Fatal("expected IsHealthy=false before connecting")
	}
	l.connected.Store(true)
	if !l.IsHealthy() {
		t.Fatal("expected IsHealthy=true when connected")
	}
	l.permanentFailure.Store(true)
	if l.IsHealthy() {
		t.Fatal("expected IsHealthy=false on permanentFailure")
	}
	if err := l.Listen(context.Background(), "ch"); !errors.Is(err, ErrListenerUnavailable) {
		t.Fatalf("expected ErrListenerUnavailable after permanentFailure, got %v", err)
	}

	l2 := NewPGListener("postgres://unused", nil, time.Second, nil, nil)
	l2.connected.Store(true)
	l2.markStopped()
	if l2.IsHealthy() {
		t.Fatal("expected IsHealthy=false after markStopped")
	}
	if err := l2.Listen(context.Background(), "ch"); !errors.Is(err, ErrListenerUnavailable) {
		t.Fatalf("expected ErrListenerUnavailable after stop, got %v", err)
	}
}
