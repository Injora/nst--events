## UI Audit Report — 2026-12-13

### Score: 6.5 / 10

| Category           | Score | Notes |
|--------------------|-------|-------|
| Visual Hierarchy   | 7.5/10 | Redesigned hubs (`/student/home`, `/students`, `/projects`, `/my/profile`, `/student/manage/*`) have crisp midnight-navy heroes and clear card hierarchy, but unmigrated detail pages and modals still clash with Neo-Brutalist boxes. |
| Typography         | 7.0/10 | Redesigned pages use clean `Plus Jakarta Sans` / `Inter` + `JetBrains Mono` accents; legacy pages still inline `Syne`, all-caps monospace headers, and `[BRACKETED]` labels. |
| Depth & Layering   | 6.0/10 | Shared `Modal.tsx`, `ConfirmDialog.tsx`, and detail pages still use `border-3 border-black` + `shadow-[10px_10px_0px_#0057FF]` hard offset shadows on top of rounded modern pages. |
| Interactive States | 7.0/10 | Global `:focus-visible` outline is present in `globals.css`; most redesigned buttons have hover/disabled states, though legacy `<style>` blocks omit `:focus-visible` and `:active` feedback. |
| Responsiveness     | 7.5/10 | Verified pages pass `390x844` with 0 horizontal overflow; remaining wide tables/calendars (`StudentCalendarView`, `manage/*/registrations`) still need mobile card/scroll polish. |
| Accessibility      | 7.0/10 | Form label associations (`htmlFor`/`id`) fixed on `/students`, `/my/profile`, and `/student/manage/events/create`; `Modal.tsx` still lacks focus trapping and `aria-labelledby`. |
| Motion             | 5.5/10 | Only `student/home/page.tsx` includes a `@media (prefers-reduced-motion: reduce)` guard; `Modal.tsx` and other animated surfaces do not guard reduced motion. |

---

### What's Remaining in the Redesign

1. **Shared Primitives & Modals (Highest ROI — affects every redesigned page):**
   - `apps/dashboard/components/ui/Modal.tsx` (sharp `border-3`, `shadow-[10px_10px_0px_#0057FF]`, `Syne` uppercase header)
   - `apps/dashboard/components/ui/ConfirmDialog.tsx`
   - `apps/dashboard/components/notifications/StudentNotificationPopover.tsx`
   - `apps/dashboard/components/public/EventRegistrationHandoff.tsx`
   - `apps/dashboard/components/results/ResultReportModal.tsx`
   - `apps/dashboard/components/projects/ProjectCaseStudySections.tsx`, `ProjectCoverBanner.tsx`, `ProjectMediaGallery.tsx`
   - `apps/dashboard/components/student/StudentEventFormModal.tsx`, `StudentEventFormFieldsConfigModal.tsx`, `StudentFormResponsesModal.tsx`, `StudentFormStudio.tsx`, `StudentRegistrationResponsesModal.tsx`
   - `apps/dashboard/components/attendance/AttendanceManagementWorkspace.tsx`
   - `apps/dashboard/components/forms/DynamicFieldInput.tsx`
   - `apps/dashboard/components/layout/ClubAdminToggle.tsx`

2. **Public & Root Pages:**
   - `apps/dashboard/app/page.tsx` (root landing page)
   - `apps/dashboard/app/(public)/event/[slug]/page.tsx` (public event detail)
   - `apps/dashboard/app/(public)/event/[slug]/results/page.tsx` (public event results)
   - `apps/dashboard/app/(public)/projects/[slug]/page.tsx`, `edit/page.tsx`, `submit/page.tsx`
   - `apps/dashboard/app/(public)/my/projects/page.tsx`
   - `apps/dashboard/app/not-found.tsx`, `app/redirect/page.tsx`

3. **Student Detail, Team, Club & Notifications Pages:**
   - `apps/dashboard/app/(student)/student/events/[id]/page.tsx` + `components/AttendanceDisputeModal.tsx` + `components/TeamGatewayModal.tsx`
   - `apps/dashboard/app/(student)/student/events/[id]/team/page.tsx` + `components/TransferLeadershipModal.tsx`
   - `apps/dashboard/app/(student)/student/events/components/StudentCalendarView.tsx`
   - `apps/dashboard/app/(student)/student/campus/clubs/[id]/page.tsx`
   - `apps/dashboard/app/(student)/student/notifications/page.tsx`

4. **Club Admin Event Management Sub-Pages (`/student/events/[id]/manage/*`):**
   - `layout.tsx`, `page.tsx`, `edit/page.tsx`, `registrations/page.tsx`, `teams/page.tsx`, `results/page.tsx`, `attendance/page.tsx`

---

### Top 3 Improvements (Highest ROI First)

1. **[Depth & Layering / Consistency] Modernize shared `Modal.tsx` (`apps/dashboard/components/ui/Modal.tsx:L43-L63`)**

   Every redesigned page that opens a modal still renders a Neo-Brutalist sharp box with a `#C8FF00` gradient bar and hard blue offset shadow.

   **Before (`Modal.tsx:L43-L55`):**
   ```tsx
   <div
     className={`bg-white dark:bg-[#090a0f] w-full ${maxWidth} border-2 sm:border-3 border-black dark:border-[#F5F5F2] flex flex-col max-h-[90vh] shadow-[10px_10px_0px_#0057FF] animate-in slide-in-from-bottom-4 md:slide-in-from-bottom-0 md:zoom-in-95 duration-200 relative overflow-hidden text-zinc-950 dark:text-[#F5F5F2]`}
   >
     <div className="h-1.5 w-full bg-gradient-to-r from-[#0057FF] via-[#C8FF00] to-[#0057FF] shrink-0" />
     <div className="flex items-center justify-between p-6 border-b-2 border-black/10 dark:border-white/15 bg-zinc-50 dark:bg-[#0e1017] shrink-0">
       <h2 className="text-2xl font-black text-zinc-950 dark:text-[#F5F5F2] tracking-tight uppercase" style={{ fontFamily: "'Syne', 'Outfit', sans-serif" }}>
         {title}
       </h2>
   ```

   **After:**
   ```tsx
   <div
     aria-labelledby="modal-title"
     className={`bg-white dark:bg-[#111625] w-full ${maxWidth} rounded-2xl border border-slate-200 dark:border-white/10 flex flex-col max-h-[90vh] shadow-2xl relative overflow-hidden text-slate-900 dark:text-slate-50`}
   >
     <div className="flex items-center justify-between px-6 py-4 border-b border-slate-100 dark:border-white/10 bg-slate-50/70 dark:bg-[#0B101D] shrink-0">
       <h2 id="modal-title" className="text-lg font-bold tracking-tight text-slate-900 dark:text-white">
         {title}
       </h2>
   ```

2. **[Visual Hierarchy / Student Journey] Redesign Student & Public Event Detail Pages (`student/events/[id]/page.tsx` & `(public)/event/[slug]/page.tsx`)**

   Clicking any event card from the redesigned `/student/home`, `/student/campus/discover`, or `/student/events` drops the user back into a 1,488-line Neo-Brutalist `#050505` / `Syne` page.

   **Before (`apps/dashboard/app/(student)/student/events/[id]/page.tsx:L29-L53`):**
   ```tsx
   const eventDetailStyles = `
     :root {
       --bg-black: #050505;
       --acid-green: #C8FF00;
       --font-display: 'Syne', 'Outfit', sans-serif;
     }
     .ed-page {
       background-color: var(--bg-black);
       color: var(--bg-paper-white);
     }
   `;
   ```

   **After:**
   ```tsx
   <div className="min-h-screen bg-[#F8FAFC] dark:bg-[#070B14] text-slate-900 dark:text-slate-50">
     <div className="max-w-6xl mx-auto px-4 sm:px-6 py-8">
       <section className="rounded-3xl border border-white/10 bg-gradient-to-br from-[#080D1A] via-[#0E162B] to-[#132042] p-6 sm:p-10 text-white shadow-xl">
         {/* Event banner, status pill, schedule & primary registration CTA */}
       </section>
     </div>
   </div>
   ```

3. **[Clean Tokens & Motion] Remove dead M3/Stitch tokens from `globals.css` and add global `prefers-reduced-motion` (`apps/dashboard/app/globals.css:L39-L80, L337-L361`)**

   `globals.css` currently mixes 3 competing token systems (Neo-Brutalist `--shadow-brutal-*`, unused `--m3-*`, and `--stitch-*`), and only `student/home/page.tsx` guards `prefers-reduced-motion`.

   **Before (`apps/dashboard/app/globals.css:L337-L344`):**
   ```css
   html {
     scroll-behavior: smooth;
   }
   ```

   **After:**
   ```css
   html {
     scroll-behavior: smooth;
   }

   @media (prefers-reduced-motion: reduce) {
     html {
       scroll-behavior: auto;
     }
     *, *::before, *::after {
       animation-duration: 0.01ms !important;
       animation-iteration-count: 1 !important;
       transition-duration: 0.01ms !important;
     }
   }
   ```

