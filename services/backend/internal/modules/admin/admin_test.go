package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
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
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func buildCSVUploadReq(t *testing.T, url, csvBody string, actor uuid.UUID) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", "students.csv")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := fw.Write([]byte(csvBody)); err != nil {
		t.Fatalf("Write CSV: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("Close multipart: %v", err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, url, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if actor != uuid.Nil {
		req = req.WithContext(middleware.WithAuthenticatedUserID(req.Context(), actor))
	}
	return req
}

func TestImportStudentsCSVValidation(t *testing.T) {
	t.Parallel()
	h := NewHandler(nil)
	actor := uuid.New()

	// 1. Missing email column -> 400
	rec := httptest.NewRecorder()
	h.importStudentsCSV(rec, buildCSVUploadReq(t, "/v1/admin/students/import", "name,batch\nAlice,2026\n", actor))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing email column: got %d want 400: %s", rec.Code, rec.Body.String())
	}

	// 2. Empty CSV (header only) -> 200 without DB call
	rec = httptest.NewRecorder()
	h.importStudentsCSV(rec, buildCSVUploadReq(t, "/v1/admin/students/import", "email\n", actor))
	if rec.Code != http.StatusOK {
		t.Fatalf("empty CSV: got %d want 200: %s", rec.Code, rec.Body.String())
	}
	var emptyResp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &emptyResp); err != nil {
		t.Fatalf("unmarshal empty CSV response: %v", err)
	}
	if emptyResp["imported"] != float64(0) || emptyResp["total_rows"] != float64(0) {
		t.Fatalf("unexpected empty CSV response: %+v", emptyResp)
	}

	// 3. > 5000 rows -> 400
	var sb strings.Builder
	sb.WriteString("email\n")
	for i := range 5001 {
		fmt.Fprintf(&sb, "stu%d@adypu.edu.in\n", i)
	}
	rec = httptest.NewRecorder()
	h.importStudentsCSV(rec, buildCSVUploadReq(t, "/v1/admin/students/import", sb.String(), actor))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf(">5000 rows: got %d want 400: %s", rec.Code, rec.Body.String())
	}

	// 4. Malformed CSV quote -> 400
	rec = httptest.NewRecorder()
	h.importStudentsCSV(rec, buildCSVUploadReq(t, "/v1/admin/students/import", "email\n\"unterminated@adypu.edu.in\n", actor))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed CSV: got %d want 400: %s", rec.Code, rec.Body.String())
	}
}

func TestUpdateUserRoleValidation(t *testing.T) {
	t.Parallel()
	h := NewHandler(nil)
	actor := uuid.New()
	target := uuid.New()

	r := chi.NewRouter()
	r.Post("/users/{userId}/role", func(w http.ResponseWriter, req *http.Request) {
		req = req.WithContext(middleware.WithAuthenticatedUserID(req.Context(), actor))
		h.updateUserRole(w, req)
	})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/users/"+target.String()+"/role", strings.NewReader(`{"role":"SUPER_HACKER"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid role: got %d want 400: %s", rec.Code, rec.Body.String())
	}
}

func TestListRateLimitOverridesLimitBounds(t *testing.T) {
	t.Parallel()
	cases := []struct {
		query string
		want  int
	}{
		{"", 50},
		{"?limit=10", 10},
		{"?limit=999", 200},
		{"?limit=notanumber", 50},
		{"?limit=-5", 50},
	}
	for _, tc := range cases {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/admin/rate-limits/overrides"+tc.query, nil)
		if got := httputil.ParseLimit(req, 50, 200); got != tc.want {
			t.Fatalf("query %q: ParseLimit = %d want %d", tc.query, got, tc.want)
		}
	}
}

func openIntegrationPools(t *testing.T) (*database.AppPool, *pgxpool.Pool) {
	t.Helper()
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	adminURL := strings.TrimSpace(os.Getenv("ADMIN_DATABASE_URL"))
	if dbURL == "" || adminURL == "" {
		t.Skip("DATABASE_URL and ADMIN_DATABASE_URL required; skipping admin PostgreSQL integration test")
	}
	pool, err := database.NewAppPool(context.Background(), database.DefaultConfig(dbURL, ""))
	if err != nil {
		t.Fatalf("NewAppPool: %v", err)
	}
	t.Cleanup(pool.Close)
	adminPool, err := pgxpool.New(context.Background(), adminURL)
	if err != nil {
		t.Fatalf("pgxpool.New(ADMIN_DATABASE_URL): %v", err)
	}
	t.Cleanup(adminPool.Close)
	return pool, adminPool
}

func TestAdminIntegrationCSVBatchOverridesAndRoles(t *testing.T) {
	pool, adminPool := openIntegrationPools(t)
	ctx := t.Context()
	suffix := uuid.NewString()[:8]

	adminID := uuid.New()
	studentID := uuid.New()
	mentorID := uuid.New()

	for _, u := range []struct {
		id   uuid.UUID
		role string
	}{
		{adminID, "PLATFORM_ADMIN"},
		{studentID, "STUDENT"},
		{mentorID, "FACULTY_MENTOR"},
	} {
		if _, err := adminPool.Exec(ctx, `
			INSERT INTO users (id, email, full_name, google_sub, global_role)
			VALUES ($1, $2, $3, $4, $5::"GlobalRole")
		`, u.id, fmt.Sprintf("adm-%s-%s@adypu.edu.in", u.role, suffix), u.role+" "+suffix, "sub-"+u.id.String(), u.role); err != nil {
			t.Fatalf("seed users: %v", err)
		}
	}
	t.Cleanup(func() {
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM authorized_students WHERE normalized_email LIKE $1`, "%"+suffix+"@adypu.edu.in")
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM rate_limit_overrides WHERE reason LIKE $1`, "adm-test-"+suffix+"%")
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM users WHERE id = ANY($1::uuid[])`, []uuid.UUID{adminID, studentID, mentorID})
	})

	h := NewHandler(pool)
	authz := middleware.NewAuthorizer(pool, nil)
	r := chi.NewRouter()
	authn := func(next http.Handler) http.Handler { return next }
	r.Route("/v1/admin", func(ar chi.Router) {
		h.Mount(ar, authn, authz)
	})

	// 1. Batched CSV import: mixed-case, duplicate inside CSV, repeated import, and 5,000-row batch.
	csvBody := fmt.Sprintf("Email\n  Alice.%s@ADYPU.EDU.IN \nalice.%s@adypu.edu.in\nbob.%s@adypu.edu.in\n", suffix, suffix, suffix)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, buildCSVUploadReq(t, "/v1/admin/students/import", csvBody, adminID))
	if rec.Code != http.StatusOK {
		t.Fatalf("CSV import 1: got %d want 200: %s", rec.Code, rec.Body.String())
	}
	var imp1 map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &imp1); err != nil {
		t.Fatalf("unmarshal imp1: %v", err)
	}
	if imp1["imported"] != float64(2) || imp1["total_rows"] != float64(3) {
		t.Fatalf("expected imported=2 total_rows=3, got %+v", imp1)
	}

	// Repeated import -> ON CONFLICT DO NOTHING => imported=0
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, buildCSVUploadReq(t, "/v1/admin/students/import", csvBody, adminID))
	if rec.Code != http.StatusOK {
		t.Fatalf("CSV import repeat: got %d want 200: %s", rec.Code, rec.Body.String())
	}
	var imp2 map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &imp2)
	if imp2["imported"] != float64(0) {
		t.Fatalf("expected repeated import imported=0, got %+v", imp2)
	}

	// Maximum 5,000-row batch import
	var sb5k strings.Builder
	sb5k.WriteString("email\n")
	for i := range 5000 {
		fmt.Fprintf(&sb5k, "batch%d.%s@adypu.edu.in\n", i, suffix)
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, buildCSVUploadReq(t, "/v1/admin/students/import", sb5k.String(), adminID))
	if rec.Code != http.StatusOK {
		t.Fatalf("5000-row CSV import: got %d want 200: %s", rec.Code, rec.Body.String())
	}
	var imp5k map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &imp5k)
	if imp5k["imported"] != float64(5000) {
		t.Fatalf("expected 5000 imported, got %+v", imp5k)
	}

	// 2. Role updates & forbidden mutations
	roleReq := func(actor, target uuid.UUID, role string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(middleware.WithAuthenticatedUserID(ctx, actor), http.MethodPost, "/v1/admin/users/"+target.String()+"/role", strings.NewReader(`{"role":"`+role+`"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	if w := roleReq(studentID, mentorID, "PLATFORM_ADMIN"); w.Code != http.StatusForbidden {
		t.Fatalf("STUDENT role mutation: got %d want 403", w.Code)
	}
	if w := roleReq(mentorID, studentID, "FACULTY_ADMIN"); w.Code != http.StatusForbidden {
		t.Fatalf("FACULTY_MENTOR role mutation: got %d want 403", w.Code)
	}
	if w := roleReq(adminID, studentID, "FACULTY_MENTOR"); w.Code != http.StatusOK {
		t.Fatalf("PLATFORM_ADMIN role mutation: got %d want 200: %s", w.Code, w.Body.String())
	}

	// 3. Rate-limit overrides pagination (seed 60 rows, test default=50, limit=10, limit=999->max 200)
	for i := range 60 {
		if _, err := adminPool.Exec(ctx, `
			INSERT INTO rate_limit_overrides (id, subject_type, subject, mode, custom_max, expires_at, reason, created_at)
			VALUES (gen_random_uuid(), 'ip', $1, 'custom_max', 100, $2, $3, now())
		`, fmt.Sprintf("198.51.100.%d", i+10), time.Now().Add(time.Hour), fmt.Sprintf("adm-test-%s-%d", suffix, i)); err != nil {
			t.Fatalf("seed overrides: %v", err)
		}
	}

	getOverrides := func(q string) int {
		req := httptest.NewRequestWithContext(middleware.WithAuthenticatedUserID(ctx, adminID), http.MethodGet, "/v1/admin/rate-limits/overrides"+q, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("GET overrides %q: got %d want 200: %s", q, w.Code, w.Body.String())
		}
		var body struct {
			Data []map[string]any `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal overrides: %v", err)
		}
		return len(body.Data)
	}
	if n := getOverrides(""); n != 50 {
		t.Fatalf("default overrides limit: got %d want 50", n)
	}
	if n := getOverrides("?limit=10"); n != 10 {
		t.Fatalf("explicit overrides limit=10: got %d want 10", n)
	}
	if n := getOverrides("?limit=999"); n < 60 {
		t.Fatalf("max-capped overrides limit=999: got %d want >=60", n)
	}
}
