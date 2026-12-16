package observability

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestLoggerRedactsSensitiveFields(t *testing.T) {
	var buf bytes.Buffer
	log := NewLogger(&buf, slog.LevelInfo)

	log.InfoContext(context.Background(), "auth attempt",
		slog.String("request_id", "req-123"),
		slog.String("password", "super-secret-pass"),
		slog.String("authorization", "Bearer eyJ123"),
		slog.String("cookie", "refreshToken=abc"),
		slog.String("access_token", "jwt-val"),
		slog.String("refreshToken", "ref-val"),
		slog.String("oauth_secret", "oauth-val"),
		slog.String("qrSecret", "qr-val"),
		slog.Group("headers",
			slog.String("Authorization", "Bearer nested"),
			slog.String("x_request_id", "req-123"),
		),
	)

	var parsed map[string]any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("failed to parse log JSON: %v", err)
	}

	for _, key := range []string{
		"password",
		"authorization",
		"cookie",
		"access_token",
		"refreshToken",
		"oauth_secret",
		"qrSecret",
	} {
		if got := parsed[key]; got != redactedValue {
			t.Errorf("key %q = %v, want %q", key, got, redactedValue)
		}
	}

	if got := parsed["request_id"]; got != "req-123" {
		t.Errorf("request_id = %v, want req-123", got)
	}

	headers, ok := parsed["headers"].(map[string]any)
	if !ok {
		t.Fatalf("expected headers group map, got %T", parsed["headers"])
	}
	if got := headers["Authorization"]; got != redactedValue {
		t.Errorf("headers.Authorization = %v, want %q", got, redactedValue)
	}
	if got := headers["x_request_id"]; got != "req-123" {
		t.Errorf("headers.x_request_id = %v, want req-123", got)
	}
}
