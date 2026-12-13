# NST Events — User & Navigation Guide (All Roles)

This guide is derived directly from the implemented routes, navigation shells, and permission guards in `apps/dashboard` and `apps/mobile`.

---

## 1. Roles Overview 

NST Events uses **Global Roles** (platform-wide) and **Club Roles** (per club):

| Role | Scope | Where You Land After Login |
|---|---|---|
| **Guest (Unauthenticated)** | Public web | Public pages (`/student/campus/discover`, `/projects`, `/students`, `/event/[slug]`) |
| **`STUDENT`** | Global | Student Shell (`/student/home`) on web; 4-tab app on mobile |
| **`CLUB_ADMIN`** | Per-Club | Student Shell with **`STUDENT` ↔ `CLUB ADMIN`** mode toggle (`ClubAdminToggle`) + `Analytics` |
| **`CORE_MEMBER`** | Per-Club | Student Shell; can manage events of their primary club (cannot manually mark attendance) |
| **`FACULTY_MENTOR`** | Per-Club | App Shell (`/dashboard`) with **`Approvals`** (`/admin/approvals`) for mentored clubs |
| **`FACULTY_ADMIN`** | Global | App Shell (`/dashboard`) with **`Admin Hub`**, **`Users & Roles`**, **`Academic Programs/Batches`**, **`Approvals`**, **`Analytics`** |
| **`PLATFORM_ADMIN`** | Global | Full App Shell including **`Rate Limits`**, **`Traffic & Security`**, **`Audit Logs`**, **`Queue Monitoring`**, **`Projects`**, **`Privacy Policy`** |

---

## 2. Public / Unauthenticated Users (Web)

From the top bar (`StudentAppShell` public mode):
- **Events** (`/student/campus/discover`) — browse public upcoming events.
- **Event Detail & Results** (`/event/[slug]`, `/event/[slug]/results`) — view public event details and published results.
- **Projects** (`/projects`, `/projects/[slug]`) — browse student project showcase.
- **Students** (`/students`, `/students/[slug]`) — view public student portfolios.
- **Sign In** (`/login`) — sign in with institutional Google OAuth (`@adypu.edu.in` / `@newtonschool.co`).

---

## 3. `STUDENT` (Web & Mobile)

### Web Navigation (`StudentAppShell`)
- **Home** (`/student/home`) — personalized feed, upcoming registered events, and quick actions.
- **Events** (`/student/campus/discover`) — discover and filter campus events.
- **Campus** (`/student/campus`, `/student/campus/clubs`, `/student/campus/clubs/[id]`) — browse campus clubs and club details.
- **My Events** (`/student/events`, `/student/events/[id]`, `/student/events/[id]/team`) — view your registrations, passes, event details, and team invitations/management.
- **Projects** (`/projects`, `/projects/submit`, `/my/projects`, `/projects/[slug]/edit`) — submit and manage your showcase projects.
- **Students** (`/students`, `/students/[slug]`) — browse peer profiles.
- **Profile** (`/my/profile`) — edit your student profile and visibility.
- **Notifications** (header bell popover & `/student/notifications`) — live notifications via SSE (`/v1/notifications/live`).

### Mobile App Navigation (`apps/mobile`)
Bottom tab bar (`(app)/(tabs)/_layout.tsx`):
1. **HOME** (`index`) — upcoming events and quick status.
2. **EXPLORE** (`explore`) — discover events and clubs (`/clubs`).
3. **ACTIVITY** (`activity`) — active registrations, passes, and check-ins.
4. **PROFILE** (`profile`) — profile, attendance history (`/history`, `/history/[id]`), disputes (`/disputes`, `/disputes/new`), team invitations (`/invitations`), notifications (`/notifications`), and settings (`/settings`).

**Mobile Event Flows:**
- View event (`/events/[id]`) → Register (`/events/[id]/register`, plus custom forms `/events/[id]/forms/[formId]`) → Form/Join Team (`/events/[id]/teams`) → Scan Attendance QR (`/events/[id]/scan`, requires camera + GPS location) → View Results (`/events/[id]/results`).

---

## 4. `CLUB_ADMIN` (Club Management Mode)

When you hold `CLUB_ADMIN` in one or more clubs, the header shows a **`STUDENT` / `CLUB ADMIN`** toggle (`ClubAdminToggle`) with a club selector dropdown if you manage multiple clubs.

Switching to **`CLUB ADMIN`** gives you:
- **Club Hub** (`/student/manage/club`) — manage club details and club memberships.
- **Manage Events** (`/student/manage/events`, `/student/manage/events/create`) — create new events and open the **Event Management Portal** (`/student/events/[id]/manage`):
  - **Overview** (`/manage`) — publish, edit (`/manage/edit`), submit for approval, or lock event.
  - **Registrations** (`/manage/registrations`) — view/export participant registrations.
  - **Teams** (`/manage/teams`) — manage teams (shown for `TEAM` events).
  - **Attendance** (`/manage/attendance`) — create/end attendance sessions, project the rotating 30s **QR Kiosk**, watch live auto-refreshing check-ins (every 5s while session is live), manually mark Present/Absent (`CLUB_ADMIN` only), resolve attendance disputes, and export CSV.
  - **Results & Winners** (`/manage/results`) — create, publish, or withdraw event results.
- **Analytics** (`/admin/analytics`) — scoped strictly to your administered clubs (`Overview`, `Events`, `Registrations`, `Attendance`, `Clubs`, `Disputes`).

---

## 5. `CORE_MEMBER`

- Uses the standard **Student Shell** (does **not** see the `CLUB ADMIN` mode toggle in `ClubAdminToggle`).
- Can manage events belonging to their **primary club** (`/events/[id]/edit`, `/events/[id]/registrations`, `/events/[id]/teams`, `/events/[id]/attendance`, and `/student/events/[id]/manage/*`), create/edit sessions, project QR codes, and lock events.
- **Cannot** manually mark attendance (`canMarkAttendanceManually` requires `CLUB_ADMIN`, `FACULTY_ADMIN`, or `PLATFORM_ADMIN`).

---

## 6. `FACULTY_MENTOR`

Uses the **App Shell** (`Sidebar.tsx`):
- **Core Pages:** `Dashboard` (`/dashboard`), `Events` (`/events`, `/events/[id]`), `Clubs` (`/clubs`, `/clubs/[clubId]`), `Notifications` (`/notifications`), `Profile` (`/profile`).
- **Approvals** (`/admin/approvals`) — review and approve/reject events for clubs where you are assigned as `FACULTY_MENTOR`.
- **Event Locking:** Can lock events for mentored clubs (`canLockEvent`).

---

## 7. `FACULTY_ADMIN`

Uses the **App Shell** (`Sidebar.tsx`) with global administrative views:
- **Core Pages:** `Dashboard`, `Events`, `Clubs`, `Notifications`, `Profile`.
- **Admin Hub** (`/admin`) — central administration entry point.
- **Users & Roles** (`/admin/users`) — view student directory and change academic batch for pure `STUDENT` accounts (cannot alter global roles or revoke sessions).
- **Academic Programs** (`/admin/academic-programs`) & **Academic Batches** (`/admin/academic-batches`) — view academic catalog.
- **Approvals** (`/admin/approvals`) — approve/reject events across clubs.
- **Analytics** (`/admin/analytics`) — platform-wide analytics (`Overview`, `Events`, `Registrations`, `Attendance`, `Clubs`, `Disputes`, `Users`).
- **Event Management:** Can manage/approve/lock events and manually mark attendance globally.

---

## 8. `PLATFORM_ADMIN`

Has everything `FACULTY_ADMIN` has, **plus** full system administration in `Sidebar.tsx` and `/admin`:
- **Users & Roles** (`/admin/users`) — change global roles (`STUDENT`, `FACULTY_MENTOR`, `FACULTY_ADMIN`, `PLATFORM_ADMIN` — cannot self-demote) and revoke user sessions.
- **Academic Catalog & Student Directory** — create/manage academic programs, batches, and authorized student directory entries.
- **Rate Limits** (`/admin/rate-limits`) — tune live rate-limit buckets (`user`, `unauth`, `auth_token`, `auth_oauth_failed`, `auth_ip_ceiling`, `attendance`) and create user/IP overrides.
- **Traffic & Security** (`/admin/traffic-security`) — inspect traffic, auth telemetry, and security metrics.
- **Audit Logs** (`/admin/audit-logs`) — inspect system-wide administrative audit trail.
- **Queue Monitoring** (`/admin/queues`) — inspect background notification queue state.
- **Projects Moderation** (`/admin/projects`) & **Privacy Policy** (`/admin/privacy-policy`) — moderate showcase projects and publish system policies.

*(Note: Initial `PLATFORM_ADMIN` promotion cannot be done in the UI; it requires the CLI bootstrap script in `OPERATIONS.md`.)*

