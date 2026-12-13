# Design System — NST Events (`apps/dashboard`)

## Stack
- **framework:** Next.js 16.4.6 (App Router, React 19.2.4)
- **styling:** Tailwind CSS v4 (`@tailwindcss/postcss`), CSS custom properties in `apps/dashboard/app/globals.css`, plus Ant Design 6 (`antd`) scoped to `(app)` admin/staff routes
- **components:** Custom Tailwind components (`apps/dashboard/components/`), Ant Design (`apps/dashboard/app/(app)/`)
- **animation:** CSS transitions & keyframe animations (`prefers-reduced-motion` guarded in `student/home/page.tsx`)
- **icons:** `lucide-react`, `@ant-design/icons` (in `(app)` admin)

## Tokens (Modern Editorial Identity)
- **brand:** `#0057FF` (electric blue primary, hover `#0042c7`)
- **hero-gradient:** `from-[#080D1A] via-[#0E162B] to-[#132042]` (midnight-navy campus hero)
- **bg-base:** `#F8FAFC` (light) / `#070B14` (dark)
- **bg-surface:** `#FFFFFF` (light) / `#111625` (dark)
- **bg-sunken:** `#F1F5F9` (light) / `#0B101D` (dark)
- **text-primary:** `#0F172A` (light) / `#F8FAFC` (dark)
- **text-secondary:** `#475467` / `#64748B` (light) / `#94A3B8` (dark)
- **border-subtle:** `rgba(15, 23, 42, 0.08)` (light) / `rgba(255, 255, 255, 0.08)` (dark)
- **radius:** `16px` (`rounded-2xl` cards), `12px` (`rounded-xl` inputs/buttons), `24px` (`rounded-3xl` heroes), `9999px` (`rounded-full` pills)
- **shadow:** Soft ambient elevation (`shadow-sm`, `shadow-lg`, `0 12px 32px -12px rgba(...)`) — replacing legacy Neo-Brutalist hard black offset shadows

## Decisions
- **2026-12-11 — Redesign override:** Approved override of legacy `nst-events-student-design-system.md` (Neo-Brutalist `#050505` + `Syne` + `0px` radius + hard offset shadows) in favor of the modern editorial NST identity across student-facing and public routes.
- **2026-12-13 — `init`:** Detected Next.js 16 + Tailwind CSS v4 + Ant Design 6 (`(app)` admin) + Lucide icons. Documented active tokens and component inventory.

## Components & Pages Inventory
### Redesigned (Modern Editorial)
- `apps/dashboard/components/layout/StudentAppShell.tsx`
- `apps/dashboard/app/(auth)/login/page.tsx`
- `apps/dashboard/app/(student)/student/home/page.tsx`
- `apps/dashboard/app/(student)/student/campus/discover/page.tsx`
- `apps/dashboard/app/(student)/student/campus/clubs/page.tsx`
- `apps/dashboard/app/(student)/student/events/page.tsx`
- `apps/dashboard/app/(public)/projects/page.tsx`
- `apps/dashboard/app/(public)/students/page.tsx`
- `apps/dashboard/app/(public)/students/[slug]/page.tsx` + `StudentDossierOwnerBanner.tsx`
- `apps/dashboard/components/student/StudentProfileView.tsx` + `StudentPortfolioSettings.tsx` (`/my/profile`, `/student/profile`)
- `apps/dashboard/app/(student)/student/manage/club/page.tsx`
- `apps/dashboard/app/(student)/student/manage/events/page.tsx`
- `apps/dashboard/app/(student)/student/manage/events/create/page.tsx`

### Remaining (Legacy Neo-Brutalist / Unmigrated)
- Public/root pages: `app/page.tsx`, `app/(public)/event/[slug]/page.tsx`, `app/(public)/event/[slug]/results/page.tsx`, `app/(public)/my/projects/page.tsx`, `app/(public)/projects/[slug]/page.tsx`, `app/(public)/projects/[slug]/edit/page.tsx`, `app/(public)/projects/submit/page.tsx`, `app/not-found.tsx`, `app/redirect/page.tsx`
- Student pages: `student/events/[id]/page.tsx`, `student/events/[id]/team/page.tsx`, `student/campus/clubs/[id]/page.tsx`, `student/notifications/page.tsx`, `student/events/components/StudentCalendarView.tsx`
- Student manage sub-pages: `student/manage/events/[id]/manage/page.tsx`, `edit/page.tsx`, `registrations/page.tsx`, `teams/page.tsx`, `results/page.tsx`, `attendance/page.tsx`
- Shared modals & UI primitives: `components/ui/Modal.tsx`, `components/ui/ConfirmDialog.tsx`, `components/notifications/StudentNotificationPopover.tsx`, `components/public/EventRegistrationHandoff.tsx`, `components/student/*Modal.tsx`, `components/student/StudentFormStudio.tsx`, `components/attendance/AttendanceManagementWorkspace.tsx`

## Non-Goals
- No Figma sync
- No automated image generation
- `(app)` admin/staff routes intentionally retain Ant Design (`antd`) layout and are separate from the student-facing redesign

