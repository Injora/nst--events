'use client';

import React, { useEffect, useMemo, useRef, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import dayjs from 'dayjs';
import isBetween from 'dayjs/plugin/isBetween';
import {
  ArrowRight,
  ArrowUpRight,
  Calendar,
  CheckCircle2,
  Compass,
  FolderGit2,
  MapPin,
  Search,
  Ticket,
  Users,
  X,
} from 'lucide-react';
import type { EventListItem, EventType } from '@nst/shared';
import { useCurrentUser } from '../../../../hooks/useCurrentUser';
import { useMyRegistrations } from '../../../../hooks/useMyRegistrations';
import { useDashboardSummary } from '../../../../hooks/useDashboardSummary';
import { useEvents } from '../../../../hooks/useEvents';
import { useDebounce } from '../../../../hooks/useDebounce';
import { Skeleton } from '../../../../components/ui/Skeleton';
import { ErrorState } from '../../../../components/ui/ErrorState';
import { CampusWeekCard } from '../../../../components/student/home/CampusWeekCard';
import { PosterEventCard } from '../../../../components/student/home/PosterEventCard';
import { EventPreviewModal } from '../../../../components/student/home/EventPreviewModal';

dayjs.extend(isBetween);

const CATEGORY_FILTERS: Array<{ label: string; value: 'ALL' | EventType }> = [
  { label: 'All events', value: 'ALL' },
  { label: 'Hackathons', value: 'HACKATHON' },
  { label: 'Workshops', value: 'WORKSHOP' },
  { label: 'Competitions', value: 'COMPETITION' },
  { label: 'Seminars', value: 'SEMINAR' },
  { label: 'Cultural', value: 'CULTURAL' },
  { label: 'Sports', value: 'SPORTS' },
];

const motionStyles = `
  @keyframes nstFadeUp {
    from {
      opacity: 0;
      transform: translateY(16px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }

  @keyframes nstFadeIn {
    from { opacity: 0; }
    to { opacity: 1; }
  }

  @keyframes nstScaleIn {
    from {
      opacity: 0;
      transform: scale(0.96) translateY(6px);
    }
    to {
      opacity: 1;
      transform: scale(1) translateY(0);
    }
  }

  .nst-hero-enter {
    animation: nstFadeUp 0.55s cubic-bezier(0.16, 1, 0.3, 1) both;
  }

  .nst-hero-enter-delay {
    animation: nstFadeUp 0.65s cubic-bezier(0.16, 1, 0.3, 1) 0.1s both;
  }

  .nst-fade-in {
    animation: nstFadeIn 0.18s ease-out both;
  }

  .nst-scale-in {
    animation: nstScaleIn 0.22s cubic-bezier(0.16, 1, 0.3, 1) both;
  }

  .nst-reveal {
    opacity: 0;
    transform: translateY(18px);
    transition: opacity 0.55s cubic-bezier(0.16, 1, 0.3, 1), transform 0.55s cubic-bezier(0.16, 1, 0.3, 1);
  }

  .nst-reveal.nst-visible {
    opacity: 1;
    transform: translateY(0);
  }

  @media (prefers-reduced-motion: reduce) {
    .nst-hero-enter,
    .nst-hero-enter-delay,
    .nst-fade-in,
    .nst-scale-in {
      animation: none !important;
      opacity: 1 !important;
      transform: none !important;
    }
    .nst-reveal {
      opacity: 1 !important;
      transform: none !important;
      transition: none !important;
    }
  }
`;

function RevealSection({
  children,
  className = '',
}: {
  children: React.ReactNode;
  className?: string;
}) {
  const ref = useRef<HTMLDivElement | null>(null);
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    const el = ref.current;
    if (!el || typeof IntersectionObserver === 'undefined') {
      setVisible(true);
      return;
    }

    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting) {
          setVisible(true);
          observer.disconnect();
        }
      },
      { threshold: 0.08, rootMargin: '0px 0px -30px 0px' }
    );

    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  return (
    <div ref={ref} className={`nst-reveal ${visible ? 'nst-visible' : ''} ${className}`}>
      {children}
    </div>
  );
}

export default function StudentHomePage() {
  const router = useRouter();
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState<'ALL' | EventType>('ALL');
  const [previewEvent, setPreviewEvent] = useState<EventListItem | null>(null);

  const [debouncedSearch] = useDebounce(searchQuery.trim(), 300);

  const {
    data: user,
    isLoading: isUserLoading,
    isError: isUserError,
    refetch: refetchUser,
  } = useCurrentUser();
  const {
    data: registrations,
    isLoading: isRegLoading,
    isError: isRegError,
    refetch: refetchReg,
  } = useMyRegistrations();
  const {
    isLoading: isSummaryLoading,
    isError: isSummaryError,
    refetch: refetchSummary,
  } = useDashboardSummary();
  const {
    data: eventsResponse,
    isLoading: isEventsLoading,
    isError: isEventsError,
    refetch: refetchEvents,
  } = useEvents({
    q: debouncedSearch || undefined,
    filter_event_type: selectedCategory === 'ALL' ? undefined : selectedCategory,
    limit: 6,
  });

  const now = dayjs();

  const liveRegistrations = useMemo(() => {
    return (registrations || []).filter((reg) => {
      if (reg.registrationStatus !== 'REGISTERED') return false;
      if (!reg.event?.startTime || !reg.event?.endTime) return false;
      try {
        const startTime = dayjs(reg.event.startTime);
        const endTime = dayjs(reg.event.endTime);
        return now.isBetween(startTime.subtract(15, 'minute'), endTime, null, '[]');
      } catch {
        return false;
      }
    });
  }, [registrations, now]);

  const activeEventReg = liveRegistrations.length > 0 ? liveRegistrations[0] : null;

  const upcomingRegistrations = useMemo(() => {
    return (registrations || [])
      .filter((reg) => {
        if (reg.registrationStatus !== 'REGISTERED' && reg.registrationStatus !== 'WAITLISTED') {
          return false;
        }
        if (activeEventReg && reg.id === activeEventReg.id) return false;
        if (!reg.event?.endTime) return false;
        return dayjs(reg.event.endTime).isAfter(now);
      })
      .sort((a, b) => dayjs(a.event?.startTime).valueOf() - dayjs(b.event?.startTime).valueOf());
  }, [registrations, activeEventReg, now]);

  const nextEventReg = upcomingRegistrations.length > 0 ? upcomingRegistrations[0] : null;
  const featuredRegistration = activeEventReg || nextEventReg;

  if (isUserLoading || isRegLoading || isSummaryLoading) {
    return (
      <div className="min-h-screen bg-[#F8FAFC] dark:bg-[#050505]">
        <div className="bg-[#090E1C] py-16 px-4 sm:px-6 lg:px-8">
          <div className="max-w-[1320px] mx-auto grid grid-cols-1 lg:grid-cols-12 gap-8 items-center">
            <div className="lg:col-span-7 space-y-4">
              <Skeleton className="h-6 w-52 bg-white/10 rounded-full" />
              <Skeleton className="h-14 w-80 bg-white/10 rounded-xl" />
              <Skeleton className="h-5 w-96 bg-white/10 rounded-lg" />
            </div>
            <div className="lg:col-span-5">
              <Skeleton className="h-56 w-full bg-white/10 rounded-2xl" />
            </div>
          </div>
        </div>
        <div className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-10 grid grid-cols-1 md:grid-cols-3 gap-6">
          {[1, 2, 3].map((n) => (
            <Skeleton key={n} className="h-72 w-full rounded-2xl" />
          ))}
        </div>
      </div>
    );
  }

  if (isUserError || isRegError || isSummaryError) {
    return (
      <div className="p-8 max-w-[1320px] mx-auto w-full min-h-[70vh] flex items-center justify-center">
        <ErrorState
          title="Could not load your home page"
          message="We could not retrieve your latest schedule and statistics."
          action={
            <button
              type="button"
              className="rounded-xl text-white font-semibold text-sm px-6 py-3 bg-[#0057FF] hover:bg-[#0046D1] transition-colors cursor-pointer"
              onClick={() => {
                refetchUser();
                refetchReg();
                refetchSummary();
              }}
            >
              Retry
            </button>
          }
        />
      </div>
    );
  }

  const hour = dayjs().hour();
  const greetingTime = hour < 12 ? 'morning' : hour < 17 ? 'afternoon' : 'evening';
  const rawFirstName =
    user?.full_name?.trim().split(/\s+/)[0] || user?.email?.split('@')[0] || 'Student';
  const formattedFirstName =
    rawFirstName.charAt(0).toUpperCase() + rawFirstName.slice(1).toLowerCase();

  const backendEvents = eventsResponse?.data || [];
  const hasActiveFilter = Boolean(debouncedSearch || selectedCategory !== 'ALL');

  return (
    <main className="min-h-screen bg-[#F8FAFC] dark:bg-[#070B14] text-[#0F172A] dark:text-[#F8FAFC] overflow-x-clip">
      <style href="student-home-styles" precedence="high">
        {motionStyles}
      </style>

      {/* ====================================================================
          1. PERSONALIZED HERO
      ==================================================================== */}
      <section className="relative overflow-hidden bg-gradient-to-br from-[#080D1A] via-[#0E162B] to-[#132042] text-white border-b border-white/10">
        {/* Subtle atmospheric radial accents */}
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -top-24 -left-24 w-[460px] h-[460px] rounded-full bg-[#2563EB]/20 blur-[110px]"
        />
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -bottom-32 right-0 w-[520px] h-[520px] rounded-full bg-[#1D4ED8]/15 blur-[130px]"
        />

        <div className="relative z-10 max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-12 sm:py-16 lg:py-20 grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-12 items-center">
          {/* Left Greeting Column */}
          <div className="lg:col-span-7 nst-hero-enter">
            <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white/[0.06] border border-white/10 font-mono text-[10px] sm:text-[11px] font-semibold tracking-[0.14em] uppercase text-[#CBD5E1] mb-5">
              <span className="w-2 h-2 rounded-full bg-emerald-400 shadow-[0_0_8px_rgba(52,211,153,0.75)]" />
              NST EVENTS / STUDENT PORTAL / ACTIVE
            </div>

            <h1 className="font-display font-extrabold text-4xl sm:text-5xl lg:text-[56px] tracking-tight leading-[1.03] text-white mb-5">
              <span className="hero-good-word">Good</span>{' '}
              <span className="hero-greeting-word">{greetingTime},</span>
              <br />
              <span className="text-[#7AA2FF]">{formattedFirstName}.</span>
            </h1>

            <p className="text-base sm:text-lg text-[#94A3B8] max-w-xl leading-relaxed mb-8">
              Your campus is full of things worth showing up for. Discover what&apos;s happening, find your next challenge and keep your events in one place.
            </p>

            <div className="flex flex-wrap items-center gap-3.5">
              <Link
                href="/student/campus/discover"
                className="inline-flex items-center gap-2 px-6 py-3.5 rounded-xl bg-[#2563EB] hover:bg-[#1D4ED8] text-white text-sm font-semibold shadow-[0_8px_24px_rgba(37,99,235,0.45)] hover:shadow-[0_10px_28px_rgba(37,99,235,0.6)] hover:-translate-y-0.5 transition-all duration-200"
              >
                Explore campus events <ArrowUpRight className="w-4 h-4" />
              </Link>
              <Link
                href="/student/events"
                className="inline-flex items-center gap-2 px-6 py-3.5 rounded-xl bg-white/[0.06] hover:bg-white/[0.12] text-white text-sm font-semibold border border-white/15 hover:border-white/25 transition-all duration-200"
              >
                My registrations
              </Link>
            </div>
          </div>

          {/* Right Compact Campus Week Card */}
          <div className="lg:col-span-5 nst-hero-enter-delay">
            <CampusWeekCard
              registrations={registrations || []}
              events={backendEvents}
            />
          </div>
        </div>
      </section>

      {/* ====================================================================
          2. QUICK-ACCESS ECOSYSTEM BAR
      ==================================================================== */}
      <section className="bg-white dark:bg-[#0D1220] border-b border-slate-200/80 dark:border-white/10">
        <div className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 grid grid-cols-2 lg:grid-cols-4 divide-y lg:divide-y-0 lg:divide-x divide-slate-200/70 dark:divide-white/10">
          <Link
            href="/student/campus/discover"
            className="flex items-center gap-3.5 py-5 px-3 sm:px-5 hover:bg-slate-50/80 dark:hover:bg-white/[0.03] transition-colors group"
          >
            <div className="w-10 h-10 rounded-xl bg-blue-50 dark:bg-blue-500/15 border border-blue-100 dark:border-blue-500/25 flex items-center justify-center text-[#0057FF] dark:text-[#7AA2FF] shrink-0 group-hover:scale-105 transition-transform">
              <Compass className="w-5 h-5" />
            </div>
            <div className="min-w-0">
              <div className="text-sm font-semibold text-[#0F172A] dark:text-white">
                Discover
              </div>
              <div className="text-xs text-[#64748B] dark:text-[#94A3B8] truncate">
                Find campus events
              </div>
            </div>
          </Link>

          <Link
            href="/student/events"
            className="flex items-center gap-3.5 py-5 px-3 sm:px-5 hover:bg-slate-50/80 dark:hover:bg-white/[0.03] transition-colors group"
          >
            <div className="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-500/15 border border-emerald-100 dark:border-emerald-500/25 flex items-center justify-center text-emerald-600 dark:text-emerald-400 shrink-0 group-hover:scale-105 transition-transform">
              <CheckCircle2 className="w-5 h-5" />
            </div>
            <div className="min-w-0">
              <div className="text-sm font-semibold text-[#0F172A] dark:text-white">
                My events
              </div>
              <div className="text-xs text-[#64748B] dark:text-[#94A3B8] truncate">
                Track registrations
              </div>
            </div>
          </Link>

          <Link
            href="/projects"
            className="flex items-center gap-3.5 py-5 px-3 sm:px-5 hover:bg-slate-50/80 dark:hover:bg-white/[0.03] transition-colors group"
          >
            <div className="w-10 h-10 rounded-xl bg-amber-50 dark:bg-amber-500/15 border border-amber-100 dark:border-amber-500/25 flex items-center justify-center text-amber-600 dark:text-amber-400 shrink-0 group-hover:scale-105 transition-transform">
              <FolderGit2 className="w-5 h-5" />
            </div>
            <div className="min-w-0">
              <div className="text-sm font-semibold text-[#0F172A] dark:text-white">
                Projects
              </div>
              <div className="text-xs text-[#64748B] dark:text-[#94A3B8] truncate">
                Student creations
              </div>
            </div>
          </Link>

          <Link
            href="/students"
            className="flex items-center gap-3.5 py-5 px-3 sm:px-5 hover:bg-slate-50/80 dark:hover:bg-white/[0.03] transition-colors group"
          >
            <div className="w-10 h-10 rounded-xl bg-violet-50 dark:bg-violet-500/15 border border-violet-100 dark:border-violet-500/25 flex items-center justify-center text-violet-600 dark:text-violet-400 shrink-0 group-hover:scale-105 transition-transform">
              <Users className="w-5 h-5" />
            </div>
            <div className="min-w-0">
              <div className="text-sm font-semibold text-[#0F172A] dark:text-white">
                Community
              </div>
              <div className="text-xs text-[#64748B] dark:text-[#94A3B8] truncate">
                Meet the builders
              </div>
            </div>
          </Link>
        </div>
      </section>

      {/* ====================================================================
          3. STUDENT DASHBOARD (UPCOMING REGISTERED EVENT)
      ==================================================================== */}
      {featuredRegistration && (
        <RevealSection className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 pt-10 pb-2">
          <div className="rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] p-6 shadow-[0_4px_20px_rgba(15,23,42,0.04)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.3)] flex flex-col sm:flex-row sm:items-center justify-between gap-5">
            <div>
              <div className="flex flex-wrap items-center gap-2.5 mb-2.5">
                <span
                  className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-semibold border ${
                    activeEventReg
                      ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/25'
                      : featuredRegistration.registrationStatus === 'WAITLISTED'
                        ? 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/25'
                        : 'bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/25'
                  }`}
                >
                  <Ticket className="w-3.5 h-3.5" />
                  {activeEventReg
                    ? 'Live Check-In Active'
                    : featuredRegistration.registrationStatus === 'WAITLISTED'
                      ? 'Waitlisted'
                      : 'Registered · Up Next'}
                </span>
                {upcomingRegistrations.length > 1 && (
                  <span className="text-xs font-medium text-[#64748B] dark:text-[#94A3B8]">
                    +{upcomingRegistrations.length - 1} more upcoming
                  </span>
                )}
              </div>

              <h2 className="font-display font-bold text-xl sm:text-2xl text-[#0F172A] dark:text-white mb-2">
                {featuredRegistration.event?.title || 'Registered Campus Event'}
              </h2>

              <div className="flex flex-wrap items-center gap-x-5 gap-y-1.5 text-xs text-[#475467] dark:text-[#94A3B8]">
                {featuredRegistration.event?.startTime && (
                  <span className="inline-flex items-center gap-1.5">
                    <Calendar className="w-3.5 h-3.5 text-[#0057FF] dark:text-[#7AA2FF]" />
                    {dayjs(featuredRegistration.event.startTime).format('MMM D, YYYY · h:mm A')}
                  </span>
                )}
                <span className="inline-flex items-center gap-1.5">
                  <MapPin className="w-3.5 h-3.5 text-[#0057FF] dark:text-[#7AA2FF]" />
                  {featuredRegistration.event?.locationName || 'Main Campus'}
                </span>
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-3 shrink-0">
              <button
                type="button"
                onClick={() => router.push(`/student/events/${featuredRegistration.eventId}`)}
                className="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold shadow-[0_4px_14px_rgba(0,87,255,0.28)] transition-all cursor-pointer"
              >
                View event pass &amp; attendance <ArrowUpRight className="w-3.5 h-3.5" />
              </button>
              <Link
                href="/student/events"
                className="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-xs font-semibold text-[#334155] dark:text-[#CBD5E1] hover:bg-slate-50 dark:hover:bg-white/5 transition-colors"
              >
                All registrations <ArrowRight className="w-3.5 h-3.5" />
              </Link>
            </div>
          </div>
        </RevealSection>
      )}

      {/* ====================================================================
          4. EVENT DISCOVERY ("THE CAMPUS POSTER WALL")
      ==================================================================== */}
      <RevealSection className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-10">
        {/* Section Header */}
        <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-4 mb-6">
          <div>
            <span className="font-mono text-[11px] font-bold tracking-[0.14em] uppercase text-[#0057FF] dark:text-[#7AA2FF] block mb-1.5">
              THE CAMPUS POSTER WALL
            </span>
            <h2 className="font-display font-extrabold text-2xl sm:text-4xl tracking-tight text-[#0F172A] dark:text-white">
              Find your next thing.
            </h2>
          </div>

          <Link
            href="/student/campus/discover"
            className="inline-flex items-center gap-1 font-mono text-xs font-bold tracking-wider uppercase text-[#0057FF] dark:text-[#93B4FF] hover:underline shrink-0"
          >
            VIEW ALL EVENTS <ArrowUpRight className="w-3.5 h-3.5" />
          </Link>
        </div>

        {/* Category Filter Pills & Search */}
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 mb-8">
          <div className="flex flex-wrap items-center gap-2" role="tablist" aria-label="Event categories">
            {CATEGORY_FILTERS.map((cat) => {
              const active = selectedCategory === cat.value;
              return (
                <button
                  key={cat.value}
                  type="button"
                  role="tab"
                  aria-selected={active}
                  onClick={() => setSelectedCategory(cat.value)}
                  className={`px-3.5 py-2 rounded-xl text-xs font-semibold transition-all duration-200 cursor-pointer border ${
                    active
                      ? 'bg-[#0F172A] text-white border-[#0F172A] dark:bg-[#2563EB] dark:border-[#3B82F6] shadow-sm'
                      : 'bg-white dark:bg-[#111625] text-[#475467] dark:text-[#CBD5E1] border-slate-200 dark:border-white/10 hover:border-slate-300 dark:hover:border-white/25'
                  }`}
                >
                  {cat.label}
                </button>
              );
            })}
          </div>

          <div className="relative w-full md:w-72 shrink-0">
            <Search className="w-4 h-4 text-[#64748B] dark:text-[#94A3B8] absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
            <input
              id="student-home-event-search"
              name="search"
              type="search"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search events..."
              aria-label="Search events"
              className="w-full pl-10 pr-9 py-2.5 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] text-sm text-[#0F172A] dark:text-white placeholder:text-[#94A3B8] focus:outline-none focus:ring-2 focus:ring-[#0057FF]/40 focus:border-[#0057FF] transition-all"
            />
            {searchQuery && (
              <button
                type="button"
                onClick={() => setSearchQuery('')}
                aria-label="Clear search"
                className="absolute right-2.5 top-1/2 -translate-y-1/2 text-[#64748B] hover:text-[#0F172A] dark:hover:text-white cursor-pointer"
              >
                <X className="w-4 h-4" />
              </button>
            )}
          </div>
        </div>

        {/* Event Grid / States */}
        {isEventsLoading ? (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {[1, 2, 3].map((n) => (
              <div
                key={n}
                className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] overflow-hidden"
              >
                <Skeleton className="h-48 w-full rounded-none" />
                <div className="p-5 space-y-3">
                  <Skeleton className="h-4 w-24 rounded-full" />
                  <Skeleton className="h-6 w-3/4 rounded-lg" />
                  <Skeleton className="h-4 w-full rounded-lg" />
                  <Skeleton className="h-4 w-1/2 rounded-lg" />
                </div>
              </div>
            ))}
          </div>
        ) : isEventsError ? (
          <div className="rounded-2xl border border-red-200 dark:border-red-500/25 bg-red-50/70 dark:bg-red-950/20 p-8 text-center">
            <div className="font-mono text-[11px] font-bold tracking-widest uppercase text-red-600 dark:text-red-400 mb-2">
              CAMPUS FEED // SYSTEM NOTICE
            </div>
            <h3 className="font-display font-bold text-xl text-[#0F172A] dark:text-white mb-2">
              Failed to load upcoming events
            </h3>
            <p className="text-sm text-[#475467] dark:text-[#94A3B8] max-w-md mx-auto mb-5">
              We could not retrieve the latest campus event schedule. Please verify your connection and try again.
            </p>
            <button
              type="button"
              onClick={() => refetchEvents()}
              className="px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors cursor-pointer"
            >
              Retry connection
            </button>
          </div>
        ) : backendEvents.length === 0 ? (
          <div className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] p-10 text-center">
            <div className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#0057FF] dark:text-[#7AA2FF] mb-2">
              CAMPUS POSTER WALL // 0 UPCOMING
            </div>
            <h3 className="font-display font-bold text-xl sm:text-2xl text-[#0F172A] dark:text-white mb-2">
              {hasActiveFilter ? 'No matching events found' : 'No upcoming events scheduled'}
            </h3>
            <p className="text-sm text-[#475467] dark:text-[#94A3B8] max-w-md mx-auto mb-6">
              {hasActiveFilter
                ? 'Try clearing your search or switching event categories to see more campus events.'
                : 'There are currently no upcoming events on the campus schedule. Check back soon for new hackathons, workshops, and tech meetups.'}
            </p>
            {hasActiveFilter ? (
              <button
                type="button"
                onClick={() => {
                  setSearchQuery('');
                  setSelectedCategory('ALL');
                }}
                className="px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors cursor-pointer"
              >
                Clear filters
              </button>
            ) : (
              <button
                type="button"
                onClick={() => router.push('/student/campus/discover')}
                className="inline-flex items-center gap-1.5 px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors cursor-pointer"
              >
                Explore campus <ArrowUpRight className="w-3.5 h-3.5" />
              </button>
            )}
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {backendEvents.slice(0, 6).map((evt, idx) => (
              <PosterEventCard
                key={evt.id}
                event={evt}
                index={idx}
                onNavigate={(id) => router.push(`/student/events/${id}`)}
                onQuickPreview={(ev) => setPreviewEvent(ev)}
              />
            ))}
          </div>
        )}
      </RevealSection>

      {/* ====================================================================
          5. STUDENT ECOSYSTEM (PROJECTS & DIRECTORY)
      ==================================================================== */}
      <RevealSection className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 pt-4 pb-16">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
          <Link
            href="/projects"
            className="rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] p-6 flex items-center justify-between gap-4 shadow-[0_4px_20px_rgba(15,23,42,0.04)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.3)] hover:border-[#0057FF]/40 dark:hover:border-[#7AA2FF]/40 hover:-translate-y-0.5 transition-all duration-200 group"
          >
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 rounded-xl bg-blue-50 dark:bg-blue-500/15 border border-blue-100 dark:border-blue-500/25 flex items-center justify-center text-[#0057FF] dark:text-[#7AA2FF] shrink-0">
                <FolderGit2 className="w-5 h-5" />
              </div>
              <div>
                <h3 className="font-display font-bold text-base text-[#0F172A] dark:text-white mb-0.5">
                  Student projects
                </h3>
                <p className="text-xs sm:text-sm text-[#475467] dark:text-[#94A3B8]">
                  Discover what the NST community is building.
                </p>
              </div>
            </div>
            <ArrowUpRight className="w-5 h-5 text-[#64748B] dark:text-[#94A3B8] group-hover:text-[#0057FF] dark:group-hover:text-[#7AA2FF] group-hover:translate-x-0.5 group-hover:-translate-y-0.5 transition-all shrink-0" />
          </Link>

          <Link
            href="/students"
            className="rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] p-6 flex items-center justify-between gap-4 shadow-[0_4px_20px_rgba(15,23,42,0.04)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.3)] hover:border-emerald-500/40 dark:hover:border-emerald-400/40 hover:-translate-y-0.5 transition-all duration-200 group"
          >
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 rounded-xl bg-emerald-50 dark:bg-emerald-500/15 border border-emerald-100 dark:border-emerald-500/25 flex items-center justify-center text-emerald-600 dark:text-emerald-400 shrink-0">
                <Users className="w-5 h-5" />
              </div>
              <div>
                <h3 className="font-display font-bold text-base text-[#0F172A] dark:text-white mb-0.5">
                  Student directory
                </h3>
                <p className="text-xs sm:text-sm text-[#475467] dark:text-[#94A3B8]">
                  Find peers, skills and developer profiles.
                </p>
              </div>
            </div>
            <ArrowUpRight className="w-5 h-5 text-[#64748B] dark:text-[#94A3B8] group-hover:text-emerald-600 dark:group-hover:text-emerald-400 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 transition-all shrink-0" />
          </Link>
        </div>
      </RevealSection>

      {/* Interactive Event Preview Modal */}
      <EventPreviewModal
        event={previewEvent}
        onClose={() => setPreviewEvent(null)}
        onOpenEvent={(id) => {
          setPreviewEvent(null);
          router.push(`/student/events/${id}`);
        }}
      />
    </main>
  );
}
