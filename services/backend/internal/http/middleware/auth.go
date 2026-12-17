package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/problem"
)

type authContextKey int

const userIDKey authContextKey = iota + 1

// Authenticator validates an access token and returns the active user's UUID.
type Authenticator interface {
	Authenticate(ctx context.Context, rawToken string) (uuid.UUID, error)
}

// WithAuthenticatedUserID attaches an authenticated user UUID to ctx.
func WithAuthenticatedUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// UserIDFromContext extracts the authenticated user UUID from ctx.
func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)
	if !ok || id == uuid.Nil {
		return uuid.Nil, false
	}
	return id, true
}

// Authenticate enforces Bearer JWT authentication + live securityVersion check.
func Authenticate(authn Authenticator, logger *slog.Logger) func(http.Handler) http.Handler {
	return authenticateMiddleware(authn, logger, true, false)
}

// AuthenticateSSE enforces Bearer JWT authentication via Authorization header or ?token= query parameter
// (required for browser EventSource compatibility).
func AuthenticateSSE(authn Authenticator, logger *slog.Logger) func(http.Handler) http.Handler {
	return authenticateMiddleware(authn, logger, true, true)
}

// OptionalAuthenticate authenticates if a Bearer header is present, or allows anonymous access when absent.
func OptionalAuthenticate(authn Authenticator, logger *slog.Logger) func(http.Handler) http.Handler {
	return authenticateMiddleware(authn, logger, false, false)
}

// TokenFromRequest extracts the Bearer token from the Authorization header, or from ?token=
// when allowQueryToken is true.
func TokenFromRequest(r *http.Request, allowQueryToken bool) string {
	rawHeader := r.Header.Get("Authorization")
	if rawHeader != "" && strings.HasPrefix(rawHeader, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(rawHeader, "Bearer "))
	}
	if allowQueryToken {
		return strings.TrimSpace(r.URL.Query().Get("token"))
	}
	return ""
}

func authenticateMiddleware(authn Authenticator, logger *slog.Logger, required, allowQueryToken bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := TokenFromRequest(r, allowQueryToken)

			if token == "" {
				if !required {
					next.ServeHTTP(w, r)
					return
				}
				writeProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid Authorization header")
				return
			}

			if authn == nil {
				writeProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Authentication service unavailable")
				return
			}

			uid, err := authn.Authenticate(r.Context(), token)
			if err != nil {
				var aErr *auth.Error
				if errors.As(err, &aErr) {
					writeProblem(w, aErr.Status, aErr.Code, aErr.Message)
					return
				}
				if logger != nil {
					logger.Error("authenticate_lookup_failed", slog.String("error", err.Error()))
				}
				writeProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Authentication verification failed")
				return
			}

			ctx := WithAuthenticatedUserID(r.Context(), uid)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ValidateClientPlatform enforces the SEC-11 X-Client-Platform: web|mobile header.
func ValidateClientPlatform(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		platform := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Client-Platform")))
		if platform != "web" && platform != "mobile" {
			writeProblem(w, http.StatusBadRequest, "BAD_REQUEST", `Missing or invalid X-Client-Platform header. Expected "web" or "mobile".`)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeProblem(w http.ResponseWriter, status int, code, detail string) {
	title := http.StatusText(status)
	if title == "" {
		title = "Error"
	}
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
		Title:  title,
		Status: status,
		Detail: detail,
		Code:   code,
	})
}
