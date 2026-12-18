-- Phase S (L5): Single-use cross-replica SSE ticket consumption ledger.
CREATE TABLE IF NOT EXISTS "consumed_sse_tickets" (
  "jti" uuid PRIMARY KEY,
  "user_id" uuid NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "consumed_at" timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS "consumed_sse_tickets_expires_at_idx"
  ON "consumed_sse_tickets" ("expires_at");

GRANT SELECT, INSERT, DELETE ON TABLE "consumed_sse_tickets" TO "nst_app";
GRANT SELECT, DELETE ON TABLE "consumed_sse_tickets" TO "nst_worker";

