package realtime

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
)

var (
	// ErrShuttingDown is returned when new SSE subscriptions are attempted during shutdown.
	ErrShuttingDown = errors.New("realtime: server is shutting down")
	// ErrTooManyConnections is returned when the configured SSE connection cap is reached.
	ErrTooManyConnections = errors.New("realtime: maximum concurrent SSE connections reached")
	// ErrTooManyUserConnections is returned when the per-user SSE connection cap is reached.
	ErrTooManyUserConnections = errors.New("realtime: maximum concurrent SSE connections per user reached")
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
	UserID     uuid.UUID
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

const defaultMaxConnectionsPerUser = 5

// Hub coordinates local SSE subscribers, reference-counted PG LISTEN channels,
// non-blocking bounded fan-out, and graceful shutdown.
type Hub struct {
	listener              ChannelListener
	metrics               *observability.Metrics
	maxPendingEvents      int
	maxConnections        int
	maxConnectionsPerUser int

	mu           sync.RWMutex
	channels     map[string]map[*Subscriber]struct{}
	userConns    map[uuid.UUID]int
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
		listener:              listener,
		metrics:               metrics,
		maxPendingEvents:      maxPendingEvents,
		maxConnections:        maxConnections,
		maxConnectionsPerUser: defaultMaxConnectionsPerUser,
		channels:              make(map[string]map[*Subscriber]struct{}),
		userConns:             make(map[uuid.UUID]int),
	}
}

// SetMaxConnectionsPerUser configures the per-user concurrent SSE connection cap (0 disables).
func (h *Hub) SetMaxConnectionsPerUser(n int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if n < 0 {
		n = 0
	}
	h.maxConnectionsPerUser = n
}

// SetListener attaches the ChannelListener (e.g., PGListener) before serving traffic.
func (h *Hub) SetListener(listener ChannelListener) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.listener = listener
}

// Subscribe registers a new subscriber on channel, issuing LISTEN on 0 -> 1 transitions.
func (h *Hub) Subscribe(ctx context.Context, channel string) (*Subscriber, error) {
	return h.SubscribeForUser(ctx, channel, uuid.Nil)
}

// SubscribeForUser registers a new subscriber on channel while enforcing per-user connection caps.
func (h *Hub) SubscribeForUser(ctx context.Context, channel string, userID uuid.UUID) (*Subscriber, error) {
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
	if userID != uuid.Nil && h.maxConnectionsPerUser > 0 && h.userConns[userID] >= h.maxConnectionsPerUser {
		h.mu.Unlock()
		return nil, ErrTooManyUserConnections
	}

	sub := &Subscriber{
		Channel:    channel,
		StreamType: streamType,
		UserID:     userID,
		ch:         make(chan Event, h.maxPendingEvents),
		done:       make(chan struct{}),
	}

	subs := h.channels[channel]
	firstSubscriber := len(subs) == 0
	if subs == nil {
		subs = make(map[*Subscriber]struct{})
		h.channels[channel] = subs
	}
	// Register subscriber BEFORE issuing LISTEN so notifications arriving immediately
	// after PostgreSQL executes LISTEN are never dropped before the subscriber is visible.
	subs[sub] = struct{}{}
	h.activeCount++
	if userID != uuid.Nil {
		h.userConns[userID]++
	}
	h.mu.Unlock()

	if firstSubscriber && h.listener != nil {
		if err := h.listener.Listen(ctx, channel); err != nil {
			h.mu.Lock()
			if curSubs := h.channels[channel]; curSubs != nil {
				if _, exists := curSubs[sub]; exists {
					delete(curSubs, sub)
					if h.activeCount > 0 {
						h.activeCount--
					}
					if userID != uuid.Nil {
						if c := h.userConns[userID]; c <= 1 {
							delete(h.userConns, userID)
						} else {
							h.userConns[userID] = c - 1
						}
					}
				}
				if len(curSubs) == 0 {
					delete(h.channels, channel)
				}
			}
			h.mu.Unlock()
			sub.closeSignal(false)
			return nil, err
		}
	}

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
	if sub.UserID != uuid.Nil {
		if c := h.userConns[sub.UserID]; c <= 1 {
			delete(h.userConns, sub.UserID)
		} else {
			h.userConns[sub.UserID] = c - 1
		}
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
