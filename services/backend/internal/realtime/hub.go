package realtime

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
)

var (
	// ErrShuttingDown is returned when new SSE subscriptions are attempted during shutdown.
	ErrShuttingDown = errors.New("realtime: server is shutting down")
	// ErrTooManyConnections is returned when the configured SSE connection cap is reached.
	ErrTooManyConnections = errors.New("realtime: maximum concurrent SSE connections reached")
)

// ChannelListener manages PostgreSQL LISTEN/UNLISTEN commands for channels.
type ChannelListener interface {
	Listen(ctx context.Context, channel string) error
	Unlisten(ctx context.Context, channel string) error
}

// Event represents a single SSE payload ready for fan-out.
type Event struct {
	ID      string
	RawJSON []byte
}

// Subscriber represents an active SSE client subscription with a bounded buffer.
type Subscriber struct {
	Channel    string
	StreamType string
	ch         chan Event
	done       chan struct{}
	closeOnce  sync.Once
	evicted    atomic.Bool
}

// Events returns the read-only bounded event channel for this subscriber.
func (s *Subscriber) Events() <-chan Event {
	return s.ch
}

// Done is closed when the subscriber is evicted or the server disconnects streams.
func (s *Subscriber) Done() <-chan struct{} {
	return s.done
}

// WasEvicted reports whether the subscriber was closed due to bounded buffer overflow.
func (s *Subscriber) WasEvicted() bool {
	return s.evicted.Load()
}

func (s *Subscriber) closeSignal(evicted bool) {
	if evicted {
		s.evicted.Store(true)
	}
	s.closeOnce.Do(func() {
		close(s.done)
	})
}

// Hub coordinates local SSE subscribers, reference-counted PG LISTEN channels,
// non-blocking bounded fan-out, and graceful shutdown.
type Hub struct {
	listener         ChannelListener
	metrics          *observability.Metrics
	maxPendingEvents int
	maxConnections   int

	mu           sync.RWMutex
	channels     map[string]map[*Subscriber]struct{}
	activeCount  int
	shuttingDown bool
}

// NewHub constructs a bounded real-time event hub.
func NewHub(
	listener ChannelListener,
	maxPendingEvents int,
	maxConnections int,
	metrics *observability.Metrics,
) *Hub {
	if maxPendingEvents <= 0 {
		maxPendingEvents = 32
	}
	if maxConnections < 0 {
		maxConnections = 0
	}
	return &Hub{
		listener:         listener,
		metrics:          metrics,
		maxPendingEvents: maxPendingEvents,
		maxConnections:   maxConnections,
		channels:         make(map[string]map[*Subscriber]struct{}),
	}
}

// SetListener attaches the ChannelListener (e.g., PGListener) before serving traffic.
func (h *Hub) SetListener(listener ChannelListener) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.listener = listener
}

// Subscribe registers a new subscriber on channel, issuing LISTEN on 0 -> 1 transitions.
func (h *Hub) Subscribe(ctx context.Context, channel string) (*Subscriber, error) {
	streamType := StreamTypeForChannel(channel)

	h.mu.Lock()
	if h.shuttingDown {
		h.mu.Unlock()
		return nil, ErrShuttingDown
	}
	if h.maxConnections > 0 && h.activeCount >= h.maxConnections {
		h.mu.Unlock()
		return nil, ErrTooManyConnections
	}

	subs := h.channels[channel]
	firstSubscriber := len(subs) == 0
	if firstSubscriber && h.listener != nil {
		// Release hub lock while issuing LISTEN, but reserve the channel entry so
		// concurrent subscribers serialize cleanly or share readiness.
		h.mu.Unlock()
		if err := h.listener.Listen(ctx, channel); err != nil {
			return nil, err
		}
		h.mu.Lock()
		if h.shuttingDown || (h.maxConnections > 0 && h.activeCount >= h.maxConnections) {
			noRemaining := len(h.channels[channel]) == 0
			h.mu.Unlock()
			if noRemaining && h.listener != nil {
				uCtx, uCancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
				_ = h.listener.Unlisten(uCtx, channel)
				uCancel()
			}
			if h.shuttingDown {
				return nil, ErrShuttingDown
			}
			return nil, ErrTooManyConnections
		}
		subs = h.channels[channel]
	}

	if subs == nil {
		subs = make(map[*Subscriber]struct{})
		h.channels[channel] = subs
	}

	sub := &Subscriber{
		Channel:    channel,
		StreamType: streamType,
		ch:         make(chan Event, h.maxPendingEvents),
		done:       make(chan struct{}),
	}
	subs[sub] = struct{}{}
	h.activeCount++
	h.mu.Unlock()

	if h.metrics != nil {
		h.metrics.SSEActiveConns.WithLabelValues(streamType).Inc()
		h.metrics.SSEConnectionsTotal.WithLabelValues(streamType, "opened").Inc()
	}

	return sub, nil
}

// Unsubscribe removes the subscriber and issues UNLISTEN on 1 -> 0 transitions.
func (h *Hub) Unsubscribe(sub *Subscriber) {
	if sub == nil {
		return
	}

	sub.closeSignal(false)

	h.mu.Lock()
	subs, ok := h.channels[sub.Channel]
	if !ok {
		h.mu.Unlock()
		return
	}
	if _, exists := subs[sub]; !exists {
		h.mu.Unlock()
		return
	}
	delete(subs, sub)
	if h.activeCount > 0 {
		h.activeCount--
	}
	shouldUnlisten := len(subs) == 0
	if shouldUnlisten {
		delete(h.channels, sub.Channel)
	}
	h.mu.Unlock()

	if h.metrics != nil {
		h.metrics.SSEActiveConns.WithLabelValues(sub.StreamType).Dec()
		h.metrics.SSEConnectionsTotal.WithLabelValues(sub.StreamType, "closed").Inc()
	}

	if shouldUnlisten && h.listener != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = h.listener.Unlisten(ctx, sub.Channel)
	}
}

// Publish fans out an event to all subscribers on channel without blocking.
// Slow subscribers whose bounded buffer is full are evicted immediately.
func (h *Hub) Publish(channel string, ev Event) {
	streamType := StreamTypeForChannel(channel)

	h.mu.RLock()
	subs := h.channels[channel]
	if len(subs) == 0 {
		h.mu.RUnlock()
		return
	}
	targets := make([]*Subscriber, 0, len(subs))
	for s := range subs {
		targets = append(targets, s)
	}
	h.mu.RUnlock()

	if h.metrics != nil {
		h.metrics.SSEEventsPublished.WithLabelValues(streamType).Inc()
	}

	for _, s := range targets {
		select {
		case <-s.done:
			continue
		default:
		}
		select {
		case s.ch <- ev:
		default:
			if h.metrics != nil {
				h.metrics.SSESubscriberOverflow.WithLabelValues(streamType).Inc()
			}
			s.closeSignal(true)
		}
	}
}

// DisconnectAll closes all active subscriber streams so EventSource clients reconnect and resync.
func (h *Hub) DisconnectAll() {
	h.mu.RLock()
	targets := make([]*Subscriber, 0, h.activeCount)
	for _, subs := range h.channels {
		for s := range subs {
			targets = append(targets, s)
		}
	}
	h.mu.RUnlock()

	for _, s := range targets {
		s.closeSignal(false)
	}
}

// Shutdown marks the hub as shutting down, rejecting new subscriptions and closing active streams.
func (h *Hub) Shutdown() {
	h.mu.Lock()
	h.shuttingDown = true
	h.mu.Unlock()
	h.DisconnectAll()
}

// ActiveSubscriberCount returns the current number of active subscribers for channel.
func (h *Hub) ActiveSubscriberCount(channel string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.channels[channel])
}

// TotalActiveConnections returns the total number of active SSE subscribers across all channels.
func (h *Hub) TotalActiveConnections() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.activeCount
}
