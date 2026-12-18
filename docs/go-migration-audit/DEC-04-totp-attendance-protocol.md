# DEC-04 — Attendance QR Protocol: Architecture Audit and Recommendation

**Repository:** `nst-sdc/nst--events`  
**Branch:** `feature/go-backend-migration`  
**Baseline Commit:** `780bdee26716bdc6905fd9f0f30306da6ac7069a`  
**Status:** **`APPROVED`** *(Approved by project owner on `2026-12-17`)*  
**Date:** `2026-12-16`

---

## 1. Executive Recommendation

**Recommendation: Adopt Option D — Hybrid Rotating Broadcast HMAC QR + Server-Side Validation + Hardened Offline Policy:**

1. **QR Protocol (Custom Time-Based HMAC QR):** Retain the existing `v1:<sessionId>:<signature>` payload format, HMAC-SHA256, per-session CSPRNG `qr_secret` (`crypto.randomBytes(32).toString('hex')`), and **30-second default rotation window**. Reconcile the conflicting `ADR-005` documentation (`15s` window / `ATTENDANCE_QR_SECRET` env var) with the actual implementation *only after* `DEC-04` is approved. Note accurately that this is a **custom time-based HMAC QR protocol**, not RFC 6238 TOTP (which specifies 6–8 digit decimal truncation and Base32 shared secrets).
2. **Online Verification Window (`[currentEpoch, currentEpoch - 1]`):** Restrict `POST /v1/attendance/mark` acceptance to the current and immediately preceding 30-second epochs (`30–60s` effective validity), **rejecting future (`+1`) epochs**. Both QR generation and verification run on backend servers using server time, so `+1` future-epoch tolerance is unnecessary.
3. **Offline Attendance Disabled by Default in V1 (`ATTENDANCE_OFFLINE_SYNC_ENABLED=false`):** Disable unverified student-initiated offline sync by default in V1. When disabled, `POST /v1/attendance/sync-offline` must fail closed with a stable `OFFLINE_SYNC_DISABLED` error, and the restriction must be enforced across both the API route and the database execution path so `sync_offline_attendance_v9` cannot be invoked via an alternate path. Any future offline capability requires a separate security design (e.g., organizer-controlled offline check-in or cryptographically signed device attestation) and explicit owner approval.

---

## 2. Existing Attendance Architecture *(Verified Existing Behavior)*

### 2.1 Secret Generation, Storage & Custom HMAC QR (`totp.utils.ts`, `events.service.ts`)
- **Secret Generation (`apps/api/src/modules/events/events.service.ts:1172`):** When an attendance session is created, `qrSecret` is generated via `crypto.randomBytes(32).toString('hex')` (**256 bits** of CSPRNG entropy, stored as a 64-character hex string in `attendance_sessions.qr_secret`, `schema.prisma:275`).
- **Secret Protection:** Redacted in Pino logs (`apps/api/src/lib/logger.ts:5`: `'*.qrSecret'`). `POST /v1/attendance/generate-qr` returns `{ qr_payload, expires_at }` and never exposes `qr_secret` to clients.
- **Byte Interpretation (`apps/api/src/modules/attendance/totp.utils.ts:17-27`):** `crypto.createHmac('sha256', qrSecret)` in Node.js receives `qrSecret` as a JS string and encodes it as **UTF-8 bytes** (the 64 ASCII hex characters, *not* hex-decoded 32 binary bytes). Go **must** use `[]byte(qrSecret)` (UTF-8 bytes) rather than `hex.DecodeString(qrSecret)` to produce identical HMAC digests.
- **Token Format:** `v1:<sessionId>:<16-char Base64URL HMAC-SHA256>` over `v1:<sessionId>:<windowEpoch>` where `windowEpoch = floor(nowMs / 30000)`.
- **Current Acceptance:** `verifyQrPayload` checks `[currentEpoch, currentEpoch - 1, currentEpoch + 1]` (**90 seconds total acceptance**) using `crypto.timingSafeEqual`.
- **Conflict with `ADR-005`:** Canonical `ADR-005` (`nst-events-docs`) specifies a `15s` window and `ATTENDANCE_QR_SECRET` env var; actual code (`totp.utils.ts` and `tests/load/lib/totp.js`) uses `30s` and per-session `session.qrSecret`.

### 2.2 End-to-End Lifecycle (Code-Verified)
```mermaid
sequenceDiagram
    autonumber
    actor Org as Organizer (Dashboard)
    actor Stu as Student (Mobile App)
    participant API as Express/Go API
    participant DB as PostgreSQL 16 + PostGIS

    Org->>API: POST /v1/attendance/generate-qr {session_id}
    API->>DB: withUserContext -> check session & event state/lock
    API-->>Org: {qr_payload: "v1:<sid>:<16B64U>", expires_at} (30s UI loop)
    Stu->>Stu: Scan QR, check v1:<sid>:<sig>, capture GPS (acc <= 100m), device_id
    Stu->>API: POST /v1/attendance/mark {session_id, totp_token, lat, lng, device_id, ...}
    API->>DB: get_session_qr_context(session_id) -> qr_secret, open_at, close_at
    API->>API: Verify HMAC (Proposed: [0, -1] server epochs; Current: [-1, 0, +1])
    API->>DB: mark_attendance_v5(...) [SECURITY DEFINER]
    DB->>DB: Check open_at/close_at, PUBLISHED & unlocked, GPS <= 100m, !mock
    DB->>DB: ST_DWithin(venue, student, geofence_radius)
    DB->>DB: check_attendance_eligibility(event_id, user_id)
    DB->>DB: pg_advisory_xact_lock(session_id, device_id) -> collision check
    DB->>DB: INSERT attendance_records ON CONFLICT (session_id, user_id) DO NOTHING
    API->>DB: INSERT attendance_attempts (telemetry)
    API-->>Stu: 201 {attendance_id, status, points_awarded: 5, flagged} (or 409 ALREADY_RECORDED)
```

### 2.3 Duplicate Attendance Semantics (Code-Verified)
- `mark_attendance_v5` executes `INSERT INTO attendance_records ... ON CONFLICT (session_id, user_id) DO NOTHING` and sets `app.attendance_is_new` (`'true'` / `'false'`).
- In `apps/api/src/modules/attendance/attendance.service.ts:140-143`, when `is_new` is `false`, the service logs an `attendance_attempts` rejection (`failure_reason: 'ALREADY_RECORDED'`) and **throws `ConflictError('ALREADY_RECORDED')` → HTTP `409 Conflict`**.
- Although `attendance.router.ts:68` has `res.status(is_new ? 201 : 200)`, the `200` branch is unreachable because `markAttendance` always throws `ConflictError` (`409`). Integration tests (`apps/api/tests/integration/attendance-attempts-telemetry.test.ts:190-216`, `attendance-reuse.test.ts:108-118`) assert `ConflictError('ALREADY_RECORDED')`.
- **Phase F Compatibility Requirement:** Preserve **`409 Conflict` (`ALREADY_RECORDED`)** on duplicate `POST /v1/attendance/mark`.

### 2.4 Client Behavior & Offline Reality (Code-Verified)
- **Dashboard (`AttendanceManagementWorkspace.tsx:334-368`):** Hardcoded `30`-second countdown (`setQrCountdown(30)`) calling `POST /v1/attendance/generate-qr`.
- **Mobile (`apps/mobile/app/(app)/events/[id]/scan.tsx:125-217`):** Validates `v1:` prefix and 3 colon-separated parts, checks foreground GPS (`<= 100m`), acquires persistent `device_id`, and calls **`POST /v1/attendance/mark` directly**.
- **No Mobile Offline Queue:** `apps/mobile` does **not** queue offline scans or call `/v1/attendance/sync-offline`; `AttendanceFailureView.tsx:22` states: *"An active network connection is required to verify attendance."*
- **Database RPCs:** Neither `mark_attendance_v5` (`20261102000000`) nor `sync_offline_attendance_v9` (`20261103000000`) reads or writes `consumed_qr_signatures` (`20260811062747`), because a single projected QR is legitimately scanned by many students within one window. `sync_offline_attendance_v9` binds `v_user_id := v_actor_id` (self-sync only) and trusts client `scan_timestamp` while inflating geofence radius by `+ LEAST(gps_accuracy, 100.0)`.

### 2.5 Rate Limiting (`DEC-05` Context)
- `createAttendanceRateLimiter` (`apps/api/src/middleware/rate-limit.ts:380-421`) resolves the `attendance` bucket per `attendance:user:<userId>` (authenticated) or `attendance:ip:<ip>`.
- Under approved `DEC-05`, Go enforces per-replica in-memory fixed-window counters across `RATE_LIMIT_REPLICAS=6` pods. **This is approximate per-replica enforcement, not globally shared or globally precise** across all 6 replicas (effective aggregate allowance can reach up to `6x` per-replica limit if traffic spreads evenly, and counters reset on pod restart). It is a coarse abuse/DoS throttle, not a strict global brute-force guarantee.

---

## 3. Threat Model & Attack Scenarios

| # | Attack Vector | Current Exposure | Security Reality & Mitigations |
|---|---|---|---|
| **T1** | **Screenshot / Messaging Sharing** | `90s` window (`-1, 0, +1`) on a single broadcast QR. | **Warning:** No broadcast QR displayed on a projector can prevent real-time screenshot/messaging sharing during its validity window. Tightening to `[0, -1]` bounds exposure to **`30–60s`**, forcing accomplices to relay + spoof GPS in real time. |
| **T2** | **Offline Sync Timestamp Backdating (CRITICAL)** | `/v1/attendance/sync-offline` validates QR against **client-supplied `scan_timestamp`**. | Any student with *one* captured QR from earlier in the session can submit it hours later with a backdated `scan_timestamp`. **Mitigated in V1 by disabling `/sync-offline` (`ATTENDANCE_OFFLINE_SYNC_ENABLED=false`).** |
| **T3** | **Offline Geofence Radius Inflation** | `sync_offline_attendance_v9` adds `LEAST(gps_accuracy, 100.0)` to `geofence_radius`. | Expands allowed radius by up to 100m. Mitigated by disabling `/sync-offline` in V1 (and aligning to exact `geofence_radius` if ever enabled). |
| **T4** | **GPS Spoofing & Mock Location Bypass** | `latitude`, `longitude`, `gps_accuracy`, and `mock_location_detected` are client-supplied JSON fields. | **Risk signals only, not cryptographic proof** of physical presence or OS integrity. Rooted/modified clients can report `mock_location_detected: false` with spoofed coordinates. Retained strictly as **defense-in-depth**. |
| **T5** | **Device Sharing / Multi-Account Check-in** | `pg_advisory_xact_lock` + `audit_metadata->>'device_id'` check sets `flagged: true` & logs `ATTENDANCE_DEVICE_COLLISION`. | **Risk signal only** (can be bypassed by resetting/spoofing client `device_id`). Does not block `PRESENT` insertion automatically; surfaces anomalies for organizer/mentor review. |
| **T6** | **Token Forgery / Prediction** | 96-bit truncated HMAC-SHA256 (`16` Base64URL chars) with 256-bit CSPRNG `qr_secret`. | Computationally infeasible to forge without `qr_secret`; requires cross-language UTF-8 secret verification. |

---

## 4. Comparison of Protocol Alternatives

| Criterion | **A: Existing TOTP (30s, ±1, As-Is)** | **B: Server-Stored Random Tokens** | **C: Asymmetric Signed QR (Ed25519/JWS)** | **D: Hybrid Rotating Broadcast HMAC QR + Hardened Server & Offline Policy (Recommended)** |
|---|---|---|---|---|
| **Screenshot Sharing Bound** | Poor (`90s` window) | Good (`15–45s`) | Moderate (`30–60s`, denser QR) | **Good (`30s` step, `[0, -1]` = `30–60s` max)** |
| **Token Forgery Resistance** | High (96-bit HMAC) | High (CSPRNG) | High (Ed25519) | **High (96-bit HMAC + `subtle.ConstantTimeCompare`)** |
| **Offline Connectivity** | Broken (client-trusted timestamp) | Impossible offline | Client timestamp still untrusted | **V1 offline self-sync disabled (`OFFLINE_SYNC_DISABLED`)** |
| **DB Load @ 3,000 Students** | Low | High (15s token writes + lookups) | Low | **Low (zero token-rotation DB writes)** |
| **Client Compatibility** | Online & offline unchanged | Breaks `v1:` format | Breaks `v1:` format | **Online flows & `v1:` QR compatible; offline endpoint intentionally disabled** |
| **Go Implementation Complexity** | Very Low | Medium | Medium | **Low (`crypto/hmac`, `crypto/sha256`, `crypto/subtle`)** |

---

## 5. Recommended Production Architecture (Option D)

1. **Custom Time-Based HMAC QR (`v1`):** Retain `v1:<sessionId>:<16-char Base64URL HMAC-SHA256>`, `30s` rotation, and 256-bit `qr_secret` (UTF-8 bytes in Node and Go). Reconcile `ADR-005` after `DEC-04` approval.
2. **Server-Time `[0, -1]` Online Window:** Accept only `currentEpoch` and `currentEpoch - 1` in `POST /v1/attendance/mark`. Reject `+1` future epochs.
3. **Database & RLS Integrity:** Execute via `database.WithUserContext` calling `get_session_qr_context` and `mark_attendance_v5` (preserving `409 ALREADY_RECORDED`, `LOCATION_VERIFICATION_FAILED` masking, `pg_advisory_xact_lock`, and `attendance_attempts` telemetry).
4. **Dual-Boundary Offline Enforcement (Application + Database):** Enforce `ATTENDANCE_OFFLINE_SYNC_ENABLED=false` across **both** boundaries:
   - **Application boundary:** `POST /v1/attendance/sync-offline` (and any service wrapper) returns `OFFLINE_SYNC_DISABLED` immediately without opening a DB transaction or invoking any offline RPC; do not expose `sync_offline_attendance` or `sync_offline_attendance_v9` in sqlc queries or any other route/worker.
   - **Database boundary (Phase F forward-only Prisma migration, post-approval):** Add a forward-only Prisma migration revoking `EXECUTE` privileges from `nst_app` and `nst_worker` on both `public.sync_offline_attendance(jsonb)` and `public.sync_offline_attendance_v9(jsonb)`, while preserving the existing `REVOKE ALL ... FROM PUBLIC`. Do **not** drop either function or modify historical migrations. Inspect role memberships, inherited privileges, function ownership, and default privileges to confirm no alternate execution path exists. *(Note: This migration is a Phase F implementation requirement after `DEC-04` approval, not performed during this audit.)*

---

## 6. Offline Synchronization Policy & Alternative Analysis

- **V1 Default (`ATTENDANCE_OFFLINE_SYNC_ENABLED=false`):** Unverified student-initiated offline sync is disabled. Because `apps/mobile` is already online-only, this imposes **zero regression on the active mobile UX**.
- **Why `15-minute max delay + flagged=true` is NOT equivalent security:** A client-supplied `scan_timestamp` within the last 15 minutes is still untrusted and can be fabricated after obtaining a leaked QR. If a future exception ever enables bounded offline sync, **flagged records must NOT automatically award `PRESENT` status or `SCORE_RULES.ATTENDANCE` (5) points**; they must remain pending/uncredited until an authorized `FACULTY_MENTOR`, `FACULTY_ADMIN`, or `PLATFORM_ADMIN` explicitly approves them.
- **Future V2 Offline Path:** Requires a separate design & approval (e.g., organizer-controlled offline kiosk scanning student badges, or hardware/app-attestation signed timestamps).

---

## 7. API & Mobile Compatibility Limitations

- **Compatible (Unchanged):** `v1:<sessionId>:<signature>` QR payload format, Dashboard 30s QR kiosk polling (`POST /v1/attendance/generate-qr`), Mobile online scanner (`POST /v1/attendance/mark` returning `201` on new / `409 ALREADY_RECORDED` on duplicate), roster/export, manual marking, and disputes.
- **Intentional Behavior Change:** `POST /v1/attendance/sync-offline` returns `OFFLINE_SYNC_DISABLED` when `ATTENDANCE_OFFLINE_SYNC_ENABLED=false`. Existing Node/backend offline-sync tests must be updated or gated behind the feature flag in Phase F rather than silently assuming student self-sync is enabled in production.

---

## 8. Operational Defaults, Security Requirements & Open Policy Decisions

| Item | Category | Value / Policy | Notes |
|---|---|---|---|
| `TOTP_WINDOW_SECONDS` | Configurable Default | **`30s`** | Matches Dashboard `30s` countdown. |
| Accepted Epochs (`mark`) | Security Requirement | **`[currentEpoch, currentEpoch - 1]`** | `30–60s` validity; `+1` rejected. |
| `ATTENDANCE_OFFLINE_SYNC_ENABLED` | Security Requirement | **`false`** (V1 default) | Returns `OFFLINE_SYNC_DISABLED`. |
| Duplicate `mark` Response | Compatibility Contract | **`409 Conflict` (`ALREADY_RECORDED`)** | Preserves Node `attendance.service.ts:142`. |
| `gps_accuracy` / Geofence / `device_id` | Defense-in-Depth Signals | `<= 100m`, `ST_DWithin`, collision flag | Not cryptographic proof; retained as risk signals. |
| `attendance` Rate Limiter | Operational Default (`DEC-05`) | 6-replica per-pod fixed window | Approximate across replicas, not globally shared. |
| **Telemetry & Audit Retention** | **Open Policy Decision** | **UNRESOLVED (Needs Owner Approval)** | `attendance_attempts`, `audit_logs`, and `audit_metadata` contain sensitive GPS coordinates & `device_id`; no worker purge exists today. Define explicit retention TTL per campus/privacy policy. |

---

## 9. Phase F Implementation & Verification Requirements

### 9.1 Verification Checklist (Required Before Phase F Sign-Off)
1. **Secret & Cross-Language Parity:** Verify `qr_secret` CSPRNG generation (`32` random bytes hex = 256-bit), confirm never logged/exposed, and add **cross-language test vectors** proving Node (`totp.utils.ts`) and Go (`[]byte(qrSecret)`) produce identical Base64URL HMAC-SHA256 signatures.
2. **Window & Multi-Replica Tests:** Test `currentEpoch` acceptance, `currentEpoch - 1` acceptance, `+1` future-epoch rejection, `-2` rejection, boundary transitions around `30s` edges, and **two API instances verifying the same QR**. Document server NTP/clock-sync monitoring requirements.
3. **Offline Disabled Enforcement & DB Privilege Revocation Tests (Mandatory Acceptance Criterion):**
   - Verify `POST /v1/attendance/sync-offline` returns `OFFLINE_SYNC_DISABLED` when `ATTENDANCE_OFFLINE_SYNC_ENABLED=false` without executing any offline RPC, and verify no alternate route or service path calls `sync_offline_attendance*`.
   - Run PostgreSQL integration tests using the actual application roles verifying that `nst_app`, `nst_worker`, and `PUBLIC` **cannot** execute `public.sync_offline_attendance(jsonb)` or `public.sync_offline_attendance_v9(jsonb)` (after inspecting role memberships, inherited privileges, function ownership, and default privileges), while confirming the normal online attendance RPC (`mark_attendance_v5`) remains executable and functional through its intended application path.
4. **Duplicate, Geofence & Collision Tests:** Verify `409 ALREADY_RECORDED` on duplicate `mark`, `ST_DWithin` boundary, `gps_accuracy > 100` rejection, `mock_location_detected` masking as `LOCATION_VERIFICATION_FAILED`, and concurrent `device_id` collision flagging.

---

## 10. Approved Decisions (`DEC-04` — Approved `2026-12-17`)

1. **Canonical `v1` Custom HMAC QR Protocol & `ADR-005` Reconciliation — APPROVED:**
   Retain `v1:<sessionId>:<16-char Base64URL HMAC-SHA256>`, per-session CSPRNG `qr_secret` (UTF-8 bytes), and `30s` default window. Authorized to reconcile `ADR-005` (`15s` / `ATTENDANCE_QR_SECRET`) to match.
2. **Online Verification Restricted to `[currentEpoch, currentEpoch - 1]` — APPROVED:**
   Reject future (`+1`) epochs on `POST /v1/attendance/mark` (`30–60s` max validity using synchronized server clocks).
3. **V1 Offline Student Self-Sync Disabled by Default (`ATTENDANCE_OFFLINE_SYNC_ENABLED=false`) + DB Privilege Revocation — APPROVED:**
   Disable unverified student-initiated `/v1/attendance/sync-offline` by default (`OFFLINE_SYNC_DISABLED`). Authorize Phase F to add a forward-only Prisma migration revoking `EXECUTE` from `nst_app` and `nst_worker` on `public.sync_offline_attendance(jsonb)` and `public.sync_offline_attendance_v9(jsonb)` while preserving `PUBLIC` revocation. Phase F acceptance tests must verify effective database privileges (including function ownership and inherited role memberships) and confirm online attendance remains functional. Any future offline attendance feature requires a separate security design and explicit approval.

*(Open policy decision tracked separately: define explicit retention TTLs for `attendance_attempts`, `audit_logs`, and GPS/device metadata in `attendance_records.audit_metadata`.)*

---

## 9. Phase S Security & Threat-Model Clarifications (M5)

1. **Client-attested telemetry cannot prove physical presence:** Client-supplied GPS coordinates, `is_mock_location` flags, and `device_id` values are treated as **untrusted client evidence** for audit correlation and anomaly scoring only — never as cryptographic proof of physical proximity.
2. **Visual QR relay limitation:** Under the approved V1 custom HMAC-SHA256 TOTP QR protocol (30-second epoch rotation, current + previous epoch acceptance, future-epoch rejection, `ATTENDANCE_OFFLINE_SYNC_ENABLED=false`), a valid QR token photographed or streamed live can be relayed to a remote student within the 60-second acceptance window. Perfect relay prevention is out of scope for V1 without hardware-backed proximity (e.g., BLE/UWB) or platform device attestation (Play Integrity / App Attest).
3. **Server-side controls enforced:** Authenticated `user_id` binding from verified JWT, session/event ownership & open-window checks, one attendance record per eligible user/session (`consumed_qr_signatures` / unique constraint), server-side geofence validation against venue coordinates when enabled, and rate-limited/audited attempts without exposing `qr_secret`.
