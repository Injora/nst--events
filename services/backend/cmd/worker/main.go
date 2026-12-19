// Command worker is the production Go background worker for NST-Events (Phase G).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
	"github.com/nst-sdc/nst--events/services/backend/internal/worker"
)

func main() {
	logger := observability.NewLogger(os.Stdout, slog.LevelInfo)
	if err := run(logger); err != nil {
		logger.Error("worker exited with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.LoadWorker()
	if err != nil {
		return err
	}
	logger.Info("loaded worker configuration", slog.Any("config", cfg))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	poolCfg, err := pgxpool.ParseConfig(database.SanitizeDatabaseURL(cfg.WorkerDatabaseURL))
	if err != nil {
		return fmt.Errorf("parse WORKER_DATABASE_URL: %w", err)
	}
	poolCfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeExec
	poolCfg.MaxConns = 10

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return fmt.Errorf("create worker db pool: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping worker database: %w", err)
	}

	w := worker.New(cfg, pool, logger)
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           w.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	srvErrCh := make(chan error, 1)
	go func() {
		logger.Info("worker HTTP server listening", slog.Int("port", cfg.Port))
		if sErr := srv.ListenAndServe(); sErr != nil && !errors.Is(sErr, http.ErrServerClosed) {
			srvErrCh <- sErr
		}
		close(srvErrCh)
	}()

	loopCtx, loopCancel := context.WithCancel(context.Background())
	defer loopCancel()
	loopDone := make(chan struct{})
	go func() {
		w.Run(loopCtx)
		close(loopDone)
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received; draining worker")
	case sErr := <-srvErrCh:
		if sErr != nil {
			loopCancel()
			_ = w.Shutdown(cfg.WorkerShutdownTimeout)
			return sErr
		}
	}

	// 1. Mark shutting down & stop claiming new jobs.
	w.Shutdown(cfg.WorkerShutdownTimeout)
	// 2. Cancel poll/sweep context and wait for Run loop exit.
	loopCancel()
	<-loopDone

	// 3. Gracefully shut down HTTP server.
	httpShutdownCtx, httpCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer httpCancel()
	if err := srv.Shutdown(httpShutdownCtx); err != nil {
		logger.Warn("worker HTTP server shutdown error", slog.String("error", err.Error()))
	}
	return nil
}
