package events

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func TestEventsAuthRequiredWithoutUser(t *testing.T) {
	t.Parallel()
	h := NewHandler(nil)

	for _, fn := range []http.HandlerFunc{h.create, h.submitForApproval, h.approve, h.validateSlug} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/events", nil)
		rec := httptest.NewRecorder()
		fn(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 when unauthenticated, got %d", rec.Code)
		}
	}
}

func TestEventsIntegrationLifecycleVisibilityAndPublishingAuthz(t *testing.T) {
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	adminURL := strings.TrimSpace(os.Getenv("ADMIN_DATABASE_URL"))
	if dbURL == "" || adminURL == "" {
		t.Skip("DATABASE_URL and ADMIN_DATABASE_URL required; skipping events PostgreSQL integration test")
	}
	pool, err := database.NewAppPool(context.Background(), database.DefaultConfig(dbURL, ""))
	if err != nil {
		t.Fatalf("NewAppPool: %v", err)
	}
	defer pool.Close()
	adminPool, err := pgxpool.New(context.Background(), adminURL)
	if err != nil {
		t.Fatalf("pgxpool.New(ADMIN_DATABASE_URL): %v", err)
	}
	defer adminPool.Close()

	ctx := t.Context()
	suffix := uuid.NewString()[:8]
	clubAdminID := uuid.New()
	primaryMentorID := uuid.New()
	secondaryMentorID := uuid.New()
	studentID := uuid.New()
	club1ID := uuid.New()
	club2ID := uuid.New()

	for _, u := range []struct {
		id   uuid.UUID
		role string
	}{
		{clubAdminID, "STUDENT"},
		{primaryMentorID, "FACULTY_MENTOR"},
		{secondaryMentorID, "FACULTY_MENTOR"},
		{studentID, "STUDENT"},
	} {
		if _, err := adminPool.Exec(ctx, `
			INSERT INTO users (id, email, full_name, google_sub, global_role)
			VALUES ($1, $2, $3, $4, $5::"GlobalRole")
		`, u.id, fmt.Sprintf("ev-%s-%s@adypu.edu.in", u.id.String()[:6], suffix), u.role+" "+u.id.String()[:6]+" "+suffix, "sub-"+u.id.String(), u.role); err != nil {
			t.Fatalf("seed users: %v", err)
		}
	}
	for _, c := range []struct {
		id   uuid.UUID
		name string
	}{
		{club1ID, "Events Club 1 " + suffix},
		{club2ID, "Events Club 2 " + suffix},
	} {
		if _, err := adminPool.Exec(ctx, `INSERT INTO clubs (id, name, status) VALUES ($1, $2, 'ACTIVE')`, c.id, c.name); err != nil {
			t.Fatalf("seed clubs: %v", err)
		}
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'CLUB_ADMIN')`, club1ID, clubAdminID); err != nil {
		t.Fatalf("seed membership 1: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'FACULTY_MENTOR')`, club1ID, primaryMentorID); err != nil {
		t.Fatalf("seed membership 2: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'FACULTY_MENTOR')`, club2ID, secondaryMentorID); err != nil {
		t.Fatalf("seed membership 3: %v", err)
	}

	var createdEventID string
	t.Cleanup(func() {
		if createdEventID != "" {
			_, _ = adminPool.Exec(context.Background(), `DELETE FROM event_clubs WHERE event_id = $1::uuid`, createdEventID)
			_, _ = adminPool.Exec(context.Background(), `DELETE FROM events WHERE id = $1::uuid`, createdEventID)
		}
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM club_memberships WHERE club_id = ANY($1::uuid[])`, []uuid.UUID{club1ID, club2ID})
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM clubs WHERE id = ANY($1::uuid[])`, []uuid.UUID{club1ID, club2ID})
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM users WHERE id = ANY($1::uuid[])`, []uuid.UUID{clubAdminID, primaryMentorID, secondaryMentorID, studentID})
	})

	h := NewHandler(pool)
	authz := middleware.NewAuthorizer(pool, nil)
	r := chi.NewRouter()
	authn := func(next http.Handler) http.Handler { return next }
	r.Route("/v1/events", func(er chi.Router) {
		h.Mount(er, authn, authn, authz)
	})

	// 1. Create DRAFT event with PUBLIC visibility and unique slug
	slug := "ev-test-" + suffix
	regStart := time.Now().Add(30 * time.Minute).UTC().Format(time.RFC3339)
	regEnd := time.Now().Add(90 * time.Minute).UTC().Format(time.RFC3339)
	start := time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)
	end := time.Now().Add(4 * time.Hour).UTC().Format(time.RFC3339)
	payload := fmt.Sprintf(`{"title":"Test Event %s","slug":%q,"event_type":"WORKSHOP","visibility":"PUBLIC","registration_start_time":%q,"registration_end_time":%q,"start_time":%q,"end_time":%q,"primary_club_id":%q}`, suffix, slug, regStart, regEnd, start, end, club1ID.String())
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/events/", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithAuthenticatedUserID(req.Context(), clubAdminID))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create event: got %d want 201: %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	createdEventID, _ = created["id"].(string)
	if createdEventID == "" {
		t.Fatalf("expected created event id in %s", rec.Body.String())
	}

	// 2. DRAFT event must NOT appear on /v1/events/public before publishing
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/events/public?search="+suffix, nil))
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), createdEventID) {
		t.Fatalf("DRAFT event leaked on /public: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 3. Submit for approval
	req = httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/events/"+createdEventID+"/submit-for-approval", nil)
	req = req.WithContext(middleware.WithAuthenticatedUserID(req.Context(), clubAdminID))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("submit-for-approval: got %d want 200: %s", rec.Code, rec.Body.String())
	}

	// 4. Student and secondary-club mentor CANNOT approve/publish (403)
	for _, forbiddenActor := range []uuid.UUID{studentID, secondaryMentorID} {
		req = httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/events/"+createdEventID+"/approve", nil)
		req = req.WithContext(middleware.WithAuthenticatedUserID(req.Context(), forbiddenActor))
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("actor %s approve: got %d want 403", forbiddenActor, rec.Code)
		}
	}

	// 5. Primary-club FACULTY_MENTOR approves -> PUBLISHED -> visible on /v1/events/public
	req = httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/events/"+createdEventID+"/approve", nil)
	req = req.WithContext(middleware.WithAuthenticatedUserID(req.Context(), primaryMentorID))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("primary mentor approve: got %d want 200: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/events/public?search="+suffix, nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), createdEventID) {
		t.Fatalf("PUBLISHED event missing from /public: code=%d body=%s", rec.Code, rec.Body.String())
	}
}
