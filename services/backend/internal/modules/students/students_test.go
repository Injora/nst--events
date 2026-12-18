package students

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func TestStudentsAuthAndHandleValidation(t *testing.T) {
	t.Parallel()
	h := NewHandler(nil)

	// Unauthenticated profile mutations -> 401
	for _, fn := range []http.HandlerFunc{h.getMe, h.updateMe, h.updateVisibility, h.claimHandle} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPatch, "/v1/students/me", nil)
		rec := httptest.NewRecorder()
		fn(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("unauthenticated handler: got %d want 401", rec.Code)
		}
	}

	// Invalid handle format on claimHandle -> 400
	req := httptest.NewRequestWithContext(
		middleware.WithAuthenticatedUserID(t.Context(), uuid.New()),
		http.MethodPost,
		"/v1/students/me/handle",
		strings.NewReader(`{"handle":"INVALID HANDLE!"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.claimHandle(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid handle: got %d want 400: %s", rec.Code, rec.Body.String())
	}
}
