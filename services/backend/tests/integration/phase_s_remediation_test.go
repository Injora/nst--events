//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/server"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/sse"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
	"github.com/nst-sdc/nst--events/services/backend/internal/realtime"
)

func TestPhaseSRemediationSuite(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	dbURL := requireEnv(t, "DATABASE_URL")
	directURL := requireEnv(t, "DIRECT_DATABASE_URL")
	adminURL := requireEnv(t, "ADMIN_DATABASE_URL")

	execMode, err := database.ParseQueryExecMode(os.Getenv("DB_QUERY_EXEC_MODE"))
	if err != nil {
		t.Fatalf("invalid DB_QUERY_EXEC_MODE: %v", err)
	}

	dbCfg := database.DefaultConfig(dbURL, directURL)
	dbCfg.QueryExecMode = execMode
	dbCfg.MaxConns = 12
	dbCfg.MinConns = 2

	appPool, err := database.NewAppPool(ctx, dbCfg)
	if err != nil {
		t.Fatalf("NewAppPool: %v", err)
	}
	defer appPool.Close()

	adminPool, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		t.Fatalf("admin pgxpool: %v", err)
	}
	defer adminPool.Close()

	cfg := config.Config{
		NodeEnv:                  "test",
		DatabaseURL:              dbURL,
		DirectDatabaseURL:        directURL,
		JWTSecret:                "phase-s-integration-jwt-secret-32-plus-chars",
		JWTIssuer:                auth.DefaultJWTIssuer,
		JWTAudience:              auth.DefaultJWTAudience,
		JWTAllowLegacyIssuerless: true,
		CookieSecret:             "phase-s-integration-cookie-secret-32-chars",
		GoogleClientID:           "test-client-id",
		GoogleClientSecret:       "test-client-secret",
		GoogleCallbackURL:        "http://localhost:3001/auth/google/callback",
		AllowedOrigins:           []string{"http://localhost:3000"},
		WebAppURL:                "http://localhost:3000",
		AuthEventsIPPepper:       "phase-s-pepper-value",
		MetricsToken:             "phase-s-metrics-token-32-chars-long",
		RateLimitReplicas:        1,
		RateLimitUserMax:         5000,
		RateLimitUnauthMax:       5000,
		TOTPWindowSeconds:        30,
		SSEHeartbeatInterval:     30 * time.Second,
		SSEMaxPendingEvents:      32,
		SSEMaxConnections:        2000,
		SSEMaxConnectionsPerUser: 3,
		SSERevalidationInterval:  60 * time.Second,
		SSEReconnectMaxBackoff:   2 * time.Second,
	}

	jwtSvc, err := auth.NewJWTServiceWithConfig(cfg.JWTSecret, auth.JWTConfig{
		Issuer:                cfg.JWTIssuer,
		Audience:              cfg.JWTAudience,
		AllowLegacyIssuerless: cfg.JWTAllowLegacyIssuerless,
	})
	if err != nil {
		t.Fatalf("NewJWTServiceWithConfig: %v", err)
	}
	authSvc := auth.NewService(cfg, appPool, jwtSvc, nil, nil, nil)
	metrics := observability.NewMetrics()
	hub := realtime.NewHub(nil, 32, 2000, metrics)
	hub.SetMaxConnectionsPerUser(3)

	pgListener := realtime.NewPGListener(directURL, hub, 2*time.Second, nil, metrics)
	hub.SetListener(pgListener)
	listenerCtx, listenerCancel := context.WithCancel(ctx)
	defer listenerCancel()
	go pgListener.Run(listenerCtx)

	deadline := time.Now().Add(10 * time.Second)
	for !pgListener.IsConnected() && time.Now().Before(deadline) {
		time.Sleep(25 * time.Millisecond)
	}
	if !pgListener.IsConnected() {
		t.Fatal("PGListener did not connect in time")
	}

	router := server.NewRouter(server.RouterDeps{
		Config:  cfg,
		Metrics: metrics,
		Health:  database.NewHealthChecker(appPool, nil),
		RealtimeHealth: func() error {
			if !pgListener.IsHealthy() {
				return realtime.ErrListenerUnavailable
			}
			return nil
		},
		RateLimiter: middleware.NoopRateLimiter{},
		Pool:        appPool,
		AuthService: authSvc,
		SSEHub:      hub,
	})

	// Helper to seed test users.
	suffix := uuid.NewString()[:8]
	seedUser := func(role, emailPrefix string) (uuid.UUID, string) {
		uid := uuid.New()
		email := fmt.Sprintf("%s-%s@newtonschool.co", emailPrefix, suffix)
		if role == "STUDENT" {
			email = fmt.Sprintf("%s-%s@adypu.edu.in", emailPrefix, suffix)
			_, aErr := adminPool.Exec(ctx, `INSERT INTO authorized_students (id, normalized_email, status) VALUES (gen_random_uuid(), $1, 'ACTIVE')`, email)
			if aErr != nil {
				t.Fatalf("seed authorized_student: %v", aErr)
			}
		}
		_, uErr := adminPool.Exec(ctx, `
			INSERT INTO users (id, google_sub, email, full_name, global_role, security_version)
			VALUES ($1, $2, $3, $4, $5::"GlobalRole", 1)
		`, uid, "gid-"+uid.String(), email, "Test "+emailPrefix, role)
		if uErr != nil {
			t.Fatalf("seed user %s: %v", role, uErr)
		}
		tok, tErr := jwtSvc.Sign(uid, 1)
		if tErr != nil {
			t.Fatalf("sign jwt: %v", tErr)
		}
		return uid, tok
	}

	platformAdminID, platformAdminTok := seedUser("PLATFORM_ADMIN", "padmin")
	facultyAdminID, facultyAdminTok := seedUser("FACULTY_ADMIN", "fadmin")
	facultyMentorID, _ := seedUser("FACULTY_MENTOR", "fmentor")
	clubAdminID, clubAdminTok := seedUser("STUDENT", "cadmin")
	studentID, studentTok := seedUser("STUDENT", "student")

	defer func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanCancel()
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM users WHERE id = ANY($1::uuid[])`, []uuid.UUID{platformAdminID, facultyAdminID, facultyMentorID, clubAdminID, studentID})
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM authorized_students WHERE normalized_email LIKE $1`, "%-"+suffix+"@adypu.edu.in")
	}()

	doReq := func(method, path, token string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequestWithContext(ctx, method, path, &buf)
		req.Header.Set("Origin", "http://localhost:3000")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	t.Run("H1_PGListener_420_concurrent_subscriptions_and_recovery", func(t *testing.T) {
		const n = 420
		var wg sync.WaitGroup
		errs := make(chan error, n)
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				sub, sErr := hub.SubscribeForUser(ctx, fmt.Sprintf("user_notifications_%d_%s", idx, suffix), uuid.New())
				if sErr != nil {
					errs <- sErr
					return
				}
				hub.Unsubscribe(sub)
			}(i)
		}
		wg.Wait()
		close(errs)
		for e := range errs {
			t.Fatalf("H1 concurrent subscribe error: %v", e)
		}
		// Verify a new subscriber succeeds afterward.
		sub, sErr := hub.SubscribeForUser(ctx, "user_notifications_post_"+suffix, studentID)
		if sErr != nil {
			t.Fatalf("expected post-burst subscribe to succeed, got %v", sErr)
		}
		hub.Unsubscribe(sub)
	})

	t.Run("H2_Faculty_Mentor_Privilege_Escalation_Blocked_API_And_RLS", func(t *testing.T) {
		clubID := uuid.New()
		_, err := adminPool.Exec(ctx, `INSERT INTO clubs (id, name, status) VALUES ($1, $2, 'ACTIVE')`, clubID, "H2 Club "+suffix)
		if err != nil {
			t.Fatalf("seed club: %v", err)
		}
		defer func() { _, _ = adminPool.Exec(context.Background(), `DELETE FROM clubs WHERE id = $1`, clubID) }()

		_, err = adminPool.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'CLUB_ADMIN')`, clubID, clubAdminID)
		if err != nil {
			t.Fatalf("seed club_admin: %v", err)
		}
		_, err = adminPool.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'FACULTY_MENTOR')`, clubID, facultyMentorID)
		if err != nil {
			t.Fatalf("seed real faculty_mentor: %v", err)
		}

		// 1. CLUB_ADMIN cannot grant FACULTY_MENTOR to a student via API -> 403.
		rec := doReq(http.MethodPost, "/clubs/"+clubID.String()+"/members", clubAdminTok, map[string]any{
			"user_id": studentID.String(),
			"role":    "FACULTY_MENTOR",
		})
		if rec.Code != http.StatusForbidden {
			t.Fatalf("CLUB_ADMIN granting FACULTY_MENTOR: got %d want 403 (%s)", rec.Code, rec.Body.String())
		}

		// 2. CLUB_ADMIN cannot remove the real FACULTY_MENTOR via API -> 403.
		rec = doReq(http.MethodDelete, "/clubs/"+clubID.String()+"/members/"+facultyMentorID.String(), clubAdminTok, nil)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("CLUB_ADMIN removing FACULTY_MENTOR: got %d want 403 (%s)", rec.Code, rec.Body.String())
		}

		// 3. CLUB_ADMIN cannot grant CLUB_ADMIN -> 403.
		rec = doReq(http.MethodPost, "/clubs/"+clubID.String()+"/members", clubAdminTok, map[string]any{
			"user_id": studentID.String(),
			"role":    "CLUB_ADMIN",
		})
		if rec.Code != http.StatusForbidden {
			t.Fatalf("CLUB_ADMIN granting CLUB_ADMIN: got %d want 403 (%s)", rec.Code, rec.Body.String())
		}

		// 4. PLATFORM_ADMIN cannot grant FACULTY_MENTOR to a global STUDENT -> 422.
		rec = doReq(http.MethodPost, "/clubs/"+clubID.String()+"/members", platformAdminTok, map[string]any{
			"user_id": studentID.String(),
			"role":    "FACULTY_MENTOR",
		})
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("PLATFORM_ADMIN granting FACULTY_MENTOR to STUDENT: got %d want 422 (%s)", rec.Code, rec.Body.String())
		}

		// 5. FACULTY_ADMIN cannot add MEMBER -> 403; CLUB_ADMIN can add MEMBER -> 201, and duplicate active membership -> 409.
		rec = doReq(http.MethodPost, "/clubs/"+clubID.String()+"/members", facultyAdminTok, map[string]any{
			"user_id": studentID.String(),
			"role":    "MEMBER",
		})
		if rec.Code != http.StatusForbidden {
			t.Fatalf("FACULTY_ADMIN adding MEMBER: got %d want 403 (%s)", rec.Code, rec.Body.String())
		}
		rec = doReq(http.MethodPost, "/clubs/"+clubID.String()+"/members", clubAdminTok, map[string]any{
			"user_id": studentID.String(),
			"role":    "MEMBER",
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("CLUB_ADMIN adding MEMBER: got %d want 201 (%s)", rec.Code, rec.Body.String())
		}
		recDup := doReq(http.MethodPost, "/clubs/"+clubID.String()+"/members", clubAdminTok, map[string]any{
			"user_id": studentID.String(),
			"role":    "MEMBER",
		})
		if recDup.Code != http.StatusConflict {
			t.Fatalf("duplicate active membership: got %d want 409 (%s)", recDup.Code, recDup.Body.String())
		}

		// Verified in H2_Direct_RLS_Enforcement_As_nst_app below.
	})

	t.Run("H2_Direct_RLS_Enforcement_As_nst_app", func(t *testing.T) {
		clubID := uuid.New()
		_, err := adminPool.Exec(ctx, `INSERT INTO clubs (id, name, status) VALUES ($1, $2, 'ACTIVE')`, clubID, "H2 RLS Club "+suffix)
		if err != nil {
			t.Fatalf("seed club: %v", err)
		}
		defer func() { _, _ = adminPool.Exec(context.Background(), `DELETE FROM clubs WHERE id = $1`, clubID) }()
		_, _ = adminPool.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'CLUB_ADMIN')`, clubID, clubAdminID)

		// Direct INSERT as CLUB_ADMIN with role=FACULTY_MENTOR must fail with SQLSTATE 42501.
		var rawErr error
		_ = database.WithSystemTx(ctx, appPool, func(tx pgx.Tx, _ *sqlc.Queries) error {
			_, _ = tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", clubAdminID.String())
			_, rawErr = tx.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'FACULTY_MENTOR')`, clubID, facultyMentorID)
			return nil
		})
		var pgErr *pgconn.PgError
		if !errors.As(rawErr, &pgErr) || pgErr.Code != "42501" {
			t.Fatalf("expected RLS 42501 on direct FACULTY_MENTOR insert by CLUB_ADMIN, got %v", rawErr)
		}
	})

	t.Run("C1_And_M6_And_L1_And_L2_And_M1_Live_Endpoints", func(t *testing.T) {
		// L1: invalid registration_mode -> 400 (not 500).
		clubID := uuid.New()
		_, _ = adminPool.Exec(ctx, `INSERT INTO clubs (id, name, status) VALUES ($1, $2, 'ACTIVE')`, clubID, "C1 Club "+suffix)
		defer func() { _, _ = adminPool.Exec(context.Background(), `DELETE FROM clubs WHERE id = $1`, clubID) }()
		_, _ = adminPool.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'CLUB_ADMIN')`, clubID, clubAdminID)

		rec := doReq(http.MethodPost, "/v1/events", clubAdminTok, map[string]any{
			"title":             "Bad Enum Event",
			"start_time":        time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339),
			"end_time":          time.Now().Add(26 * time.Hour).UTC().Format(time.RFC3339),
			"registration_mode": "OPEN",
			"primary_club_id":   clubID.String(),
		})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("L1 invalid registration_mode: got %d want 400 (%s)", rec.Code, rec.Body.String())
		}

		// C1: projects list, categories, and admin moderate.
		projID := uuid.New()
		_, err := adminPool.Exec(ctx, `
			INSERT INTO projects (id, owner_id, title, slug, tagline, description, category, tags, project_type, development_status, visibility, cover_image_url, updated_at)
			VALUES ($1, $2, 'Test Project', $3, 'Tagline', 'Desc', 'AI', ARRAY['go'], 'PERSONAL', 'PROTOTYPE', 'PUBLISHED', 'https://example.com/a.png', now())
		`, projID, studentID, "proj-"+suffix)
		if err != nil {
			t.Fatalf("seed project: %v", err)
		}
		defer func() { _, _ = adminPool.Exec(context.Background(), `DELETE FROM projects WHERE id = $1`, projID) }()

		if r := doReq(http.MethodGet, "/v1/projects", "", nil); r.Code != http.StatusOK {
			t.Fatalf("GET /v1/projects: got %d (%s)", r.Code, r.Body.String())
		}
		if r := doReq(http.MethodGet, "/v1/projects/categories", "", nil); r.Code != http.StatusOK {
			t.Fatalf("GET /v1/projects/categories: got %d (%s)", r.Code, r.Body.String())
		}
		if r := doReq(http.MethodPost, "/v1/admin/projects/"+projID.String()+"/moderate", platformAdminTok, map[string]any{"action": "HIDE", "reason": "test"}); r.Code != http.StatusOK {
			t.Fatalf("POST /v1/admin/projects/{id}/moderate: got %d (%s)", r.Code, r.Body.String())
		}
		// Restore visibility to PUBLISHED for M6 report test.
		_, _ = adminPool.Exec(ctx, `UPDATE projects SET visibility = 'PUBLISHED' WHERE id = $1`, projID)

		// Re-sign studentTok since H2 incremented studentID's security_version when adding club membership.
		studentTok, _ = jwtSvc.Sign(studentID, 2)

		// M6: unauthenticated report -> 401; authenticated (non-owner) -> 201; duplicate -> 409.
		if r := doReq(http.MethodPost, "/v1/projects/"+projID.String()+"/report", "", map[string]any{"reason": "SPAM"}); r.Code != http.StatusUnauthorized {
			t.Fatalf("M6 unauthenticated project report: got %d want 401", r.Code)
		}
		if r := doReq(http.MethodPost, "/v1/projects/"+projID.String()+"/report", clubAdminTok, map[string]any{"reason": "SPAM"}); r.Code != http.StatusCreated {
			t.Fatalf("M6 authenticated project report: got %d want 201 (%s)", r.Code, r.Body.String())
		}
		if r := doReq(http.MethodPost, "/v1/projects/"+projID.String()+"/report", clubAdminTok, map[string]any{"reason": "SPAM"}); r.Code != http.StatusConflict {
			t.Fatalf("M6 duplicate project report: got %d want 409 (%s)", r.Code, r.Body.String())
		}

		// C1: admin queue & dead-letter endpoints.
		if r := doReq(http.MethodGet, "/v1/admin/queue/jobs", platformAdminTok, nil); r.Code != http.StatusOK {
			t.Fatalf("GET /v1/admin/queue/jobs: got %d (%s)", r.Code, r.Body.String())
		}
		if r := doReq(http.MethodGet, "/v1/admin/queue/dead-letters", platformAdminTok, nil); r.Code != http.StatusOK {
			t.Fatalf("GET /v1/admin/queue/dead-letters: got %d (%s)", r.Code, r.Body.String())
		}

		// C1 & M1: student profile privacy + curation.
		slug := "stud-" + suffix
		_, err = adminPool.Exec(ctx, `
			UPDATE student_profiles
			SET slug = $2,
				headline = 'Secret Headline',
				bio = 'Secret Bio',
				section_visibility = '{"bio": false, "skills": false, "avatar": true, "identity": true}'::jsonb,
				directory_listed = true,
				updated_at = now()
			WHERE user_id = $1
		`, studentID, slug)
		if err != nil {
			t.Fatalf("seed student_profile: %v", err)
		}
		pubRec := doReq(http.MethodGet, "/v1/students/"+slug, "", nil)
		if pubRec.Code != http.StatusOK {
			t.Fatalf("GET /v1/students/{slug}: got %d (%s)", pubRec.Code, pubRec.Body.String())
		}
		var pubBody map[string]any
		_ = json.Unmarshal(pubRec.Body.Bytes(), &pubBody)
		if pubBody["bio"] != nil || pubBody["headline"] != nil {
			t.Fatalf("M1 privacy leak: expected nil bio/headline for public caller, got bio=%v headline=%v", pubBody["bio"], pubBody["headline"])
		}
		var stuSecVer int32
		_ = adminPool.QueryRow(ctx, `SELECT security_version FROM users WHERE id = $1`, studentID).Scan(&stuSecVer)
		studentTok, _ = authSvc.JWT().Sign(studentID, stuSecVer)
		ownerRec := doReq(http.MethodGet, "/v1/students/"+slug, studentTok, nil)
		var ownerBody map[string]any
		_ = json.Unmarshal(ownerRec.Body.Bytes(), &ownerBody)
		if ownerBody["bio"] != "Secret Bio" || ownerBody["headline"] != "Secret Headline" {
			t.Fatalf("M1 owner view: expected Secret Bio/Headline, got %v", ownerBody)
		}

		// C1: student curation.
		curRec := doReq(http.MethodPost, "/v1/students/me/curation", studentTok, map[string]any{
			"items": []map[string]any{
				{"entity_type": "PROJECT", "entity_id": projID.String(), "is_pinned": true, "display_order": 1},
			},
		})
		if curRec.Code != http.StatusOK {
			t.Fatalf("POST /v1/students/me/curation: got %d (%s)", curRec.Code, curRec.Body.String())
		}
	})

	t.Run("L5_SingleUse_SSE_Ticket_And_M4_PKCE", func(t *testing.T) {
		signer := sse.NewTicketSigner(cfg.JWTSecret)
		consumer := sse.NewPoolTicketConsumer(appPool)
		ticket, err := signer.Mint(studentID, 1, realtime.StreamTypeNotificationsLive, nil)
		if err != nil {
			t.Fatalf("Mint ticket: %v", err)
		}
		h := sse.AuthenticateSSEOrTicket(authSvc, signer, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}), consumer)

		req1 := httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/notifications/live?ticket="+ticket, nil)
		rec1 := httptest.NewRecorder()
		h.ServeHTTP(rec1, req1)
		if rec1.Code != http.StatusOK {
			t.Fatalf("first ticket use: got %d want 200 (%s)", rec1.Code, rec1.Body.String())
		}

		// Replay must be rejected with 401.
		req2 := httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/notifications/live?ticket="+ticket, nil)
		rec2 := httptest.NewRecorder()
		h.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusUnauthorized {
			t.Fatalf("replayed ticket: got %d want 401", rec2.Code)
		}

		// M4 PKCE round-trip against PostgreSQL mobile_auth_codes.
		verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
		challenge := auth.ComputePKCES256Challenge(verifier)
		code, cErr := authSvc.CreateMobileAuthCodeWithPKCE(ctx, auth.TokenResponse{
			AccessToken:  "test-access",
			RefreshToken: "test-refresh",
			ExpiresIn:    900,
		}, challenge, "S256")
		if cErr != nil {
			t.Fatalf("CreateMobileAuthCodeWithPKCE: %v", cErr)
		}
		// Wrong verifier fails AND consumes single-use code.
		if _, rErr := authSvc.RedeemMobileAuthCodeWithPKCE(ctx, code, "wrong-verifier-that-is-at-least-43-characters-long"); rErr == nil {
			t.Fatal("expected wrong PKCE verifier to fail")
		}
		// Replay fails.
		if res, rErr := authSvc.RedeemMobileAuthCodeWithPKCE(ctx, code, verifier); rErr != nil || res != nil {
			t.Fatalf("expected replayed code to return nil, got res=%v err=%v", res, rErr)
		}
		// Valid verifier succeeds.
		code2, _ := authSvc.CreateMobileAuthCodeWithPKCE(ctx, auth.TokenResponse{AccessToken: "ok-access", ExpiresIn: 900}, challenge, "S256")
		res2, rErr2 := authSvc.RedeemMobileAuthCodeWithPKCE(ctx, code2, verifier)
		if rErr2 != nil || res2 == nil || res2.AccessToken != "ok-access" {
			t.Fatalf("expected valid PKCE redeem to succeed, got res=%v err=%v", res2, rErr2)
		}
	})

	t.Run("E4_DynamicSQLBranchesAgainstPostgres", func(t *testing.T) {
		// Exercise dynamic SQL filter/search/cursor branches across admin, clubs, events, registrations, and students.
		endpoints := []string{
			"/v1/admin/queue/jobs?status=PENDING&limit=5",
			"/v1/admin/users?role=STUDENT&search=phase&limit=5",
			"/v1/admin/students?status=ACTIVE&search=test&limit=5",
			"/clubs?status=ACTIVE&search=PhaseS&limit=5",
			"/v1/events?state=PUBLISHED&search=PhaseS&limit=5",
			"/v1/events/public?search=PhaseS&limit=5",
			"/v1/users/me/registrations?filter_status=REGISTERED&limit=5",
			"/v1/students?search=stud&limit=5",
		}
		for _, ep := range endpoints {
			rec := doReq(http.MethodGet, ep, platformAdminTok, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("E4 dynamic SQL %s: got %d (%s)", ep, rec.Code, rec.Body.String())
			}
		}
	})
}
