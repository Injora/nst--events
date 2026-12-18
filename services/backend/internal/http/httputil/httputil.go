// Package httputil provides shared HTTP request parsing, validation, and RFC 7807 response helpers.
package httputil

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/problem"
)

// DomainError is a typed HTTP error returned by domain services.
type DomainError struct {
	Status int
	Code   string
	Detail string
	Err    error
}

func (e *DomainError) Error() string {
	if e.Detail != "" {
		return e.Detail
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Code
}

func (e *DomainError) Unwrap() error { return e.Err }

// HTTPProblem returns the HTTP status, error code, and detail for RFC 7807 error mapping.
func (e *DomainError) HTTPProblem() (int, string, string) {
	return e.Status, e.Code, e.Detail
}

// BadRequest constructs a 400 DomainError.
func BadRequest(detail string) *DomainError {
	return &DomainError{Status: http.StatusBadRequest, Code: "BAD_REQUEST", Detail: detail}
}

// Unauthorized constructs a 401 DomainError.
func Unauthorized(detail string) *DomainError {
	return &DomainError{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Detail: detail}
}

// Forbidden constructs a 403 DomainError.
func Forbidden(detail string) *DomainError {
	return &DomainError{Status: http.StatusForbidden, Code: "FORBIDDEN", Detail: detail}
}

// NotFound constructs a 404 DomainError.
func NotFound(detail string) *DomainError {
	return &DomainError{Status: http.StatusNotFound, Code: "NOT_FOUND", Detail: detail}
}

// Conflict constructs a 409 DomainError.
func Conflict(code, detail string) *DomainError {
	if code == "" {
		code = "CONFLICT"
	}
	return &DomainError{Status: http.StatusConflict, Code: code, Detail: detail}
}

// UnprocessableEntity constructs a 422 DomainError.
func UnprocessableEntity(detail string) *DomainError {
	return &DomainError{Status: http.StatusUnprocessableEntity, Code: "UNPROCESSABLE_ENTITY", Detail: detail}
}

// WriteJSON writes a JSON response with status code.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// WriteProblem writes an RFC 7807 ProblemDetails response.
func WriteProblem(w http.ResponseWriter, status int, code, detail string) {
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
	case http.StatusConflict:
		typeURI = "https://api.nstsdc.org/errors/conflict"
	}
	problem.Write(w, problem.Details{
		Type:   typeURI,
		Title:  title,
		Status: status,
		Detail: detail,
		Code:   code,
	})
}

// HandleError maps DomainError, pgx.ErrNoRows, and database SQLSTATE errors to RFC 7807 responses.
func HandleError(w http.ResponseWriter, err error) {
	var dErr *DomainError
	if errors.As(err, &dErr) {
		WriteProblem(w, dErr.Status, dErr.Code, dErr.Detail)
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		WriteProblem(w, http.StatusNotFound, "NOT_FOUND", "Resource not found")
		return
	}
	if mapped := database.MapError(err); mapped != nil {
		problem.Write(w, problem.Details{
			Type:   mapped.Type,
			Title:  mapped.Title,
			Status: mapped.HTTPStatus,
			Detail: mapped.Detail,
			Code:   mapped.Code,
		})
		return
	}
	WriteProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "An unexpected error occurred")
}

// DecodeJSON decodes a JSON request body into dst and returns a 400 DomainError on failure.
func DecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return BadRequest("Request body is required")
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return BadRequest("Invalid JSON request body")
	}
	return nil
}

// ValidateHTTPURL ensures raw is a valid http:// or https:// URL with a non-empty host,
// rejecting javascript:, data:, vbscript:, and other unsafe URI schemes (L10).
func ValidateHTTPURL(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if len(trimmed) > 2048 {
		return BadRequest("URL must not exceed 2048 characters")
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return BadRequest("URL must be a valid http or https URL")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return BadRequest("URL scheme must be http or https")
	}
	return nil
}

// ParseUUIDParam parses a chi URL parameter as a non-nil UUID.
func ParseUUIDParam(r *http.Request, name string) (uuid.UUID, error) {
	raw := strings.TrimSpace(chi.URLParam(r, name))
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, BadRequest("Invalid " + name + " UUID")
	}
	return id, nil
}

// RequireUserID extracts the authenticated user UUID from request context.
func RequireUserID(r *http.Request) (uuid.UUID, error) {
	uid, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		return uuid.Nil, Unauthorized("Unauthorized")
	}
	return uid, nil
}

// ParseLimit parses a bounded positive integer limit query parameter.
func ParseLimit(r *http.Request, defaultVal, maxVal int) int {
	raw := strings.TrimSpace(r.URL.Query().Get("limit"))
	if raw == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return defaultVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
