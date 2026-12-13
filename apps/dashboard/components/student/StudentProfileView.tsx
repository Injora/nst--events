'use client';

import React, { useState, useEffect } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useCurrentUser } from '../../hooks/useCurrentUser';
import { useLogout } from '../../hooks/useLogout';
import {
  useNotificationPreferences,
  useUpdateNotificationPreferences,
  NotificationPreferences,
} from '../../hooks/useNotificationPreferences';
import {
  ExternalLink,
  ShieldCheck,
  FolderHeart,
  Award,
  Bell,
  LogOut,
  CheckCircle2,
} from 'lucide-react';
import { Modal } from '../ui/Modal';
import { useQuery } from '@tanstack/react-query';
import { useDashboardSummary } from '../../hooks/useDashboardSummary';
import { eventResultsApi } from '../../lib/event-results-api';
import { StudentPortfolioSettings } from './StudentPortfolioSettings';
import { getWebAuthStore } from '../../lib/auth-store';
import { refreshToken } from '../../lib/api';

interface StudentAchievementItem {
  id: string;
  placement?: number | null;
  published_at: string;
  award_title: string;
  is_team_award?: boolean;
  team_name?: string | null;
  event: {
    id: string;
    title: string;
    slug: string;
  };
  linked_project?: {
    id: string;
    slug: string;
    title: string;
  } | null;
}

/** Shared student/scholar profile control center view (shell-agnostic). */
export function StudentProfileView({ loginReturnTo = '/my/profile' }: { loginReturnTo?: string }) {
  const router = useRouter();
  const authStore = getWebAuthStore();
  const { data: user, isLoading: isUserLoading } = useCurrentUser();
  const { mutate: logout, isPending: isLoggingOut } = useLogout();
  const { data: prefs, isLoading: isPrefsLoading } = useNotificationPreferences();
  const { mutate: updatePref } = useUpdateNotificationPreferences();

  const [isSignOutModalOpen, setIsSignOutModalOpen] = useState(false);

  // Authenticate user
  useEffect(() => {
    const checkAuth = async () => {
      if (!authStore.accessToken) {
        try {
          const res = await refreshToken();
          if (res.status === 'SUCCESS') {
            authStore.setAccessToken(res.token);
            return;
          }
        } catch {
          // Token refresh failed
        }
        router.push(`/login?return_to=${encodeURIComponent(loginReturnTo)}`);
      }
    };

    checkAuth();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Fetch verified event achievements
  const { data: achievements, isLoading: isLoadingAchievements } = useQuery({
    queryKey: ['my-achievements', user?.id],
    queryFn: async () => {
      if (!user?.id) return [];
      try {
        const res = await eventResultsApi.getStudentAchievements(user.id);
        return (res?.achievements || []) as StudentAchievementItem[];
      } catch {
        return [];
      }
    },
    enabled: !!user?.id,
  });

  // Fetch verified event attendance count from dashboard summary
  const { data: summary } = useDashboardSummary();
  const attendedCount = summary?.eventsAttendedCount ?? 0;

  if (isUserLoading) {
    return (
      <div className="min-h-[70vh] bg-[#F8FAFC] dark:bg-[#070B14] flex items-center justify-center p-8">
        <div className="text-center space-y-4">
          <div className="w-10 h-10 rounded-full border-2 border-[#0057FF] border-t-transparent animate-spin mx-auto" />
          <p className="font-mono text-xs text-[#64748B] dark:text-[#94A3B8] uppercase tracking-widest font-semibold">
            Synchronizing profile...
          </p>
        </div>
      </div>
    );
  }

  if (!user) {
    return (
      <div className="min-h-[70vh] bg-[#F8FAFC] dark:bg-[#070B14] flex items-center justify-center p-6">
        <div className="text-center space-y-4 max-w-sm p-8 rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] shadow-lg">
          <ShieldCheck className="w-10 h-10 text-[#0057FF] dark:text-[#7AA2FF] mx-auto" />
          <h2 className="font-display text-lg font-bold text-[#0F172A] dark:text-white">
            Authentication Required
          </h2>
          <p className="text-xs text-[#475467] dark:text-[#94A3B8] leading-relaxed">
            Please sign in with your verified institutional Google account (@adypu.edu.in) to access your profile settings.
          </p>
          <Link
            href={`/login?return_to=${encodeURIComponent(loginReturnTo)}`}
            className="inline-flex items-center justify-center px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors"
          >
            Sign in to portal
          </Link>
        </div>
      </div>
    );
  }

  const studentId = user.email ? user.email.split('@')[0].toUpperCase() : 'NST-STUDENT';
  const batch = user.academic_profile?.batch;
  const program = batch?.program?.name || batch?.program?.code || 'B.Tech Program';
  const batchName = batch?.graduation_year ? `Batch of ${batch.graduation_year}` : 'Class of 2026';
  const campusName = 'Newton School of Technology';

  const handleTogglePreference = (key: keyof NotificationPreferences, currentValue: boolean) => {
    updatePref({ [key]: !currentValue });
  };

  return (
    <div className="min-h-screen bg-[#F8FAFC] dark:bg-[#070B14] text-[#0F172A] dark:text-[#F8FAFC] overflow-x-clip">
      {/* Sign Out Modal */}
      <Modal
        isOpen={isSignOutModalOpen}
        onClose={() => !isLoggingOut && setIsSignOutModalOpen(false)}
        title="Sign out of NST Events"
      >
        <div className="p-6 pt-2 bg-white dark:bg-[#111625] text-[#0F172A] dark:text-[#F8FAFC]">
          <p className="text-sm text-[#475467] dark:text-[#94A3B8] mb-6 leading-relaxed">
            Are you sure you want to sign out of your institutional scholar account on this device?
          </p>
          <div className="flex flex-col sm:flex-row gap-3">
            <button
              type="button"
              onClick={() => setIsSignOutModalOpen(false)}
              disabled={isLoggingOut}
              className="w-full sm:w-auto px-5 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-[#334155] dark:text-[#CBD5E1] font-semibold text-xs hover:bg-slate-50 dark:hover:bg-white/5 transition-colors disabled:opacity-50 cursor-pointer"
            >
              Cancel
            </button>
            <button
              type="button"
              onClick={() => logout()}
              disabled={isLoggingOut}
              className="w-full sm:flex-1 px-5 py-2.5 rounded-xl bg-red-600 hover:bg-red-700 text-white font-semibold text-xs transition-colors disabled:opacity-50 cursor-pointer"
            >
              {isLoggingOut ? 'Signing out...' : 'Sign out now'}
            </button>
          </div>
        </div>
      </Modal>

      {/* ====================================================================
          HERO HEADER
      ==================================================================== */}
      <section className="relative overflow-hidden bg-gradient-to-br from-[#080D1A] via-[#0E162B] to-[#132042] text-white border-b border-white/10">
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -top-24 -left-24 w-[420px] h-[420px] rounded-full bg-[#2563EB]/20 blur-[110px]"
        />
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -bottom-32 right-0 w-[440px] h-[440px] rounded-full bg-[#1D4ED8]/15 blur-[120px]"
        />

        <div className="relative z-10 max-w-5xl mx-auto px-4 sm:px-6 py-10 sm:py-12">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-6">
            <div className="flex items-center gap-4 sm:gap-5">
              <div className="relative shrink-0">
                <div className="w-16 h-16 sm:w-20 sm:h-20 rounded-2xl border border-white/20 bg-gradient-to-br from-[#2563EB] to-[#0047FF] flex items-center justify-center text-white font-display font-extrabold text-2xl sm:text-3xl shadow-[0_10px_28px_rgba(37,99,235,0.45)] overflow-hidden">
                  {user.avatar_url ? (
                    /* eslint-disable-next-line @next/next/no-img-element */
                    <img
                      src={user.avatar_url}
                      alt={user.full_name || 'Student'}
                      className="w-full h-full object-cover"
                    />
                  ) : (
                    user.full_name?.charAt(0) || 'S'
                  )}
                </div>
                <span
                  title="Verified Institutional Scholar"
                  className="absolute -bottom-1 -right-1 w-6 h-6 rounded-full bg-emerald-500 text-white flex items-center justify-center border-2 border-[#0E162B]"
                >
                  <CheckCircle2 className="w-3.5 h-3.5" />
                </span>
              </div>

              <div className="min-w-0">
                <div className="inline-flex items-center gap-1.5 font-mono text-[10px] font-semibold uppercase tracking-[0.14em] text-[#93B4FF] mb-1">
                  <ShieldCheck className="w-3.5 h-3.5" />
                  SCHOLAR PORTFOLIO &amp; PRIVACY
                </div>
                <h1 className="font-display font-extrabold text-2xl sm:text-4xl tracking-tight text-white truncate">
                  {user.full_name || 'NST Student'}
                </h1>
                <p className="font-mono text-xs text-[#94A3B8] mt-0.5 truncate">{user.email}</p>
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-2.5 shrink-0">
              <Link
                href="/my/projects"
                className="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-white/[0.08] hover:bg-white/[0.14] text-white text-xs font-semibold border border-white/15 transition-colors"
              >
                <FolderHeart className="w-3.5 h-3.5 text-[#7AA2FF]" />
                My projects
              </Link>
              <button
                type="button"
                onClick={() => setIsSignOutModalOpen(true)}
                className="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-red-500/15 hover:bg-red-500/25 text-red-200 text-xs font-semibold border border-red-400/25 transition-colors cursor-pointer"
              >
                <LogOut className="w-3.5 h-3.5" />
                Sign out
              </button>
            </div>
          </div>

          {/* Academic Metadata Grid */}
          <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3 mt-8">
            <div className="rounded-xl border border-white/10 bg-white/[0.05] px-4 py-3">
              <p className="font-mono text-[10px] font-semibold text-[#94A3B8] uppercase tracking-wider">
                Student ID
              </p>
              <p className="font-mono text-xs font-bold text-white mt-1 truncate" title={studentId}>
                {studentId}
              </p>
            </div>
            <div className="rounded-xl border border-white/10 bg-white/[0.05] px-4 py-3">
              <p className="font-mono text-[10px] font-semibold text-[#94A3B8] uppercase tracking-wider">
                Program
              </p>
              <p className="font-mono text-xs font-bold text-white mt-1 truncate" title={program}>
                {program}
              </p>
            </div>
            <div className="rounded-xl border border-white/10 bg-white/[0.05] px-4 py-3">
              <p className="font-mono text-[10px] font-semibold text-[#94A3B8] uppercase tracking-wider">
                Batch
              </p>
              <p className="font-mono text-xs font-bold text-white mt-1 truncate" title={batchName}>
                {batchName}
              </p>
            </div>
            <div className="rounded-xl border border-white/10 bg-white/[0.05] px-4 py-3">
              <p className="font-mono text-[10px] font-semibold text-[#94A3B8] uppercase tracking-wider">
                Campus
              </p>
              <p className="font-mono text-xs font-bold text-[#93B4FF] mt-1 truncate" title={campusName}>
                {campusName}
              </p>
            </div>
            <div className="rounded-xl border border-[#3B82F6]/30 bg-[#2563EB]/15 px-4 py-3">
              <p className="font-mono text-[10px] font-semibold text-[#93B4FF] uppercase tracking-wider">
                Events attended
              </p>
              <p className="font-mono text-xs font-bold text-white mt-1 truncate">
                {String(attendedCount).padStart(2, '0')} verified
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* ====================================================================
          MAIN SETTINGS & HONORS CONTENT
      ==================================================================== */}
      <main className="relative z-10 max-w-5xl mx-auto px-4 sm:px-6 py-8 sm:py-10 space-y-6">
        {/* Portfolio Settings */}
        <StudentPortfolioSettings />

        {/* Verified Honors & Achievements */}
        <section className="rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] p-6 shadow-[0_4px_20px_rgba(15,23,42,0.04)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.3)]">
          <div className="flex flex-wrap items-center justify-between gap-2 pb-4 mb-5 border-b border-slate-100 dark:border-white/10">
            <div>
              <div className="font-mono text-[10px] font-bold uppercase tracking-widest text-amber-600 dark:text-amber-400 mb-1">
                CREDENTIAL LEDGER
              </div>
              <h2 className="font-display text-lg font-bold text-[#0F172A] dark:text-white flex items-center gap-2">
                <Award className="w-5 h-5 text-amber-500" />
                <span>Official Honors &amp; Event Placements</span>
              </h2>
            </div>
            <span className="px-2.5 py-1 rounded-full font-mono text-[11px] font-semibold bg-slate-100 dark:bg-white/10 text-[#475467] dark:text-[#CBD5E1]">
              {achievements?.length || 0} recognized
            </span>
          </div>

          {isLoadingAchievements ? (
            <div className="space-y-3 py-2">
              <div className="h-16 w-full rounded-xl bg-slate-100 dark:bg-white/5 animate-pulse" />
              <div className="h-16 w-full rounded-xl bg-slate-100 dark:bg-white/5 animate-pulse" />
            </div>
          ) : achievements && achievements.length > 0 ? (
            <div className="space-y-3">
              {achievements.map((ach) => (
                <div
                  key={ach.id}
                  className="p-4 rounded-xl border border-amber-200 dark:border-amber-500/25 bg-amber-50/60 dark:bg-amber-500/5 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
                >
                  <div>
                    <div className="flex flex-wrap items-center gap-2 mb-1">
                      <span className="px-2 py-0.5 rounded-full text-[10px] font-mono font-bold uppercase bg-amber-500 text-white dark:text-black">
                        {ach.placement ? `${ach.placement} Place` : 'Award'}
                      </span>
                      <span className="font-display text-sm font-bold text-[#0F172A] dark:text-white">
                        {ach.award_title}
                      </span>
                    </div>
                    <div className="text-xs text-[#475467] dark:text-[#94A3B8]">
                      <span>Event: </span>
                      <Link
                        href={`/event/${ach.event.slug}/results`}
                        className="text-[#0057FF] dark:text-[#7AA2FF] hover:underline font-semibold"
                      >
                        {ach.event.title} ↗
                      </Link>
                      <span> &middot; {new Date(ach.published_at).toLocaleDateString()}</span>
                    </div>
                  </div>

                  {ach.linked_project && (
                    <Link
                      href={`/projects/${ach.linked_project.slug}`}
                      className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-white/5 text-xs font-semibold text-[#0F172A] dark:text-white hover:border-[#0057FF]/40 transition-colors shrink-0"
                    >
                      <span>{ach.linked_project.title}</span>
                      <ExternalLink className="w-3.5 h-3.5 text-[#0057FF] dark:text-[#7AA2FF]" />
                    </Link>
                  )}
                </div>
              ))}
            </div>
          ) : (
            <div className="p-8 rounded-xl border border-dashed border-slate-200 dark:border-white/15 text-center bg-slate-50/60 dark:bg-white/[0.02]">
              <Award className="w-8 h-8 text-[#94A3B8] mx-auto mb-2" />
              <p className="text-xs font-semibold text-[#0F172A] dark:text-white">
                No official event recognitions recorded yet
              </p>
              <p className="text-xs text-[#64748B] dark:text-[#94A3B8] mt-1 max-w-md mx-auto">
                Verified competition results and awards won during NST hackathons will automatically appear here.
              </p>
            </div>
          )}
        </section>

        {/* Notification & Communication Preferences */}
        <section className="rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] p-6 shadow-[0_4px_20px_rgba(15,23,42,0.04)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.3)]">
          <div className="pb-4 mb-5 border-b border-slate-100 dark:border-white/10">
            <div className="font-mono text-[10px] font-bold uppercase tracking-widest text-[#0057FF] dark:text-[#7AA2FF] mb-1">
              PREFERENCES
            </div>
            <h2 className="font-display text-lg font-bold text-[#0F172A] dark:text-white flex items-center gap-2">
              <Bell className="w-5 h-5 text-[#0057FF] dark:text-[#7AA2FF]" />
              <span>Notification &amp; Communication Channels</span>
            </h2>
          </div>

          {isPrefsLoading ? (
            <div className="h-24 w-full rounded-xl bg-slate-100 dark:bg-white/5 animate-pulse" />
          ) : (
            <div className="space-y-3">
              <div className="flex items-center justify-between gap-4 p-4 rounded-xl bg-slate-50/80 dark:bg-white/[0.03] border border-slate-200/80 dark:border-white/10">
                <div>
                  <p className="text-sm font-semibold text-[#0F172A] dark:text-white">
                    Event &amp; Competition Announcements
                  </p>
                  <p className="text-xs text-[#64748B] dark:text-[#94A3B8] mt-0.5">
                    Receive alerts when campus hackathons, workshops, and team registrations open.
                  </p>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-checked={prefs?.eventReminders ?? true}
                  onClick={() => handleTogglePreference('eventReminders', prefs?.eventReminders ?? true)}
                  aria-label="Toggle Event Reminders"
                  className={`relative w-11 h-6 rounded-full transition-colors cursor-pointer shrink-0 ${
                    (prefs?.eventReminders ?? true)
                      ? 'bg-[#0057FF]'
                      : 'bg-slate-300 dark:bg-white/20'
                  }`}
                >
                  <span
                    className={`block w-4 h-4 rounded-full bg-white shadow-xs transition-transform ${
                      (prefs?.eventReminders ?? true) ? 'translate-x-6' : 'translate-x-1'
                    }`}
                  />
                </button>
              </div>

              <div className="flex items-center justify-between gap-4 p-4 rounded-xl bg-slate-50/80 dark:bg-white/[0.03] border border-slate-200/80 dark:border-white/10">
                <div>
                  <p className="text-sm font-semibold text-[#0F172A] dark:text-white">
                    Campus Club &amp; Team Announcements
                  </p>
                  <p className="text-xs text-[#64748B] dark:text-[#94A3B8] mt-0.5">
                    Receive notifications when clubs post updates and event activities.
                  </p>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-checked={prefs?.clubAnnouncements ?? true}
                  onClick={() =>
                    handleTogglePreference('clubAnnouncements', prefs?.clubAnnouncements ?? true)
                  }
                  aria-label="Toggle Club Announcements"
                  className={`relative w-11 h-6 rounded-full transition-colors cursor-pointer shrink-0 ${
                    (prefs?.clubAnnouncements ?? true)
                      ? 'bg-[#0057FF]'
                      : 'bg-slate-300 dark:bg-white/20'
                  }`}
                >
                  <span
                    className={`block w-4 h-4 rounded-full bg-white shadow-xs transition-transform ${
                      (prefs?.clubAnnouncements ?? true) ? 'translate-x-6' : 'translate-x-1'
                    }`}
                  />
                </button>
              </div>
            </div>
          )}
        </section>
      </main>
    </div>
  );
}
