// Command api is the NST-Events Go API server entrypoint.
//
// Phase C Status: Core HTTP infrastructure, middleware pipeline, config validation,
// Prometheus /metrics, /health, /ready, AppPool integration, DEC-05 per-replica
// fixed-window rate limiting with LISTEN/NOTIFY + reconnect reload, and graceful
// shutdown are active. Business routes and OAuth/RBAC (Phase D) are not yet mounted.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/server"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/tekron"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
	"github.com/nst-sdc/nst--events/services/backend/internal/realtime"
)

type appRateLimitRepo struct {
	pool *database.AppPool
}

func (r appRateLimitRepo) LoadSettings(ctx context.Context) ([]middleware.RateLimitSettingRow, error) {
	rows, err := r.pool.LoadRateLimitSettings(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]middleware.RateLimitSettingRow, len(rows))
	for i, row := range rows {
		out[i] = middleware.RateLimitSettingRow{
			Bucket:   row.Bucket,
			MaxTotal: row.MaxTotal,
			Enabled:  row.Enabled,
		}
	}
	return out, nil
}

func (r appRateLimitRepo) LoadActiveOverrides(ctx context.Context) ([]middleware.RateLimitOverrideRow, error) {
	rows, err := r.pool.LoadActiveRateLimitOverrides(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]middleware.RateLimitOverrideRow, len(rows))
	for i, row := range rows {
		out[i] = middleware.RateLimitOverrideRow{
			SubjectType: row.SubjectType,
			Subject:     row.Subject,
			Mode:        row.Mode,
			CustomMax:   row.CustomMax,
			ExpiresAt:   row.ExpiresAt,
			Reason:      row.Reason,
		}
	}
	return out, nil
}

func main() {
	logger := observability.NewLogger(os.Stdout, slog.LevelInfo)
	if err := run(logger); err != nil {
		logger.Error("api exited with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	logger.InfoContext(ctx, "configuration validated", slog.Any("config", cfg))

	dbCfg := database.DefaultConfig(cfg.DatabaseURL, cfg.DirectDatabaseURL)
	if cfg.DBMaxConns > 0 {
		dbCfg.MaxConns = cfg.DBMaxConns
	}
	if rawMode := os.Getenv("DB_QUERY_EXEC_MODE"); rawMode != "" {
		mode, parseErr := database.ParseQueryExecMode(rawMode)
		if parseErr != nil {
			return fmt.Errorf("parse DB_QUERY_EXEC_MODE: %w", parseErr)
		}
		dbCfg.QueryExecMode = mode
	}

	appPool, err := database.NewAppPool(ctx, dbCfg)
	if err != nil {
		return fmt.Errorf("connect AppPool: %w", err)
	}

	rlCache := middleware.NewRateLimitSettingsCache(
		appRateLimitRepo{pool: appPool},
		middleware.RateLimitDefaults{
			Replicas:          cfg.RateLimitReplicas,
			UserMax:           cfg.RateLimitUserMax,
			UnauthMax:         cfg.RateLimitUnauthMax,
			FallbackPollEvery: 60 * time.Second,
		},
		logger,
	)
	if reloadErr := rlCache.Reload(ctx); reloadErr != nil {
		logger.WarnContext(ctx, "initial rate-limit settings reload failed; using env defaults", slog.String("error", reloadErr.Error()))
	}

	var bgWG sync.WaitGroup
	bgWG.Add(1)
	go func() {
		defer bgWG.Done()
		rlCache.RunSyncLoop(ctx, cfg.DirectDatabaseURL)
	}()

	metrics := observability.NewMetrics()
	metrics.RegisterPoolStats(func() observability.PoolStatSnapshot {
		st := appPool.Stat()
		if st == nil {
			return observability.PoolStatSnapshot{}
		}
		return observability.PoolStatSnapshot{
			TotalConns:           st.TotalConns(),
			AcquiredConns:        st.AcquiredConns(),
			IdleConns:            st.IdleConns(),
			MaxConns:             st.MaxConns(),
			AcquireCount:         st.AcquireCount(),
			AcquireDurationSec:   st.AcquireDuration().Seconds(),
			EmptyAcquireCount:    st.EmptyAcquireCount(),
			CanceledAcquireCount: st.CanceledAcquireCount(),
		}
	})
	sseHub := realtime.NewHub(nil, cfg.SSEMaxPendingEvents, cfg.SSEMaxConnections, metrics)
	sseHub.SetMaxConnectionsPerUser(cfg.SSEMaxConnectionsPerUser)
	pgListener := realtime.NewPGListener(cfg.DirectDatabaseURL, sseHub, cfg.SSEReconnectMaxBackoff, logger, metrics)
	sseHub.SetListener(pgListener)
	bgWG.Add(1)
	go func() {
		defer bgWG.Done()
		pgListener.Run(ctx)
	}()
	// Close active SSE streams immediately when shutdown begins so http.Server.Shutdown does not block.
	bgWG.Add(1)
	go func() {
		defer bgWG.Done()
		<-ctx.Done()
		sseHub.Shutdown()
	}()

	jwtSvc, err := auth.NewJWTServiceWithConfig(cfg.JWTSecret, auth.JWTConfig{
		Issuer:                cfg.JWTIssuer,
		Audience:              cfg.JWTAudience,
		AllowLegacyIssuerless: cfg.JWTAllowLegacyIssuerless,
		LegacyIssuerlessUntil: cfg.JWTLegacyIssuerlessUntil,
	})
	if err != nil {
		appPool.Close()
		return fmt.Errorf("init jwt service: %w", err)
	}

	rateLimiter := middleware.NewMemoryRateLimiter(
		cfg.NodeEnv,
		time.Duration(cfg.RateLimitWindowSeconds)*time.Second,
		rlCache,
		metrics,
		nil,
	)
	rateLimiter.SetRequestUserExtractor(func(r *http.Request) (*http.Request, string) {
		tok := middleware.TokenFromRequest(r, false)
		if tok == "" {
			return r, ""
		}
		claims, vErr := jwtSvc.Verify(tok)
		if vErr != nil {
			return r, ""
		}
		return r.WithContext(auth.WithVerifiedClaims(r.Context(), tok, claims)), claims.UserID.String()
	})
	rateLimiter.StartEvictionLoop(ctx, time.Minute)
	googleClient := auth.NewGoogleOIDCClient(cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleCallbackURL)
	telemetry := auth.NewTelemetryLogger(appPool, cfg.AuthEventsIPPepper, cfg.CampusCIDRBlocks, logger)
	authSvc := auth.NewService(cfg, appPool, jwtSvc, googleClient, telemetry, logger)

	tekronMailer := tekron.NewMailer(appPool, cfg, logger)
	bgWG.Add(1)
	go func() {
		defer bgWG.Done()
		tekronMailer.Run(ctx)
	}()

	health := database.NewHealthChecker(appPool, nil)
	deps := server.RouterDeps{
		Config:  cfg,
		Logger:  logger,
		Metrics: metrics,
		Health:  health,
		RealtimeHealth: func() error {
			if !pgListener.IsHealthy() {
				return realtime.ErrListenerUnavailable
			}
			return nil
		},
		RateLimiter: rateLimiter,
		Pool:        appPool,
		AuthService: authSvc,
		SSEHub:      sseHub,

		TekronMailer: tekronMailer,
	}
	if err := server.ValidateRouterDeps(deps); err != nil {
		appPool.Close()
		return err
	}
	router := server.NewRouter(deps)

	addr := fmt.Sprintf(":%d", cfg.Port)
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		appPool.Close()
		return fmt.Errorf("listen %s: %w", addr, err)
	}

	srv := server.NewHTTPServer(addr, router)
	logger.InfoContext(ctx, "nst-events go api listening", slog.String("addr", addr))

	return server.ServeWithGracefulShutdown(ctx, srv, ln, logger, func(context.Context) {
		stop()
		bgWG.Wait()
		telemetry.Wait()
		appPool.Close()
		logger.Info("database AppPool and rate-limit sync loop closed")
	})
}
