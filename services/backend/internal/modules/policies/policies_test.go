package policies

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func TestPoliciesHandlerValidationAndRoutes(t *testing.T) {
	t.Parallel()
	h := NewHandler(nil)
	pubRouter := h.PublicRoutes()

	uid := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	passthrough := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(middleware.WithAuthenticatedUserID(r.Context(), uid)))
		})
	}
	authz := middleware.NewAuthorizer(nil, nil)
	adminRouter := h.AdminRoutes(passthrough, authz)

	t.Run("getPublished rejects oversized slug", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/"+strings.Repeat("a", 65), nil)
		rec := httptest.NewRecorder()
		pubRouter.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("getPublished with valid slug and nil pool returns 500 cleanly", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/privacy-policy", nil)
		rec := httptest.NewRecorder()
		pubRouter.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("admin route fails closed with nil pool", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/privacy-policy", nil)
		rec := httptest.NewRecorder()
		adminRouter.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("updateAdmin rejects unauthenticated caller", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/privacy-policy", strings.NewReader(`{"content":"ok"}`))
		rec := httptest.NewRecorder()
		h.updateAdmin(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})
}
