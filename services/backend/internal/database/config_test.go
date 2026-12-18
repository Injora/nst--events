package database

import (
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestConfigValidate(t *testing.T) {
	valid := DefaultConfig("postgresql://nst_app:secret@localhost:6432/nst_events", "postgresql://nst_app:secret@localhost:5432/nst_events")
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*Config)
	}{
		{"missing database url", func(c *Config) { c.DatabaseURL = "" }},
		{"non-positive max conns", func(c *Config) { c.MaxConns = 0 }},
		{"negative min conns", func(c *Config) { c.MinConns = -1 }},
		{"min exceeds max", func(c *Config) { c.MinConns = 30; c.MaxConns = 10 }},
		{"non-positive conn lifetime", func(c *Config) { c.MaxConnLifetime = 0 }},
		{"non-positive idle lifetime", func(c *Config) { c.MaxConnIdleTime = 0 }},
		{"non-positive connect timeout", func(c *Config) { c.ConnectTimeout = -time.Second }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := valid
			tc.mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}
}

func TestParseQueryExecMode(t *testing.T) {
	cases := map[string]pgx.QueryExecMode{
		"":                pgx.QueryExecModeExec,
		"exec":            pgx.QueryExecModeExec,
		"simple_protocol": pgx.QueryExecModeSimpleProtocol,
		"cache_statement": pgx.QueryExecModeCacheStatement,
		"cache_describe":  pgx.QueryExecModeCacheDescribe,
		"describe_exec":   pgx.QueryExecModeDescribeExec,
	}
	for in, want := range cases {
		got, err := ParseQueryExecMode(in)
		if err != nil {
			t.Fatalf("ParseQueryExecMode(%q) error = %v", in, err)
		}
		if got != want {
			t.Errorf("ParseQueryExecMode(%q) = %v, want %v", in, got, want)
		}
	}
	if _, err := ParseQueryExecMode("invalid"); err == nil {
		t.Fatal("expected error for invalid mode")
	}
}

func TestRedactedURL(t *testing.T) {
	got := RedactedURL("postgresql://nst_app:super-secret-pw@pgbouncer:5432/nst_events?sslmode=disable")
	if strings.Contains(got, "super-secret-pw") {
		t.Fatalf("RedactedURL leaked password: %s", got)
	}
	if !strings.Contains(got, "REDACTED") {
		t.Fatalf("expected REDACTED marker, got: %s", got)
	}
}
