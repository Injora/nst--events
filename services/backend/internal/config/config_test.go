package config

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func baseTestEnv() map[string]string {
	return map[string]string{
		"NODE_ENV":              "test",
		"PORT":                  "3001",
		"DATABASE_URL":          "postgresql://nst_app:pw@127.0.0.1:6432/nst_events_test",
		"JWT_SECRET":            "01234567890123456789012345678901",
		"COOKIE_SECRET":         "abcdefghijklmnopqrstuvwxyz012345",
		"GOOGLE_CLIENT_ID":      "test-client-id",
		"GOOGLE_CLIENT_SECRET":  "test-client-secret",
		"GOOGLE_CALLBACK_URL":   "http://localhost:3001/auth/google/callback",
		"AUTH_EVENTS_IP_PEPPER": "test-pepper-value-at-least-32-chars",
	}
}

func mapGetenv(m map[string]string) func(string) string {
	return func(k string) string {
		return m[k]
	}
}

func TestLoadFromEnvValid(t *testing.T) {
	t.Parallel()
	cfg, err := LoadFromEnv(mapGetenv(baseTestEnv()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 3001 {
		t.Fatalf("expected port 3001, got %d", cfg.Port)
	}
	if cfg.MinAppVersion != "1.0.0" {
		t.Fatalf("expected MinAppVersion 1.0.0, got %q", cfg.MinAppVersion)
	}
	if cfg.TOTPWindowSeconds != 30 {
		t.Fatalf("expected TOTPWindowSeconds 30, got %d", cfg.TOTPWindowSeconds)
	}
	if cfg.AttendanceOfflineSyncEnabled {
		t.Fatalf("expected AttendanceOfflineSyncEnabled false by default")
	}
}

func TestRejectsOfflineSyncEnabled(t *testing.T) {
	t.Parallel()
	env := baseTestEnv()
	env["ATTENDANCE_OFFLINE_SYNC_ENABLED"] = "true"
	if _, err := LoadFromEnv(mapGetenv(env)); err == nil || !strings.Contains(err.Error(), "DEC-04") {
		t.Fatalf("expected DEC-04 startup error when ATTENDANCE_OFFLINE_SYNC_ENABLED=true, got %v", err)
	}
}

func TestAssertProductionConfig(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		mutate  func(map[string]string)
		wantErr bool
	}{
		{
			name: "production valid",
			mutate: func(m map[string]string) {
				m["NODE_ENV"] = "production"
				m["METRICS_TOKEN"] = "prod-metrics-token-32-characters-long"
				m["ALLOWED_ORIGINS"] = "https://events.nstsdc.org"
			},
			wantErr: false,
		},
		{
			name: "production localhost allowed_origins rejected",
			mutate: func(m map[string]string) {
				m["NODE_ENV"] = "production"
				m["METRICS_TOKEN"] = "prod-metrics-token-32-characters-long"
				m["ALLOWED_ORIGINS"] = "http://localhost:3000"
			},
			wantErr: true,
		},
		{
			name: "production placeholder jwt_secret rejected",
			mutate: func(m map[string]string) {
				m["NODE_ENV"] = "production"
				m["METRICS_TOKEN"] = "prod-metrics-token-32-characters-long"
				m["ALLOWED_ORIGINS"] = "https://events.nstsdc.org"
				m["JWT_SECRET"] = "change-me-in-production-32-chars-minimum"
			},
			wantErr: true,
		},
		{
			name: "production missing metrics token",
			mutate: func(m map[string]string) {
				m["NODE_ENV"] = "production"
			},
			wantErr: true,
		},
		{
			name: "production default pepper rejected",
			mutate: func(m map[string]string) {
				m["NODE_ENV"] = "production"
				m["METRICS_TOKEN"] = "prod-metrics-token-32-characters-long"
				m["AUTH_EVENTS_IP_PEPPER"] = defaultIPPepper
			},
			wantErr: true,
		},
		{
			name: "production insecure cookies rejected",
			mutate: func(m map[string]string) {
				m["NODE_ENV"] = "production"
				m["METRICS_TOKEN"] = "prod-metrics-token-32-characters-long"
				m["ALLOW_INSECURE_COOKIES_LOCAL_DEV"] = "true"
			},
			wantErr: true,
		},
		{
			name: "short jwt secret rejected",
			mutate: func(m map[string]string) {
				m["JWT_SECRET"] = "too-short"
			},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := baseTestEnv()
			tc.mutate(env)
			_, err := LoadFromEnv(mapGetenv(env))
			if (err != nil) != tc.wantErr {
				t.Fatalf("wantErr=%v, got err=%v", tc.wantErr, err)
			}
		})
	}
}

func TestConfigLogValueRedactsSecrets(t *testing.T) {
	t.Parallel()
	cfg, err := LoadFromEnv(mapGetenv(baseTestEnv()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	logger.Info("config loaded", slog.Any("cfg", cfg))
	out := buf.String()
	for _, secret := range []string{cfg.JWTSecret, cfg.CookieSecret, cfg.GoogleClientSecret, cfg.AuthEventsIPPepper, cfg.DatabaseURL} {
		if strings.Contains(out, secret) {
			t.Fatalf("secret leaked in config log output: %s", out)
		}
	}
}

func TestAssertProductionConfigRejectsUnboundedLegacyJWT(t *testing.T) {
	t.Parallel()
	cfg := Config{
		NodeEnv:                  "production",
		JWTSecret:                "prod-jwt-secret-with-32-plus-characters-valid",
		CookieSecret:             "prod-cookie-secret-with-32-plus-chars-valid",
		AuthEventsIPPepper:       "non-default-prod-pepper-value",
		MetricsToken:             "metrics-secret-valid-32-plus-chars",
		AllowedOrigins:           []string{"https://events.nstsdc.org"},
		JWTAllowLegacyIssuerless: true,
	}
	if err := AssertProductionConfig(cfg); err == nil {
		t.Fatal("expected production config with JWTAllowLegacyIssuerless=true and nil until to fail")
	}
	until := time.Now().UTC().Add(15 * time.Minute)
	cfg.JWTLegacyIssuerlessUntil = &until
	if err := AssertProductionConfig(cfg); err != nil {
		t.Fatalf("expected bounded legacy JWT window to pass, got %v", err)
	}
}
