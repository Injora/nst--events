package realtime

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
)

type fakeListener struct {
	mu       sync.Mutex
	listened map[string]int
	unlist   map[string]int
	err      error
}

func newFakeListener() *fakeListener {
	return &fakeListener{
		listened: make(map[string]int),
		unlist:   make(map[string]int),
	}
}

func (f *fakeListener) Listen(_ context.Context, channel string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.listened[channel]++
	return nil
}

func (f *fakeListener) Unlisten(_ context.Context, channel string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.unlist[channel]++
	return nil
}

func TestChannelHelpers(t *testing.T) {
	id := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	evCh := BuildEventChannel(id)
	if evCh != "event_11111111-2222-3333-4444-555555555555_live" {
		t.Fatalf("unexpected event channel: %s", evCh)
	}
	if got := StreamTypeForChannel(evCh); got != StreamTypeEventLive {
		t.Fatalf("expected %s, got %s", StreamTypeEventLive, got)
	}

	uCh := BuildUserNotificationChannel(id)
	if uCh != "user_11111111-2222-3333-4444-555555555555_notifications_live" {
		t.Fatalf("unexpected user channel: %s", uCh)
	}
	if got := StreamTypeForChannel(uCh); got != StreamTypeNotificationsLive {
		t.Fatalf("expected %s, got %s", StreamTypeNotificationsLive, got)
	}
}

func TestHubRefCountingAndIsolation(t *testing.T) {
	fl := newFakeListener()
	m := observability.NewMetrics()
	hub := NewHub(fl, 8, 10, m)

	ctx := context.Background()
	ch := BuildEventChannel(uuid.New())

	sub1, err := hub.Subscribe(ctx, ch)
	if err != nil {
		t.Fatalf("sub1 failed: %v", err)
	}
	sub2, err := hub.Subscribe(ctx, ch)
	if err != nil {
		t.Fatalf("sub2 failed: %v", err)
	}

	if fl.listened[ch] != 1 {
		t.Fatalf("expected Listen called once, got %d", fl.listened[ch])
	}
	if hub.ActiveSubscriberCount(ch) != 2 {
		t.Fatalf("expected 2 subscribers, got %d", hub.ActiveSubscriberCount(ch))
	}

	hub.Publish(ch, Event{ID: "e1", RawJSON: []byte(`{"type":"registration_count"}`)})

	for i, s := range []*Subscriber{sub1, sub2} {
		select {
		case ev := <-s.Events():
			if ev.ID != "e1" {
				t.Fatalf("sub%d expected e1, got %s", i+1, ev.ID)
			}
		case <-time.After(time.Second):
			t.Fatalf("sub%d timed out waiting for event", i+1)
		}
	}

	hub.Unsubscribe(sub1)
	if fl.unlist[ch] != 0 {
		t.Fatalf("expected Unlisten not called while sub2 remains, got %d", fl.unlist[ch])
	}
	if hub.ActiveSubscriberCount(ch) != 1 {
		t.Fatalf("expected 1 subscriber remaining, got %d", hub.ActiveSubscriberCount(ch))
	}

	hub.Unsubscribe(sub2)
	if fl.unlist[ch] != 1 {
		t.Fatalf("expected Unlisten called once when last subscriber leaves, got %d", fl.unlist[ch])
	}
	if hub.TotalActiveConnections() != 0 {
		t.Fatalf("expected 0 active connections, got %d", hub.TotalActiveConnections())
	}
}

func TestHubSlowSubscriberBackpressureAndMaxConnections(t *testing.T) {
	fl := newFakeListener()
	m := observability.NewMetrics()
	hub := NewHub(fl, 2, 2, m)

	ctx := context.Background()
	ch := BuildUserNotificationChannel(uuid.New())

	slow, err := hub.Subscribe(ctx, ch)
	if err != nil {
		t.Fatalf("slow subscribe: %v", err)
	}
	fast, err := hub.Subscribe(ctx, ch)
	if err != nil {
		t.Fatalf("fast subscribe: %v", err)
	}

	if _, capErr := hub.Subscribe(ctx, ch); !errors.Is(capErr, ErrTooManyConnections) {
		t.Fatalf("expected ErrTooManyConnections, got %v", capErr)
	}

	// Publish 5 events in lockstep with fast draining so fast never overflows,
	// while slow never reads and is deterministically evicted after buffer=2 fills.
	for i := range 5 {
		hub.Publish(ch, Event{ID: string(rune('a' + i)), RawJSON: []byte(`{"ok":true}`)})
		select {
		case <-fast.Events():
		case <-time.After(time.Second):
			t.Fatalf("fast subscriber timed out on event %d", i)
		}
	}

	select {
	case <-slow.Done():
		if !slow.WasEvicted() {
			t.Fatalf("expected slow subscriber WasEvicted() == true")
		}
	case <-time.After(time.Second):
		t.Fatalf("expected slow subscriber to be evicted on overflow")
	}

	hub.Unsubscribe(slow)
	hub.Unsubscribe(fast)

	hub.Shutdown()
	if _, sErr := hub.Subscribe(ctx, ch); !errors.Is(sErr, ErrShuttingDown) {
		t.Fatalf("expected ErrShuttingDown after Shutdown, got %v", sErr)
	}
}

func TestParseNotificationPayload(t *testing.T) {
	ev := parseNotificationPayload(`{"type":"NOTIFICATION_CREATED","notification":{"id":"n-123"}}`)
	if ev.ID != "n-123" {
		t.Fatalf("expected id n-123, got %q", ev.ID)
	}

	ev2 := parseNotificationPayload(`{"type":"NOTIFICATION_READ","notification_id":"n-456"}`)
	if ev2.ID != "n-456" {
		t.Fatalf("expected id n-456, got %q", ev2.ID)
	}

	evBad := parseNotificationPayload(`not-json`)
	if string(evBad.RawJSON) != `{"raw":"not-json"}` {
		t.Fatalf("unexpected fallback JSON: %s", string(evBad.RawJSON))
	}
}

func BenchmarkHubPublish(b *testing.B) {
	hub := NewHub(nil, 1024, 100, nil)
	ctx := context.Background()
	ch := "event_bench_live"
	sub, err := hub.Subscribe(ctx, ch)
	if err != nil {
		b.Fatalf("Subscribe: %v", err)
	}
	defer hub.Unsubscribe(sub)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-sub.Events():
			case <-sub.Done():
				return
			}
		}
	}()

	ev := Event{ID: "evt-1", RawJSON: []byte(`{"type":"REGISTRATION_COUNT_CHANGED","count":42}`)}
	b.ReportAllocs()
	for b.Loop() {
		hub.Publish(ch, ev)
	}
	hub.Shutdown()
	<-done
}
