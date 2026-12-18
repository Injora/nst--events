// Package observability provides structured JSON logging with secret redaction.
package observability

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
)

const redactedValue = "[REDACTED]"

var sensitiveSubstrings = []string{
	"password",
	"authorization",
	"cookie",
	"token",
	"secret",
	"nonce",
}

// NewLogger initializes a JSON slog.Logger writing to w (defaults to os.Stdout)
// with automatic redaction of credentials, tokens, cookies, and secrets.
func NewLogger(w io.Writer, level slog.Level) *slog.Logger {
	if w == nil {
		w = os.Stdout
	}
	opts := &slog.HandlerOptions{
		Level:       level,
		ReplaceAttr: redactAttr,
	}
	return slog.New(slog.NewJSONHandler(w, opts))
}

// FromContext returns logger if non-nil, or a default JSON logger.
// Phase C will attach request-scoped loggers to context.
func FromContext(_ context.Context, fallback *slog.Logger) *slog.Logger {
	if fallback != nil {
		return fallback
	}
	return NewLogger(os.Stdout, slog.LevelInfo)
}

func redactAttr(_ []string, a slog.Attr) slog.Attr {
	if a.Value.Kind() == slog.KindGroup {
		attrs := a.Value.Group()
		redacted := make([]slog.Attr, len(attrs))
		for i, sub := range attrs {
			redacted[i] = redactAttr(nil, sub)
		}
		return slog.Attr{Key: a.Key, Value: slog.GroupValue(redacted...)}
	}

	if isSensitiveKey(a.Key) {
		return slog.String(a.Key, redactedValue)
	}
	return a
}

func isSensitiveKey(key string) bool {
	lower := strings.ToLower(key)
	for _, needle := range sensitiveSubstrings {
		if strings.Contains(lower, needle) {
			return true
		}
	}
	return false
}
