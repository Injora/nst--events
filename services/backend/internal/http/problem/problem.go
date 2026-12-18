// Package problem implements RFC 7807 Problem Details JSON responses.
package problem

import (
	"encoding/json"
	"net/http"
)

// ContentType is the standard media type for RFC 7807 Problem Details.
const ContentType = "application/problem+json; charset=utf-8"

// Details represents an RFC 7807 error payload matching NST-Events API conventions.
type Details struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Detail    string `json:"detail"`
	Code      string `json:"code,omitempty"`
	Instance  string `json:"instance,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

// Write serializes d as RFC 7807 JSON to w with the appropriate status code.
func Write(w http.ResponseWriter, d Details) {
	status := d.Status
	if status < 400 || status > 599 {
		status = http.StatusInternalServerError
		d.Status = status
	}
	if d.Type == "" {
		d.Type = "about:blank"
	}

	payload, err := json.Marshal(d)
	if err != nil {
		w.Header().Set("Content-Type", ContentType)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"type":"https://api.nstsdc.org/errors/internal-server-error","title":"Internal Server Error","status":500,"detail":"An unexpected error occurred"}`))
		return
	}

	w.Header().Set("Content-Type", ContentType)
	w.WriteHeader(status)
	_, _ = w.Write(payload)
}
