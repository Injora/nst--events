package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
)

type mockGoogleClient struct{}

func (m mockGoogleClient) AuthCodeURL(state, nonce string) string {
	return "https://accounts.google.com/o/oauth2/v2/auth?state=" + url.QueryEscape(state) + "&nonce=" + url.QueryEscape(nonce)
}

func (m mockGoogleClient) ExchangeCodeForIDToken(_ context.Context, _ string) (string, error) {
	return "mock-id-token", nil
}

func (m mockGoogleClient) VerifyIDToken(_ context.Context, _, _ string) (auth.VerifiedGoogleUser, error) {
	return auth.VerifiedGoogleUser{}, nil
}

func TestAuthHandlersStateNonceAndLogout(t *testing.T) {
	cfg := config.Config{
		CookieSecret: "12345678901234567890123456789012",
		JWTSecret:    "12345678901234567890123456789012",
		WebAppURL:    "http://localhost:3000",
	}
	jwtSvc, _ := auth.NewJWTService(cfg.JWTSecret)
	svc := auth.NewService(cfg, nil, jwtSvc, mockGoogleClient{}, nil, nil)
	r := NewAuthHandler(svc, cfg, nil).Routes()

	// 1. GET /google sets signed oauth_state and oauth_nonce cookies and redirects
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/google?platform=web", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("GET /google: got %d want 302", rec.Code)
	}
	var stateCookie, nonceCookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.OAuthStateCookieName {
			stateCookie = c
		}
		if c.Name == auth.OAuthNonceCookieName {
			nonceCookie = c
		}
	}
	if stateCookie == nil || nonceCookie == nil {
		t.Fatal("expected oauth_state and oauth_nonce cookies")
	}

	// 2. Callback with mismatched state returns 401 when Accept: application/json
	req = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/google/callback?code=abc&state=wrong", nil)
	req.Header.Set("Accept", "application/json")
	req.AddCookie(stateCookie)
	req.AddCookie(nonceCookie)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("mismatched state: got %d want 401", rec.Code)
	}

	// 3. Callback with missing nonce cookie returns 401
	cc := auth.CookieConfig{Secret: cfg.CookieSecret}
	rawState, _ := cc.UnsignCookieValue(stateCookie.Value)
	req = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/google/callback?code=abc&state="+url.QueryEscape(rawState), nil)
	req.Header.Set("Accept", "application/json")
	req.AddCookie(stateCookie)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing nonce: got %d want 401", rec.Code)
	}

	// 4. Logout without X-Client-Platform -> 400; with X-Client-Platform: web -> 204 and clears cookies
	req = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/logout", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("logout missing header: got %d want 400", rec.Code)
	}

	req = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/logout", strings.NewReader(`{}`))
	req.Header.Set("X-Client-Platform", "web")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout valid: got %d want 204", rec.Code)
	}
}
