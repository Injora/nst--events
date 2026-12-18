//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"

	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
)

func requireEnv(t *testing.T, key string) string {
	t.Helper()
	val := os.Getenv(key)
	if val == "" {
		t.Fatalf("required integration env var %s is not set", key)
	}
	return val
}

func TestPgBouncerAndRLSMatrix(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	dbURL := requireEnv(t, "DATABASE_URL")
	directURL := requireEnv(t, "DIRECT_DATABASE_URL")
	adminURL := requireEnv(t, "ADMIN_DATABASE_URL")

	execMode, err := database.ParseQueryExecMode(os.Getenv("DB_QUERY_EXEC_MODE"))
	if err != nil {
		t.Fatalf("invalid DB_QUERY_EXEC_MODE: %v", err)
	}

	cfg := database.DefaultConfig(dbURL, directURL)
	cfg.QueryExecMode = execMode
	cfg.MaxConns = 8
	cfg.MinConns = 2

	appPool, err := database.NewAppPool(ctx, cfg)
	if err != nil {
		t.Fatalf("NewAppPool(mode=%v) failed: %v", execMode, err)
	}
	defer appPool.Close()

	directConn, err := database.NewDirectConn(ctx, cfg)
	if err != nil {
		t.Fatalf("NewDirectConn failed: %v", err)
	}
	defer func() {
		if cerr := directConn.Close(ctx); cerr != nil {
			t.Errorf("DirectConn.Close failed: %v", cerr)
		}
	}()

	hc := database.NewHealthChecker(appPool, directConn)
	if err := hc.Liveness(); err != nil {
		t.Fatalf("Liveness() = %v", err)
	}
	if err := hc.ReadinessAppPool(ctx); err != nil {
		t.Fatalf("ReadinessAppPool() = %v", err)
	}
	if err := hc.ReadinessDirectConn(ctx); err != nil {
		t.Fatalf("ReadinessDirectConn() = %v", err)
	}

	adminPool, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		t.Fatalf("admin pgxpool.New failed: %v", err)
	}
	t.Cleanup(adminPool.Close)

	// Verify application roles have NOBYPASSRLS and NOSUPERUSER.
	var bypassRLS, isSuper bool
	for _, roleName := range []string{"nst_app", "nst_worker"} {
		err := adminPool.QueryRow(ctx,
			"SELECT rolbypassrls, rolsuper FROM pg_roles WHERE rolname = $1",
			roleName,
		).Scan(&bypassRLS, &isSuper)
		if err != nil {
			t.Fatalf("query pg_roles for %s: %v", roleName, err)
		}
		if bypassRLS || isSuper {
			t.Fatalf("role %s has unsafe privileges: rolbypassrls=%v rolsuper=%v", roleName, bypassRLS, isSuper)
		}
	}

	// Seed two synthetic users + private notification rows as admin.
	userA := uuid.New()
	userB := uuid.New()
	notifA := uuid.New()
	notifB := uuid.New()

	_, err = adminPool.Exec(ctx, `
		INSERT INTO users (id, google_sub, email, full_name, global_role, updated_at)
		VALUES
			($1, $2, $3, 'Test User A', 'STUDENT', now()),
			($4, $5, $6, 'Test User B', 'STUDENT', now())
	`, userA, "sub-a-"+userA.String(), "a-"+userA.String()+"@adypu.edu.in",
		userB, "sub-b-"+userB.String(), "b-"+userB.String()+"@adypu.edu.in")
	if err != nil {
		t.Fatalf("seed users: %v", err)
	}
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanCancel()
		_, _ = adminPool.Exec(cleanCtx, "DELETE FROM notifications WHERE user_id IN ($1, $2)", userA, userB)
		_, _ = adminPool.Exec(cleanCtx, "DELETE FROM users WHERE id IN ($1, $2)", userA, userB)
	})

	_, err = adminPool.Exec(ctx, `
		INSERT INTO notifications (id, user_id, type, title, body, idempotency_key)
		VALUES
			($1, $2, 'EVENT_REMINDER', 'Only A', 'Secret A', $3),
			($4, $5, 'EVENT_REMINDER', 'Only B', 'Secret B', $6)
	`, notifA, userA, "idem-a-"+notifA.String(), notifB, userB, "idem-b-"+notifB.String())
	if err != nil {
		t.Fatalf("seed notifications: %v", err)
	}

	t.Run("sqlc_ping_and_rls_isolation", func(t *testing.T) {
		var gotA string
		err := database.WithUserContext(ctx, appPool, userA, func(q *sqlc.Queries) error {
			ok, err := q.Ping(ctx)
			if err != nil || ok != 1 {
				return fmt.Errorf("Ping() = %d, %w", ok, err)
			}
			uid, err := q.CurrentUserID(ctx)
			if err != nil {
				return err
			}
			gotA = uid
			u, err := q.GetUserByID(ctx, userA)
			if err != nil || u.ID != userA {
				return fmt.Errorf("GetUserByID(userA) failed: %w", err)
			}
			return nil
		})
		if err != nil || gotA != userA.String() {
			t.Fatalf("WithUserContext(userA) failed: got=%q err=%v", gotA, err)
		}

		// User A must see only User A's notification, never User B's.
		err = database.WithSystemTx(ctx, appPool, func(tx pgx.Tx, _ *sqlc.Queries) error {
			var uid string
			if err := tx.QueryRow(ctx, "SELECT COALESCE(NULLIF(current_setting('app.user_id', true), ''), '')").Scan(&uid); err != nil {
				return err
			}
			if uid != "" {
				return fmt.Errorf("app.user_id leaked after commit: got %q", uid)
			}
			var count int64
			if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM notifications WHERE id IN ($1, $2)", notifA, notifB).Scan(&count); err != nil {
				return err
			}
			if count != 0 {
				return fmt.Errorf("missing user context saw %d private notifications, want 0", count)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("post-commit / missing-context check failed: %v", err)
		}
	})

	t.Run("rollback_and_cancellation_cleanup", func(t *testing.T) {
		sentinel := errors.New("intentional rollback")
		err := database.WithUserContext(ctx, appPool, userA, func(_ *sqlc.Queries) error {
			return sentinel
		})
		if !errors.Is(err, sentinel) {
			t.Fatalf("expected sentinel error, got %v", err)
		}

		cancelCtx, cancelFn := context.WithCancel(ctx)
		err = database.WithUserContext(cancelCtx, appPool, userB, func(q *sqlc.Queries) error {
			cancelFn()
			_, qErr := q.Ping(cancelCtx)
			return qErr
		})
		if err == nil {
			t.Fatal("expected cancellation error")
		}

		// Verify app.user_id did not leak after rollback or cancellation.
		err = database.WithSystemTx(ctx, appPool, func(_ pgx.Tx, q *sqlc.Queries) error {
			uid, err := q.CurrentUserID(ctx)
			if err != nil {
				return err
			}
			if uid != "" {
				return fmt.Errorf("app.user_id leaked after rollback/cancel: %q", uid)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("cleanup verification failed: %v", err)
		}
	})

	t.Run("single_connection_reuse_and_concurrent_isolation", func(t *testing.T) {
		// Force MaxConns=1 to prove physical connection reuse across users never leaks context.
		singleCfg := cfg
		singleCfg.MaxConns = 1
		singleCfg.MinConns = 1
		singlePool, err := database.NewAppPool(ctx, singleCfg)
		if err != nil {
			t.Fatalf("NewAppPool(MaxConns=1) failed: %v", err)
		}
		defer singlePool.Close()

		g, gCtx := errgroup.WithContext(ctx)
		g.SetLimit(10)
		for i := 0; i < 30; i++ {
			targetUser := userA
			targetNotif := notifA
			forbiddenNotif := notifB
			if i%2 == 1 {
				targetUser = userB
				targetNotif = notifB
				forbiddenNotif = notifA
			}
			g.Go(func() error {
				return database.WithSystemTx(gCtx, singlePool, func(tx pgx.Tx, _ *sqlc.Queries) error {
					if _, err := tx.Exec(gCtx, "SELECT set_config('app.user_id', $1, true)", targetUser.String()); err != nil {
						return err
					}
					var visibleSelf, visibleOther int
					if err := tx.QueryRow(gCtx, "SELECT COUNT(*) FROM notifications WHERE id = $1", targetNotif).Scan(&visibleSelf); err != nil {
						return err
					}
					if err := tx.QueryRow(gCtx, "SELECT COUNT(*) FROM notifications WHERE id = $1", forbiddenNotif).Scan(&visibleOther); err != nil {
						return err
					}
					if visibleSelf != 1 || visibleOther != 0 {
						return fmt.Errorf("RLS isolation breach for %s: self=%d other=%d", targetUser, visibleSelf, visibleOther)
					}
					return nil
				})
			})
		}
		if err := g.Wait(); err != nil {
			t.Fatalf("concurrent connection reuse isolation failed: %v", err)
		}
	})

	t.Run("jsonb_postgis_rpc_and_sqlstate", func(t *testing.T) {
		err := database.WithSystemTx(ctx, appPool, func(tx pgx.Tx, q *sqlc.Queries) error {
			// JSONB parameter + decode (pass string so QueryExecModeExec does not encode []byte as bytea)
			payload := map[string]any{"device_id": "dev-1", "accuracy": 12.5}
			rawIn, _ := json.Marshal(payload)
			var rawOut []byte
			if err := tx.QueryRow(ctx, "SELECT $1::jsonb", string(rawIn)).Scan(&rawOut); err != nil {
				return fmt.Errorf("jsonb roundtrip: %w", err)
			}
			var decoded map[string]any
			if err := json.Unmarshal(rawOut, &decoded); err != nil || decoded["device_id"] != "dev-1" {
				return fmt.Errorf("jsonb decode mismatch: %s, %v", string(rawOut), err)
			}

			// PostGIS spatial query
			var within bool
			if err := tx.QueryRow(ctx,
				"SELECT ST_DWithin(ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography, $5)",
				73.8567, 18.5204, 73.8568, 18.5204, 100.0,
			).Scan(&within); err != nil {
				return fmt.Errorf("postgis ST_DWithin: %w", err)
			}
			if !within {
				return errors.New("expected PostGIS ST_DWithin to be true")
			}
			return nil
		})
		if err != nil {
			t.Fatalf("jsonb/postgis failed: %v", err)
		}

		// SECURITY DEFINER RPC + SQLSTATE error propagation (no user context -> U0001)
		// Run in its own tx because PostgreSQL aborts the tx on raised SQLSTATE.
		err = database.WithSystemTx(ctx, appPool, func(_ pgx.Tx, q *sqlc.Queries) error {
			_, rpcErr := q.RegisterEventRPC(ctx, uuid.New())
			return rpcErr
		})
		if err == nil {
			t.Fatal("expected RegisterEventRPC without user context to fail")
		}
		if mapped := database.MapError(err); mapped.Code != "UNAUTHORIZED" {
			t.Fatalf("expected UNAUTHORIZED (U0001), got %+v", mapped)
		}

		// With user context, unknown event ID should propagate U0032 (EVENT_NOT_FOUND).
		err = database.WithUserContext(ctx, appPool, userA, func(q *sqlc.Queries) error {
			_, rpcErr := q.RegisterEventRPC(ctx, uuid.New())
			return rpcErr
		})
		if err == nil {
			t.Fatal("expected RegisterEventRPC for missing event to fail")
		}
		if mapped := database.MapError(err); mapped.Code != "EVENT_NOT_FOUND" {
			t.Fatalf("expected EVENT_NOT_FOUND (U0032), got %+v", mapped)
		}
	})

	t.Run("pool_saturation_and_timeout_rollback", func(t *testing.T) {
		satCfg := cfg
		satCfg.MaxConns = 2
		satCfg.MinConns = 1
		satPool, err := database.NewAppPool(ctx, satCfg)
		if err != nil {
			t.Fatalf("NewAppPool(MaxConns=2) failed: %v", err)
		}
		defer satPool.Close()

		g, _ := errgroup.WithContext(ctx)
		g.SetLimit(8)
		for i := 0; i < 8; i++ {
			g.Go(func() error {
				opCtx, opCancel := context.WithTimeout(ctx, 2*time.Second)
				defer opCancel()
				return database.WithUserContext(opCtx, satPool, userA, func(q *sqlc.Queries) error {
					_, err := q.Ping(opCtx)
					return err
				})
			})
		}
		if err := g.Wait(); err != nil {
			t.Fatalf("pool saturation run failed: %v", err)
		}
	})

	t.Run("bounded_50_goroutines_with_user_context", func(t *testing.T) {
		g, gCtx := errgroup.WithContext(ctx)
		g.SetLimit(50)
		for i := 0; i < 50; i++ {
			uid := userA
			if i%2 == 1 {
				uid = userB
			}
			g.Go(func() error {
				return database.WithUserContextTx(gCtx, appPool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
					var gotUID string
					if err := tx.QueryRow(gCtx, "SELECT current_setting('app.user_id', true)").Scan(&gotUID); err != nil {
						return err
					}
					if gotUID != uid.String() {
						return fmt.Errorf("app.user_id mismatch: got %q, want %q", gotUID, uid.String())
					}
					_, err := q.Ping(gCtx)
					return err
				})
			})
		}
		if err := g.Wait(); err != nil {
			t.Fatalf("bounded 50-goroutine PgBouncer WithUserContextTx failed: %v", err)
		}
	})
}
