package eventforms

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func TestEventFormsAuthAndValidation(t *testing.T) {
	t.Parallel()
	h := NewHandler(nil)

	// Unauthenticated createForm -> 401
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/events/"+uuid.NewString()+"/forms", nil)
	rec := httptest.NewRecorder()
	h.createForm(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated createForm: got %d want 401", rec.Code)
	}

	// Invalid event UUID on createForm -> 400/422
	r := chi.NewRouter()
	r.Post("/{id}/forms", h.createForm)
	req = httptest.NewRequestWithContext(
		middleware.WithAuthenticatedUserID(t.Context(), uuid.New()),
		http.MethodPost,
		"/bad-uuid/forms",
		strings.NewReader(`{"title":"Feedback"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid event id: got %d want 400/422", rec.Code)
	}
}
