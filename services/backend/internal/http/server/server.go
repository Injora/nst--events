package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

const (
	// DefaultReadHeaderTimeout protects against slowloris header attacks.
	DefaultReadHeaderTimeout = 5 * time.Second
	// DefaultIdleTimeout stays above Traefik's idle pool timeout to prevent 502 races.
	DefaultIdleTimeout = 90 * time.Second
	// DefaultMaxHeaderBytes caps request headers at 64 KiB.
	DefaultMaxHeaderBytes = 64 << 10
	// DefaultShutdownTimeout bounds graceful shutdown draining.
	DefaultShutdownTimeout = 10 * time.Second
)

// NewHTTPServer constructs the hardened net/http.Server with SSE-safe global timeouts.
func NewHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: DefaultReadHeaderTimeout,
		ReadTimeout:       0,
		WriteTimeout:      0,
		IdleTimeout:       DefaultIdleTimeout,
		MaxHeaderBytes:    DefaultMaxHeaderBytes,
	}
}

// ServeWithGracefulShutdown serves on the provided listener until ctx is cancelled,
// then gracefully drains in-flight requests and runs cleanup.
func ServeWithGracefulShutdown(
	ctx context.Context,
	srv *http.Server,
	ln net.Listener,
	logger *slog.Logger,
	cleanup func(context.Context),
) error {
	errCh := make(chan error, 1)
	go func() {
		err := srv.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		if cleanup != nil {
			cleanup(ctx)
		}
		if err != nil {
			return fmt.Errorf("server: serve failed: %w", err)
		}
		return nil
	case <-ctx.Done():
		if logger != nil {
			logger.Info("received shutdown signal, draining HTTP server")
		}
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), DefaultShutdownTimeout)
		defer cancel()

		shutdownErr := srv.Shutdown(shutdownCtx)
		if cleanup != nil {
			cleanup(shutdownCtx)
		}
		serveErr := <-errCh
		if shutdownErr != nil {
			return fmt.Errorf("server: graceful shutdown failed: %w", shutdownErr)
		}
		if serveErr != nil {
			return fmt.Errorf("server: serve failed during shutdown: %w", serveErr)
		}
		return nil
	}
}
