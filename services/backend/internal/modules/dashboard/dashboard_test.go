package dashboard

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func TestDashboardSummaryValidation(t *testing.T) {
	t.Parallel()
	h := NewHandler(nil)

	t.Run("Summary requires authenticated user", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/dashboard/summary", nil)
		rec := httptest.NewRecorder()
		h.Summary(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("Summary with nil pool returns 500 cleanly", func(t *testing.T) {
		t.Parallel()
		uid := uuid.MustParse("11111111-1111-4111-8111-111111111111")
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/dashboard/summary", nil)
		req = req.WithContext(middleware.WithAuthenticatedUserID(req.Context(), uid))
		rec := httptest.NewRecorder()
		h.Summary(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}
