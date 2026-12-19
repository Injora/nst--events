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
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
)

var (
	// ErrListenerUnavailable is returned when a channel subscription is requested
	// while the direct PostgreSQL LISTEN connection is unavailable.
	ErrListenerUnavailable = errors.New("realtime: postgres listener unavailable")

	// ErrListenerCommandTimeout is returned when a LISTEN/UNLISTEN command cannot be
	// queued or acknowledged within the configured command timeout.
	ErrListenerCommandTimeout = errors.New("realtime: postgres listener command timed out")
)

const defaultCommandTimeout = 5 * time.Second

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
	cmdTimeout time.Duration

	mu              sync.Mutex
	desiredChannels map[string]int
	waitCancel      context.CancelFunc

	cmdCh    chan listenCmd
	stopCh   chan struct{}
	stopOnce sync.Once

	connected        atomic.Bool
	hadFirstConnect  atomic.Bool
	stopped          atomic.Bool
	permanentFailure atomic.Bool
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
		cmdTimeout:      defaultCommandTimeout,
		desiredChannels: make(map[string]int),
		cmdCh:           make(chan listenCmd, 64),
		stopCh:          make(chan struct{}),
	}
}

// SetCommandTimeout overrides the per-command queue/execution timeout (primarily for tests).
func (l *PGListener) SetCommandTimeout(d time.Duration) {
	if d > 0 {
		l.cmdTimeout = d
	}
}

// IsConnected reports whether the direct PostgreSQL LISTEN connection is active.
func (l *PGListener) IsConnected() bool {
	return l.connected.Load()
}

// IsHealthy reports whether the listener is healthy for readiness checks.
// Returns false if the listener has stopped or suffered a permanent failure,
// or if a configured directDSN is currently disconnected after startup.
func (l *PGListener) IsHealthy() bool {
	if l.directDSN == "" {
		return true
	}
	if l.stopped.Load() || l.permanentFailure.Load() {
		return false
	}
	return l.connected.Load()
}

// DesiredChannelCount returns the number of channels with at least one subscriber.
func (l *PGListener) DesiredChannelCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.desiredChannels)
}

// Listen registers a channel subscriber (ref-counted) and issues LISTEN "<channel>"
// on the active direct connection when transitioning 0 -> 1.
func (l *PGListener) Listen(ctx context.Context, channel string) error {
	return l.sendCmd(ctx, channel, true)
}

// Unlisten removes a channel subscriber (ref-counted) and issues UNLISTEN "<channel>"
// when transitioning 1 -> 0 on an active connection.
func (l *PGListener) Unlisten(ctx context.Context, channel string) error {
	return l.sendCmd(ctx, channel, false)
}

func (l *PGListener) sendCmd(ctx context.Context, channel string, listen bool) error {
	if l.stopped.Load() || l.permanentFailure.Load() {
		if listen {
			return ErrListenerUnavailable
		}
		return nil
	}

	l.mu.Lock()
	if listen {
		if !l.connected.Load() {
			l.mu.Unlock()
			return ErrListenerUnavailable
		}
		l.desiredChannels[channel]++
	} else {
		count := l.desiredChannels[channel]
		if count > 1 {
			l.desiredChannels[channel] = count - 1
			l.mu.Unlock()
			return nil
		}
		delete(l.desiredChannels, channel)
		if !l.connected.Load() {
			l.mu.Unlock()
			return nil
		}
	}
	l.mu.Unlock()

	cmd := listenCmd{
		channel: channel,
		listen:  listen,
		done:    make(chan error, 1),
	}

	timeout := l.cmdTimeout
	if timeout <= 0 {
		timeout = defaultCommandTimeout
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	// Never hold l.mu while sending on l.cmdCh; otherwise a full cmdCh blocks
	// callers holding l.mu while runOnce needs l.mu to progress.
	select {
	case l.cmdCh <- cmd:
	case <-ctx.Done():
		l.rollbackListen(channel, listen)
		return ctx.Err()
	case <-l.stopCh:
		l.rollbackListen(channel, listen)
		if listen {
			return ErrListenerUnavailable
		}
		return nil
	case <-timer.C:
		l.rollbackListen(channel, listen)
		return ErrListenerCommandTimeout
	}

	l.wakeWait()

	select {
	case err := <-cmd.done:
		if err != nil && listen {
			l.rollbackListen(channel, true)
		}
		return err
	case <-ctx.Done():
		l.rollbackListen(channel, listen)
		return ctx.Err()
	case <-l.stopCh:
		l.rollbackListen(channel, listen)
		if listen {
			return ErrListenerUnavailable
		}
		return nil
	case <-timer.C:
		l.rollbackListen(channel, listen)
		return ErrListenerCommandTimeout
	}
}

func (l *PGListener) rollbackListen(channel string, listen bool) {
	if !listen {
		return
	}
	l.mu.Lock()
	if count := l.desiredChannels[channel]; count <= 1 {
		delete(l.desiredChannels, channel)
	} else {
		l.desiredChannels[channel] = count - 1
	}
	l.mu.Unlock()
}

func (l *PGListener) wakeWait() {
	l.mu.Lock()
	cancel := l.waitCancel
	l.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (l *PGListener) markStopped() {
	l.stopped.Store(true)
	l.connected.Store(false)
	l.stopOnce.Do(func() {
		close(l.stopCh)
	})
}

// Run maintains the direct PostgreSQL LISTEN connection until ctx is cancelled.
func (l *PGListener) Run(ctx context.Context) {
	defer l.markStopped()

	if l.directDSN == "" {
		<-ctx.Done()
		return
	}

	backoff := 500 * time.Millisecond
	for ctx.Err() == nil {
		panicked, err := l.runOnceSafe(ctx)
		if panicked {
			l.permanentFailure.Store(true)
			if l.metrics != nil {
				l.metrics.SSENotificationErrors.WithLabelValues("listener_panic").Inc()
			}
			if l.logger != nil {
				l.logger.ErrorContext(ctx, "sse pg listener panicked; marking realtime unhealthy", slog.String("error", err.Error()))
			}
			return
		}
		if err != nil && ctx.Err() == nil {
			if l.metrics != nil {
				l.metrics.SSENotificationErrors.WithLabelValues("connection_lost").Inc()
			}
			if l.logger != nil {
				l.logger.WarnContext(ctx, "sse pg listener disconnected; will reconnect", slog.String("error", err.Error()))
			}
		} else if err == nil {
			backoff = 500 * time.Millisecond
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

func (l *PGListener) runOnceSafe(ctx context.Context) (panicked bool, err error) {
	defer func() {
		if r := recover(); r != nil {
			panicked = true
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return false, l.runOnce(ctx)
}

func (l *PGListener) runOnce(ctx context.Context) error {
	conn, err := pgx.Connect(ctx, database.SanitizeDatabaseURL(l.directDSN))
	if err != nil {
		return err
	}

	activeChannels := make(map[string]bool)

	l.mu.Lock()
	channels := make([]string, 0, len(l.desiredChannels))
	for ch, count := range l.desiredChannels {
		if count > 0 {
			channels = append(channels, ch)
		}
	}
	l.mu.Unlock()

	for _, ch := range channels {
		if _, execErr := conn.Exec(ctx, fmt.Sprintf(`LISTEN %s`, pgx.Identifier{ch}.Sanitize())); execErr != nil {
			closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
			_ = conn.Close(closeCtx)
			cancel()
			return fmt.Errorf("restore listen %s: %w", ch, execErr)
		}
		activeChannels[ch] = true
	}

	l.connected.Store(true)
	if l.hadFirstConnect.Swap(true) && l.logger != nil {
		l.logger.InfoContext(ctx, "sse pg listener reconnected", slog.Int("restored_channels", len(channels)))
	}

	defer func() {
		l.connected.Store(false)
		l.mu.Lock()
		l.waitCancel = nil
		l.mu.Unlock()

		// Drain any pending commands queued during teardown without holding l.mu.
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
		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		_ = conn.Close(closeCtx)
		cancel()

		if ctx.Err() == nil && l.sink != nil {
			// Signal active streams to close cleanly so EventSource clients reconnect and resync.
			l.sink.DisconnectAll()
		}
	}()

	for {
		if err := l.drainCommands(ctx, conn, activeChannels); err != nil {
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

func (l *PGListener) drainCommands(ctx context.Context, conn *pgx.Conn, activeChannels map[string]bool) error {
	for {
		select {
		case cmd := <-l.cmdCh:
			l.mu.Lock()
			desired := l.desiredChannels[cmd.channel] > 0
			l.mu.Unlock()

			if desired {
				if activeChannels[cmd.channel] {
					cmd.done <- nil
					continue
				}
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
				activeChannels[cmd.channel] = true
				cmd.done <- nil
			} else {
				if !activeChannels[cmd.channel] {
					cmd.done <- nil
					continue
				}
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
				delete(activeChannels, cmd.channel)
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
