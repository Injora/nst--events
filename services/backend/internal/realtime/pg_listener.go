package realtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
)

// ErrListenerUnavailable is returned when a channel subscription is requested
// while the direct PostgreSQL LISTEN connection is unavailable.
var ErrListenerUnavailable = errors.New("realtime: postgres listener unavailable")

// EventSink receives PostgreSQL notifications and disconnect signals.
type EventSink interface {
	Publish(channel string, ev Event)
	DisconnectAll()
}

type listenCmd struct {
	channel string
	listen  bool
	done    chan error
}

// PGListener maintains a dedicated direct PostgreSQL connection (DEC-09) for
// dynamic LISTEN/UNLISTEN channel subscriptions across API replicas.
// All pgx.Conn operations are owned exclusively by the runOnce goroutine to
// prevent concurrent access races with WaitForNotification.
type PGListener struct {
	directDSN  string
	sink       EventSink
	logger     *slog.Logger
	metrics    *observability.Metrics
	maxBackoff time.Duration

	mu              sync.Mutex
	desiredChannels map[string]struct{}
	cmdCh           chan listenCmd
	waitCancel      context.CancelFunc

	connected       atomic.Bool
	hadFirstConnect atomic.Bool
}

// NewPGListener constructs a direct-connection PostgreSQL LISTEN/NOTIFY listener.
func NewPGListener(
	directDSN string,
	sink EventSink,
	maxBackoff time.Duration,
	logger *slog.Logger,
	metrics *observability.Metrics,
) *PGListener {
	if maxBackoff <= 0 {
		maxBackoff = 30 * time.Second
	}
	return &PGListener{
		directDSN:       directDSN,
		sink:            sink,
		logger:          logger,
		metrics:         metrics,
		maxBackoff:      maxBackoff,
		desiredChannels: make(map[string]struct{}),
		cmdCh:           make(chan listenCmd, 64),
	}
}

// IsConnected reports whether the direct PostgreSQL LISTEN connection is active.
func (l *PGListener) IsConnected() bool {
	return l.connected.Load()
}

// Listen registers a channel and issues LISTEN "<channel>" on the active direct connection.
func (l *PGListener) Listen(ctx context.Context, channel string) error {
	return l.sendCmd(ctx, channel, true)
}

// Unlisten removes a channel and issues UNLISTEN "<channel>" if the connection is active.
func (l *PGListener) Unlisten(ctx context.Context, channel string) error {
	return l.sendCmd(ctx, channel, false)
}

func (l *PGListener) sendCmd(ctx context.Context, channel string, listen bool) error {
	l.mu.Lock()
	if listen {
		if _, exists := l.desiredChannels[channel]; exists {
			l.mu.Unlock()
			return nil
		}
		if !l.connected.Load() {
			l.mu.Unlock()
			return ErrListenerUnavailable
		}
	} else {
		delete(l.desiredChannels, channel)
		if !l.connected.Load() {
			l.mu.Unlock()
			return nil
		}
	}

	cmd := listenCmd{
		channel: channel,
		listen:  listen,
		done:    make(chan error, 1),
	}
	l.cmdCh <- cmd
	if l.waitCancel != nil {
		l.waitCancel()
	}
	l.mu.Unlock()

	select {
	case err := <-cmd.done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Run maintains the direct PostgreSQL LISTEN connection until ctx is cancelled.
func (l *PGListener) Run(ctx context.Context) {
	if l.directDSN == "" {
		<-ctx.Done()
		return
	}

	backoff := 500 * time.Millisecond
	for ctx.Err() == nil {
		if err := l.runOnce(ctx); err != nil && ctx.Err() == nil {
			if l.metrics != nil {
				l.metrics.SSENotificationErrors.WithLabelValues("connection_lost").Inc()
			}
			if l.logger != nil {
				l.logger.WarnContext(ctx, "sse pg listener disconnected; will reconnect", slog.String("error", err.Error()))
			}
		}
		if ctx.Err() != nil {
			break
		}
		if l.metrics != nil {
			l.metrics.SSEListenerReconnects.Inc()
		}
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if backoff < l.maxBackoff {
			backoff *= 2
			if backoff > l.maxBackoff {
				backoff = l.maxBackoff
			}
		}
	}
}

func (l *PGListener) runOnce(ctx context.Context) error {
	conn, err := pgx.Connect(ctx, l.directDSN)
	if err != nil {
		return err
	}

	l.mu.Lock()
	channels := make([]string, 0, len(l.desiredChannels))
	for ch := range l.desiredChannels {
		channels = append(channels, ch)
	}
	l.mu.Unlock()

	for _, ch := range channels {
		if _, execErr := conn.Exec(ctx, fmt.Sprintf(`LISTEN %s`, pgx.Identifier{ch}.Sanitize())); execErr != nil {
			closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
			_ = conn.Close(closeCtx)
			cancel()
			return fmt.Errorf("restore listen %s: %w", ch, execErr)
		}
	}

	l.connected.Store(true)
	if l.hadFirstConnect.Swap(true) && l.logger != nil {
		l.logger.InfoContext(ctx, "sse pg listener reconnected", slog.Int("restored_channels", len(channels)))
	}

	defer func() {
		l.connected.Store(false)
		l.mu.Lock()
		l.waitCancel = nil
		// Fail any pending commands queued during teardown.
		for {
			select {
			case cmd := <-l.cmdCh:
				if cmd.listen {
					cmd.done <- ErrListenerUnavailable
				} else {
					cmd.done <- nil
				}
			default:
				goto drained
			}
		}
	drained:
		l.mu.Unlock()

		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		_ = conn.Close(closeCtx)
		cancel()

		if ctx.Err() == nil && l.sink != nil {
			// Signal active streams to close cleanly so EventSource clients reconnect and resync.
			l.sink.DisconnectAll()
		}
	}()

	for {
		if err := l.drainCommands(ctx, conn); err != nil {
			return err
		}

		waitCtx, waitCancel := context.WithCancel(ctx)
		l.mu.Lock()
		l.waitCancel = waitCancel
		l.mu.Unlock()

		notif, err := conn.WaitForNotification(waitCtx)
		waitCancel()

		l.mu.Lock()
		l.waitCancel = nil
		l.mu.Unlock()

		if err != nil {
			// If waitCtx was cancelled only to wake for a queued LISTEN/UNLISTEN command,
			// and the parent ctx is still alive, process the command and continue waiting.
			if ctx.Err() == nil && errors.Is(err, context.Canceled) {
				continue
			}
			return err
		}
		l.dispatchNotification(notif)
	}
}

func (l *PGListener) drainCommands(ctx context.Context, conn *pgx.Conn) error {
	for {
		select {
		case cmd := <-l.cmdCh:
			if cmd.listen {
				_, execErr := conn.Exec(ctx, fmt.Sprintf(`LISTEN %s`, pgx.Identifier{cmd.channel}.Sanitize()))
				if execErr != nil {
					if l.metrics != nil {
						l.metrics.SSENotificationErrors.WithLabelValues("listen_failed").Inc()
					}
					cmd.done <- fmt.Errorf("listen %s: %w", cmd.channel, execErr)
					if ctx.Err() != nil {
						return ctx.Err()
					}
					continue
				}
				l.mu.Lock()
				l.desiredChannels[cmd.channel] = struct{}{}
				l.mu.Unlock()
				cmd.done <- nil
			} else {
				_, execErr := conn.Exec(ctx, fmt.Sprintf(`UNLISTEN %s`, pgx.Identifier{cmd.channel}.Sanitize()))
				if execErr != nil {
					if l.metrics != nil {
						l.metrics.SSENotificationErrors.WithLabelValues("unlisten_failed").Inc()
					}
					cmd.done <- fmt.Errorf("unlisten %s: %w", cmd.channel, execErr)
					if ctx.Err() != nil {
						return ctx.Err()
					}
					continue
				}
				cmd.done <- nil
			}
		default:
			return nil
		}
	}
}

func (l *PGListener) dispatchNotification(notif *pgconn.Notification) {
	if notif == nil || notif.Channel == "" || l.sink == nil {
		return
	}
	ev := parseNotificationPayload(notif.Payload)
	l.sink.Publish(notif.Channel, ev)
}

func parseNotificationPayload(raw string) Event {
	if raw == "" {
		return Event{RawJSON: []byte("{}")}
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		fallback, _ := json.Marshal(map[string]string{"raw": raw})
		return Event{RawJSON: fallback}
	}
	var eventID string
	if idVal, ok := obj["notification_id"].(string); ok && idVal != "" {
		eventID = idVal
	} else if notifMap, ok := obj["notification"].(map[string]any); ok {
		if idVal, ok := notifMap["id"].(string); ok && idVal != "" {
			eventID = idVal
		}
	}
	return Event{
		ID:      eventID,
		RawJSON: []byte(raw),
	}
}
