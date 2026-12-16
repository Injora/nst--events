package database

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateSchemaScriptNeverLogsCredentials(t *testing.T) {
	scriptPath := filepath.Join("..", "..", "db", "generate-schema.sh")
	rawScript, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatalf("read %s: %v", scriptPath, err)
	}
	scriptText := string(rawScript)
	if strings.Contains(scriptText, "DB_URL%%") || strings.Contains(scriptText, "DATABASE_URL%%") {
		t.Fatalf("generate-schema.sh must not slice/log DB_URL")
	}

	tmpDir := t.TempDir()
	mockBin := filepath.Join(tmpDir, "bin")
	if err := os.MkdirAll(mockBin, 0o755); err != nil {
		t.Fatalf("mkdir mock bin: %v", err)
	}

	// Mock pg_dump emits sample pg_dump output without leaking args.
	mockPgDump := filepath.Join(mockBin, "pg_dump")
	mockBody := `#!/usr/bin/env bash
cat <<'SQL'
-- Dumped from database version 16.4
SET statement_timeout = 0;
SELECT pg_catalog.set_config('search_path', '', false);
CREATE EXTENSION IF NOT EXISTS postgis WITH SCHEMA public;
COMMENT ON EXTENSION postgis IS 'PostGIS';
CREATE TABLE public.users (id uuid NOT NULL PRIMARY KEY);
SQL
`
	if err := os.WriteFile(mockPgDump, []byte(mockBody), 0o755); err != nil {
		t.Fatalf("write mock pg_dump: %v", err)
	}

	outSchema := filepath.Join(tmpDir, "schema.sql")
	cmd := exec.CommandContext(context.Background(), "bash", scriptPath, outSchema)
	cmd.Env = append(os.Environ(),
		"PATH="+mockBin+":"+os.Getenv("PATH"),
		"DATABASE_URL=postgresql://secret_ci_user:super_secret_pw_999@private.db.internal:5432/nst_events",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generate-schema.sh failed: %v\n%s", err, string(out))
	}

	outStr := string(out)
	for _, forbidden := range []string{"secret_ci_user", "super_secret_pw_999", "private.db.internal", "postgresql://"} {
		if strings.Contains(outStr, forbidden) {
			t.Fatalf("generate-schema.sh output leaked %q: %s", forbidden, outStr)
		}
	}

	schemaBytes, err := os.ReadFile(outSchema)
	if err != nil {
		t.Fatalf("read generated schema: %v", err)
	}
	schemaText := string(schemaBytes)
	if strings.Contains(schemaText, "CREATE EXTENSION") || strings.Contains(schemaText, "SET statement_timeout") {
		t.Fatalf("expected extension/SET lines stripped, got:\n%s", schemaText)
	}
	if !strings.Contains(schemaText, "CREATE TABLE public.users") {
		t.Fatalf("expected users table preserved, got:\n%s", schemaText)
	}
}
