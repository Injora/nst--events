package clubs

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func TestClubsValidationWithoutDB(t *testing.T) {
	t.Parallel()
	h := NewHandler(nil)

	// Missing auth -> 401
	rec := httptest.NewRecorder()
	h.search(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/clubs/search?q=tech", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated search: got %d want 401", rec.Code)
	}

	// Invalid search type -> 400
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/clubs/search?type=users&q=tech", nil)
	req = req.WithContext(middleware.WithAuthenticatedUserID(req.Context(), uuid.New()))
	rec = httptest.NewRecorder()
	h.search(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid search type: got %d want 400", rec.Code)
	}
}

func TestClubsIntegrationMembershipRoleAndScoping(t *testing.T) {
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	adminURL := strings.TrimSpace(os.Getenv("ADMIN_DATABASE_URL"))
	if dbURL == "" || adminURL == "" {
		t.Skip("DATABASE_URL and ADMIN_DATABASE_URL required; skipping clubs PostgreSQL integration test")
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
	clubAdminAID := uuid.New()
	clubAdminBID := uuid.New()
	mentorAID := uuid.New()
	memberID := uuid.New()
	clubAID := uuid.New()
	clubBID := uuid.New()

	for _, u := range []struct {
		id   uuid.UUID
		role string
	}{
		{clubAdminAID, "STUDENT"},
		{clubAdminBID, "STUDENT"},
		{mentorAID, "FACULTY_MENTOR"},
		{memberID, "STUDENT"},
	} {
		if _, err := adminPool.Exec(ctx, `
			INSERT INTO users (id, email, full_name, google_sub, global_role)
			VALUES ($1, $2, $3, $4, $5::"GlobalRole")
		`, u.id, fmt.Sprintf("clb-%s-%s@adypu.edu.in", u.id.String()[:6], suffix), u.role+" "+u.id.String()[:6]+" "+suffix, "sub-"+u.id.String(), u.role); err != nil {
			t.Fatalf("seed users: %v", err)
		}
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO clubs (id, name, status) VALUES ($1, $2, 'ACTIVE'), ($3, $4, 'ACTIVE')`,
		clubAID, "Club A "+suffix, clubBID, "Club B "+suffix); err != nil {
		t.Fatalf("seed clubs: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `
		INSERT INTO club_memberships (id, club_id, user_id, role) VALUES
		(gen_random_uuid(), $1, $2, 'CLUB_ADMIN'),
		(gen_random_uuid(), $1, $3, 'FACULTY_MENTOR'),
		(gen_random_uuid(), $1, $4, 'MEMBER'),
		(gen_random_uuid(), $5, $6, 'CLUB_ADMIN')
	`, clubAID, clubAdminAID, mentorAID, memberID, clubBID, clubAdminBID); err != nil {
		t.Fatalf("seed memberships: %v", err)
	}
	t.Cleanup(func() {
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM club_memberships WHERE club_id = ANY($1::uuid[])`, []uuid.UUID{clubAID, clubBID})
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM clubs WHERE id = ANY($1::uuid[])`, []uuid.UUID{clubAID, clubBID})
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM users WHERE id = ANY($1::uuid[])`, []uuid.UUID{clubAdminAID, clubAdminBID, mentorAID, memberID})
	})

	h := NewHandler(pool)
	authz := middleware.NewAuthorizer(pool, nil)
	authn := func(next http.Handler) http.Handler { return next }
	router := h.Routes(authn, authz)

	patchRole := func(actor, clubID, targetUser uuid.UUID, role string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(middleware.WithAuthenticatedUserID(ctx, actor), http.MethodPatch, "/"+clubID.String()+"/members/"+targetUser.String(), strings.NewReader(`{"role":"`+role+`"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	// 1. Cross-club CLUB_ADMIN (Club B) CANNOT mutate Club A member -> 403
	if w := patchRole(clubAdminBID, clubAID, memberID, "CORE_MEMBER"); w.Code != http.StatusForbidden {
		t.Fatalf("cross-club mutation: got %d want 403", w.Code)
	}

	// 2. Primary-club FACULTY_MENTOR CANNOT mutate club membership -> 403 (DEC-07)
	if w := patchRole(mentorAID, clubAID, memberID, "CORE_MEMBER"); w.Code != http.StatusForbidden {
		t.Fatalf("FACULTY_MENTOR membership mutation: got %d want 403", w.Code)
	}

	// 3. Club A CLUB_ADMIN CAN promote member to CORE_MEMBER -> 200
	if w := patchRole(clubAdminAID, clubAID, memberID, "CORE_MEMBER"); w.Code != http.StatusOK {
		t.Fatalf("Club A CLUB_ADMIN member role update: got %d want 200: %s", w.Code, w.Body.String())
	}

	// 4. Primary-club FACULTY_MENTOR CAN view Club A analytics (200), but NOT Club B analytics (403)
	for _, tc := range []struct {
		club uuid.UUID
		want int
	}{
		{clubAID, http.StatusOK},
		{clubBID, http.StatusForbidden},
	} {
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/"+tc.club.String()+"/analytics", nil)
		req = req.WithContext(middleware.WithAuthenticatedUserID(req.Context(), mentorAID))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Fatalf("mentor analytics on club %s: got %d want %d: %s", tc.club, w.Code, tc.want, w.Body.String())
		}
	}
}
