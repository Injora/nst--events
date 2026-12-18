package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strings"
	"time"
)

// Cookie names used across web and mobile authentication flows.
const (
	RefreshTokenCookieName = "refreshToken"
	OAuthStateCookieName   = "oauth_state"
	OAuthNonceCookieName   = "oauth_nonce"
	UserRoleCookieName     = "user_role"
)

// CookieConfig controls cookie security attributes and HMAC signing.
type CookieConfig struct {
	Secret        string
	AllowInsecure bool
}

// SignCookieValue signs val using Express cookie-parser's HMAC-SHA256 format: "s:<val>.<base64nopad>".
func (c CookieConfig) SignCookieValue(val string) string {
	mac := hmac.New(sha256.New, []byte(c.Secret))
	_, _ = mac.Write([]byte(val))
	sig := base64.RawStdEncoding.EncodeToString(mac.Sum(nil))
	return "s:" + val + "." + sig
}

// UnsignCookieValue verifies an Express cookie-parser signed cookie value and returns the payload.
func (c CookieConfig) UnsignCookieValue(signed string) (string, bool) {
	if !strings.HasPrefix(signed, "s:") {
		return "", false
	}
	body := signed[2:]
	dotIdx := strings.LastIndexByte(body, '.')
	if dotIdx <= 0 {
		return "", false
	}
	val := body[:dotIdx]
	providedSig := body[dotIdx+1:]

	mac := hmac.New(sha256.New, []byte(c.Secret))
	_, _ = mac.Write([]byte(val))
	expectedSig := base64.RawStdEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(providedSig), []byte(expectedSig)) {
		return "", false
	}
	return val, true
}

// NewRefreshTokenCookie builds the HttpOnly SameSite=Strict refresh token cookie.
func (c CookieConfig) NewRefreshTokenCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name:     RefreshTokenCookieName,
		Value:    token,
		Path:     "/auth",
		HttpOnly: true,
		Secure:   !c.AllowInsecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int((30 * 24 * time.Hour).Seconds()),
	}
}

// ClearRefreshTokenCookie expires the refresh token cookie.
func (c CookieConfig) ClearRefreshTokenCookie() *http.Cookie {
	return &http.Cookie{
		Name:     RefreshTokenCookieName,
		Value:    "",
		Path:     "/auth",
		HttpOnly: true,
		Secure:   !c.AllowInsecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
	}
}

// NewOAuthStateCookie builds a signed HttpOnly SameSite=Lax cookie for OAuth state/nonce.
func (c CookieConfig) NewOAuthStateCookie(name, value string) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    c.SignCookieValue(value),
		Path:     "/auth",
		HttpOnly: true,
		Secure:   !c.AllowInsecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int((10 * time.Minute).Seconds()),
	}
}

// ClearOAuthStateCookie expires an OAuth state or nonce cookie.
func (c CookieConfig) ClearOAuthStateCookie(name string) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/auth",
		HttpOnly: true,
		Secure:   !c.AllowInsecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
	}
}

// NewUserRoleCookie builds the non-HttpOnly UI routing hint cookie matching Node's getUserRoleCookieOptions.
func (c CookieConfig) NewUserRoleCookie(globalRole string) *http.Cookie {
	return &http.Cookie{
		Name:     UserRoleCookieName,
		Value:    globalRole,
		Path:     "/",
		HttpOnly: false,
		Secure:   !c.AllowInsecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int((30 * 24 * time.Hour).Seconds()),
	}
}

// ClearUserRoleCookie expires the user_role cookie.
func (c CookieConfig) ClearUserRoleCookie() *http.Cookie {
	return &http.Cookie{
		Name:     UserRoleCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: false,
		Secure:   !c.AllowInsecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
	}
}
