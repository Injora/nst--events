package worker

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/worker/expo"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"golang.org/x/sync/errgroup"
)

// Worker coordinates notification_jobs polling, Expo delivery, maintenance sweeps, and health/metrics HTTP endpoints.
type Worker struct {
	cfg        config.WorkerConfig
	pool       *pgxpool.Pool
	expoClient *expo.Client
	metrics    *Metrics
	logger     *slog.Logger

	initialized  atomic.Bool
	shuttingDown atomic.Bool
	dbFailures   atomic.Int32

	batchMu sync.Mutex
	batchWg sync.WaitGroup
}

// New constructs a Worker with bounded concurrency and an isolated Prometheus registry.
func New(cfg config.WorkerConfig, pool *pgxpool.Pool, logger *slog.Logger) *Worker {
	return &Worker{
		cfg:        cfg,
		pool:       pool,
		expoClient: expo.NewClient(cfg.ExpoBaseURL, cfg.ExpoAccessToken, cfg.ExpoRequestTimeout, cfg.ExpoMaxBatchSize),
		metrics:    NewMetrics(),
		logger:     logger,
	}
}

func (w *Worker) queries() *sqlc.Queries {
	return sqlc.New(w.pool)
}

func (w *Worker) withTx(ctx context.Context, fn func(pgx.Tx, *sqlc.Queries) error) error {
	if w.pool == nil {
		return errors.New("worker: database pool is not initialized")
	}
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	if err := fn(tx, sqlc.New(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

// SetInitialized marks startup complete for /ready.
func (w *Worker) SetInitialized(v bool) {
	w.initialized.Store(v)
}

// Run executes the polling loop, periodic sweeps, and 15s queue-depth metric refresh until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) {
	w.initialized.Store(true)
	w.RefreshQueueDepth(ctx)

	depthTicker := time.NewTicker(15 * time.Second)
	defer depthTicker.Stop()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-depthTicker.C:
				w.RefreshQueueDepth(ctx)
			}
		}
	}()

	var lastAuthRet, lastNotifRet time.Time
	for {
		if ctx.Err() != nil || w.shuttingDown.Load() {
			return
		}
		if err := w.ProcessBatch(ctx); err != nil {
			failures := w.dbFailures.Add(1)
			if w.logger != nil {
				if failures >= 5 {
					w.logger.ErrorContext(ctx, "WORKER_DB_UNREACHABLE: consecutive batch failures", slog.Int("consecutive_failures", int(failures)), slog.String("error", err.Error()))
				} else {
					w.logger.WarnContext(ctx, "worker batch failed", slog.Int("consecutive_failures", int(failures)), slog.String("error", err.Error()))
				}
			}
		} else {
			w.dbFailures.Store(0)
		}

		if ctx.Err() == nil && !w.shuttingDown.Load() {
			w.runMaintenanceSweeps(ctx, &lastAuthRet, &lastNotifRet)
		}

		wait := w.cfg.WorkerPollInterval
		if f := w.dbFailures.Load(); f > 0 {
			wait = min(wait*time.Duration(1<<min(f, 4)), 60*time.Second)
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (w *Worker) runMaintenanceSweeps(ctx context.Context, lastAuthRet, lastNotifRet *time.Time) {
	if _, err := RunFormReleaseSweep(ctx, w.withTx, w.logger); err != nil && w.logger != nil && ctx.Err() == nil {
		w.logger.WarnContext(ctx, "form release sweep failed", slog.String("error", err.Error()))
	}
	if _, err := RunRateLimitOverridesPurge(ctx, w.queries()); err != nil && w.logger != nil && ctx.Err() == nil {
		w.logger.WarnContext(ctx, "rate limit overrides purge failed", slog.String("error", err.Error()))
	}
	now := time.Now()
	if lastAuthRet.IsZero() || now.Sub(*lastAuthRet) >= w.cfg.AuthEventsRetentionInterval {
		if _, err := RunAuthEventsRetention(ctx, w.queries(), w.cfg.AuthEventsRetentionDays); err != nil && w.logger != nil && ctx.Err() == nil {
			w.logger.WarnContext(ctx, "auth events retention failed", slog.String("error", err.Error()))
		} else {
			*lastAuthRet = now
		}
	}
	if lastNotifRet.IsZero() || now.Sub(*lastNotifRet) >= w.cfg.NotificationJobsRetentionIntv {
		if _, err := RunNotificationJobsRetention(ctx, w.queries(), w.cfg.NotificationJobsRetentionDays, w.cfg.NotificationJobsPurgeBatchSize); err != nil && w.logger != nil && ctx.Err() == nil {
			w.logger.WarnContext(ctx, "notification jobs retention failed", slog.String("error", err.Error()))
		} else {
			*lastNotifRet = now
		}
	}
}

// ProcessBatch atomically claims up to WorkerBatchSize jobs via FOR UPDATE SKIP LOCKED and dispatches them with bounded concurrency.
func (w *Worker) ProcessBatch(ctx context.Context) error {
	if w.shuttingDown.Load() || ctx.Err() != nil {
		return nil
	}
	w.batchMu.Lock()
	w.batchWg.Add(1)
	w.batchMu.Unlock()
	defer w.batchWg.Done()

	claimCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var claimed []sqlc.ClaimNotificationJobsRow
	if err := w.withTx(claimCtx, func(_ pgx.Tx, q *sqlc.Queries) error {
		rows, err := q.ClaimNotificationJobs(claimCtx, int32(w.cfg.WorkerBatchSize))
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		processingIDs := make([]string, 0, len(rows))
		receiptIDs := make([]string, 0, len(rows))
		for _, r := range rows {
			if r.Status == "WAITING_FOR_RECEIPTS" {
				receiptIDs = append(receiptIDs, r.ID.String())
			} else {
				processingIDs = append(processingIDs, r.ID.String())
			}
		}
		if len(processingIDs) > 0 {
			if err := q.MarkNotificationJobsProcessing(claimCtx, processingIDs); err != nil {
				return err
			}
		}
		if len(receiptIDs) > 0 {
			if err := q.MarkReceiptJobsLocked(claimCtx, receiptIDs); err != nil {
				return err
			}
		}
		claimed = rows
		return nil
	}); err != nil {
		return err
	}

	if len(claimed) == 0 {
		return nil
	}

	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(w.cfg.WorkerConcurrency)
	for _, row := range claimed {
		g.Go(func() error {
			w.dispatchRow(gCtx, row)
			return nil
		})
	}
	return g.Wait()
}

func (w *Worker) dispatchRow(ctx context.Context, row sqlc.ClaimNotificationJobsRow) {
	defer func() {
		if rec := recover(); rec != nil {
			w.metrics.JobsProcessedTotal.WithLabelValues("PANIC", "unknown").Inc()
			if w.logger != nil {
				w.logger.ErrorContext(ctx, "worker job panic recovered",
					slog.String("job_id", row.ID.String()),
					slog.Any("panic", rec),
				)
			}
			_ = w.handleTransientError(ctx, claimedJob{
				ID:           row.ID,
				Status:       row.Status,
				AttemptCount: row.AttemptCount,
				MaxAttempts:  row.MaxAttempts,
				Payload:      jobPayload{JobType: "SEND_PUSH"},
			}, fmt.Sprintf("job panic: %v", rec))
		}
	}()

	job, err := decodeClaimedJob(row)
	if err != nil {
		_ = w.handleDeadLetter(ctx, claimedJob{ID: row.ID, Payload: jobPayload{JobType: "unknown"}}, "Malformed payload: "+err.Error())
		return
	}
	// Older SQL producers enqueue only the recipient and notification IDs.
	if job.NotificationID != nil && (job.Payload.JobType == "" || (job.Payload.JobType == "SEND_PUSH" && job.Payload.NotificationType == "")) {
		err := w.pool.QueryRow(ctx, "SELECT title,body,type::text,metadata FROM notifications WHERE id=$1 AND user_id=$2", *job.NotificationID, job.UserUUID).Scan(&job.Payload.Title, &job.Payload.Body, &job.Payload.NotificationType, &job.Payload.Metadata)
		if err != nil {
			if retryErr := w.handleTransientError(ctx, job, "load notification: "+err.Error()); retryErr != nil && w.logger != nil {
				w.logger.ErrorContext(ctx, "retry notification lookup", "error", retryErr)
			}
			return
		}
		job.Payload.JobType = "SEND_PUSH"
	}
	if job.Payload.JobType != "SEND_PUSH" {
		w.metrics.JobsProcessedTotal.WithLabelValues("FAILED", job.Payload.JobType).Inc()
		_ = w.handlePermanentError(ctx, job, "Unknown job_type: "+job.Payload.JobType)
		return
	}

	start := time.Now()
	defer func() {
		w.metrics.ProcessingDuration.WithLabelValues(job.Payload.JobType).Observe(time.Since(start).Seconds())
	}()

	var execErr error
	switch job.Status {
	case "PENDING", "RETRY_PENDING", "PROCESSING":
		execErr = w.executePush(ctx, job)
	case "WAITING_FOR_RECEIPTS":
		execErr = w.executeReceiptPolling(ctx, job)
	default:
		execErr = w.handlePermanentError(ctx, job, "Invalid status "+job.Status+" for SEND_PUSH")
	}
	if execErr != nil && w.logger != nil && !errors.Is(execErr, context.Canceled) {
		w.logger.ErrorContext(ctx, "job dispatch failed", slog.String("job_id", job.ID.String()), slog.String("error", execErr.Error()))
	}
}

// RefreshQueueDepth updates nst_queue_depth gauges from notification_jobs.
func (w *Worker) RefreshQueueDepth(ctx context.Context) {
	if w.pool == nil {
		return
	}
	rows, err := w.queries().GetNotificationQueueDepth(ctx)
	if err != nil {
		return
	}
	w.metrics.QueueDepth.Reset()
	for _, r := range rows {
		w.metrics.QueueDepth.WithLabelValues(r.Status).Set(float64(r.Count))
	}
}

// Shutdown marks the worker as shutting down and waits for active jobs within WORKER_SHUTDOWN_TIMEOUT_MS.
func (w *Worker) Shutdown(timeout time.Duration) bool {
	w.shuttingDown.Store(true)
	done := make(chan struct{})
	go func() {
		w.batchWg.Wait()
		close(done)
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

// Handler returns the HTTP handler for /health, /ready, and /metrics on port 3002.
func (w *Worker) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(rw http.ResponseWriter, _ *http.Request) {
		writeJSON(rw, http.StatusOK, map[string]any{
			"status":    "ok",
			"timestamp": time.Now().UTC().Format(time.RFC3339Nano),
		})
	})
	mux.HandleFunc("GET /ready", func(rw http.ResponseWriter, r *http.Request) {
		dbHealthy := w.pool != nil && w.pool.Ping(r.Context()) == nil
		dbStatus := "disconnected"
		if dbHealthy {
			dbStatus = "connected"
		}
		ready := w.initialized.Load() && dbHealthy && !w.shuttingDown.Load()
		code := http.StatusOK
		statusStr := "ok"
		if !ready {
			code = http.StatusServiceUnavailable
			statusStr = "error"
		}
		writeJSON(rw, code, map[string]any{
			"status":        statusStr,
			"database":      dbStatus,
			"shutting_down": w.shuttingDown.Load(),
			"initialized":   w.initialized.Load(),
			"timestamp":     time.Now().UTC().Format(time.RFC3339Nano),
		})
	})

	promHandler := promhttp.HandlerFor(w.metrics.Registry, promhttp.HandlerOpts{})
	mux.HandleFunc("GET /metrics", func(rw http.ResponseWriter, r *http.Request) {
		if w.cfg.NodeEnv == "production" && w.cfg.MetricsToken == "" {
			writeJSON(rw, http.StatusServiceUnavailable, map[string]string{"error": "Metrics endpoint not configured"})
			return
		}
		if w.cfg.MetricsToken != "" {
			authHdr := r.Header.Get("Authorization")
			provided := ""
			if strings.HasPrefix(authHdr, "Bearer ") {
				provided = strings.TrimSpace(strings.TrimPrefix(authHdr, "Bearer "))
			}
			if len(provided) == 0 || subtle.ConstantTimeCompare([]byte(provided), []byte(w.cfg.MetricsToken)) != 1 {
				writeJSON(rw, http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
				return
			}
		}
		promHandler.ServeHTTP(rw, r)
	})
	return mux
}

func writeJSON(rw http.ResponseWriter, code int, v any) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(code)
	_ = json.NewEncoder(rw).Encode(v)
}
