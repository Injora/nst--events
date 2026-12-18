//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/server"
)

type fakeGoogleClient struct {
	tokens map[string]auth.VerifiedGoogleUser
}

func (f *fakeGoogleClient) AuthCodeURL(state, nonce string) string {
	return "https://accounts.google.com/o/oauth2/v2/auth?state=" + url.QueryEscape(state) + "&nonce=" + url.QueryEscape(nonce)
}

func (f *fakeGoogleClient) ExchangeCodeForIDToken(_ context.Context, code string) (string, error) {
	if code == "bad-code" {
		return "", errors.New("invalid authorization code")
	}
	return code, nil
}

func (f *fakeGoogleClient) VerifyIDToken(_ context.Context, rawIDToken, expectedNonce string) (auth.VerifiedGoogleUser, error) {
	u, ok := f.tokens[rawIDToken]
	if !ok {
		return auth.VerifiedGoogleUser{}, errors.New("invalid Google ID token")
	}
	if !u.EmailVerified {
		return auth.VerifiedGoogleUser{}, auth.ErrEmailNotVerified
	}
	if expectedNonce != "" && u.Nonce != expectedNonce {
		return auth.VerifiedGoogleUser{}, errors.New("Invalid or mismatched OAuth nonce")
	}
	return u, nil
}

func setupPhaseDTestEnv(t *testing.T) (
	ctx context.Context,
	appPool *database.AppPool,
	adminPool *pgxpool.Pool,
	cfg config.Config,
	fakeGoogle *fakeGoogleClient,
	authSvc *auth.Service,
) {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL")
	directURL := os.Getenv("DIRECT_DATABASE_URL")
	adminURL := os.Getenv("ADMIN_DATABASE_URL")
	if dbURL == "" || adminURL == "" {
		t.Skip("DATABASE_URL and ADMIN_DATABASE_URL must be set for integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	dbCfg := database.DefaultConfig(dbURL, directURL)
	var err error
	appPool, err = database.NewAppPool(ctx, dbCfg)
	if err != nil {
		t.Fatalf("NewAppPool: %v", err)
	}
	t.Cleanup(appPool.Close)

	adminPool, err = pgxpool.New(ctx, adminURL)
	if err != nil {
		t.Fatalf("admin pgxpool: %v", err)
	}
	t.Cleanup(adminPool.Close)

	cfg = config.Config{
		NodeEnv:                   "test",
		JWTSecret:                 "integration-jwt-secret-key-32-chars-minimum",
		CookieSecret:              "integration-cookie-secret-key-32-chars-min",
		AllowedEmailDomains:       []string{"adypu.edu.in", "newtonschool.co"},
		AllowedOrigins:            []string{"http://localhost:3000"},
		WebAppURL:                 "http://localhost:3000",
		AllowInsecureCookiesLocal: true,
		MinAppVersion:             "1.0.0",
		AuthEventsIPPepper:        "integration-ip-pepper-value",
	}

	jwtSvc, err := auth.NewJWTService(cfg.JWTSecret)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	fakeGoogle = &fakeGoogleClient{tokens: map[string]auth.VerifiedGoogleUser{}}
	telemetry := auth.NewTelemetryLogger(appPool, cfg.AuthEventsIPPepper, "", nil)
	t.Cleanup(telemetry.Wait)

	authSvc = auth.NewService(cfg, appPool, jwtSvc, fakeGoogle, telemetry, nil)
	return ctx, appPool, adminPool, cfg, fakeGoogle, authSvc
}

func TestPhaseDOAuthOIDCRefreshAndSecurityVersion(t *testing.T) {
	ctx, appPool, adminPool, cfg, fakeGoogle, authSvc := setupPhaseDTestEnv(t)

	suffix := uuid.New().String()[:8]
	studentEmail := "e25b" + suffix + "@adypu.edu.in"
	mentorEmail := "mentor." + suffix + "@newtonschool.co"
	unauthStudentEmail := "unauth." + suffix + "@adypu.edu.in"

	// Seed authorized student directory row
	_, err := adminPool.Exec(ctx,
		`INSERT INTO authorized_students (id, normalized_email, status, updated_at) VALUES ($1, $2, 'ACTIVE', now())`,
		uuid.New(), studentEmail,
	)
	if err != nil {
		t.Fatalf("seed authorized_students: %v", err)
	}
	t.Cleanup(func() {
		cleanCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM refresh_tokens WHERE user_id IN (SELECT id FROM users WHERE email IN ($1, $2))`, studentEmail, mentorEmail)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM auth_events WHERE user_id IN (SELECT id FROM users WHERE email IN ($1, $2))`, studentEmail, mentorEmail)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM student_profiles WHERE user_id IN (SELECT id FROM users WHERE email IN ($1, $2))`, studentEmail, mentorEmail)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM user_academic_profiles WHERE user_id IN (SELECT id FROM users WHERE email IN ($1, $2))`, studentEmail, mentorEmail)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM users WHERE email IN ($1, $2)`, studentEmail, mentorEmail)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM authorized_students WHERE normalized_email = $1`, studentEmail)
	})

	router := server.NewRouter(server.RouterDeps{
		Config:      cfg,
		Health:      database.NewHealthChecker(appPool, nil),
		RateLimiter: middleware.NoopRateLimiter{},
		Pool:        appPool,
		AuthService: authSvc,
	})

	// 1. OAuth state, PKCE & one-time nonce replay check
	const pkceVerifier = "phase-d-pkce-verifier-secret-at-least-43-characters-long-12345"
	pkceChallenge := auth.ComputePKCES256Challenge(pkceVerifier)
	req := httptest.NewRequest(http.MethodGet, "/auth/google?platform=mobile&code_challenge_method=S256&code_challenge="+url.QueryEscape(pkceChallenge), nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("GET /auth/google: got %d want 302", rec.Code)
	}
	var stateCookie, nonceCookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.OAuthStateCookieName {
			stateCookie = c
		}
		if c.Name == auth.OAuthNonceCookieName {
			nonceCookie = c
		}
	}
	cc := auth.CookieConfig{Secret: cfg.CookieSecret, AllowInsecure: true}
	rawState, _ := cc.UnsignCookieValue(stateCookie.Value)
	rawNonce, _ := cc.UnsignCookieValue(nonceCookie.Value)

	fakeGoogle.tokens["tok-student"] = auth.VerifiedGoogleUser{
		Sub:           "sub-stu-" + suffix,
		Email:         studentEmail,
		Name:          "Student " + suffix,
		EmailVerified: true,
		Nonce:         rawNonce,
	}

	cbURL := "/auth/google/callback?code=tok-student&state=" + url.QueryEscape(rawState)
	req = httptest.NewRequest(http.MethodGet, cbURL, nil)
	req.AddCookie(stateCookie)
	req.AddCookie(nonceCookie)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("callback mobile: got %d want 303 (loc=%s)", rec.Code, rec.Header().Get("Location"))
	}
	loc := rec.Header().Get("Location")
	if !strings.HasPrefix(loc, "nst-events://(auth)/callback?code=") {
		t.Fatalf("unexpected mobile redirect: %s", loc)
	}
	mobileCode := strings.TrimPrefix(loc, "nst-events://(auth)/callback?code=")

	// 2. Mobile single-use code exchange succeeds once, fails on replay
	req = httptest.NewRequest(http.MethodPost, "/auth/mobile/exchange", strings.NewReader(`{"code":"`+mobileCode+`","code_verifier":"`+pkceVerifier+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-App-Version", "1.0.0")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("mobile exchange #1: got %d want 200: %s", rec.Code, rec.Body.String())
	}
	var exResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&exResp); err != nil {
		t.Fatalf("decode exchange: %v", err)
	}
	if exResp.AccessToken == "" || exResp.RefreshToken == "" {
		t.Fatalf("expected non-empty tokens in exchange response: %+v", exResp)
	}

	req = httptest.NewRequest(http.MethodPost, "/auth/mobile/exchange", strings.NewReader(`{"code":"`+mobileCode+`","code_verifier":"`+pkceVerifier+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-App-Version", "1.0.0")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("mobile exchange replay: got %d want 401", rec.Code)
	}

	// 3. /users/me and /v1/users/me compatibility parity
	for _, path := range []string{"/users/me", "/v1/users/me"} {
		req = httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+exResp.AccessToken)
		req.Header.Set("X-App-Version", "1.0.0")
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: got %d want 200: %s", path, rec.Code, rec.Body.String())
		}
	}

	// 4. Reject unverified email, disallowed domain, and unauthorized @adypu.edu.in student
	fakeGoogle.tokens["tok-unverified"] = auth.VerifiedGoogleUser{Sub: "s1", Email: studentEmail, EmailVerified: false}
	fakeGoogle.tokens["tok-gmail"] = auth.VerifiedGoogleUser{Sub: "s2", Email: "outsider@gmail.com", EmailVerified: true}
	fakeGoogle.tokens["tok-unauth-adypu"] = auth.VerifiedGoogleUser{Sub: "s3", Email: unauthStudentEmail, EmailVerified: true}
	for _, tok := range []string{"tok-unverified", "tok-gmail", "tok-unauth-adypu"} {
		req = httptest.NewRequest(http.MethodPost, "/auth/mobile/login-id-token", strings.NewReader(`{"id_token":"`+tok+`"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-App-Version", "1.0.0")
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("login %s: got %d want 403 (%s)", tok, rec.Code, rec.Body.String())
		}
	}

	// 5. @newtonschool.co auto-assigns GlobalRole=FACULTY_MENTOR, and securityVersion bump invalidates JWT
	fakeGoogle.tokens["tok-mentor"] = auth.VerifiedGoogleUser{Sub: "sub-men-" + suffix, Email: mentorEmail, Name: "Mentor", EmailVerified: true}
	mentorRes, err := authSvc.LoginWithIDToken(ctx, "tok-mentor", "", "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("mentor login: %v", err)
	}
	if mentorRes.User.GlobalRole != "FACULTY_MENTOR" {
		t.Fatalf("expected FACULTY_MENTOR for @newtonschool.co, got %s", mentorRes.User.GlobalRole)
	}

	_, err = adminPool.Exec(ctx, `UPDATE users SET security_version = security_version + 1 WHERE id = $1`, mentorRes.User.ID)
	if err != nil {
		t.Fatalf("bump security_version: %v", err)
	}
	req = httptest.NewRequest(http.MethodGet, "/v1/users/me", nil)
	req.Header.Set("Authorization", "Bearer "+mentorRes.AccessToken)
	req.Header.Set("X-App-Version", "1.0.0")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("securityVersion mismatch: got %d want 401", rec.Code)
	}

	// 6. Refresh token rotation, 5s grace window, >5s reuse detection, and logout family revocation
	rot1, err := authSvc.RefreshTokens(ctx, exResp.RefreshToken, "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("refresh rotation #1: %v", err)
	}
	// Concurrent reuse within 5s returns 401 WITHOUT revoking rot1
	if _, err := authSvc.RefreshTokens(ctx, exResp.RefreshToken, "127.0.0.1", "test"); err == nil {
		t.Fatal("expected concurrent reuse to fail")
	}
	rot2, err := authSvc.RefreshTokens(ctx, rot1.RefreshToken, "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("rot1 should remain valid after <=5s grace race: %v", err)
	}

	// Simulate >5s elapsed since exResp.RefreshToken revocation -> reuse detection revokes family
	_, err = adminPool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() - interval '10 seconds' WHERE token_hash = $1`, auth.HashToken(exResp.RefreshToken))
	if err != nil {
		t.Fatalf("age revoked_at: %v", err)
	}
	if _, err := authSvc.RefreshTokens(ctx, exResp.RefreshToken, "127.0.0.1", "test"); err == nil {
		t.Fatal("expected >5s reuse detection error")
	}
	if _, err := authSvc.RefreshTokens(ctx, rot2.RefreshToken, "127.0.0.1", "test"); err == nil {
		t.Fatal("expected family revocation to invalidate rot2")
	}

	var reuseCount int
	if err := adminPool.QueryRow(ctx, `SELECT COUNT(*) FROM auth_events WHERE user_id = $1 AND event_type = 'REUSE_DETECTED'`, rot2.User.ID).Scan(&reuseCount); err != nil {
		t.Fatalf("count REUSE_DETECTED: %v", err)
	}
	if reuseCount == 0 {
		t.Fatal("expected REUSE_DETECTED telemetry row")
	}
}

func TestPhaseDDEC07AuthorizationMatrixAndTeamCompat(t *testing.T) {
	ctx, appPool, adminPool, cfg, _, authSvc := setupPhaseDTestEnv(t)

	clubA := uuid.New()
	clubB := uuid.New()
	eventA := uuid.New()
	teamA := uuid.New()

	users := map[string]uuid.UUID{
		"global_student":        uuid.New(),
		"global_faculty_mentor": uuid.New(),
		"global_faculty_admin":  uuid.New(),
		"global_platform_admin": uuid.New(),
		"club_member":           uuid.New(),
		"club_core":             uuid.New(),
		"club_admin":            uuid.New(),
		"club_mentor":           uuid.New(),
	}

	t.Cleanup(func() {
		cleanCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM teams WHERE id = $1`, teamA)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM event_clubs WHERE event_id = $1`, eventA)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM events WHERE id = $1`, eventA)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM club_memberships WHERE club_id IN ($1, $2)`, clubA, clubB)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM clubs WHERE id IN ($1, $2)`, clubA, clubB)
		for _, id := range users {
			_, _ = adminPool.Exec(cleanCtx, `DELETE FROM users WHERE id = $1`, id)
		}
	})

	insertUser := func(id uuid.UUID, role, tag string) {
		_, err := adminPool.Exec(ctx,
			`INSERT INTO users (id, google_sub, email, full_name, global_role, updated_at) VALUES ($1, $2, $3, $4, $5::"GlobalRole", now())`,
			id, "sub-"+id.String(), tag+"-"+id.String()[:8]+"@newtonschool.co", tag, role,
		)
		if err != nil {
			t.Fatalf("insert user %s: %v", tag, err)
		}
	}
	insertUser(users["global_student"], "STUDENT", "stu")
	insertUser(users["global_faculty_mentor"], "FACULTY_MENTOR", "gfm")
	insertUser(users["global_faculty_admin"], "FACULTY_ADMIN", "gfa")
	insertUser(users["global_platform_admin"], "PLATFORM_ADMIN", "gpa")
	insertUser(users["club_member"], "STUDENT", "cmem")
	insertUser(users["club_core"], "STUDENT", "ccore")
	insertUser(users["club_admin"], "STUDENT", "cadm")
	insertUser(users["club_mentor"], "FACULTY_MENTOR", "cmen")

	for _, c := range []struct {
		id   uuid.UUID
		name string
	}{{clubA, "Club A " + clubA.String()[:6]}, {clubB, "Club B " + clubB.String()[:6]}} {
		if _, err := adminPool.Exec(ctx, `INSERT INTO clubs (id, name, updated_at) VALUES ($1, $2, now())`, c.id, c.name); err != nil {
			t.Fatalf("insert club: %v", err)
		}
	}

	insertMembership := func(clubID, userID uuid.UUID, role string) {
		if _, err := adminPool.Exec(ctx,
			`INSERT INTO club_memberships (id, club_id, user_id, role) VALUES ($1, $2, $3, $4::"ClubRole")`,
			uuid.New(), clubID, userID, role,
		); err != nil {
			t.Fatalf("insert membership %s: %v", role, err)
		}
	}
	insertMembership(clubA, users["club_member"], "MEMBER")
	insertMembership(clubA, users["club_core"], "CORE_MEMBER")
	insertMembership(clubA, users["club_admin"], "CLUB_ADMIN")
	insertMembership(clubA, users["club_mentor"], "FACULTY_MENTOR")

	if _, err := adminPool.Exec(ctx,
		`INSERT INTO events (id, title, start_time, end_time, event_type, created_by, updated_at) VALUES ($1, 'Matrix Event', now() + interval '1 day', now() + interval '2 days', 'WORKSHOP'::"EventType", $2, now())`,
		eventA, users["club_admin"],
	); err != nil {
		t.Fatalf("insert event: %v", err)
	}
	if _, err := adminPool.Exec(ctx,
		`INSERT INTO event_clubs (event_id, club_id, is_primary) VALUES ($1, $2, true)`,
		eventA, clubA,
	); err != nil {
		t.Fatalf("insert event_club: %v", err)
	}
	if _, err := adminPool.Exec(ctx,
		`INSERT INTO teams (id, event_id, name, leader_id, normalized_name) VALUES ($1, $2, 'Alpha', $3, 'alpha')`,
		teamA, eventA, users["club_member"],
	); err != nil {
		t.Fatalf("insert team: %v", err)
	}

	// Build chi router exercising all 7 Node authorization guards + DEC-07 team invitations stub
	authz := middleware.NewAuthorizer(appPool, nil)
	authn := middleware.Authenticate(authSvc, nil)
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	clubFromParam := func(r *http.Request) (uuid.UUID, error) { return uuid.Parse(chi.URLParam(r, "clubId")) }
	eventFromParam := func(r *http.Request) (uuid.UUID, error) { return uuid.Parse(chi.URLParam(r, "eventId")) }

	r := chi.NewRouter()
	r.Use(authn)
	r.With(authz.RequireRole("PLATFORM_ADMIN")).Get("/admin/platform", okHandler)
	r.With(authz.RequireRole("PLATFORM_ADMIN", "FACULTY_ADMIN")).Get("/admin/faculty", okHandler)
	r.With(authz.CanViewClubOversight(clubFromParam)).Get("/clubs/{clubId}/oversight", okHandler)
	r.With(authz.CanManageClubDetails(clubFromParam)).Patch("/clubs/{clubId}/details", okHandler)
	r.With(authz.CanManageClubMembers(clubFromParam, "CLUB_ADMIN")).Post("/clubs/{clubId}/members", okHandler)
	r.With(authz.CanManageEvent(eventFromParam)).Patch("/events/{eventId}/edit", okHandler)
	r.With(authz.CanManageEvent(eventFromParam, "CLUB_ADMIN")).Post("/events/{eventId}/manual-attendance", okHandler)
	r.With(authz.CanManageEvent(eventFromParam, "CLUB_ADMIN", "CORE_MEMBER", "FACULTY_MENTOR")).Get("/events/{eventId}/attendance-roster", okHandler)
	r.With(authz.CanApproveEvent(eventFromParam)).Post("/events/{eventId}/approve", okHandler)
	r.With(authz.CanLockEvent(eventFromParam)).Post("/events/{eventId}/lock", okHandler)

	// Mount DEC-07 team invitations compatibility handler on top of standard router
	compatRouter := server.NewRouter(server.RouterDeps{
		Config:      cfg,
		Health:      database.NewHealthChecker(appPool, nil),
		RateLimiter: middleware.NoopRateLimiter{},
		Pool:        appPool,
		AuthService: authSvc,
	})

	tokens := make(map[string]string, len(users))
	for k, uid := range users {
		tok, err := authSvc.JWT().Sign(uid, 1)
		if err != nil {
			t.Fatalf("sign %s: %v", k, err)
		}
		tokens[k] = tok
	}

	cases := []struct {
		user   string
		method string
		path   string
		want   int
	}{
		// Global FACULTY_MENTOR: zero admin or unrelated club privileges
		{"global_faculty_mentor", http.MethodGet, "/admin/platform", http.StatusForbidden},
		{"global_faculty_mentor", http.MethodGet, "/admin/faculty", http.StatusForbidden},
		{"global_faculty_mentor", http.MethodGet, "/clubs/" + clubA.String() + "/oversight", http.StatusForbidden},
		{"global_faculty_mentor", http.MethodPost, "/events/" + eventA.String() + "/approve", http.StatusForbidden},

		// Club FACULTY_MENTOR: approved oversight/approve/lock/roster, denied mutations
		{"club_mentor", http.MethodGet, "/clubs/" + clubA.String() + "/oversight", http.StatusOK},
		{"club_mentor", http.MethodGet, "/clubs/" + clubB.String() + "/oversight", http.StatusForbidden},
		{"club_mentor", http.MethodPost, "/events/" + eventA.String() + "/approve", http.StatusOK},
		{"club_mentor", http.MethodPost, "/events/" + eventA.String() + "/lock", http.StatusOK},
		{"club_mentor", http.MethodGet, "/events/" + eventA.String() + "/attendance-roster", http.StatusOK},
		{"club_mentor", http.MethodPost, "/clubs/" + clubA.String() + "/members", http.StatusForbidden},
		{"club_mentor", http.MethodPatch, "/clubs/" + clubA.String() + "/details", http.StatusForbidden},
		{"club_mentor", http.MethodPatch, "/events/" + eventA.String() + "/edit", http.StatusForbidden},
		{"club_mentor", http.MethodPost, "/events/" + eventA.String() + "/manual-attendance", http.StatusForbidden},

		// CLUB_ADMIN, CORE_MEMBER, MEMBER boundaries
		{"club_admin", http.MethodPatch, "/clubs/" + clubA.String() + "/details", http.StatusOK},
		{"club_admin", http.MethodPost, "/clubs/" + clubA.String() + "/members", http.StatusOK},
		{"club_admin", http.MethodPost, "/events/" + eventA.String() + "/manual-attendance", http.StatusOK},
		{"club_admin", http.MethodPost, "/events/" + eventA.String() + "/approve", http.StatusForbidden},
		{"club_core", http.MethodPatch, "/events/" + eventA.String() + "/edit", http.StatusOK},
		{"club_core", http.MethodPost, "/events/" + eventA.String() + "/lock", http.StatusOK},
		{"club_core", http.MethodPost, "/events/" + eventA.String() + "/manual-attendance", http.StatusForbidden},
		{"club_core", http.MethodPost, "/clubs/" + clubA.String() + "/members", http.StatusForbidden},
		{"club_member", http.MethodGet, "/clubs/" + clubA.String() + "/oversight", http.StatusForbidden},
		{"club_member", http.MethodPatch, "/events/" + eventA.String() + "/edit", http.StatusForbidden},

		// FACULTY_ADMIN vs PLATFORM_ADMIN boundaries (Phase S H2: FACULTY_ADMIN reaches club member route for FACULTY_MENTOR/CLUB_ADMIN; handler & RLS block MEMBER/CORE)
		{"global_faculty_admin", http.MethodGet, "/admin/faculty", http.StatusOK},
		{"global_faculty_admin", http.MethodGet, "/admin/platform", http.StatusForbidden},
		{"global_faculty_admin", http.MethodPost, "/clubs/" + clubA.String() + "/members", http.StatusOK},
		{"global_faculty_admin", http.MethodPost, "/events/" + eventA.String() + "/approve", http.StatusOK},
		{"global_platform_admin", http.MethodGet, "/admin/platform", http.StatusOK},
		{"global_platform_admin", http.MethodPost, "/clubs/" + clubA.String() + "/members", http.StatusOK},

		// STUDENT global baseline
		{"global_student", http.MethodGet, "/admin/faculty", http.StatusForbidden},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", "Bearer "+tokens[tc.user])
		req.Header.Set("X-App-Version", "1.0.0")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %s %s: got %d want %d (%s)", tc.user, tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}

	// DEC-07 GET /v1/teams/{id}/invitations compatibility check
	for _, tc := range []struct {
		user string
		id   string
		want int
	}{
		{"club_member", teamA.String(), http.StatusOK},
		{"club_core", teamA.String(), http.StatusForbidden},
		{"club_member", uuid.New().String(), http.StatusNotFound},
	} {
		req := httptest.NewRequest(http.MethodGet, "/v1/teams/"+tc.id+"/invitations", nil)
		req.Header.Set("Authorization", "Bearer "+tokens[tc.user])
		req.Header.Set("X-App-Version", "1.0.0")
		rec := httptest.NewRecorder()
		compatRouter.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("GET /v1/teams/%s/invitations (%s): got %d want %d (%s)", tc.id, tc.user, rec.Code, tc.want, rec.Body.String())
		}
	}
}
