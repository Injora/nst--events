package projects

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func TestProjectsAuthAndValidation(t *testing.T) {
	t.Parallel()
	h := NewHandler(nil)

	// Unauthenticated private handlers -> 401
	for _, fn := range []http.HandlerFunc{h.listMine, h.create, h.adminList} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/projects", nil)
		rec := httptest.NewRecorder()
		fn(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 when unauthenticated, got %d", rec.Code)
		}
	}

	// Invalid UUID param -> 400/422
	r := chi.NewRouter()
	r.Get("/{id}/contributors", h.listContributors)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/not-a-uuid/contributors", nil))
	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid project id: got %d want 400/422", rec.Code)
	}

	// Empty title on create -> 400
	req := httptest.NewRequestWithContext(
		middleware.WithAuthenticatedUserID(t.Context(), uuid.New()),
		http.MethodPost,
		"/v1/projects",
		strings.NewReader(`{"title":"   "}`),
	)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.create(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty project title: got %d want 400: %s", rec.Code, rec.Body.String())
	}
}
