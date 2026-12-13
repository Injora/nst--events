'use client';

import React, { useState, useEffect } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import dayjs from 'dayjs';
import {
  Calendar as CalendarIcon,
  MapPin,
  List,
  ArrowUpRight,
  Ticket,
  Users,
  RefreshCw,
} from 'lucide-react';
import { useMyRegistrations, MyRegistration } from '../../../../hooks/useMyRegistrations';
import { Skeleton } from '../../../../components/ui/Skeleton';
import { StudentCalendarView } from './components/StudentCalendarView';

type MyEventsTab = 'upcoming' | 'past';

const CARD_GRADIENTS = [
  'from-[#1E3A8A] via-[#274690] to-[#3B5998]',
  'from-[#134E4A] via-[#115E59] to-[#2B8A82]',
  'from-[#4C1D95] via-[#5B21B6] to-[#7C3AED]',
  'from-[#9A3412] via-[#B45309] to-[#D97706]',
  'from-[#1E293B] via-[#334155] to-[#475569]',
  'from-[#14532D] via-[#166534] to-[#2E7D4F]',
];

function getStatusPill(status: string): { label: string; className: string } {
  switch (status) {
    case 'WAITLISTED':
      return {
        label: 'Waitlisted',
        className:
          'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/25',
      };
    case 'CANCELLED':
      return {
        label: 'Cancelled',
        className:
          'bg-red-50 text-red-700 border-red-200 dark:bg-red-500/15 dark:text-red-300 dark:border-red-500/25',
      };
    case 'CONFIRMED':
    case 'REGISTERED':
    default:
      return {
        label: 'Pass confirmed',
        className:
          'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/25',
      };
  }
}

function RegistrationCard({
  reg,
  index,
  isPast,
  onOpenEvent,
  onOpenTeam,
}: {
  reg: MyRegistration;
  index: number;
  isPast: boolean;
  onOpenEvent: (eventId: string) => void;
  onOpenTeam: (eventId: string) => void;
}) {
  const [failedBannerUrl, setFailedBannerUrl] = useState<string | null>(null);
  const meta = (reg.event?.metadata as Record<string, unknown> | null | undefined) || {};
  const bannerUrl =
    typeof meta.banner_url === 'string' && meta.banner_url.trim()
      ? meta.banner_url.trim()
      : null;

  const imgFailed = Boolean(bannerUrl && failedBannerUrl === bannerUrl);
  const showImage = Boolean(bannerUrl && !imgFailed);
  const gradientClass = CARD_GRADIENTS[index % CARD_GRADIENTS.length];
  const statusPill = getStatusPill(reg.registrationStatus);

  const dateObj = reg.event?.startTime ? dayjs(reg.event.startTime) : null;
  const dateLabel = dateObj ? dateObj.format('MMM D, YYYY') : 'TBA';
  const timeLabel = dateObj ? dateObj.format('h:mm A') : 'TBA';
  const locationLabel = reg.event?.locationName || 'Main Campus';
  const eventTitle = reg.event?.title || 'Campus Event';

  return (
    <article
      onClick={() => onOpenEvent(reg.eventId)}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          onOpenEvent(reg.eventId);
        }
      }}
      tabIndex={0}
      role="button"
      aria-label={`View ${eventTitle}`}
      className={`group flex flex-col rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] overflow-hidden shadow-[0_4px_20px_rgba(15,23,42,0.05)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.35)] hover:shadow-[0_16px_38px_rgba(15,23,42,0.12)] dark:hover:shadow-[0_16px_38px_rgba(0,87,255,0.16)] hover:border-[#0057FF]/35 dark:hover:border-[#7AA2FF]/40 hover:-translate-y-1 transition-all duration-300 cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#0057FF] ${
        isPast ? 'opacity-85 hover:opacity-100' : ''
      }`}
    >
      {/* Banner Header */}
      <div className="relative h-44 w-full overflow-hidden bg-slate-900">
        {showImage ? (
          <>
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src={bannerUrl!}
              alt={eventTitle}
              loading="lazy"
              decoding="async"
              onError={() => setFailedBannerUrl(bannerUrl)}
              className={`w-full h-full object-cover transition-transform duration-500 group-hover:scale-105 ${
                isPast ? 'grayscale-[45%]' : ''
              }`}
            />
            <div className="absolute inset-0 bg-gradient-to-t from-black/70 via-black/15 to-black/25" />
          </>
        ) : (
          <div
            className={`relative w-full h-full bg-gradient-to-br ${gradientClass} p-5 flex flex-col justify-between text-white overflow-hidden`}
          >
            <div
              aria-hidden="true"
              className="absolute inset-0 pointer-events-none opacity-25 flex items-center justify-center"
            >
              <div className="w-40 h-40 rounded-full border border-white/40 transition-transform duration-500 group-hover:scale-110" />
              <div className="absolute w-60 h-60 rounded-full border border-white/25" />
            </div>
            <span className="relative z-10 font-mono text-[10px] font-semibold tracking-[0.14em] uppercase text-white/80">
              ENTRY PASS
            </span>
            <div className="relative z-10 my-auto text-center px-2">
              <div className="font-display font-extrabold text-xl uppercase tracking-tight leading-tight line-clamp-2">
                {eventTitle}
              </div>
            </div>
            <span className="relative z-10 font-mono text-[10px] font-medium tracking-[0.12em] uppercase text-white/75">
              {dateLabel}
            </span>
          </div>
        )}
      </div>

      {/* Body */}
      <div className="p-5 flex-1 flex flex-col justify-between gap-4">
        <div>
          <div className="flex items-center justify-between gap-2 mb-2.5">
            <span className="font-mono text-[11px] font-semibold text-[#0057FF] dark:text-[#7AA2FF]">
              {dateLabel}
            </span>
            <span
              className={`px-2.5 py-0.5 rounded-full text-[11px] font-semibold border ${statusPill.className}`}
            >
              {statusPill.label}
            </span>
          </div>

          <h2 className="font-display font-bold text-lg text-[#0F172A] dark:text-white leading-snug mb-2.5 group-hover:text-[#0057FF] dark:group-hover:text-[#93B4FF] transition-colors line-clamp-2">
            {eventTitle}
          </h2>

          <div className="flex flex-col gap-1.5 text-xs text-[#64748B] dark:text-[#94A3B8]">
            <span className="inline-flex items-center gap-1.5 truncate">
              <CalendarIcon className="w-3.5 h-3.5 text-[#0057FF] dark:text-[#7AA2FF] shrink-0" />
              <span>{timeLabel}</span>
            </span>
            <span className="inline-flex items-center gap-1.5 truncate">
              <MapPin className="w-3.5 h-3.5 shrink-0" />
              <span className="truncate">{locationLabel}</span>
            </span>
          </div>

          {reg.team && (
            <div className="mt-3.5 px-3 py-2 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/[0.03] flex items-center justify-between gap-2 text-xs">
              <span className="inline-flex items-center gap-1.5 font-medium text-[#0F172A] dark:text-white truncate">
                <Users className="w-3.5 h-3.5 text-[#0057FF] dark:text-[#7AA2FF] shrink-0" />
                <span className="truncate">{reg.team.name}</span>
              </span>
              <span className="font-mono text-[10px] font-bold uppercase text-[#0057FF] dark:text-[#7AA2FF] shrink-0">
                {reg.team.status}
              </span>
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="pt-3.5 border-t border-slate-100 dark:border-white/10 flex items-center justify-between gap-3 text-xs">
          {reg.team ? (
            <button
              type="button"
              onClick={(e) => {
                e.stopPropagation();
                onOpenTeam(reg.eventId);
              }}
              className="inline-flex items-center gap-1 font-semibold text-[#475467] dark:text-[#CBD5E1] hover:text-[#0057FF] dark:hover:text-[#93B4FF] transition-colors cursor-pointer bg-transparent border-none p-0"
            >
              Team hub <ArrowUpRight className="w-3.5 h-3.5" />
            </button>
          ) : (
            <span className="font-mono text-[11px] text-[#64748B] dark:text-[#94A3B8]">
              NST Pass
            </span>
          )}

          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              onOpenEvent(reg.eventId);
            }}
            className="inline-flex items-center gap-1 font-semibold text-[#0057FF] dark:text-[#93B4FF] hover:underline cursor-pointer bg-transparent border-none p-0"
          >
            View pass <ArrowUpRight className="w-3.5 h-3.5" />
          </button>
        </div>
      </div>
    </article>
  );
}

export default function MyEventsPage() {
  const router = useRouter();
  const [activeTab, setActiveTab] = useState<MyEventsTab>('upcoming');
  const [viewMode, setViewModeState] = useState<'list' | 'calendar'>('list');

  useEffect(() => {
    const saved = sessionStorage.getItem('student-events-viewmode');
    if (saved === 'list' || saved === 'calendar') {
      // eslint-disable-next-line react-hooks/set-state-in-effect
      setViewModeState(saved);
    }
  }, []);

  const setViewMode = (mode: 'list' | 'calendar') => {
    sessionStorage.setItem('student-events-viewmode', mode);
    setViewModeState(mode);
  };

  const { data: registrations, isLoading, isError, refetch } = useMyRegistrations();

  const now = dayjs();
  const upcoming: MyRegistration[] = [];
  const pastAndCancelled: MyRegistration[] = [];

  (registrations || []).forEach((reg) => {
    const isCancelled = reg.registrationStatus === 'CANCELLED';
    const isPast =
      dayjs(reg.event?.endTime).isBefore(now) || dayjs(reg.event?.endTime).isSame(now);

    if (isCancelled || isPast) {
      pastAndCancelled.push(reg);
    } else {
      upcoming.push(reg);
    }
  });

  upcoming.sort((a, b) => dayjs(a.event?.startTime).valueOf() - dayjs(b.event?.startTime).valueOf());
  pastAndCancelled.sort(
    (a, b) => dayjs(b.event?.startTime).valueOf() - dayjs(a.event?.startTime).valueOf()
  );

  const displayedList = activeTab === 'upcoming' ? upcoming : pastAndCancelled;

  return (
    <main className="min-h-screen bg-[#F8FAFC] dark:bg-[#070B14] text-[#0F172A] dark:text-[#F8FAFC] overflow-x-clip">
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

        <div className="relative z-10 max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-12 sm:py-14">
          <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white/[0.06] border border-white/10 font-mono text-[10px] sm:text-[11px] font-semibold tracking-[0.14em] uppercase text-[#CBD5E1] mb-4">
            <Ticket className="w-3.5 h-3.5 text-[#7AA2FF]" />
            PERSONAL ARCHIVE // REGISTRATIONS &amp; SCHEDULE
          </div>

          <div className="flex flex-col md:flex-row md:items-end justify-between gap-6">
            <div>
              <h1 className="font-display font-extrabold text-3xl sm:text-5xl tracking-tight leading-[1.05] text-white mb-3">
                My <span className="text-[#7AA2FF]">Events.</span>
              </h1>
              <p className="text-sm sm:text-base text-[#94A3B8] max-w-xl leading-relaxed">
                Access your event passes, team registrations, and personal campus schedule in one place.
              </p>
            </div>

            <Link
              href="/student/campus/discover"
              className="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-[#2563EB] hover:bg-[#1D4ED8] text-white text-xs sm:text-sm font-semibold shadow-[0_8px_24px_rgba(37,99,235,0.4)] transition-all shrink-0 self-start md:self-auto"
            >
              Find more events <ArrowUpRight className="w-4 h-4" />
            </Link>
          </div>
        </div>
      </section>

      {/* ====================================================================
          CONTROLS & REGISTRATIONS
      ==================================================================== */}
      <section className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
        {/* Tabs & View Switcher */}
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-6 mb-8 border-b border-slate-200/80 dark:border-white/10">
          <div className="flex flex-wrap items-center gap-2" role="tablist" aria-label="Registration status tabs">
            <button
              id="tab-myevents-upcoming"
              type="button"
              role="tab"
              aria-selected={activeTab === 'upcoming'}
              onClick={() => setActiveTab('upcoming')}
              className={`px-4 py-2 rounded-xl text-xs font-semibold transition-all cursor-pointer border ${
                activeTab === 'upcoming'
                  ? 'bg-[#0F172A] text-white border-[#0F172A] dark:bg-[#2563EB] dark:border-[#3B82F6] shadow-sm'
                  : 'bg-white dark:bg-[#111625] text-[#475467] dark:text-[#CBD5E1] border-slate-200 dark:border-white/10 hover:border-slate-300 dark:hover:border-white/25'
              }`}
            >
              Upcoming ({upcoming.length})
            </button>

            <button
              id="tab-myevents-past"
              type="button"
              role="tab"
              aria-selected={activeTab === 'past'}
              onClick={() => setActiveTab('past')}
              className={`px-4 py-2 rounded-xl text-xs font-semibold transition-all cursor-pointer border ${
                activeTab === 'past'
                  ? 'bg-[#0F172A] text-white border-[#0F172A] dark:bg-[#2563EB] dark:border-[#3B82F6] shadow-sm'
                  : 'bg-white dark:bg-[#111625] text-[#475467] dark:text-[#CBD5E1] border-slate-200 dark:border-white/10 hover:border-slate-300 dark:hover:border-white/25'
              }`}
            >
              Past &amp; Cancelled ({pastAndCancelled.length})
            </button>
          </div>

          {/* View Mode Switcher */}
          <div className="inline-flex items-center rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] p-1 self-start sm:self-auto">
            <button
              type="button"
              onClick={() => setViewMode('list')}
              className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors cursor-pointer ${
                viewMode === 'list'
                  ? 'bg-[#0057FF] text-white'
                  : 'text-[#475467] dark:text-[#94A3B8] hover:text-[#0F172A] dark:hover:text-white'
              }`}
            >
              <List className="w-3.5 h-3.5" />
              List
            </button>
            <button
              type="button"
              onClick={() => setViewMode('calendar')}
              className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors cursor-pointer ${
                viewMode === 'calendar'
                  ? 'bg-[#0057FF] text-white'
                  : 'text-[#475467] dark:text-[#94A3B8] hover:text-[#0F172A] dark:hover:text-white'
              }`}
            >
              <CalendarIcon className="w-3.5 h-3.5" />
              Calendar
            </button>
          </div>
        </div>

        {/* Content */}
        {isLoading ? (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {[1, 2, 3].map((i) => (
              <div
                key={i}
                className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] overflow-hidden"
              >
                <Skeleton className="h-44 w-full rounded-none" />
                <div className="p-5 space-y-3">
                  <Skeleton className="h-4 w-24 rounded-full" />
                  <Skeleton className="h-6 w-3/4 rounded-lg" />
                  <Skeleton className="h-4 w-1/2 rounded-lg" />
                </div>
              </div>
            ))}
          </div>
        ) : isError ? (
          <div className="rounded-2xl border border-red-200 dark:border-red-500/25 bg-red-50/70 dark:bg-red-950/20 p-10 text-center">
            <div className="font-mono text-[11px] font-bold tracking-widest uppercase text-red-600 dark:text-red-400 mb-2">
              REGISTRATIONS // CONNECTION ERROR
            </div>
            <h2 className="font-display font-bold text-xl sm:text-2xl text-[#0F172A] dark:text-white mb-2">
              Could not load your registrations
            </h2>
            <p className="text-sm text-[#475467] dark:text-[#94A3B8] max-w-md mx-auto mb-6">
              We encountered an error synchronizing your event passes with the server.
            </p>
            <button
              type="button"
              onClick={() => refetch()}
              className="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors cursor-pointer"
            >
              <RefreshCw className="w-3.5 h-3.5" />
              Retry connection
            </button>
          </div>
        ) : viewMode === 'calendar' ? (
          <div className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] p-3 sm:p-5 overflow-hidden">
            <StudentCalendarView />
          </div>
        ) : displayedList.length === 0 ? (
          <div className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] p-12 text-center">
            <div className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#0057FF] dark:text-[#7AA2FF] mb-2">
              {activeTab === 'upcoming' ? 'SCHEDULE STATUS // 0 UPCOMING' : 'ARCHIVE STATUS // 0 RECORDED'}
            </div>
            <h2 className="font-display font-bold text-xl sm:text-2xl text-[#0F172A] dark:text-white mb-2">
              {activeTab === 'upcoming' ? 'Nothing scheduled yet' : 'No past events recorded'}
            </h2>
            <p className="text-sm text-[#475467] dark:text-[#94A3B8] max-w-md mx-auto mb-6">
              {activeTab === 'upcoming'
                ? "You don't have anything coming up yet. Explore campus events, hackathons, and workshops."
                : "You haven't attended or cancelled any campus events yet."}
            </p>
            <Link
              href="/student/campus/discover"
              className="inline-flex items-center gap-1.5 px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors"
            >
              Explore events <ArrowUpRight className="w-3.5 h-3.5" />
            </Link>
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {displayedList.map((reg, idx) => (
              <RegistrationCard
                key={reg.id}
                reg={reg}
                index={idx}
                isPast={activeTab === 'past'}
                onOpenEvent={(id) => router.push(`/student/events/${id}`)}
                onOpenTeam={(id) => router.push(`/student/events/${id}/team`)}
              />
            ))}
          </div>
        )}
      </section>
    </main>
  );
}
