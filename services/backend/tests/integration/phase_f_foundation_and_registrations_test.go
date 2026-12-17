//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/server"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/notifications"
)

func TestPhaseFOfflineSyncPrivilegeRevocationAndMarkExecutable(t *testing.T) {
	ctx, appPool, adminPool, _, _, _ := setupPhaseDTestEnv(t)

	// 1. Inspect pg_proc ACLs, ownership, and routine_privileges (no SET ROLE PUBLIC).
	for _, fn := range []string{"sync_offline_attendance", "sync_offline_attendance_v9"} {
		var owner, acl string
		err := adminPool.QueryRow(ctx, `
			SELECT r.rolname, COALESCE(p.proacl::text, '')
			FROM pg_proc p
			JOIN pg_namespace n ON n.oid = p.pronamespace
			JOIN pg_roles r ON r.oid = p.proowner
			WHERE n.nspname = 'public' AND p.proname = $1
		`, fn).Scan(&owner, &acl)
		if err != nil {
			t.Fatalf("inspect pg_proc %s: %v", fn, err)
		}
		if owner != "postgres" {
			t.Fatalf("%s owner = %q, want postgres", fn, owner)
		}
		if strings.Contains(acl, "{=X/") || strings.Contains(acl, ",=X/") || strings.Contains(acl, "nst_app=") || strings.Contains(acl, "nst_worker=") {
			t.Fatalf("%s unexpected EXECUTE in proacl: %s", fn, acl)
		}

		var grantCount int
		if err := adminPool.QueryRow(ctx, `
			SELECT COUNT(*)::int
			FROM information_schema.routine_privileges
			WHERE routine_schema = 'public'
			  AND routine_name = $1
			  AND privilege_type = 'EXECUTE'
			  AND grantee IN ('PUBLIC', 'nst_app', 'nst_worker')
		`, fn).Scan(&grantCount); err != nil {
			t.Fatalf("routine_privileges %s: %v", fn, err)
		}
		if grantCount != 0 {
			t.Fatalf("%s still has %d EXECUTE grants for PUBLIC/nst_app/nst_worker", fn, grantCount)
		}
	}

	// Verify nst_app and nst_worker do not inherit privileged memberships.
	var inheritedPrivs int
	if err := adminPool.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM pg_auth_members m
		JOIN pg_roles member ON member.oid = m.member
		JOIN pg_roles role ON role.oid = m.roleid
		WHERE member.rolname IN ('nst_app', 'nst_worker')
		  AND (role.rolsuper OR role.rolbypassrls OR role.rolname = 'postgres')
	`).Scan(&inheritedPrivs); err != nil {
		t.Fatalf("pg_auth_members: %v", err)
	}
	if inheritedPrivs != 0 {
		t.Fatalf("unexpected privileged role membership for nst_app/nst_worker: %d", inheritedPrivs)
	}

	// 2. Test actual execution failure as nst_app, nst_worker, and a separate unprivileged role.
	if _, err := adminPool.Exec(ctx, `
		DO $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'nst_unpriv_test') THEN
				CREATE ROLE nst_unpriv_test NOLOGIN NOSUPERUSER NOBYPASSRLS;
			END IF;
		END$$;
		GRANT USAGE ON SCHEMA public TO nst_unpriv_test;
	`); err != nil {
		t.Fatalf("create nst_unpriv_test: %v", err)
	}
	defer func() {
		_, _ = adminPool.Exec(context.Background(), `REVOKE USAGE ON SCHEMA public FROM nst_unpriv_test; DROP ROLE IF EXISTS nst_unpriv_test;`)
	}()

	for _, role := range []string{"nst_app", "nst_worker", "nst_unpriv_test"} {
		for _, fnCall := range []string{
			`SELECT public.sync_offline_attendance('[]'::jsonb)`,
			`SELECT public.sync_offline_attendance_v9('[]'::jsonb)`,
		} {
			tx, err := adminPool.Begin(ctx)
			if err != nil {
				t.Fatalf("begin as %s: %v", role, err)
			}
			if _, err := tx.Exec(ctx, `SET LOCAL ROLE `+role); err != nil {
				_ = tx.Rollback(ctx)
				t.Fatalf("SET LOCAL ROLE %s: %v", role, err)
			}
			_, execErr := tx.Exec(ctx, fnCall)
			_ = tx.Rollback(ctx)
			var pgErr *pgconn.PgError
			if !errors.As(execErr, &pgErr) || pgErr.Code != "42501" {
				t.Fatalf("role %s executing %s: got %v, want SQLSTATE 42501 permission denied", role, fnCall, execErr)
			}
		}
	}

	// 3. Verify mark_attendance_v5 remains executable by nst_app through AppPool.
	err := database.WithUserContextTx(ctx, appPool, uuid.New(), func(tx pgx.Tx, _ *sqlc.Queries) error {
		_, qErr := tx.Exec(ctx, `SELECT * FROM mark_attendance_v5($1::uuid, 'v1:tok', 0, 0, 'dev', 'ios', 10, false, '1.0.0')`, uuid.New())
		return qErr
	})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code == "42501" {
		t.Fatalf("mark_attendance_v5 should remain executable by nst_app (got %v)", err)
	}
}

func TestPhaseFRegistrationsConcurrencyWaitlistAndNotifications(t *testing.T) {
	ctx, appPool, adminPool, cfg, _, authSvc := setupPhaseDTestEnv(t)

	clubAdminID := uuid.New()
	stu1 := uuid.New()
	stu2 := uuid.New()
	stu3 := uuid.New()
	clubID := uuid.New()
	eventID := uuid.New()
	fdID := uuid.New()

	defer func() {
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM notification_jobs WHERE payload->>'user_id' = ANY($1::text[])`, []string{stu1.String(), stu2.String(), stu3.String()})
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM notifications WHERE user_id = ANY($1::uuid[])`, []uuid.UUID{stu1, stu2, stu3})
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM event_registration_responses WHERE field_definition_id = $1`, fdID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM event_registrations WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM event_form_fields WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM field_definitions WHERE id = $1`, fdID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM events WHERE id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM clubs WHERE id = $1`, clubID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM users WHERE id = ANY($1::uuid[])`, []uuid.UUID{clubAdminID, stu1, stu2, stu3})
	}()

	seedUser := func(id uuid.UUID, role, tag string) string {
		if _, err := adminPool.Exec(ctx,
			`INSERT INTO users (id, google_sub, email, full_name, global_role, updated_at) VALUES ($1, $2, $3, $4, $5::"GlobalRole", now())`,
			id, "sub-"+id.String(), tag+"-"+id.String()[:8]+"@adypu.edu.in", "User "+tag, role,
		); err != nil {
			t.Fatalf("seed user %s: %v", tag, err)
		}
		tok, err := authSvc.JWT().Sign(id, 1)
		if err != nil {
			t.Fatalf("sign %s: %v", tag, err)
		}
		return tok
	}

	tokAdmin := seedUser(clubAdminID, "STUDENT", "ca")
	tokStu1 := seedUser(stu1, "STUDENT", "s1")
	tokStu2 := seedUser(stu2, "STUDENT", "s2")
	tokStu3 := seedUser(stu3, "STUDENT", "s3")

	if _, err := adminPool.Exec(ctx, `INSERT INTO clubs (id, name, description, updated_at) VALUES ($1, $2, 'Club', now())`, clubID, "Club "+clubID.String()[:6]); err != nil {
		t.Fatalf("seed club: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'CLUB_ADMIN')`, clubID, clubAdminID); err != nil {
		t.Fatalf("seed membership: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `
		INSERT INTO events (id, title, start_time, end_time, registration_start_time, registration_end_time, event_type, state, visibility, registration_type, registration_mode, max_capacity, created_by, updated_at)
		VALUES ($1, 'Reg Test', now() + interval '2 days', now() + interval '3 days', now() - interval '1 hour', now() + interval '1 day', 'WORKSHOP', 'PUBLISHED', 'PUBLIC', 'INDIVIDUAL', 'REQUIRED', 1, $2, now())
	`, eventID, clubAdminID); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO event_clubs (event_id, club_id, is_primary) VALUES ($1, $2, true)`, eventID, clubID); err != nil {
		t.Fatalf("seed event_club: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO field_definitions (id, key, label, field_type, is_reusable, created_by_club_id) VALUES ($1, $2, 'GitHub', 'URL', true, $3)`, fdID, "gh_"+fdID.String()[:6], clubID); err != nil {
		t.Fatalf("seed field_def: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO event_form_fields (id, event_id, field_definition_id, is_required, "order") VALUES (gen_random_uuid(), $1, $2, true, 1)`, eventID, fdID); err != nil {
		t.Fatalf("seed event_form_field: %v", err)
	}

	router := server.NewRouter(server.RouterDeps{
		Config:      cfg,
		Health:      database.NewHealthChecker(appPool, nil),
		RateLimiter: middleware.NoopRateLimiter{},
		Pool:        appPool,
		AuthService: authSvc,
	})

	validBody := `{"responses":[{"fieldDefinitionId":"` + fdID.String() + `","value":"https://github.com/nst"}]}`

	// 1. Organizing CLUB_ADMIN cannot register (403).
	if rec := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/register", tokAdmin, validBody); rec.Code != 403 {
		t.Fatalf("CLUB_ADMIN register: got %d want 403 (%s)", rec.Code, rec.Body.String())
	}

	// 2. Missing required field fails (400) without emitting notifications.
	if rec := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/register", tokStu1, `{}`); rec.Code != 400 {
		t.Fatalf("missing required field: got %d want 400 (%s)", rec.Code, rec.Body.String())
	}

	// 3. Concurrent registrations at max_capacity=1 -> 1 REGISTERED, 1 WAITLISTED.
	var wg sync.WaitGroup
	codes := make([]int, 2)
	statuses := make([]string, 2)
	for i, tok := range []string{tokStu1, tokStu2} {
		wg.Add(1)
		go func(idx int, token string) {
			defer wg.Done()
			rec := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/register", token, validBody)
			codes[idx] = rec.Code
			var out map[string]any
			_ = json.Unmarshal(rec.Body.Bytes(), &out)
			if s, ok := out["status"].(string); ok {
				statuses[idx] = s
			}
		}(i, tok)
	}
	wg.Wait()
	if codes[0] != 201 || codes[1] != 201 {
		t.Fatalf("concurrent register codes: %v", codes)
	}
	if !((statuses[0] == "REGISTERED" && statuses[1] == "WAITLISTED") || (statuses[1] == "REGISTERED" && statuses[0] == "WAITLISTED")) {
		t.Fatalf("expected 1 REGISTERED + 1 WAITLISTED, got %v", statuses)
	}

	// 4. Duplicate registration fails (409).
	if rec := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/register", tokStu1, validBody); rec.Code != 409 {
		t.Fatalf("duplicate register: got %d want 409 (%s)", rec.Code, rec.Body.String())
	}

	// Identify which student was REGISTERED vs WAITLISTED.
	tokReg, tokWait, waitUID := tokStu1, tokStu2, stu2
	if statuses[1] == "REGISTERED" {
		tokReg, tokWait, waitUID = tokStu2, tokStu1, stu1
	}

	// Waitlist position check before cancellation.
	posRec := doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String()+"/my-registration", tokWait, "")
	if posRec.Code != 200 || !strings.Contains(posRec.Body.String(), `"waitlist_position":1`) {
		t.Fatalf("waitlist position: got %d (%s)", posRec.Code, posRec.Body.String())
	}

	// 5. Cancel registered student -> promotes waitlisted student & enqueues WAITLIST_PROMOTED notification atomically.
	if rec := doJSONReq(t, router, http.MethodDelete, "/v1/events/"+eventID.String()+"/register", tokReg, ""); rec.Code != 204 {
		t.Fatalf("cancel registration: got %d (%s)", rec.Code, rec.Body.String())
	}

	afterRec := doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String()+"/my-registration", tokWait, "")
	if afterRec.Code != 200 || !strings.Contains(afterRec.Body.String(), `"status":"REGISTERED"`) {
		t.Fatalf("promoted status: got %d (%s)", afterRec.Code, afterRec.Body.String())
	}

	var notifCount int
	if err := adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM notifications WHERE user_id = $1 AND type = 'WAITLIST_PROMOTED'`, waitUID).Scan(&notifCount); err != nil || notifCount != 1 {
		t.Fatalf("expected 1 WAITLIST_PROMOTED notification, got %d (err=%v)", notifCount, err)
	}

	// 6. Retried notifications.Enqueue with same IdempotencyString does not duplicate.
	if err := database.WithUserContextTx(ctx, appPool, waitUID, func(tx pgx.Tx, _ *sqlc.Queries) error {
		return notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
			UserID:            waitUID,
			Type:              "WAITLIST_PROMOTED",
			Title:             "You are off the waitlist!",
			Body:              "A spot opened up and you are now registered.",
			PreferenceGate:    "push_enabled",
			IdempotencyString: "WAITLIST_PROMOTED:" + waitUID.String() + ":" + eventID.String(),
		})
	}); err != nil {
		t.Fatalf("idempotent re-enqueue: %v", err)
	}
	if err := adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM notifications WHERE user_id = $1 AND type = 'WAITLIST_PROMOTED'`, waitUID).Scan(&notifCount); err != nil || notifCount != 1 {
		t.Fatalf("expected still 1 notification after retry, got %d (err=%v)", notifCount, err)
	}

	// 7. Organizer roster & responses + RLS isolation (student cannot list event registrations).
	if rec := doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String()+"/registrations", tokStu3, ""); rec.Code != 403 {
		t.Fatalf("student list event registrations: got %d want 403", rec.Code)
	}
	rosterRec := doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String()+"/registrations", tokAdmin, "")
	if rosterRec.Code != 200 || !strings.Contains(rosterRec.Body.String(), waitUID.String()) {
		t.Fatalf("admin list registrations: got %d (%s)", rosterRec.Code, rosterRec.Body.String())
	}
	if rec := doJSONReq(t, router, http.MethodGet, "/v1/users/me/registrations", tokWait, ""); rec.Code != 200 {
		t.Fatalf("GET /v1/users/me/registrations: got %d (%s)", rec.Code, rec.Body.String())
	}
}
