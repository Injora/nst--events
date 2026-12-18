# DEC-07 — Authorization Matrix & Route Disposition Audit

**Status:** `APPROVED` *(Approved: 2026-12-16; Phase D Authorization & Route Disposition)*  
**Repository:** `nst-sdc/nst--events` (`feature/go-backend-migration` @ `7e4aeee02ec623bc4a4dd6a148db31143e590086`)  
**Scope:** Audit & recommendation only (no source code, schema, or route behavior modified).

---

## 1. Executive Findings

1. **`FACULTY_MENTOR` is strictly a dual-tier role (`GlobalRole` vs `ClubRole`) — verified fact:**
   - `packages/database/prisma/schema.prisma:641-655` defines `FACULTY_MENTOR` in both `enum GlobalRole` and `enum ClubRole` with explicit comments (`Do NOT merge`).
   - `GlobalRole = FACULTY_MENTOR` (auto-assigned to `@newtonschool.co` accounts in `upsert_oauth_user`) grants **no** administrative privileges in Express (`requireRole` never includes `FACULTY_MENTOR` in any admin router) and **no** club-oversight bypass. Its only direct consumer use is as a UI routing hint in Next.js (`apps/dashboard/proxy.ts:14`, `apps/dashboard/app/(app)/layout.tsx:85`) and an access restriction on the student mobile app (`apps/mobile/app/(app)/_layout.tsx`).
   - `ClubRole = FACULTY_MENTOR` (per-club in `club_memberships`) grants **club-scoped oversight**: event approval/rejection (`POST /v1/events/:id/approve`, `reject`), event lock/unlock (`POST /v1/events/:id/lock`, `unlock`), club analytics/activity (`GET /clubs/:id/analytics`, `activity`), attendance read/export (`GET /v1/events/:id/attendance*`), team roster reads, dispute resolution, and mentor dashboard aggregation. It is explicitly **excluded** from club membership mutations, club detail edits, event creation/editing/cancellation/deletion/archiving, manual/bulk attendance marking, and admin team actions.
2. **Legacy `/users/*` vs `/v1/users/*` mount is actively consumed — verified fact:**
   - `apps/api/src/app.ts:208-209` mounts `usersRouter` at both `/users` and `/v1/users`.
   - Both Next.js (`apps/dashboard/hooks/useCurrentUser.ts:21`) and Expo mobile (`apps/mobile/app/(auth)/index.tsx:109`, `apps/mobile/src/hooks/use-user-profile.ts:16`) actively call `/users/me`. Removing `/users/*` in Phase D without updating clients would break login and profile loading.
3. **Two shadowed routes and three dead rate-limiter mounts exist — verified fact:**
   - `POST /v1/events/:id/teams` and `GET /v1/events/:id/teams` in `apps/api/src/modules/registrations/registrations.router.ts:60-86` are shadowed by `eventsRouter` mounted earlier at `apps/api/src/app.ts:212` (`eventsRouter` vs `registrationsRouter` at `L217`).
   - `app.use('/attendance/mark', ...)`, `app.use('/attendance/sync-offline', ...)`, and `app.use('/attendance/generate-qr', ...)` in `apps/api/src/app.ts:199-201` have no corresponding `/attendance` router mount (attendance routes are only mounted at `/v1`).
4. **`GET /v1/teams/:id/invitations` is a stubbed legacy contract still called by mobile — verified fact:**
   - `apps/api/src/modules/teams/teams.service.ts:420-437` checks team existence and `team.leaderId === userId`, then unconditionally returns `[]` because `team_invitations` was dropped in `20260902213638_remove_invitations_add_normalized_name`.
   - `apps/mobile/src/hooks/use-invitations.ts:109` (`useSentInvitations`) and `apps/mobile/tests/phase3-remediation.test.tsx:106-167` still query/test this endpoint. It should be **DEPRECATED** (retained temporarily returning `[]`), not abruptly removed.
5. **Two subtle authorization behaviors require explicit Phase D parity confirmation:**
   - `adminAnalyticsRouter` (`apps/api/src/modules/admin/analytics.router.ts:8`) uses `authenticate` only; `AdminAnalyticsService.getScope` (`analytics.service.ts:13-41`) restricts access to `PLATFORM_ADMIN`, `FACULTY_ADMIN`, and `ClubRole = CLUB_ADMIN` (excluding `FACULTY_MENTOR` and `CORE_MEMBER`).
   - `academicBatchesService` (`academic-batches.service.ts:22-33`) and `academicProgramsService` (`academic-programs.service.ts:22-33`) allow `PLATFORM_ADMIN`, `FACULTY_ADMIN`, and any `ClubRole IN ('CLUB_ADMIN', 'CORE_MEMBER')` (excluding `FACULTY_MENTOR`).

---

## 2. Existing Role & Permission Inventory

### 2.1 Global Roles (`GlobalRole`, `packages/database/prisma/schema.prisma:641-646`)
| Role | Assignment Mechanism | Intended Scope |
|---|---|---|
| `STUDENT` | Default for `@adypu.edu.in` / student directory users | Standard participant/student actions; eligible for mobile app and club memberships |
| `FACULTY_MENTOR` | Auto-assigned to `@newtonschool.co` accounts in `upsert_oauth_user` (`auth.service.ts:147`) | Staff identity; **no global admin bypass**; dashboard routing hint (`proxy.ts:14`); blocked from student mobile shell (`apps/mobile/app/(app)/_layout.tsx`) |
| `FACULTY_ADMIN` | Assigned via `POST /v1/admin/users/:userId/role` (`PLATFORM_ADMIN` only) | Global read/oversight across users, students, clubs, events, analytics, and project moderation; **excluded** from `PLATFORM_ADMIN`-only system/provision/policy/rate-limit/queue/club-membership-bypass endpoints |
| `PLATFORM_ADMIN` | Assigned via DB seed / `POST /v1/admin/users/:userId/role` | Full system administration, user provisioning/role/session revocation, student CSV import/delete, club creation/status/membership bypass, policies, queue, rate limits, auth analytics, academic program/batch mutations |

### 2.2 Club Roles (`ClubRole`, `packages/database/prisma/schema.prisma:650-655`)
Scoped per club via `club_memberships` (`deletedAt IS NULL`):
| Role | Primary Guard(s) | Summary Scope |
|---|---|---|
| `MEMBER` | `authenticate` + RLS | Basic club member; no event/club management or oversight privileges |
| `CORE_MEMBER` | `canManageEvent` (default), `canViewClubOversight`, `canLockEvent` | Event/form/result/QR/session creation & editing in primary club; club oversight read; event lock/unlock; attendance roster/export; academic program/batch & field-definition creation |
| `CLUB_ADMIN` | `canManageClubDetails`, `canManageClubMembers`, `canManageEvent(..., ['CLUB_ADMIN'])`, `canViewClubOversight`, `canLockEvent` | Full club management (edit club, manage members), event delete/cancel/archive, manual/bulk attendance, admin team actions, club-scoped `/v1/admin/analytics` |
| `FACULTY_MENTOR` | `canApproveEvent`, `canLockEvent`, `canViewClubOversight`, `canManageEvent(..., ['CLUB_ADMIN','CORE_MEMBER','FACULTY_MENTOR'])` | Club oversight (`analytics`, `activity`), primary-club event `approve`/`reject`/`lock`/`unlock`, attendance roster/read/export, team roster read, dispute resolution |

### 2.3 Guard Functions (`apps/api/src/middleware/authorize.ts`)
- `requireRole(roles: GlobalRole[])` (`L9-32`): Live DB lookup of `user.globalRole` via `withUserContext`.
- `canManageClubDetails(getClubId)` (`L38-78`): `PLATFORM_ADMIN`, `FACULTY_ADMIN`, or club `CLUB_ADMIN`.
- `canViewClubOversight(getClubId)` (`L85-125`): `PLATFORM_ADMIN`, `FACULTY_ADMIN`, or club `CLUB_ADMIN` / `CORE_MEMBER` / `FACULTY_MENTOR`.
- `canManageClubMembers(getClubId, allowedRoles=['CLUB_ADMIN'])` (`L132-173`): `PLATFORM_ADMIN` (explicitly **excludes** `FACULTY_ADMIN`), or club `allowedRoles`.
- `canManageEvent(getEventId, allowedRoles=['CLUB_ADMIN','CORE_MEMBER'])` (`L180-228`): `PLATFORM_ADMIN`, `FACULTY_ADMIN`, or `allowedRoles` in the event's **primary** club (`isPrimary: true`).
- `canApproveEvent(getEventId)` (`L235-282`): `PLATFORM_ADMIN`, `FACULTY_ADMIN`, or `FACULTY_MENTOR` in the event's **primary** club.
- `canLockEvent(getEventId)` (`L289-336`): `PLATFORM_ADMIN`, `FACULTY_ADMIN`, or `CLUB_ADMIN` / `CORE_MEMBER` / `FACULTY_MENTOR` in the event's **primary** club.

---

## 3. Proposed Authorization Matrix

### 3.1 Global Roles Matrix
| Resource / Action | `STUDENT` | `GlobalRole.FACULTY_MENTOR` | `FACULTY_ADMIN` | `PLATFORM_ADMIN` | Evidence |
|---|---|---|---|---|---|
| Public discovery (`/v1/events/public*`, `/v1/projects`, `/v1/students*`, `/v1/policies/:slug`) | Allow | Allow | Allow | Allow | `events.router.ts`, `projects.router.ts`, `students.router.ts`, `policies.router.ts` |
| Self profile, registrations, attendance, notifications, projects CRUD (`/users/me*`, `/v1/users/me*`, `/v1/notifications*`, `/v1/projects/my`) | Allow (own) | Allow (own) | Allow (own) | Allow (own) | `users.router.ts`, `registrations.router.ts`, `attendance.router.ts`, `notifications.router.ts`, `projects.router.ts` |
| Event registration / team join / attendance mark / dispute file | Allow (if eligible) | Allow (if eligible via RLS) | Allow (if eligible) | Allow (if eligible) | `registrations.router.ts`, `teams.router.ts`, `attendance.router.ts` |
| Read club list / event list / sessions / teams (`GET /clubs*`, `GET /v1/events*`) | Allow (RLS filtered) | Allow (RLS filtered) | Allow | Allow | `clubs.router.ts:21-70`, `events.router.ts:89-115` |
| Academic programs/batches read (`GET /v1/academic-programs`, `/v1/academic-batches`) | Deny (403 unless club `CLUB_ADMIN`/`CORE_MEMBER`) | **Deny (403 unless club `CLUB_ADMIN`/`CORE_MEMBER`)** | Allow | Allow | `academic-batches.service.ts:18-37`, `academic-programs.service.ts:18-37` |
| Admin users read & batch update (`GET /v1/admin/users*`, `PATCH /:userId/academic-batch`) | Deny (403) | **Deny (403)** | Allow | Allow | `admin/users.router.ts:12-43,115-130`, `phase-faculty-users-04.test.ts:93,121` |
| Admin user role / provision / sessions / revoke (`POST /:userId/role`, `/provision`, `/sessions`, `/revoke-sessions`) | Deny (403) | Deny (403) | Deny (403) | Allow | `admin/users.router.ts:45-113` |
| Admin students read (`GET /v1/admin/students`) | Deny (403) | Deny (403) | Allow | Allow | `admin/students.router.ts:14-36` |
| Admin students create / CSV import / delete (`POST`, `/import`, `DELETE`) | Deny (403) | Deny (403) | Deny (403) | Allow | `admin/students.router.ts:38-155` |
| Club create & status (`POST /clubs`, `PATCH /clubs/:id/status`) | Deny (403) | Deny (403) | Deny (403) | Allow | `clubs.router.ts:104-117,137-157` |
| Club details / event management / approval / lock / admin teams bypass | Only via `ClubRole` | Only via `ClubRole` | Allow (global bypass) | Allow (global bypass) | `authorize.ts:55,102,198,252,306` |
| Club membership mutations (`POST/PATCH/DELETE /clubs/:id/members*`) | Only if `CLUB_ADMIN` | Only if `CLUB_ADMIN` | **Deny (403 unless club `CLUB_ADMIN`)** | Allow (global bypass) | `authorize.ts:130,150`, `phase23-club-roster.test.ts` |
| Admin analytics (`/v1/admin/analytics/*`) | Only if `CLUB_ADMIN` | **Deny (403 unless `CLUB_ADMIN`)** | Allow (`GLOBAL`) | Allow (`GLOBAL`) | `admin/analytics.service.ts:23-40` |
| Project moderation & reports (`/v1/admin/projects/*`) | Deny (403) | Deny (403) | Allow | Allow | `admin-projects.router.ts:41` |
| Audit logs, Queue, Rate limits, Auth analytics, Academic CRUD, Policies PUT | Deny (403) | Deny (403) | Deny (403) | Allow | `audit-logs.router.ts`, `queue.router.ts`, `rate-limits.router.ts`, `auth-analytics.router.ts`, `admin/academic-*.router.ts`, `policies.router.ts:40` |

### 3.2 Club Roles Matrix (Scoped to Club / Primary Club of Event)
| Action / Endpoint Group | `MEMBER` | `CORE_MEMBER` | `CLUB_ADMIN` | `ClubRole.FACULTY_MENTOR` | Evidence |
|---|---|---|---|---|---|
| Club oversight (`GET /clubs/:id/analytics`, `/activity`) | Deny | Allow | Allow | Allow | `authorize.ts:85-125`, `clubs.router.ts:74-102` |
| Edit club details (`PATCH /clubs/:id`) | Deny | Deny | Allow | Deny | `authorize.ts:38-78`, `clubs.router.ts:119-135` |
| Manage club members (`POST/PATCH/DELETE /clubs/:id/members*`) | Deny | Deny | Allow | **Deny (403)** | `authorize.ts:132-173`, `phase23-club-roster.test.ts:57,66,74` |
| Event edit, form fields, submit-for-approval, sessions, forms CRUD, results manage/publish | Deny | Allow (primary club) | Allow (primary club) | **Deny (403)** | `authorize.ts:180-228`, `events.router.ts`, `event-forms.router.ts`, `event-results.router.ts` |
| Event delete, cancel, archive (`DELETE /v1/events/:id`, `POST /cancel`, `/archive`) | Deny | Deny | Allow (primary club) | Deny | `events.router.ts:147,304,323` (`['CLUB_ADMIN']`) |
| Event approve / reject (`POST /v1/events/:id/approve`, `/reject`) | Deny | Deny | **Deny (403)** | **Allow (primary club)** | `authorize.ts:235-282`, `events-rls-update.test.ts:340` |
| Event lock / unlock (`POST /v1/events/:id/lock`, `/unlock`) | Deny | Allow (primary club) | Allow (primary club) | Allow (primary club) | `authorize.ts:289-336` |
| Attendance QR generate (`POST /v1/attendance/generate-qr`) | Deny | Allow (primary club) | Allow (primary club) | Deny | `attendance.router.ts:40-56` (`canManageEvent` default) |
| Attendance roster / list / export (`GET /v1/events/:id/attendance*`) | Deny | Allow (primary club) | Allow (primary club) | Allow (primary club) | `attendance.router.ts:100-153` |
| Manual / bulk attendance (`POST /v1/events/:id/attendance/manual*`) | Deny | Deny | Allow (primary club) | **Deny (403)** | `attendance.router.ts:171-224`, `attendance-modern-roster.test.ts:855` |
| Attendance dispute resolution (`PATCH /v1/attendance/disputes/:id`) | Deny | Allow (service/RLS) | Allow (service/RLS) | Allow (service/RLS) | `attendance.service.ts:834` |
| Admin team mutations (`/v1/admin/teams/:id/*`) | Deny | Deny | Allow (primary club) | Deny | `admin/teams.router.ts:29-85` (`['CLUB_ADMIN']`) |
| Team roster reads (`GET /v1/events/:id/teams`, `teams.service.ts`) | Participant | Allow | Allow | Allow | `teams.service.ts:128,286` |
| Dashboard club oversight (`GET /v1/dashboard/summary`) | Basic | Included | Included | Included | `dashboard.service.ts:52` |

---

## 4. `FACULTY_MENTOR` Behavior & Recommendation

- **Verified Behavior:**
  1. Express and PostgreSQL RLS treat `GlobalRole.FACULTY_MENTOR` and `ClubRole.FACULTY_MENTOR` as **completely separate**. Having `GlobalRole = FACULTY_MENTOR` does **not** grant club oversight or event approval for clubs the user is not a `ClubRole = FACULTY_MENTOR` member of, nor does it grant access to `/v1/admin/*` endpoints.
  2. Next.js `apps/dashboard/proxy.ts:14` and `apps/dashboard/app/(app)/layout.tsx:85` include `FACULTY_MENTOR` in `ADMIN_ROLES` solely to allow staff users into the operations shell where `FacultyMentorDashboard.tsx` (`L16`) renders club-scoped mentor cards based on `club_memberships`.
  3. Mobile `apps/mobile/app/(app)/_layout.tsx` blocks `GlobalRole = FACULTY_MENTOR` from the student-only mobile app.
- **Recommendation:**
  - **Preserve the exact dual-tier separation verbatim in Go Phase D.** Do **not** grant `GlobalRole.FACULTY_MENTOR` any implicit club or admin permissions, and do **not** collapse `GlobalRole.FACULTY_MENTOR` into `ClubRole.FACULTY_MENTOR`.
  - Mirror `authorize.ts` checks (`canViewClubOversight`, `canApproveEvent`, `canLockEvent`, `canManageEvent` with explicit role lists) plus RLS `withUserContext` in Go.

---

## 5. Complete Route Disposition Table

Disposition definitions: **RETAIN** (migrate as-is), **MIGRATE** (active route needing Go-specific implementation adjustment such as multipart/SSE/shadow-fix), **DEPRECATE** (retain temporarily with documented removal path), **REMOVE** (dead/shadowed/unreachable, subject to approval).

### 5.1 Infrastructure & Auth (`apps/api/src/app.ts`, `modules/auth/auth.router.ts`)
| Method & Path | Current Guard | Disposition | Rationale & Dependencies |
|---|---|---|---|
| `GET /health`, `GET /ready` | Public | **RETAIN** | K8s probes (already implemented in Phase C) |
| `GET /metrics` | `METRICS_TOKEN` / Loopback / `PLATFORM_ADMIN` | **RETAIN** | Prometheus scrape endpoint (implemented in Phase C) |
| `GET /auth/google`, `GET /auth/google/callback` | Public + `authRateLimiter` | **RETAIN** | Web & mobile OAuth login flow |
| `POST /auth/mobile/login-id-token`, `POST /auth/mobile/exchange` | Public + `authRateLimiter` | **RETAIN** | Mobile native Google Sign-In & PKCE/code exchange |
| `POST /auth/refresh`, `POST /auth/logout` | `validateClientPlatform` + `authRateLimiter` | **RETAIN** | Web cookie & mobile refresh-token rotation/logout |

### 5.2 Users, Students, Clubs, Dashboard, Academic & Metadata
| Method & Path | Current Guard | Disposition | Rationale & Dependencies |
|---|---|---|---|
| `GET /v1/users/me`, `GET /v1/users/me/profile-values`, `PATCH /v1/users/me`, `GET /v1/users/:id/profile`, `POST /v1/users/me/push-token` | `authenticate` | **RETAIN** | Canonical versioned user routes (`useProfileValues.ts` uses `/v1/users/me/profile-values`) |
| `GET/PATCH/POST /users/*` (legacy unversioned mount of `usersRouter`) | `authenticate` | **DEPRECATE** | Actively called by `apps/dashboard/hooks/useCurrentUser.ts` and `apps/mobile/src/hooks/use-user-profile.ts` (`/users/me`). Must remain active during Phase D; migrate clients to `/v1/users/*` in a dedicated frontend cleanup before removing |
| `GET /v1/students`, `GET /v1/students/:slug` | Public | **RETAIN** | Public student directory & portfolios |
| `GET/PATCH /v1/students/me/profile`, `PATCH /me/visibility`, `POST /me/curation`, `POST /me/handle` | `authenticate` | **RETAIN** | Student portfolio self-management |
| `GET /clubs/search`, `GET /clubs`, `GET /clubs/:id` | `authenticate` | **RETAIN** | Club discovery |
| `GET /clubs/:id/analytics`, `GET /clubs/:id/activity` | `authenticate` + `canViewClubOversight` | **RETAIN** | Club oversight (includes `FACULTY_MENTOR`) |
| `POST /clubs`, `PATCH /clubs/:id/status` | `authenticate` + `requireRole(['PLATFORM_ADMIN'])` | **RETAIN** | Platform-admin club lifecycle |
| `PATCH /clubs/:id` | `authenticate` + `canManageClubDetails` | **RETAIN** | Club settings (`CLUB_ADMIN` / global admins) |
| `POST/PATCH/DELETE /clubs/:id/members*` | `authenticate` + `canManageClubMembers(['CLUB_ADMIN'])` | **RETAIN** | Roster mutations (`PLATFORM_ADMIN` + club `CLUB_ADMIN` only) |
| `GET /v1/dashboard/summary` | `authenticate` | **RETAIN** | Role-aware dashboard summary |
| `GET /v1/academic-batches`, `GET /v1/academic-programs` | `authenticate` + service role check | **RETAIN** | Organizer/admin batch & program lookup |
| `GET /v1/field-definitions` | `authenticate` | **RETAIN** | Custom profile/event field definitions |
| `POST /v1/field-definitions` | `authenticate` + inline global/club admin check | **RETAIN** | Field definition creation (`PLATFORM_ADMIN`, `FACULTY_ADMIN`, `CLUB_ADMIN`, `CORE_MEMBER`) |
| `GET /v1/policies/:slug` | Public (60s cache) | **RETAIN** | Public privacy/terms policy |

### 5.3 Events, Forms, Results, Registrations, Teams, Attendance, SSE, Notifications, Projects
| Method & Path | Current Guard | Disposition | Rationale & Dependencies |
|---|---|---|---|
| `GET /v1/events/public`, `GET /v1/events/public/:slug`, `GET /v1/events/:id/form-fields` | Public / `optionalAuthenticate` | **RETAIN** | Public event discovery |
| `GET /v1/events/validate-slug`, `GET /v1/events`, `GET /v1/events/:id`, `POST /v1/events`, `GET /v1/events/:id/sessions`, `GET /v1/events/:id/teams`, `POST /v1/events/:id/teams` | `authenticate` | **RETAIN** | Core event & team workflows (`events.router.ts`) |
| `PATCH /v1/events/:id`, `PUT /v1/events/:id/form-fields`, `POST /submit-for-approval`, `POST/PATCH /sessions*` | `authenticate` + `canManageEvent` | **RETAIN** | Event & session management |
| `DELETE /v1/events/:id`, `POST /cancel`, `POST /archive` | `authenticate` + `canManageEvent(['CLUB_ADMIN'])` | **RETAIN** | Destructive/lifecycle actions |
| `POST /v1/events/:id/approve`, `POST /v1/events/:id/reject` | `authenticate` + `canApproveEvent` | **RETAIN** | `FACULTY_MENTOR` + global admins |
| `POST /v1/events/:id/lock`, `POST /v1/events/:id/unlock` | `authenticate` + `canLockEvent` | **RETAIN** | Lock/unlock (`CLUB_ADMIN`, `CORE_MEMBER`, `FACULTY_MENTOR`, global admins) |
| `GET /v1/events/:eventId/forms`, `GET /:formId`, `POST /:formId/responses` | `authenticate` | **RETAIN** | Event form reads & submissions |
| `POST/PATCH/DELETE /v1/events/:eventId/forms*`, `POST /publish`, `/unpublish`, `PATCH /fields`, `GET /responses` | `authenticate` + `canManageEvent` | **RETAIN** | Form Studio management |
| `GET /v1/events/public/:slug/results`, `POST /:id/results/report`, `GET /users/:id/achievements` | `optionalAuthenticate` | **RETAIN** | Public results, reporting, achievements |
| `GET/POST /v1/events/:id/results/{manage,eligible-*,draft,publish,correction,withdraw,restore}` | `authenticate` + `canManageEvent` | **RETAIN** | Results publishing lifecycle |
| `POST/DELETE /v1/events/:id/register`, `GET /v1/users/me/registrations`, `GET /v1/events/:id/my-registration` | `authenticate` | **RETAIN** | Individual event registration |
| `GET /v1/events/:id/registrations`, `GET /v1/events/:id/registrations/:registrationId/responses` | `authenticate` + `canManageEvent` | **RETAIN** | Organizer registration views |
| `POST /v1/events/:id/teams`, `GET /v1/events/:id/teams` (`registrations.router.ts:60-86`) | `authenticate` | **REMOVE** | **Shadowed dead routes:** unreachable in Express because `eventsRouter` (`app.ts:212`) matches `/v1/events/:id/teams` before `registrationsRouter` (`app.ts:217`). Zero runtime callers |
| `GET /v1/teams/:id`, `POST /:id/join`, `DELETE /:id/leave`, `POST /:id/transfer-leadership`, `DELETE /:id/members/:userId` | `authenticate` | **RETAIN** | Active team lifecycle (`teams.router.ts`) |
| `GET /v1/teams/:id/invitations` (`teams.router.ts:28`) | `authenticate` + `team.leaderId` check | **DEPRECATE** | `team_invitations` table was removed; handler always returns `[]`. Still called by `apps/mobile/src/hooks/use-invitations.ts:109` (`useSentInvitations`) and tested in `phase3-remediation.test.tsx`. Keep returning `[]` until mobile removes `useSentInvitations` |
| `POST /v1/attendance/generate-qr` | `authenticate` + `canManageEvent` + `attendanceRateLimiter` | **RETAIN** | Attendance QR generation |
| `POST /v1/attendance/mark`, `POST /v1/attendance/sync-offline` | `authenticate` + `attendanceRateLimiter` | **RETAIN** | Student & offline attendance check-in |
| `app.use('/attendance/{mark,sync-offline,generate-qr}', attendanceRateLimiter)` (`app.ts:199-201`) | Rate-limiter mount only | **REMOVE** | **Dead middleware mounts:** no router is mounted at `/attendance/*` (all attendance routes live under `/v1/attendance/*`); zero client callers |
| `GET /v1/events/:id/attendance{,/roster,/export}` | `authenticate` + `canManageEvent(['CLUB_ADMIN','CORE_MEMBER','FACULTY_MENTOR'])` | **RETAIN** | Attendance roster & CSV export |
| `POST /v1/events/:id/attendance/manual{,/bulk}` | `authenticate` + `canManageEvent(['CLUB_ADMIN'])` | **RETAIN** | Manual attendance overrides (`CLUB_ADMIN` / global admins only) |
| `GET /v1/users/me/attendance`, `POST /v1/attendance/disputes`, `PATCH /disputes/:id`, `PATCH /attendance/:id/review` | `authenticate` (RLS/RPC enforced) | **RETAIN** | Student attendance history, disputes, flagged review |
| `GET /v1/events/:id/live`, `GET /v1/notifications/live` | `authMiddleware` (SSE JWT/cookie) | **MIGRATE** | Active SSE streams; Go must preserve no global `WriteTimeout` (`DEC-09` / Phase H) |
| `GET /v1/notifications*`, `PATCH /read-all`, `/:id/read`, `GET/PATCH /preferences` | `authenticate` | **RETAIN** | In-app notifications & preferences |
| `GET /v1/projects*`, `POST/PUT/PATCH/DELETE /v1/projects*`, likes, contributors, report | Public / `optionalAuthenticate` / `authenticate` | **RETAIN** | Student Projects showcase |

### 5.4 Admin Endpoints (`/v1/admin/*`)
| Sub-router & Routes | Current Guard | Disposition | Rationale & Dependencies |
|---|---|---|---|
| `users`: `GET /`, `GET /:userId`, `PATCH /:userId/academic-batch` | `authenticate` + `requireRole(['PLATFORM_ADMIN','FACULTY_ADMIN'])` | **RETAIN** | Staff user directory & academic batch assignment |
| `users`: `POST /:userId/role`, `POST /provision`, `GET /:userId/sessions`, `POST /:userId/revoke-sessions` | `authenticate` + `requireRole(['PLATFORM_ADMIN'])` | **RETAIN** | Privileged account & session governance |
| `students`: `GET /` | `authenticate` + `requireRole(['PLATFORM_ADMIN','FACULTY_ADMIN'])` | **RETAIN** | Authorized student whitelist read |
| `students`: `POST /`, `POST /import` (CSV), `DELETE /:id` | `authenticate` + `requireRole(['PLATFORM_ADMIN'])` | **MIGRATE** | CSV import (`POST /import`) requires Go route-specific `2MB` / `60s` deadline (`DEC` in Phase C/E) |
| `teams`: `POST /:id/{promote-waitlist,cancel,transfer-leadership}`, `DELETE /:id/members/:userId` | `authenticate` + `canManageEvent(..., ['CLUB_ADMIN'])` | **RETAIN** | Club-admin team moderation |
| `projects`: `GET /`, `POST /:id/moderate`, `GET /reports`, `POST /reports/:reportId/resolve` | `authenticate` + `requireRole(['PLATFORM_ADMIN','FACULTY_ADMIN'])` | **RETAIN** | Project moderation |
| `analytics`: `GET /access`, `/overview`, `/attendance`, `/events`, `/registrations`, `/clubs`, `/disputes`, `/users` | `authenticate` + `AdminAnalyticsService.getScope` | **RETAIN** | Global admins (`GLOBAL`) + club `CLUB_ADMIN` (`CLUB`); `FACULTY_MENTOR` excluded |
| `audit-logs`, `academic-programs`, `academic-batches`, `queue`, `rate-limits`, `auth-analytics`, `policies` | `authenticate` + `requireRole(['PLATFORM_ADMIN'])` | **RETAIN** | Platform-admin governance & operations |

---

## 6. Evidence References

- **Role & Guard Definitions:** `packages/database/prisma/schema.prisma:641-655`, `apps/api/src/middleware/authorize.ts:9-336`, `apps/api/src/middleware/authenticate.ts`
- **Route Registration & Dead/Shadowed Mounts:** `apps/api/src/app.ts:193-239`, `apps/api/src/modules/registrations/registrations.router.ts:60-86`, `apps/api/src/modules/teams/teams.router.ts:28-39`, `apps/api/src/modules/teams/teams.service.ts:420-437`
- **Service-Level Role Checks:** `apps/api/src/modules/admin/analytics.service.ts:13-41`, `apps/api/src/modules/academic-batches/academic-batches.service.ts:18-37`, `apps/api/src/modules/academic-programs/academic-programs.service.ts:18-37`, `apps/api/src/modules/field-definitions/field-definitions.router.ts:28-55`, `apps/api/src/modules/attendance/attendance.service.ts:834`, `apps/api/src/modules/dashboard/dashboard.service.ts:52`
- **Frontend & Mobile Consumers:** `apps/dashboard/proxy.ts:14`, `apps/dashboard/app/(app)/layout.tsx:85`, `apps/dashboard/hooks/useCurrentUser.ts:21`, `apps/dashboard/hooks/useProfileValues.ts:16`, `apps/mobile/app/(app)/_layout.tsx`, `apps/mobile/src/hooks/use-user-profile.ts:16`, `apps/mobile/src/hooks/use-invitations.ts:109`
- **Tests:** `apps/api/tests/admin-identity.e2e.test.ts:115-128`, `apps/api/tests/integration/phase-faculty-users-04.test.ts:93,121`, `apps/api/tests/integration/events-rls-update.test.ts:340`, `apps/api/tests/integration/phase23-club-roster.test.ts:57-74`, `apps/api/tests/integration/attendance-modern-roster.test.ts:855`, `apps/mobile/tests/phase3-remediation.test.tsx:106-167`

---

## 7. Unresolved Questions & Risks

1. **Future removal timeline for `/users/*` and `GET /v1/teams/:id/invitations`:** Both remain active in clients; removing either in Phase D without coordinated dashboard/mobile PRs would break production clients.
2. **Audit-only status:** `adminAnalyticsRouter` and `attendance.router.ts` (`disputes`, `review`) delegate authorization to service/RLS/RPC layers rather than Express route middleware; Go handlers must preserve `WithUserContext` + identical service-layer checks so no endpoint fails open.

---

## 8. Approved Decisions (Closed 2026-12-16)

1. **APPROVED — Dual-tier `FACULTY_MENTOR` matrix:** `GlobalRole.FACULTY_MENTOR` grants no global admin privileges and no implicit club membership or oversight. `ClubRole.FACULTY_MENTOR` grants only club oversight, primary-club event approve/reject and lock/unlock, attendance read/export, team roster reads, and dispute resolution—never club membership mutations, event editing/cancellation, manual attendance, or admin team mutations.
2. **APPROVED — Dead & shadowed route cleanup:** Exclude the 2 shadowed routes in `registrations.router.ts:60-86` (`POST/GET /v1/events/:id/teams`) while preserving active `events.router.ts` handlers, and exclude the 3 dead unversioned `/attendance/{mark,sync-offline,generate-qr}` rate-limiter mounts (`app.ts:199-201`) while preserving all `/v1/attendance/*` endpoints.
3. **APPROVED — Temporary deprecation with compatibility:** Retain `/users/*` aliases alongside `/v1/users/*` and retain `GET /v1/teams/:id/invitations` (returning `[]` for the authorized team leader) during Phase D until dashboard and mobile consumers are migrated and verified in a separate cleanup task.

---

## 9. Recommended Acceptance Criteria for Phase D

1. Go `authenticate` middleware validates JWT signature/issuer/audience/expiry AND checks `securityVersion` against PostgreSQL via `WithUserContext` (matching `authenticate.ts`).
2. Go RBAC middleware + integration tests cover all 4 `GlobalRole` and 4 `ClubRole` values, explicitly asserting `GlobalRole.FACULTY_MENTOR` gets `403` on all `PLATFORM_ADMIN` / `FACULTY_ADMIN` routes and unrelated clubs, while `ClubRole.FACULTY_MENTOR` passes oversight/approve/lock/roster-read and gets `403` on club membership edits, event edits/cancellations, and manual attendance.
3. Google OAuth/OIDC handlers implement and test independent `state` cookie validation, one-time `nonce` replay rejection, `email_verified`, `ALLOWED_EMAIL_DOMAINS`, and `lookup_authorized_student` / `upsert_oauth_user`.
4. Legacy `/users/*` and `GET /v1/teams/:id/invitations` parity tests pass; shadowed `/events/:id/teams` and dead `/attendance/*` mounts are absent from Go routing.

