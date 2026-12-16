package httputil

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func TestHandleErrorAndHelpers(t *testing.T) {
	// DomainError -> RFC7807
	rec := httptest.NewRecorder()
	HandleError(rec, Forbidden("denied"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}

	// pgx.ErrNoRows -> 404
	rec = httptest.NewRecorder()
	HandleError(rec, pgx.ErrNoRows)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}

	// PostgreSQL unique violation -> 409
	rec = httptest.NewRecorder()
	HandleError(rec, &pgconn.PgError{Code: "23505"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec.Code)
	}

	// DecodeJSON
	var dst struct {
		Name string `json:"name"`
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{"name":"ok"}`))
	if err := DecodeJSON(req, &dst); err != nil || dst.Name != "ok" {
		t.Fatalf("DecodeJSON failed: %v %+v", err, dst)
	}
	badReq := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{`))
	if err := DecodeJSON(badReq, &dst); err == nil {
		t.Fatal("expected DecodeJSON error for invalid JSON")
	}

	// ParseLimit bounds
	if ParseLimit(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?limit=500", nil), 20, 100) != 100 {
		t.Fatal("expected limit clamped to 100")
	}
	if ParseLimit(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?limit=-1", nil), 20, 100) != 20 {
		t.Fatal("expected negative limit fallback to 20")
	}

	// RequireUserID
	if _, err := RequireUserID(req); err == nil {
		t.Fatal("expected 401 when user missing from context")
	}
	uid := uuid.New()
	authReq := req.WithContext(middleware.WithAuthenticatedUserID(req.Context(), uid))
	gotUID, err := RequireUserID(authReq)
	if err != nil || gotUID != uid {
		t.Fatalf("RequireUserID got %v, err=%v", gotUID, err)
	}
}
