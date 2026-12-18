-- Phase S (M6): Enforce duplicate-report prevention at the database level.
CREATE UNIQUE INDEX IF NOT EXISTS "project_reports_project_id_reporter_id_key"
  ON "project_reports" ("project_id", "reporter_id")
  WHERE "reporter_id" IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS "result_reports_set_rev_reporter_key"
  ON "result_reports" ("result_set_id", "revision_id", "reporter_id")
  WHERE "reporter_id" IS NOT NULL;

