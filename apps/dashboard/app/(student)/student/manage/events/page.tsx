'use client';

import React, { useEffect } from 'react';
import { useClubAdmin } from '../../../../../components/layout/ClubAdminProvider';
import { useEvents } from '../../../../../hooks/useEvents';
import { Plus, Calendar as CalendarIcon, MapPin, Users, Settings, ArrowUpRight } from 'lucide-react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';

const dateFormatter = new Intl.DateTimeFormat('en-US', {
  month: 'short',
  day: 'numeric',
  year: 'numeric',
});

function getStatusPill(state: string): { label: string; className: string } {
  if (state === 'PUBLISHED') {
    return {
      label: 'Published',
      className:
        'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/25',
    };
  }
  if (state === 'DRAFT') {
    return {
      label: 'Draft',
      className:
        'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/25',
    };
  }
  return {
    label: state,
    className:
      'bg-slate-100 text-slate-600 border-slate-200 dark:bg-white/10 dark:text-slate-300 dark:border-white/15',
  };
}

export default function ClubEventsPage() {
  const { activeClubId, managedClubs, isHydrated } = useClubAdmin();
  const router = useRouter();

  useEffect(() => {
    if (isHydrated && !activeClubId && managedClubs.length === 0) {
      router.push('/student/home');
    }
  }, [isHydrated, activeClubId, managedClubs.length, router]);

  const { data: eventsData, isLoading } = useEvents({
    filter_club_id: activeClubId || undefined,
    limit: 100,
  });

  if (!isHydrated || isLoading) {
    return (
      <div className="min-h-[70vh] bg-[#F8FAFC] dark:bg-[#070B14] flex items-center justify-center p-8">
        <div className="text-center space-y-3">
          <div className="w-9 h-9 rounded-full border-2 border-[#0057FF] border-t-transparent animate-spin mx-auto" />
          <p className="font-mono text-xs font-semibold uppercase tracking-widest text-[#64748B] dark:text-[#94A3B8]">
            Loading events...
          </p>
        </div>
      </div>
    );
  }

  const events = eventsData?.data || [];

  return (
    <main className="min-h-screen bg-[#F8FAFC] dark:bg-[#070B14] text-[#0F172A] dark:text-[#F8FAFC] overflow-x-clip">
      {/* Hero Header */}
      <section className="relative overflow-hidden bg-gradient-to-br from-[#080D1A] via-[#0E162B] to-[#132042] text-white border-b border-white/10">
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -top-24 -left-24 w-[420px] h-[420px] rounded-full bg-[#2563EB]/20 blur-[110px]"
        />
        <div className="relative z-10 max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-10 sm:py-12 flex flex-col sm:flex-row sm:items-end justify-between gap-6">
          <div>
            <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white/[0.06] border border-white/10 font-mono text-[10px] sm:text-[11px] font-semibold tracking-[0.14em] uppercase text-[#CBD5E1] mb-3">
              <CalendarIcon className="w-3.5 h-3.5 text-[#7AA2FF]" />
              CLUB MANAGEMENT // EVENTS
            </div>
            <h1 className="font-display font-extrabold text-3xl sm:text-5xl tracking-tight text-white">
              Club <span className="text-[#7AA2FF]">Events.</span>
            </h1>
          </div>

          <Link
            href="/student/manage/events/create"
            className="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-[#2563EB] hover:bg-[#1D4ED8] text-white text-xs sm:text-sm font-semibold shadow-[0_8px_24px_rgba(37,99,235,0.4)] transition-all shrink-0 self-start sm:self-auto"
          >
            <Plus className="w-4 h-4" /> Create event
          </Link>
        </div>
      </section>

      {/* Events Grid */}
      <section className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
        {events.length === 0 ? (
          <div className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] p-12 text-center">
            <div className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#0057FF] dark:text-[#7AA2FF] mb-2">
              CLUB EVENTS // EMPTY
            </div>
            <h2 className="font-display font-bold text-xl sm:text-2xl text-[#0F172A] dark:text-white mb-2">
              No events yet
            </h2>
            <p className="text-sm text-[#475467] dark:text-[#94A3B8] max-w-md mx-auto mb-6">
              Get started by creating your first event. Manage registrations, teams, and attendance from here.
            </p>
            <Link
              href="/student/manage/events/create"
              className="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors"
            >
              <Plus className="w-4 h-4" /> Create first event
            </Link>
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {events.map((event) => {
              const pill = getStatusPill(event.state);
              return (
                <div
                  key={event.id}
                  className="rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] shadow-[0_4px_20px_rgba(15,23,42,0.04)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.3)] flex flex-col justify-between overflow-hidden hover:border-[#0057FF]/35 dark:hover:border-[#7AA2FF]/40 transition-all"
                >
                  <div className="p-6">
                    <div className="flex items-center justify-between gap-2 mb-3">
                      <span
                        className={`px-2.5 py-0.5 rounded-full text-[11px] font-semibold border ${pill.className}`}
                      >
                        {pill.label}
                      </span>
                      {event.registrationType === 'TEAM' && (
                        <span className="px-2 py-0.5 rounded-md bg-slate-100 dark:bg-white/10 font-mono text-[10px] font-bold uppercase text-[#475467] dark:text-[#CBD5E1]">
                          TEAM
                        </span>
                      )}
                    </div>

                    <h2 className="font-display font-bold text-lg text-[#0F172A] dark:text-white leading-snug mb-3 line-clamp-2">
                      {event.title}
                    </h2>

                    <div className="space-y-1.5 text-xs text-[#64748B] dark:text-[#94A3B8]">
                      <div className="flex items-center gap-2">
                        <CalendarIcon className="w-3.5 h-3.5 text-[#0057FF] dark:text-[#7AA2FF] shrink-0" />
                        <span>{dateFormatter.format(new Date(event.startTime))}</span>
                      </div>
                      {event.locationName && (
                        <div className="flex items-center gap-2">
                          <MapPin className="w-3.5 h-3.5 shrink-0" />
                          <span className="truncate">{event.locationName}</span>
                        </div>
                      )}
                      <div className="flex items-center gap-2">
                        <Users className="w-3.5 h-3.5 shrink-0" />
                        <span>
                          {event.registrationCount}
                          {event.maxCapacity ? ` / ${event.maxCapacity}` : ''} registered
                        </span>
                      </div>
                    </div>
                  </div>

                  <div className="border-t border-slate-100 dark:border-white/10 grid grid-cols-2 divide-x divide-slate-100 dark:divide-white/10 text-xs font-semibold">
                    <Link
                      href={`/student/events/${event.id}`}
                      className="py-3 flex items-center justify-center gap-1.5 text-[#475467] dark:text-[#CBD5E1] hover:bg-slate-50 dark:hover:bg-white/5 transition-colors"
                    >
                      View <ArrowUpRight className="w-3.5 h-3.5" />
                    </Link>
                    <Link
                      href={`/student/events/${event.id}/manage`}
                      className="py-3 flex items-center justify-center gap-1.5 text-[#0057FF] dark:text-[#93B4FF] hover:bg-blue-50/60 dark:hover:bg-white/5 transition-colors"
                    >
                      <Settings className="w-3.5 h-3.5" /> Manage
                    </Link>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </section>
    </main>
  );
}
