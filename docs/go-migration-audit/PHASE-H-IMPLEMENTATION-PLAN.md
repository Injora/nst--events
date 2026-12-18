# Phase H — SSE & Real-Time Features Implementation Plan & Record

**Status:** COMPLETE  
**Branch:** `feature/go-backend-migration`  
**Starting HEAD:** `f6a42f6ca28c536e12f5485c8c5723849ab43373`  

---

## 1. Audited Node.js SSE & Real-Time Contract

Source files inspected in `apps/api/src/modules/sse/`:
- `sse.router.ts`
- `sse.utils.ts`
- `event-bus.ts`
- `pg-listener.ts`
- `sse-connection-manager.ts`

### 1.1 Endpoints
1. **`GET /v1/events/:id/live`**
   - **Authentication:** `Bearer` JWT via `Authorization` header or `?token=<jwt>` query parameter (for browser `EventSource` compatibility). Unauthenticated/invalid/revoked JWTs return `401`.
   - **Validation:** `:id` must be a valid UUID (`422` `Invalid event ID format` otherwise).
   - **Authorization:** `checkEventReadAuthorization(callerId, eventId)` via `WithUserContext` PostgreSQL RLS (`SELECT id FROM events WHERE id = $1 AND deleted_at IS NULL`). Unauthorized/non-existent/draft events return `404`.
   - **PostgreSQL Channel:** `event_<uuid>_live`.
   - **Events emitted:**
     - `{"type":"registration_count","payload":{"count":N}}` (from `emit_event_live_update` DB function)
     - `{"type":"waitlist_update","payload":{"user_id":"...","status":"REGISTERED"}}` (from `process_waitlist` DB function)
     - `{"type":"heartbeat","payload":{"timestamp":"<ISO-8601>"}}` (every 30s)
2. **`GET /v1/notifications/live`**
   - **Authentication:** `Bearer` JWT via `Authorization` header or `?token=<jwt>` query parameter.
   - **PostgreSQL Channel:** `user_<uuid>_notifications_live`.
   - **Events emitted:**
     - `{"type":"NOTIFICATION_CREATED","notification":{...}}` (from `packages/shared/src/notifications.ts` & Go `notifications.Enqueue`)
     - `{"type":"NOTIFICATION_RECEIVED","notification_id":"...","title":"...","body":"..."}` (from `event-results.service.ts`)
     - `{"type":"NOTIFICATION_READ","notification_id":"..."}`
     - `{"type":"NOTIFICATIONS_READ_ALL"}`
     - `{"type":"heartbeat","payload":{"timestamp":"<ISO-8601>"}}` (every 30s)

### 1.2 Wire Headers & Backpressure Policy
- Headers: `Content-Type: text/event-stream`, `Cache-Control: no-cache, no-transform`, `Connection: keep-alive`, `X-Accel-Buffering: no`.
- Backpressure: Per-client bounded buffer (`32` chunks default). Heartbeats are skipped while congested. Slow clients exceeding buffer capacity are disconnected cleanly so `EventSource` reconnects without blocking publishers or healthy subscribers.
- Reconnection: On PG listener disconnect, active streams are closed cleanly (`system:disconnect`) so `EventSource` reconnects and resyncs authoritative state.

---

## 2. Go Phase H Target Architecture

1. **Configuration (`internal/config/config.go`)**:
   - `SSE_HEARTBEAT_INTERVAL_MS` (default `30000`)
   - `SSE_MAX_PENDING_EVENTS` (default `32`)
   - `SSE_MAX_CONNECTIONS` (default `2000`, `0` = unlimited)
   - `SSE_REVALIDATION_INTERVAL_MS` (default `60000`)
   - `SSE_RECONNECT_MAX_BACKOFF_MS` (default `30000`)
2. **Auth Middleware (`internal/http/middleware/auth.go`)**:
   - `AuthenticateSSE`: extracts `Authorization: Bearer <token>` or falls back to `?token=<token>` query parameter, then runs the exact same `Authenticator` (JWT + live `securityVersion` + `is_active` check).
   - `RequestLoggerAndMetrics` logs normalized route templates only (never raw query strings).
3. **Real-Time Engine (`internal/realtime/`)**:
   - `PGListener`: Dedicated `DIRECT_DATABASE_URL` (`pgx.Connect`, `DEC-09`, never PgBouncer `AppPool`), serialized `LISTEN`/`UNLISTEN`, automatic exponential-backoff reconnect with channel restoration, `system:disconnect` broadcast on connection drop, clean shutdown.
   - `Hub`: Thread-safe reference-counted channel subscriptions (`event_<uuid>_live`, `user_<uuid>_notifications_live`), bounded per-client `chan Event` (`SSEMaxPendingEvents`), non-blocking fan-out with slow-client eviction, global connection cap (`SSEMaxConnections`), `BeginShutdown()` / `CloseAll()` before HTTP server drain.
4. **SSE HTTP Module (`internal/modules/sse/`)**:
   - Mounts `GET /v1/events/{id}/live` and `GET /v1/notifications/live` with `AuthenticateSSE`.
   - Enforces `CheckEventReadAuthorization` via `WithUserContext` before committing SSE headers.
   - Supports `Last-Event-ID` catch-up replay from durable PostgreSQL state (`notifications` table for `/v1/notifications/live`; authoritative `events.registration_count` for `/v1/events/{id}/live`) with `RESYNC_REQUIRED` fallback on invalid/expired cursors.
   - Periodic authorization revalidation (`SSERevalidationInterval`) to close long-lived streams if user session/role/event access is revoked.
5. **Observability (`internal/observability/metrics.go`)**:
   - Low-cardinality `nst_api_sse_*` Prometheus counters and gauges (`active_connections`, `connections_total`, `events_published_total`, `events_delivered_total`, `listener_reconnects_total`, `notification_errors_total`, `subscriber_overflow_total`, `write_errors_total`, `resync_total`).
6. **Tests & CI**:
   - Unit tests (`internal/realtime/`, `internal/modules/sse/`, `internal/http/middleware/`).
   - PostgreSQL 16 integration tests (`tests/integration/phase_h_sse_test.go`): real HTTP streaming, headers, `pg_notify` cross-replica fan-out, private isolation, `Last-Event-ID` replay, auth revocation, slow-client backpressure, `PGListener` disconnect/reconnect, rollback non-publication, graceful shutdown.
   - Registered as `go-phase-h-unit` and `go-phase-h-integration` in `scripts/ci/registry.json`.

---

## 3. Operational Guarantees, Limitations & Reverse-Proxy Notes
1. **At-least-once / recoverable delivery:** PostgreSQL `LISTEN/NOTIFY` is non-durable; notifications emitted while a replica's `PGListener` is disconnected are not buffered by PostgreSQL. Recovery relies on:
   - `PGListener` closing active SSE streams (`DisconnectAll()`) on unexpected `DirectConn` drop so `EventSource` reconnects automatically.
   - `Last-Event-ID` catch-up replay from the durable `notifications` table (up to 50 missed rows) for `/v1/notifications/live`, `RESYNC_REQUIRED` fallback on invalid/expired cursors, and authoritative `events.registration_count` snapshot resync for `/v1/events/{id}/live`.
2. **Reverse-proxy / Traefik compatibility (Phase K):** The Go server disables per-request read/write deadlines on `/v1/events/{id}/live` and `/v1/notifications/live` (`middleware.RouteLimits`) and sets `X-Accel-Buffering: no`, `Cache-Control: no-cache, no-transform`, and `Connection: keep-alive`. Production Traefik/Ingress must not apply short response-buffering or idle timeouts below `SSE_HEARTBEAT_INTERVAL_MS` (`30s`).
3. **Zero schema changes:** Existing PostgreSQL `emit_event_live_update`, `notifications`, and `user_<uuid>_notifications_live` channels are reused without modifying historical migrations.

---

## 4. Verification Results
- `make -C services/backend sqlc-generate` (twice): deterministic output (`0` changes on second run).
- `make -C services/backend check`: PASS (`go vet`, `go build`, `go test -race -count=1 ./...`, `golangci-lint`, `redocly lint` = 0 issues).
- `make ci-local-phase PHASE=H`: PASS (5/5 suites: `ci-registry-verify`, `ci-runner-self-test`, `workflows-actionlint`, `go-phase-h-unit`, `go-phase-h-integration`).
- Deferred to Phase I–L: Frontend OpenAPI/contract alignment (Phase I), k6 SSE load testing (Phase J), Traefik/K8s rollout & Docker image cutover (Phase K/L).


