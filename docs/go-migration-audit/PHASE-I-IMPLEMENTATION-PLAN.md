# Phase I — Frontend & API Contract Integration Plan & Record

**Status:** COMPLETE  
**Branch:** `feature/go-backend-migration`  
**Starting HEAD:** `fdc0a3219ecfc123a9691b2703a79664c7fbb5e9`  

---

## 1. Frontend & Mobile Architecture
- **Dashboard (`apps/dashboard/`):** Next.js App Router + TanStack Query + `apiClient` (`apps/dashboard/lib/api.ts`) with cookie-based `POST /auth/refresh` rotation, `Authorization: Bearer` injection, RFC 7807 `detail`/`message` parsing, and Next.js server rewrites (`next.config.ts`).
- **Mobile (`apps/mobile/`):** Expo React Native + Zustand auth store + `react-native-sse` (`SSEManager`) + `apiClient` (`apps/mobile/src/infrastructure/api.ts`) with `X-App-Version`, `X-Client-Platform: mobile`, `serverClock` HTTP `Date` skew tracking, and `SecureStore` token persistence.
- **Shared (`packages/shared/`):** Canonical OpenAPI 3.1 generated TypeScript types (`src/generated/openapi.ts`) and shared utilities.

---

## 2. Frontend-to-Go Endpoint Coverage Matrix

| Domain | Dashboard / Mobile Operations | Go Route | Status |
| :--- | :--- | :--- | :--- |
| **Auth** | `/auth/google`, `/auth/callback`, `/auth/refresh`, `/auth/logout`, `/auth/mobile/login-id-token` | `/auth/*` | Compatible |
| **Users** | `/v1/users/me`, `/users/me`, `/v1/users/me/profile-values`, `/v1/users/me/push-token`, `/users/{id}/profile` | `/v1/users/*`, `/users/*` | Compatible (DEC-07) |
| **Academics** | `/v1/academic-batches`, `/v1/academic-programs` | `/v1/academic-*` | Compatible |
| **Clubs** | `/clubs`, `/clubs/search`, `/clubs/{id}`, `/clubs/{id}/members`, `/clubs/{id}/analytics`, `/clubs/{id}/activity` | `/clubs/*` | **Fixed in Phase I**: `useClubActivity.ts` & `useClubAnalytics.ts` corrected from `/v1/clubs/*` to `/clubs/*`; Go `clubs.go` `analytics` updated to return `total_attendance`, `unique_attendees`, `attendance_rate`, `pipeline_counts` |
| **Events & Forms** | `/v1/events`, `/v1/events/public`, `/v1/events/{id}`, `/v1/events/{id}/forms*`, `/v1/events/{id}/sessions*` | `/v1/events/*` | **Fixed in Phase I**: removed non-existent `poster_url` column from `events.go` `SELECT`/`RETURNING` queries |
| **Registrations** | `/v1/events/{id}/register`, `/v1/events/{id}/my-registration`, `/v1/users/me/registrations` | `/v1/events/{id}/*`, `/v1/users/me/registrations` | Compatible |
| **Teams** | `/v1/events/{id}/teams`, `/v1/teams/{id}`, `/v1/teams/{id}/join`, `/v1/teams/{id}/leave`, `/v1/teams/{id}/invitations` | `/v1/events/{id}/teams`, `/v1/teams/*` | Compatible (DEC-07 stub `[]`) |
| **Team Invitations (Removed)** | `/v1/users/me/team-invitations`, `/v1/teams/{id}/invitations/{id}/accept\|decline`, `/v1/events/{id}/invitee-search` | Intentionally absent | Isolated in `apps/mobile/src/hooks/use-invitations.ts` (`UnsupportedEndpointError` on 404/410) |
| **Attendance** | `/v1/attendance/generate-qr`, `/v1/attendance/mark`, `/v1/attendance/disputes*`, `/v1/users/me/attendance`, `/v1/events/{id}/attendance*` | `/v1/attendance/*`, `/v1/events/{id}/attendance*` | Compatible (DEC-04); `/v1/attendance/sync-offline` returns `403 OFFLINE_SYNC_DISABLED` |
| **Notifications** | `/v1/notifications*`, `/v1/notifications/unread-count`, `/v1/notifications/preferences` | `/v1/notifications/*` | Compatible |
| **SSE & Tickets** | `/v1/sse/ticket`, `/v1/events/{id}/live`, `/v1/notifications/live` | `/v1/sse/ticket`, `/v1/events/{id}/live`, `/v1/notifications/live` | Compatible + hardened in Phase I |
| **Dashboard / Policies / Projects / Students / Results** | `/v1/dashboard/summary`, `/v1/policies/*`, `/v1/projects*`, `/v1/students*`, `/v1/events/{id}/results*` | `/v1/*` | Compatible |
| **Admin** | `/v1/admin/users*`, `/v1/admin/students*`, `/v1/admin/analytics/*`, `/v1/admin/queue/*`, `/v1/admin/rate-limits*`, `/v1/admin/audit-logs`, `/v1/admin/auth-*`, `/v1/admin/teams/*`, `/v1/admin/policies/*`, `/v1/admin/projects/*` | `/v1/admin/*` | Compatible |

---

## 3. OpenAPI 3.1 & TypeScript Codegen (`DEC-10`)
- Expanded `services/backend/api/openapi/openapi.yaml` to cover all 43 core client-facing paths across Auth, Users, Academics, Clubs, Events, Registrations, Teams, Attendance, Notifications, Realtime/SSE Tickets, Dashboard, Policies, Projects, Students, and Admin.
- Updated `services/backend/api/openapi/redocly.yaml` (`operation-2xx-response: off` documented for `DEC-04` `POST /v1/attendance/sync-offline`).
- Regenerated `services/backend/internal/http/openapi/openapi.gen.go` (`oapi-codegen v2.8.1`) and `packages/shared/src/generated/openapi.ts` (`openapi-typescript@7.13.0`) deterministically via `make -C services/backend generate-api`.

## 4. Environment Variable Alignment (`DEC-13`)
- `apps/dashboard/lib/api.ts` now checks `process.env.API_INTERNAL_URL || process.env.INTERNAL_API_URL || process.env.INTERNAL_SERVICE_URL` for SSR fetches, aligning with `apps/dashboard/next.config.ts` (`API_INTERNAL_URL`) without breaking existing `INTERNAL_API_URL` test harnesses.
- Mobile continues using `EXPO_PUBLIC_API_URL` / `EXPO_PUBLIC_PROD_API_URL` in `apps/mobile/src/infrastructure/config.ts`.

## 5. SSE Ticket Security & Resync Integration
- **Backend (`services/backend/internal/modules/sse/ticket.go`):** Added `POST /v1/sse/ticket` (authenticated via `Authenticate`) minting 60s HMAC-SHA256 `sse_v1.*` tickets bound to `(sub, stream, event_id)`. Tickets are rejected (`401`) on ordinary REST endpoints and scope-enforced (`403`) on `/v1/events/{id}/live` and `/v1/notifications/live`.
- **Dashboard (`useEventLiveUpdates.ts`, `useRealtimeNotifications.ts`):** Request a short-lived SSE ticket before opening `EventSource` (`?ticket=...`), never placing long-lived access JWTs in browser `EventSource` URLs; handle `RESYNC_REQUIRED` via TanStack Query invalidation.
- **Mobile (`use-event-live.ts`, `use-notification-inbox.ts`):** Removed `?token=${token}` from SSE URLs since `SSEManager` (`react-native-sse`) sends `Authorization: Bearer <token>` and `Last-Event-ID` headers; added `RESYNC_REQUIRED` invalidation.

## 6. Verification Results & Deferred Work
- **Go `make check`:** PASS (`go vet`, `go build`, `go test -race -count=1 ./...`, `golangci-lint`, `redocly lint` = 0 issues/0 warnings).
- **Golden JSON & Contract Tests:** `TestPhaseIGoldenJSONContractsAndSSETicket` (`services/backend/tests/integration/phase_i_contract_golden_test.go`) and `packages/shared/tests/openapi-contract.test.ts` PASS.
- **Dashboard & Mobile Tests:** `apps/dashboard/tests/sse-ticket-hooks.test.tsx`, `pnpm --filter @nst/dashboard test`, `pnpm --filter @nst/mobile test`, `pnpm --filter @nst/shared test` PASS.
- **Remaining Node dependencies:** Node API/worker remain in the repo until Phase K/L cutover; no frontend endpoints require routing exclusively to Node.
- **Deferred to Phases J–L:** Load testing (Phase J), K8s `API_INTERNAL_URL` & Traefik SSE tuning / Docker cutover (Phase K), and final production launch verification (Phase L).

