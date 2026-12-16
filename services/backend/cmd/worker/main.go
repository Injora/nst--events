// Command worker is the Phase A skeleton entrypoint for the NST-Events Go background worker.
//
// Phase A Status: Foundation skeleton only. It does NOT connect to PostgreSQL,
// poll notification_jobs, send Expo push notifications, or serve production traffic.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
)

func main() {
	logger := observability.NewLogger(os.Stdout, slog.LevelInfo)
	if err := run(logger); err != nil {
		logger.Error("worker skeleton exited with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.InfoContext(ctx, "nst-events worker phase-a skeleton initialized (no queue polling active)")
	// Phase G will start the notification_jobs poller and health/metrics server here.
	return nil
}
