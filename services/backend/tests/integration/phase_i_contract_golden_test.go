//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/server"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
	"github.com/nst-sdc/nst--events/services/backend/internal/realtime"
)

func assertJSONHasKeys(t *testing.T, raw []byte, keys ...string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("expected JSON object, got %q: %v", string(raw), err)
	}
	for _, k := range keys {
		if _, ok := m[k]; !ok {
			t.Fatalf("golden JSON contract missing key %q in %s", k, string(raw))
		}
	}
	return m
}

func TestPhaseIGoldenJSONContractsAndSSETicket(t *testing.T) {
	ctx, appPool, adminPool, cfg, _, authSvc := setupPhaseDTestEnv(t)

	adminID := uuid.New()
	studentID := uuid.New()
	clubID := uuid.New()
	eventID := uuid.New()
	teamID := uuid.New()
	notifID := uuid.New()
	runTag := uuid.New().String()[:8]

	t.Cleanup(func() {
		cleanCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM notifications WHERE user_id = ANY($1::uuid[])`, []uuid.UUID{adminID, studentID})
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM event_registrations WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM teams WHERE id = $1`, teamID)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM event_clubs WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM events WHERE id = $1`, eventID)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM club_memberships WHERE club_id = $1`, clubID)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM clubs WHERE id = $1`, clubID)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM users WHERE id = ANY($1::uuid[])`, []uuid.UUID{adminID, studentID})
	})

	if _, err := adminPool.Exec(ctx, `
		INSERT INTO users (id, email, full_name, global_role, google_sub, security_version)
		VALUES
		  ($1, $3, 'Phase I Admin', 'PLATFORM_ADMIN', $5, 1),
		  ($2, $4, 'Phase I Student', 'STUDENT', $6, 1)
	`, adminID, studentID, "pi-admin-"+runTag+"@adypu.edu.in", "pi-stu-"+runTag+"@adypu.edu.in", "sub-pia-"+runTag, "sub-pis-"+runTag); err != nil {
		t.Fatalf("seed users: %v", err)
	}

	if _, err := adminPool.Exec(ctx, `INSERT INTO clubs (id, name, description, updated_at) VALUES ($1, $2, 'Golden Club', now())`, clubID, "GoldenClub "+runTag); err != nil {
		t.Fatalf("seed club: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'CLUB_ADMIN')`, clubID, adminID); err != nil {
		t.Fatalf("seed club member: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `
		INSERT INTO events (id, title, slug, state, visibility, event_type, registration_type, registration_mode, audience, max_capacity, start_time, end_time, registration_start_time, registration_end_time, created_by, updated_at)
		VALUES ($1, 'Golden Event', $2, 'PUBLISHED', 'PUBLIC', 'WORKSHOP', 'INDIVIDUAL', 'REQUIRED', 'ALL_STUDENTS', 50, now() + interval '1 day', now() + interval '2 days', now() - interval '1 hour', now() + interval '12 hours', $3, now())
	`, eventID, "golden-"+runTag, adminID); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO event_clubs (event_id, club_id, is_primary) VALUES ($1, $2, true)`, eventID, clubID); err != nil {
		t.Fatalf("seed event_clubs: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO teams (id, event_id, name, leader_id, normalized_name) VALUES ($1, $2, 'Golden Team', $3, $4)`, teamID, eventID, studentID, "golden-team-"+runTag); err != nil {
		t.Fatalf("seed team: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO notifications (id, user_id, title, body, type, metadata) VALUES ($1, $2, 'Golden Notice', 'Golden body', 'SYSTEM_ALERT', '{}'::jsonb)`, notifID, studentID); err != nil {
		t.Fatalf("seed notification: %v", err)
	}

	tokAdmin, err := authSvc.JWT().Sign(adminID, 1)
	if err != nil {
		t.Fatalf("sign admin token: %v", err)
	}
	tokStudent, err := authSvc.JWT().Sign(studentID, 1)
	if err != nil {
		t.Fatalf("sign student token: %v", err)
	}

	metrics := observability.NewMetrics()
	hub := realtime.NewHub(nil, 32, 100, metrics)
	defer hub.Shutdown()

	router := server.NewRouter(server.RouterDeps{
		Config:      cfg,
		Metrics:     metrics,
		Health:      database.NewHealthChecker(appPool, nil),
		RateLimiter: middleware.NoopRateLimiter{},
		Pool:        appPool,
		AuthService: authSvc,
		SSEHub:      hub,
	})

	// 1. User profile (/v1/users/me)
	rec := doJSONReq(t, router, http.MethodGet, "/v1/users/me", tokStudent, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/users/me: status=%d body=%s", rec.Code, rec.Body.String())
	}
	assertJSONHasKeys(t, rec.Body.Bytes(), "id", "email", "full_name", "global_role")

	// 2. Event listing & detail (/v1/events, /v1/events/{id})
	rec = doJSONReq(t, router, http.MethodGet, "/v1/events", tokStudent, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/events: status=%d body=%s", rec.Code, rec.Body.String())
	}
	assertJSONHasKeys(t, rec.Body.Bytes(), "data")

	rec = doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String(), tokStudent, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/events/{id}: status=%d body=%s", rec.Code, rec.Body.String())
	}
	assertJSONHasKeys(t, rec.Body.Bytes(), "id", "title", "state", "registration_count")

	// 3. Registration (/v1/events/{id}/register)
	rec = doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/register", tokStudent, `{}`)
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
		t.Fatalf("POST /v1/events/{id}/register: status=%d body=%s", rec.Code, rec.Body.String())
	}
	assertJSONHasKeys(t, rec.Body.Bytes(), "registration_id", "status")

	// 4. Team detail (/v1/teams/{id})
	rec = doJSONReq(t, router, http.MethodGet, "/v1/teams/"+teamID.String(), tokStudent, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/teams/{id}: status=%d body=%s", rec.Code, rec.Body.String())
	}
	assertJSONHasKeys(t, rec.Body.Bytes(), "id", "event_id", "name")

	// 5. Attendance history & disabled offline sync (/v1/users/me/attendance, /v1/attendance/sync-offline)
	rec = doJSONReq(t, router, http.MethodGet, "/v1/users/me/attendance", tokStudent, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/users/me/attendance: status=%d body=%s", rec.Code, rec.Body.String())
	}
	assertJSONHasKeys(t, rec.Body.Bytes(), "data")

	rec = doJSONReq(t, router, http.MethodPost, "/v1/attendance/sync-offline", tokStudent, `{}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /v1/attendance/sync-offline: expected 403, got %d body=%s", rec.Code, rec.Body.String())
	}
	errObj := assertJSONHasKeys(t, rec.Body.Bytes(), "type", "title", "status", "detail", "code")
	if errObj["code"] != "FORBIDDEN" {
		t.Fatalf("expected FORBIDDEN code, got %v", errObj["code"])
	}

	// 6. Dashboard summary (/v1/dashboard/summary)
	rec = doJSONReq(t, router, http.MethodGet, "/v1/dashboard/summary", tokStudent, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/dashboard/summary: status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Exercise the club-scoped pending approvals query as a non-platform admin.
	if _, err := adminPool.Exec(ctx, "INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'CLUB_ADMIN')", clubID, studentID); err != nil {
		t.Fatalf("seed student club role: %v", err)
	}
	for _, path := range []string{"/v1/users/me/registrations", "/v1/dashboard/summary"} {
		res := doJSONReq(t, router, http.MethodGet, path, tokStudent, "")
		if res.Code != http.StatusOK {
			t.Errorf("club admin GET %s: status=%d body=%s", path, res.Code, res.Body.String())
		}
	}
	for _, endpoint := range []string{
		"users", "users/" + studentID.String(), "users/" + studentID.String() + "/sessions",
		"students", "audit-logs", "auth-events", "auth-stats", "rate-limits", "rate-limits/overrides",
		"queue/dead-letters", "queue/jobs", "projects", "projects/reports",
	} {
		res := doJSONReq(t, router, http.MethodGet, "/v1/admin/"+endpoint, tokAdmin, "")
		if res.Code != http.StatusOK {
			t.Errorf("GET /v1/admin/%s: status=%d body=%s", endpoint, res.Code, res.Body.String())
		}
	}

	// Check both global and club-scoped analytics, including the global-only users tab.
	for _, endpoint := range []string{
		"access", "overview", "clubs", "disputes", "events", "registrations", "users",
		"attendance?start=2026-01-01T00:00:00Z&end=2026-02-01T00:00:00Z",
	} {
		for role, token := range map[string]string{"platform": tokAdmin, "club": tokStudent} {
			res := doJSONReq(t, router, http.MethodGet, "/v1/admin/analytics/"+endpoint, token, "")
			want := http.StatusOK
			if role == "club" && endpoint == "users" {
				want = http.StatusForbidden
			}
			if res.Code != want {
				t.Errorf("%s admin analytics %s: status=%d body=%s", role, endpoint, res.Code, res.Body.String())
			}
		}
	}
	// 7. Notifications listing & unread count
	if _, err := adminPool.Exec(ctx, `INSERT INTO notifications(id,user_id,title,body,type,created_at)
		SELECT gen_random_uuid(),$1,'same timestamp','test','SYSTEM_ALERT',now() FROM generate_series(1,3)`, studentID); err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool, 4)
	path := "/v1/notifications?limit=1"
	for range 4 {
		page := doJSONReq(t, router, http.MethodGet, path, tokStudent, "")
		var inbox struct {
			Data []struct {
				ID        string
				CreatedAt string
				Legacy    string `json:"created_at"`
			}
			Pagination struct {
				Cursor string `json:"next_cursor"`
			}
		}
		if err := json.Unmarshal(page.Body.Bytes(), &inbox); err != nil || len(inbox.Data) != 1 {
			t.Fatalf("invalid inbox: %s", page.Body.String())
		}
		row := inbox.Data[0]
		if seen[row.ID] || row.CreatedAt == "" || row.CreatedAt != row.Legacy {
			t.Fatalf("invalid notification: %+v", row)
		}
		seen[row.ID] = true
		path = "/v1/notifications?limit=1&cursor=" + inbox.Pagination.Cursor
	}
	rec = doJSONReq(t, router, http.MethodGet, "/v1/notifications", tokStudent, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/notifications: status=%d body=%s", rec.Code, rec.Body.String())
	}
	assertJSONHasKeys(t, rec.Body.Bytes(), "data")

	rec = doJSONReq(t, router, http.MethodGet, "/v1/notifications/unread-count", tokStudent, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/notifications/unread-count: status=%d body=%s", rec.Code, rec.Body.String())
	}
	assertJSONHasKeys(t, rec.Body.Bytes(), "unread_count")

	// 8. Club oversight (/clubs/{id}/analytics, /clubs/{id}/activity)
	rec = doJSONReq(t, router, http.MethodGet, "/clubs/"+clubID.String()+"/analytics", tokAdmin, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /clubs/{id}/analytics: status=%d body=%s", rec.Code, rec.Body.String())
	}
	assertJSONHasKeys(t, rec.Body.Bytes(), "total_events", "total_registrations", "attendance_rate")

	rec = doJSONReq(t, router, http.MethodGet, "/clubs/"+clubID.String()+"/activity", tokAdmin, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /clubs/{id}/activity: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 9. Admin analytics & queue monitoring
	rec = doJSONReq(t, router, http.MethodGet, "/v1/admin/analytics/overview", tokAdmin, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/admin/analytics/overview: status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doJSONReq(t, router, http.MethodGet, "/v1/admin/queue/monitoring", tokAdmin, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/admin/queue/monitoring: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 10. SSE ticket minting + stream open over real HTTP
	srv := httptest.NewServer(router)
	defer srv.Close()

	rec = doJSONReq(t, router, http.MethodPost, "/v1/sse/ticket", tokStudent, `{"stream":"notifications_live"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /v1/sse/ticket: status=%d body=%s", rec.Code, rec.Body.String())
	}
	ticketBody := assertJSONHasKeys(t, rec.Body.Bytes(), "ticket", "expires_in")

	sCtx, sCancel := context.WithTimeout(ctx, 2*time.Second)
	defer sCancel()
	reqSSE, _ := http.NewRequestWithContext(sCtx, http.MethodGet, srv.URL+"/v1/notifications/live?ticket="+ticketBody["ticket"].(string), nil)
	reqSSE.Header.Set("X-App-Version", "1.0.0")
	sseResp, err := http.DefaultClient.Do(reqSSE)
	if err != nil {
		t.Fatalf("GET /v1/notifications/live?ticket=: %v", err)
	}
	_ = sseResp.Body.Close()
	if sseResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on ticketed SSE stream, got %d", sseResp.StatusCode)
	}

	// 11. RFC 7807 ProblemDetails on 401
	rec = doJSONReq(t, router, http.MethodGet, "/v1/users/me", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated, got %d", rec.Code)
	}
	assertJSONHasKeys(t, rec.Body.Bytes(), "type", "title", "status", "detail", "code")
}
