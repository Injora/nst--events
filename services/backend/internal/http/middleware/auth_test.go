package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
)

type stubAuthenticator struct {
	fn func(ctx context.Context, token string) (uuid.UUID, error)
}

func (s stubAuthenticator) Authenticate(ctx context.Context, token string) (uuid.UUID, error) {
	return s.fn(ctx, token)
}

func TestAuthenticateMiddleware(t *testing.T) {
	expectedUID := uuid.New()
	authn := stubAuthenticator{
		fn: func(_ context.Context, token string) (uuid.UUID, error) {
			switch token {
			case "valid":
				return expectedUID, nil
			case "revoked":
				return uuid.Nil, &auth.Error{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "Session revoked"}
			case "deactivated":
				return uuid.Nil, &auth.Error{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "Account deactivated"}
			default:
				return uuid.Nil, errors.New("db connection error")
			}
		},
	}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid, ok := UserIDFromContext(r.Context())
		if !ok {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		if uid != expectedUID {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	h := Authenticate(authn, nil)(nextHandler)

	// Missing header -> 401
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing header: got %d want 401", rec.Code)
	}

	// Revoked securityVersion -> 401
	req = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer revoked")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked: got %d want 401", rec.Code)
	}

	// Deactivated account -> 403
	req = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer deactivated")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("deactivated: got %d want 403", rec.Code)
	}

	// DB failure -> fails closed with 500
	req = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer dberr")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("db failure: got %d want 500", rec.Code)
	}

	// Valid -> 200
	req = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer valid")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid: got %d want 200", rec.Code)
	}

	// OptionalAuthenticate without header passes through
	optH := OptionalAuthenticate(authn, nil)(nextHandler)
	req = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	rec = httptest.NewRecorder()
	optH.ServeHTTP(rec, req)
	if rec.Code != http.StatusTeapot {
		t.Fatalf("optional without header: got %d want 418", rec.Code)
	}
}

func TestValidateClientPlatformAndFailClosedAuthorizer(t *testing.T) {
	okH := ValidateClientPlatform(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for _, tc := range []struct {
		hdr  string
		want int
	}{
		{"", http.StatusBadRequest},
		{"desktop", http.StatusBadRequest},
		{"web", http.StatusOK},
		{"MOBILE", http.StatusOK},
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/auth/refresh", nil)
		if tc.hdr != "" {
			req.Header.Set("X-Client-Platform", tc.hdr)
		}
		rec := httptest.NewRecorder()
		okH.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("header=%q: got %d want %d", tc.hdr, rec.Code, tc.want)
		}
	}

	// Authorizer with nil pool must fail closed when user context is present
	authz := NewAuthorizer(nil, nil)
	guarded := authz.RequireRole("PLATFORM_ADMIN")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin", nil)
	req = req.WithContext(WithAuthenticatedUserID(req.Context(), uuid.New()))
	rec := httptest.NewRecorder()
	guarded.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("nil pool fail-closed: got %d want 500", rec.Code)
	}
}
