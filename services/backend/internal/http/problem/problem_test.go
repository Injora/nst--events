package problem

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWrite(t *testing.T) {
	rec := httptest.NewRecorder()
	in := Details{
		Type:      "https://api.nstsdc.org/errors/bad-request",
		Title:     "Bad Request",
		Status:    http.StatusBadRequest,
		Detail:    "Validation failed",
		Code:      "VALIDATION_ERROR",
		Instance:  "/v1/events",
		RequestID: "req-42",
	}

	Write(rec, in)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if got := rec.Header().Get("Content-Type"); got != ContentType {
		t.Fatalf("Content-Type = %q, want %q", got, ContentType)
	}

	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	if out["type"] != in.Type || out["title"] != in.Title || out["detail"] != in.Detail || out["code"] != in.Code {
		t.Errorf("unexpected serialized fields: %+v", out)
	}
	if int(out["status"].(float64)) != http.StatusBadRequest {
		t.Errorf("status field = %v, want %d", out["status"], http.StatusBadRequest)
	}
}

func TestWriteDefaultsAndOmitEmpty(t *testing.T) {
	rec := httptest.NewRecorder()
	Write(rec, Details{
		Title:  "Internal Server Error",
		Status: 0,
		Detail: "An unexpected error occurred",
	})

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	if out["type"] != "about:blank" {
		t.Errorf("type = %v, want about:blank", out["type"])
	}
	for _, omitted := range []string{"code", "instance", "request_id"} {
		if _, exists := out[omitted]; exists {
			t.Errorf("expected %q to be omitted when empty", omitted)
		}
	}
}
