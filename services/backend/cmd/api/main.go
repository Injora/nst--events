// Command api is the Phase A skeleton entrypoint for the NST-Events Go API server.
//
// Phase A Status: Foundation skeleton only. It does NOT connect to PostgreSQL,
// mount business routes, enforce authentication/RBAC, or serve production traffic.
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
		logger.Error("api skeleton exited with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.InfoContext(ctx, "nst-events api phase-a skeleton initialized (no routes or database active)")
	// Phase C will bind net/http.Server and graceful shutdown here.
	return nil
}
