//go:build integration

package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

type pgRateLimitRepo struct {
	pool *database.AppPool
}

func (r pgRateLimitRepo) LoadSettings(ctx context.Context) ([]middleware.RateLimitSettingRow, error) {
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

func (r pgRateLimitRepo) LoadActiveOverrides(ctx context.Context) ([]middleware.RateLimitOverrideRow, error) {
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

// TestRateLimitSettingsDisconnectReconnectReload verifies DEC-05 recovery:
// 1. Instance loads startup settings and listens on rate_limit_changed.
// 2. Listener disconnects from PostgreSQL.
// 3. rate_limit_settings changes and pg_notify('rate_limit_changed') fires while disconnected.
// 4. Listener reconnects and immediately reloads authoritative settings without relying on missed notifications.
func TestRateLimitSettingsDisconnectReconnectReload(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	directURL := os.Getenv("DIRECT_DATABASE_URL")
	adminURL := os.Getenv("ADMIN_DATABASE_URL")
	if dbURL == "" || directURL == "" || adminURL == "" {
		t.Skip("DATABASE_URL, DIRECT_DATABASE_URL, and ADMIN_DATABASE_URL must be set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	cfg := database.DefaultConfig(dbURL, directURL)
	appPool, err := database.NewAppPool(ctx, cfg)
	if err != nil {
		t.Fatalf("NewAppPool: %v", err)
	}
	defer appPool.Close()

	adminConn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("admin connect: %v", err)
	}
	defer func() { _ = adminConn.Close(context.Background()) }()

	// Clean up test row afterwards
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		_, _ = adminConn.Exec(cleanCtx, `DELETE FROM rate_limit_settings WHERE bucket = 'user'`)
	})

	_, err = adminConn.Exec(ctx, `
		INSERT INTO rate_limit_settings (bucket, max_total, enabled)
		VALUES ('user', 1200, true)
		ON CONFLICT (bucket) DO UPDATE SET max_total = EXCLUDED.max_total, enabled = EXCLUDED.enabled
	`)
	if err != nil {
		t.Fatalf("seed rate_limit_settings: %v", err)
	}

	cache := middleware.NewRateLimitSettingsCache(
		pgRateLimitRepo{pool: appPool},
		middleware.RateLimitDefaults{Replicas: 6, FallbackPollEvery: 10 * time.Minute},
		nil,
	)

	// Phase 1: Start sync loop, verify startup load (1200 / 6 = 200)
	loopCtx1, cancel1 := context.WithCancel(ctx)
	done1 := make(chan struct{})
	go func() {
		defer close(done1)
		cache.RunSyncLoop(loopCtx1, directURL)
	}()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if q := cache.ResolveQuota(middleware.BucketUser, "u1", ""); q.Max == 200 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if q := cache.ResolveQuota(middleware.BucketUser, "u1", ""); q.Max != 200 {
		cancel1()
		<-done1
		t.Fatalf("expected initial reloaded quota 200, got %+v", q)
	}

	// Phase 2: Disconnect listener
	cancel1()
	<-done1

	// Phase 3: Mutate DB and send notification while listener is disconnected
	_, err = adminConn.Exec(ctx, `UPDATE rate_limit_settings SET max_total = 3600 WHERE bucket = 'user'`)
	if err != nil {
		t.Fatalf("update rate_limit_settings: %v", err)
	}
	_, err = adminConn.Exec(ctx, `SELECT pg_notify('rate_limit_changed', '{"bucket":"user"}')`)
	if err != nil {
		t.Fatalf("pg_notify: %v", err)
	}

	// Phase 4: Reconnect listener -> must immediately reload authoritative value (3600 / 6 = 600)
	loopCtx2, cancel2 := context.WithCancel(ctx)
	done2 := make(chan struct{})
	go func() {
		defer close(done2)
		cache.RunSyncLoop(loopCtx2, directURL)
	}()
	defer func() {
		cancel2()
		<-done2
	}()

	deadline2 := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline2) {
		if q := cache.ResolveQuota(middleware.BucketUser, "u1", ""); q.Max == 600 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("expected immediate reload on reconnect to max=600, got %+v", cache.ResolveQuota(middleware.BucketUser, "u1", ""))
}
