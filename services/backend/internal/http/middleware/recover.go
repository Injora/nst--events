package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"

	"github.com/nst-sdc/nst--events/services/backend/internal/http/problem"
)

var secretRedactionRe = regexp.MustCompile(`(?i)(bearer\s+[a-z0-9._-]+|ticket=[^&\s]+|sse_v1\.[^\s]+|eyJ[a-zA-Z0-9_-]+\.[a-zA-Z0-9_-]+\.[a-zA-Z0-9_-]+)`)

func redactPanicText(s string) string {
	return secretRedactionRe.ReplaceAllString(s, "[REDACTED]")
}

// Recover catches panics in downstream handlers, logs redacted server-side diagnostics, and writes RFC 7807 500 JSON.
func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func(ctx context.Context) {
				if rec := recover(); rec != nil {
					if logger != nil {
						logger.ErrorContext(
							ctx,
							"http handler panic recovered",
							slog.String("request_id", GetRequestID(ctx)),
							slog.String("method", r.Method),
							slog.String("path", r.URL.Path),
							slog.String("panic", redactPanicText(fmt.Sprintf("%v", rec))),
							slog.String("stack", redactPanicText(string(debug.Stack()))),
						)
					}
					problem.Write(w, problem.Details{
						Type:   "https://api.nstsdc.org/errors/internal-server-error",
						Title:  "Internal Server Error",
						Status: http.StatusInternalServerError,
						Detail: "An unexpected internal error occurred.",
						Code:   "INTERNAL_ERROR",
					})
				}
			}(r.Context())
			next.ServeHTTP(w, r)
		})
	}
}
