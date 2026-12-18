package eventresults

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func TestEventResultsAuthAndValidation(t *testing.T) {
	t.Parallel()
	h := NewHandler(nil)

	// Unauthenticated getManage & publish via Chi route -> 401
	r := chi.NewRouter()
	r.Get("/{id}/results/manage", h.getManage)
	r.Post("/{id}/results/publish", h.publish)
	r.Post("/{id}/results/report", h.reportResult)
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/" + uuid.NewString() + "/results/manage"},
		{http.MethodPost, "/" + uuid.NewString() + "/results/publish"},
	} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("unauthenticated %s %s: got %d want 401", tc.method, tc.path, rec.Code)
		}
	}

	// Unauthenticated reportResult -> 401 (M6)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/"+uuid.NewString()+"/results/report", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated reportResult: got %d want 401", rec.Code)
	}

	// Authenticated reportResult with empty/missing JSON -> 400
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(middleware.WithAuthenticatedUserID(t.Context(), uuid.New()), http.MethodPost, "/"+uuid.NewString()+"/results/report", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("reportResult missing body: got %d want 400", rec.Code)
	}

	// Invalid event UUID -> 400/422
	req := httptest.NewRequestWithContext(
		middleware.WithAuthenticatedUserID(t.Context(), uuid.New()),
		http.MethodGet,
		"/invalid-uuid/results/manage",
		nil,
	)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid event id: got %d want 400/422", rec.Code)
	}
}
