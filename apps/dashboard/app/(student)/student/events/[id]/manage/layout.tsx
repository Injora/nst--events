'use client';

import React, { useEffect, use } from 'react';
import { useClubAdmin } from '../../../../../../components/layout/ClubAdminProvider';
import { useRouter, usePathname } from 'next/navigation';
import { useEventDetail } from '../../../../../../hooks/useEventDetail';
import Link from 'next/link';
import clsx from 'clsx';
import { ArrowLeft, LayoutDashboard, Users, UserCheck, ShieldAlert, Trophy } from 'lucide-react';

export default function EventManageLayout({ children, params }: { children: React.ReactNode, params: Promise<{ id: string }> }) {
  const { id: eventId } = use(params);
  const { isClubAdminMode, setClubAdminMode, setActiveClubId, managedClubs, isHydrated } = useClubAdmin();
  const router = useRouter();
  const pathname = usePathname();
  const { data: event, isLoading } = useEventDetail(eventId);

  useEffect(() => {
    if (!isHydrated || isLoading) return;

    // Check if the current user manages a club associated with this event
    const eventClubIds = event?.eventClubs?.map(ec => ec.clubId) || [];
    const matchedClub = managedClubs.find(mc => eventClubIds.includes(mc.id));

    if (matchedClub) {
      if (!isClubAdminMode) {
        setClubAdminMode(true);
      }
      setActiveClubId(matchedClub.id);
    } else if (!isClubAdminMode) {
      // User is neither in admin mode nor manages this event's club
      router.push(`/student/events/${eventId}`);
    }
  }, [isHydrated, isLoading, isClubAdminMode, event, managedClubs, setClubAdminMode, setActiveClubId, eventId, router]);

  const tabs = [
    { name: 'Overview', path: `/student/events/${eventId}/manage`, icon: LayoutDashboard },
    { name: 'Registrations', path: `/student/events/${eventId}/manage/registrations`, icon: Users },
    { name: 'Teams', path: `/student/events/${eventId}/manage/teams`, icon: ShieldAlert, show: event?.registrationType === 'TEAM' },
    { name: 'Attendance', path: `/student/events/${eventId}/manage/attendance`, icon: UserCheck },
    { name: 'Results & Winners', path: `/student/events/${eventId}/manage/results`, icon: Trophy },
  ];

  if (!isHydrated || isLoading) {
    return (
      <div className="w-full flex-grow flex justify-center items-center h-64 bg-[#F8FAFC] dark:bg-[#070B14]">
        <div className="flex flex-col items-center">
          <div className="h-8 w-8 border-2 border-[#0057FF] border-t-transparent rounded-full animate-spin" />
          <p className="mt-4 text-xs font-mono text-slate-500 dark:text-slate-400 uppercase tracking-widest">Loading event management...</p>
        </div>
      </div>
    );
  }

  if (!event) return null;

  return (
    <div className="w-full min-h-screen bg-[#F8FAFC] dark:bg-[#070B14] text-slate-900 dark:text-slate-50 font-sans">
      <div className="w-full max-w-[1360px] mx-auto px-4 sm:px-6 py-8 md:px-10 md:py-10">
      
        <Link 
          href={`/student/events/${eventId}`}
          className="flex items-center gap-2 text-xs font-semibold text-[#0057FF] dark:text-blue-400 hover:underline transition-colors mb-6 inline-flex no-underline"
        >
          <ArrowLeft className="w-4 h-4" /> Return to event view
        </Link>

        <div className="mb-8 p-6 sm:p-8 rounded-3xl bg-gradient-to-br from-[#080D1A] via-[#0E162B] to-[#132042] border border-white/10 shadow-xl relative overflow-hidden text-white">
          <div className="pointer-events-none absolute -right-12 -top-12 h-48 w-48 rounded-full bg-[#0057FF]/20 blur-3xl" />
          
          <div className="relative font-mono text-[11px] font-semibold tracking-wider uppercase mb-2 text-blue-300 flex items-center gap-2.5">
            <span>Event Management Portal</span>
            <span className="text-white/30">·</span>
            <span className={clsx(
              "px-2.5 py-0.5 rounded-full text-[10px] font-bold tracking-wider uppercase",
              event.state === 'PUBLISHED' ? "bg-emerald-500/20 text-emerald-300 border border-emerald-400/30" :
              event.state === 'DRAFT' ? "border border-amber-400/30 bg-amber-500/20 text-amber-200" :
              "bg-white/10 text-slate-200 border border-white/15"
            )}>
              {event.state}
            </span>
          </div>
          <h1 className="relative text-2xl sm:text-3xl md:text-4xl font-extrabold text-white tracking-tight leading-tight">
            {event.title}
          </h1>
        </div>

        <div className="flex flex-col md:flex-row items-start gap-8">
          {/* Nav Rail */}
          <div className="w-full md:w-64 flex-shrink-0 flex md:flex-col gap-2 overflow-x-auto pb-2 md:pb-0">
            {tabs.filter(t => t.show !== false).map((tab) => {
              const isActive = pathname === tab.path;
              return (
                <Link
                  key={tab.name}
                  href={tab.path}
                  className={clsx(
                    "flex items-center gap-3 px-4 py-3 rounded-xl border whitespace-nowrap transition-all no-underline",
                    isActive 
                      ? "bg-[#0057FF] border-[#0057FF] text-white font-semibold shadow-sm" 
                      : "border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] hover:border-slate-300 dark:hover:border-white/25 text-slate-600 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white font-medium"
                  )}
                >
                  <tab.icon className={clsx("w-4 h-4", isActive ? "text-white" : "text-slate-500 dark:text-slate-400")} />
                  <span className="text-xs font-semibold">{tab.name}</span>
                </Link>
              );
            })}
          </div>

          {/* Content Area */}
          <div className="flex-grow w-full min-w-0">
            {children}
          </div>
        </div>
      </div>
    </div>
  );
}
