package academics

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func TestAcademicsHandlerAuthAndPoolValidation(t *testing.T) {
	t.Parallel()
	h := NewHandler(nil)

	t.Run("ListBatches requires authenticated user", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/academic-batches", nil)
		rec := httptest.NewRecorder()
		h.ListBatches(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("ListPrograms requires authenticated user", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/academic-programs", nil)
		rec := httptest.NewRecorder()
		h.ListPrograms(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("ListBatches with nil pool returns 500 cleanly", func(t *testing.T) {
		t.Parallel()
		uid := uuid.MustParse("11111111-1111-4111-8111-111111111111")
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/academic-batches", nil)
		req = req.WithContext(middleware.WithAuthenticatedUserID(req.Context(), uid))
		rec := httptest.NewRecorder()
		h.ListBatches(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("ListPrograms with nil pool returns 500 cleanly", func(t *testing.T) {
		t.Parallel()
		uid := uuid.MustParse("11111111-1111-4111-8111-111111111111")
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/academic-programs", nil)
		req = req.WithContext(middleware.WithAuthenticatedUserID(req.Context(), uid))
		rec := httptest.NewRecorder()
		h.ListPrograms(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}
