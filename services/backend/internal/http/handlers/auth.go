// Package handlers provides HTTP transport handlers for the NST-Events Go API.
package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/problem"
)

// AuthHandler serves /auth/* endpoints with Node.js behavioral parity.
type AuthHandler struct {
	svc     *auth.Service
	cfg     config.Config
	cookies auth.CookieConfig
	logger  *slog.Logger
}

// NewAuthHandler constructs an AuthHandler.
func NewAuthHandler(svc *auth.Service, cfg config.Config, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		svc: svc,
		cfg: cfg,
		cookies: auth.CookieConfig{
			Secret:        cfg.CookieSecret,
			AllowInsecure: cfg.AllowInsecureCookiesLocal,
		},
		logger: logger,
	}
}

// Routes returns a chi.Router mounted at /auth.
func (h *AuthHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/google", h.handleGoogleInit)
	r.Get("/google/callback", h.handleGoogleCallback)
	r.Post("/mobile/login-id-token", h.handleMobileLoginIDToken)
	r.Post("/mobile/exchange", h.handleMobileExchange)
	r.With(middleware.ValidateClientPlatform).Post("/refresh", h.handleRefresh)
	r.With(middleware.ValidateClientPlatform).Post("/logout", h.handleLogout)
	return r
}

func (h *AuthHandler) handleGoogleInit(w http.ResponseWriter, r *http.Request) {
	state, err := auth.GenerateRandomHex(16)
	if err != nil {
		writeAuthProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Failed to generate OAuth state")
		return
	}
	nonce, err := auth.GenerateRandomHex(16)
	if err != nil {
		writeAuthProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Failed to generate OAuth nonce")
		return
	}

	platform := "web"
	if r.URL.Query().Get("platform") == "mobile" {
		platform = "mobile"
	}
	statePayload := state + ":" + platform

	http.SetCookie(w, h.cookies.NewOAuthStateCookie(auth.OAuthStateCookieName, statePayload))
	http.SetCookie(w, h.cookies.NewOAuthStateCookie(auth.OAuthNonceCookieName, nonce))

	authURL := h.svc.Google().AuthCodeURL(statePayload, nonce)
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (h *AuthHandler) handleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	platform := "web"
	fail := func(err error, status int) {
		h.logEvent(r, auth.EventInput{
			EventType:     "LOGIN_FAILED",
			Platform:      platform,
			IP:            middleware.ClientIP(r),
			UserAgent:     r.UserAgent(),
			FailureReason: err.Error(),
		})
		http.SetCookie(w, h.cookies.ClearOAuthStateCookie(auth.OAuthStateCookieName))
		http.SetCookie(w, h.cookies.ClearOAuthStateCookie(auth.OAuthNonceCookieName))

		if strings.Contains(r.Header.Get("Accept"), "application/json") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error":      err.Error(),
				"statusCode": status,
			})
			return
		}

		errCode := "authentication_failed"
		if slices.Contains([]string{
			"INSTITUTIONAL_DOMAIN_NOT_ALLOWED",
			"STUDENT_ACCESS_NOT_AUTHORIZED",
			"Account deactivated",
		}, err.Error()) {
			errCode = err.Error()
		}

		escaped := url.QueryEscape(errCode)
		if platform == "mobile" {
			http.Redirect(w, r, "nst-events://(auth)/callback?error="+escaped, http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, strings.TrimRight(h.cfg.WebAppURL, "/")+"/login?error="+escaped, http.StatusSeeOther)
	}

	code := strings.TrimSpace(r.URL.Query().Get("code"))
	queryState := strings.TrimSpace(r.URL.Query().Get("state"))
	if code == "" || queryState == "" {
		fail(errors.New("authorization code and state are required"), http.StatusBadRequest)
		return
	}

	stateCookie, err := r.Cookie(auth.OAuthStateCookieName)
	if err != nil {
		fail(errors.New("invalid OAuth state parameter"), http.StatusUnauthorized)
		return
	}
	cookieState, ok := h.cookies.UnsignCookieValue(stateCookie.Value)
	if !ok || cookieState == "" || cookieState != queryState {
		fail(errors.New("invalid OAuth state parameter"), http.StatusUnauthorized)
		return
	}
	if parts := strings.Split(cookieState, ":"); len(parts) > 0 && parts[len(parts)-1] == "mobile" {
		platform = "mobile"
	}

	nonceCookie, err := r.Cookie(auth.OAuthNonceCookieName)
	if err != nil {
		fail(errors.New("missing OAuth nonce"), http.StatusUnauthorized)
		return
	}
	cookieNonce, ok := h.cookies.UnsignCookieValue(nonceCookie.Value)
	if !ok || cookieNonce == "" {
		fail(errors.New("missing OAuth nonce"), http.StatusUnauthorized)
		return
	}

	// Clear one-time state & nonce cookies immediately to prevent replay even on concurrent callbacks.
	http.SetCookie(w, h.cookies.ClearOAuthStateCookie(auth.OAuthStateCookieName))
	http.SetCookie(w, h.cookies.ClearOAuthStateCookie(auth.OAuthNonceCookieName))

	idToken, err := h.svc.Google().ExchangeCodeForIDToken(r.Context(), code)
	if err != nil {
		fail(err, http.StatusUnauthorized)
		return
	}

	res, err := h.svc.LoginWithIDToken(r.Context(), idToken, cookieNonce, middleware.ClientIP(r), r.UserAgent())
	if err != nil {
		status := http.StatusUnauthorized
		var aErr *auth.Error
		if errors.As(err, &aErr) {
			status = aErr.Status
		}
		fail(err, status)
		return
	}

	h.logEvent(r, auth.EventInput{
		EventType: "LOGIN_SUCCESS",
		UserID:    mustParseUUID(res.User),
		Platform:  platform,
		IP:        middleware.ClientIP(r),
		UserAgent: r.UserAgent(),
	})

	if platform == "mobile" {
		mobileCode, cErr := h.svc.CreateMobileAuthCode(r.Context(), res)
		if cErr != nil {
			fail(cErr, http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "nst-events://(auth)/callback?code="+url.QueryEscape(mobileCode), http.StatusSeeOther)
		return
	}

	http.SetCookie(w, h.cookies.NewRefreshTokenCookie(res.RefreshToken))
	if res.User != nil && res.User.GlobalRole != "" {
		http.SetCookie(w, h.cookies.NewUserRoleCookie(res.User.GlobalRole))
	}
	target := strings.TrimRight(h.cfg.WebAppURL, "/") + "/dashboard"
	if res.User != nil && res.User.GlobalRole == "STUDENT" {
		target = strings.TrimRight(h.cfg.WebAppURL, "/") + "/student/home"
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (h *AuthHandler) handleMobileLoginIDToken(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDToken string `json:"id_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.IDToken) == "" {
		h.logEvent(r, auth.EventInput{
			EventType:     "LOGIN_FAILED",
			Platform:      "mobile",
			IP:            middleware.ClientIP(r),
			UserAgent:     r.UserAgent(),
			FailureReason: "Missing or invalid id_token",
		})
		writeAuthProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid id_token")
		return
	}

	res, err := h.svc.LoginWithIDToken(r.Context(), body.IDToken, "", middleware.ClientIP(r), r.UserAgent())
	if err != nil {
		h.logEvent(r, auth.EventInput{
			EventType:     "LOGIN_FAILED",
			Platform:      "mobile",
			IP:            middleware.ClientIP(r),
			UserAgent:     r.UserAgent(),
			FailureReason: err.Error(),
		})
		writeMappedAuthError(w, err)
		return
	}

	h.logEvent(r, auth.EventInput{
		EventType: "LOGIN_SUCCESS",
		UserID:    mustParseUUID(res.User),
		Platform:  "mobile",
		IP:        middleware.ClientIP(r),
		UserAgent: r.UserAgent(),
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":  res.AccessToken,
		"refresh_token": res.RefreshToken,
		"expires_in":    res.ExpiresIn,
	})
}

func (h *AuthHandler) handleMobileExchange(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Code) == "" {
		h.logEvent(r, auth.EventInput{
			EventType:     "LOGIN_FAILED",
			Platform:      "mobile",
			IP:            middleware.ClientIP(r),
			UserAgent:     r.UserAgent(),
			FailureReason: "Missing or invalid authorization code",
		})
		writeAuthProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid authorization code")
		return
	}

	res, err := h.svc.RedeemMobileAuthCode(r.Context(), body.Code)
	if err != nil || res == nil {
		reason := "Invalid, expired, or already-used authorization code"
		if err != nil {
			reason = err.Error()
		}
		h.logEvent(r, auth.EventInput{
			EventType:     "LOGIN_FAILED",
			Platform:      "mobile",
			IP:            middleware.ClientIP(r),
			UserAgent:     r.UserAgent(),
			FailureReason: reason,
		})
		writeAuthProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid, expired, or already-used authorization code")
		return
	}

	h.logEvent(r, auth.EventInput{
		EventType: "LOGIN_SUCCESS",
		UserID:    mustParseUUID(res.User),
		Platform:  "mobile",
		IP:        middleware.ClientIP(r),
		UserAgent: r.UserAgent(),
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":  res.AccessToken,
		"refresh_token": res.RefreshToken,
		"expires_in":    res.ExpiresIn,
	})
}

func (h *AuthHandler) handleRefresh(w http.ResponseWriter, r *http.Request) {
	rawToken := extractRefreshToken(r)
	if rawToken == "" {
		writeAuthProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing refresh token cookie")
		return
	}

	res, err := h.svc.RefreshTokens(r.Context(), rawToken, middleware.ClientIP(r), r.UserAgent())
	if err != nil {
		if !strings.Contains(err.Error(), "reuse detected") {
			h.logEvent(r, auth.EventInput{
				EventType:     "REFRESH_FAILED",
				Platform:      clientPlatform(r),
				IP:            middleware.ClientIP(r),
				UserAgent:     r.UserAgent(),
				FailureReason: err.Error(),
			})
		}
		writeMappedAuthError(w, err)
		return
	}

	http.SetCookie(w, h.cookies.NewRefreshTokenCookie(res.RefreshToken))
	if res.User != nil && res.User.GlobalRole != "" {
		http.SetCookie(w, h.cookies.NewUserRoleCookie(res.User.GlobalRole))
	}

	payload := map[string]any{
		"access_token": res.AccessToken,
		"expires_in":   res.ExpiresIn,
		"user":         res.User,
	}
	if clientPlatform(r) == "mobile" {
		payload["refresh_token"] = res.RefreshToken
	}
	writeJSON(w, http.StatusOK, payload)
}

func (h *AuthHandler) handleLogout(w http.ResponseWriter, r *http.Request) {
	rawToken := extractRefreshToken(r)
	uid, _ := h.svc.Logout(r.Context(), rawToken)

	h.logEvent(r, auth.EventInput{
		EventType: "LOGOUT",
		UserID:    uid,
		Platform:  clientPlatform(r),
		IP:        middleware.ClientIP(r),
		UserAgent: r.UserAgent(),
	})

	http.SetCookie(w, h.cookies.ClearRefreshTokenCookie())
	http.SetCookie(w, h.cookies.ClearUserRoleCookie())
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) logEvent(r *http.Request, in auth.EventInput) {
	if h.svc == nil || h.svc.Telemetry() == nil {
		return
	}
	in.AppVersion = r.Header.Get("X-App-Version")
	h.svc.Telemetry().LogAsync(r.Context(), in)
}

func extractRefreshToken(r *http.Request) string {
	for _, name := range []string{auth.RefreshTokenCookieName, "refresh_token"} {
		if c, err := r.Cookie(name); err == nil && strings.TrimSpace(c.Value) != "" {
			return strings.TrimSpace(c.Value)
		}
	}
	if r.Body != nil {
		var body struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil && strings.TrimSpace(body.RefreshToken) != "" {
			return strings.TrimSpace(body.RefreshToken)
		}
	}
	return ""
}

func clientPlatform(r *http.Request) string {
	if strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Client-Platform")), "mobile") {
		return "mobile"
	}
	return "web"
}

func writeMappedAuthError(w http.ResponseWriter, err error) {
	var aErr *auth.Error
	if errors.As(err, &aErr) {
		writeAuthProblem(w, aErr.Status, aErr.Code, aErr.Message)
		return
	}
	writeAuthProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Authentication failed")
}

func writeAuthProblem(w http.ResponseWriter, status int, code, detail string) {
	typeURI := "https://api.nstsdc.org/errors/internal-error"
	switch status {
	case http.StatusBadRequest:
		typeURI = "https://api.nstsdc.org/errors/bad-request"
	case http.StatusUnauthorized:
		typeURI = "https://api.nstsdc.org/errors/unauthorized"
	case http.StatusForbidden:
		typeURI = "https://api.nstsdc.org/errors/forbidden"
	case http.StatusNotFound:
		typeURI = "https://api.nstsdc.org/errors/not-found"
	}
	problem.Write(w, problem.Details{
		Type:   typeURI,
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
		Code:   code,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
