package middleware

import (
	"errors"
	"net/http"
	"strings"
	"time"
)

const (
	// DefaultBodyLimitBytes matches Express's 100 KiB JSON/urlencoded body limit.
	DefaultBodyLimitBytes int64 = 100 * 1024
	// PolicyBodyLimitBytes matches /v1/admin/policies 256 KiB limit.
	PolicyBodyLimitBytes int64 = 256 * 1024
	// StudentImportBodyLimitBytes caps CSV/multipart student import at 2 MiB.
	StudentImportBodyLimitBytes int64 = 2 * 1024 * 1024

	// StandardDeadline is applied per-request via http.ResponseController for normal JSON routes.
	StandardDeadline = 15 * time.Second
	// UploadDeadline is applied for /v1/admin/students/import and CSV exports.
	UploadDeadline = 60 * time.Second
)

// RouteLimits applies route-specific body size limits and ResponseController deadlines,
// leaving SSE streaming endpoints free of global request write deadlines.
func RouteLimits(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		isSSE := path == "/v1/notifications/live" ||
			(strings.HasPrefix(path, "/v1/events/") && strings.HasSuffix(path, "/live"))

		limit := DefaultBodyLimitBytes
		deadline := StandardDeadline
		switch {
		case strings.HasPrefix(path, "/v1/admin/students/import"):
			limit = StudentImportBodyLimitBytes
			deadline = UploadDeadline
		case strings.HasPrefix(path, "/v1/tekron/admin/events/") && strings.HasSuffix(path, "/import"):
			limit = StudentImportBodyLimitBytes
			deadline = UploadDeadline
		case strings.HasSuffix(path, "/attendance/export"):
			deadline = UploadDeadline
		case strings.HasPrefix(path, "/v1/admin/policies"):
			limit = PolicyBodyLimitBytes
		}

		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, limit)
		}

		if !isSSE {
			rc := http.NewResponseController(w)
			now := time.Now()
			// Ignore ErrNotSupported (e.g., httptest.ResponseRecorder in unit tests).
			if err := rc.SetReadDeadline(now.Add(deadline)); err != nil && !errors.Is(err, http.ErrNotSupported) {
				http.Error(w, "failed to configure request deadline", http.StatusInternalServerError)
				return
			}
			if err := rc.SetWriteDeadline(now.Add(deadline)); err != nil && !errors.Is(err, http.ErrNotSupported) {
				http.Error(w, "failed to configure response deadline", http.StatusInternalServerError)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
