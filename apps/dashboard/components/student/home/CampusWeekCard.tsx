'use client';

import React, { useMemo, useState } from 'react';
import Link from 'next/link';
import dayjs from 'dayjs';
import { Sparkles, ArrowUpRight, Calendar } from 'lucide-react';
import type { EventListItem } from '@nst/shared';
import type { MyRegistration } from '../../../hooks/useMyRegistrations';

interface CampusWeekCardProps {
  registrations: MyRegistration[];
  events: EventListItem[];
}

export function CampusWeekCard({ registrations, events }: CampusWeekCardProps) {
  const today = dayjs();
  // Monday-first week: if today is Sunday (day() === 0), go back 6 days; otherwise go back (day() - 1) days
  const monday = useMemo(() => {
    const dayOfWeek = today.day();
    const diffToMonday = dayOfWeek === 0 ? -6 : 1 - dayOfWeek;
    return today.startOf('day').add(diffToMonday, 'day');
  }, [today.format('YYYY-MM-DD')]); // eslint-disable-line react-hooks/exhaustive-deps

  const weekDays = useMemo(
    () => Array.from({ length: 7 }, (_, i) => monday.add(i, 'day')),
    [monday]
  );

  const [selectedDateStr, setSelectedDateStr] = useState<string>(today.format('YYYY-MM-DD'));

  const dayEventsMap = useMemo(() => {
    const map = new Map<string, Array<{ id: string; title: string; time: string; registered: boolean }>>();

    const addItem = (dateIso: string | undefined, item: { id: string; title: string; time: string; registered: boolean }) => {
      if (!dateIso) return;
      const key = dayjs(dateIso).format('YYYY-MM-DD');
      const list = map.get(key) || [];
      if (!list.some((existing) => existing.id === item.id)) {
        list.push(item);
        map.set(key, list);
      }
    };

    for (const reg of registrations) {
      if (reg.registrationStatus !== 'REGISTERED' && reg.registrationStatus !== 'WAITLISTED') continue;
      if (!reg.event?.startTime) continue;
      addItem(reg.event.startTime, {
        id: reg.eventId,
        title: reg.event.title || 'Registered Event',
        time: dayjs(reg.event.startTime).format('h:mm A'),
        registered: true,
      });
    }

    for (const evt of events) {
      if (!evt.startTime) continue;
      addItem(evt.startTime, {
        id: evt.id,
        title: evt.title,
        time: dayjs(evt.startTime).format('h:mm A'),
        registered: false,
      });
    }

    return map;
  }, [registrations, events]);

  const selectedDayEvents = dayEventsMap.get(selectedDateStr) || [];
  const selectedDayObj = dayjs(selectedDateStr);

  return (
    <div className="rounded-2xl border border-white/12 bg-white/[0.04] backdrop-blur-xl p-5 sm:p-6 shadow-[0_20px_50px_rgba(0,0,0,0.35)]">
      {/* Header */}
      <div className="flex items-center justify-between gap-2 mb-5">
        <span className="text-sm font-semibold text-white">Your campus week</span>
        <span className="font-mono text-[10px] font-semibold tracking-[0.14em] uppercase text-[#94A3B8]">
          EVENT OVERVIEW
        </span>
      </div>

      {/* 7-Day Strip */}
      <div className="grid grid-cols-7 gap-1.5 sm:gap-2 mb-5">
        {weekDays.map((day) => {
          const dateKey = day.format('YYYY-MM-DD');
          const isToday = dateKey === today.format('YYYY-MM-DD');
          const isSelected = dateKey === selectedDateStr;
          const hasEvents = (dayEventsMap.get(dateKey)?.length || 0) > 0;

          return (
            <button
              key={dateKey}
              type="button"
              onClick={() => setSelectedDateStr(dateKey)}
              aria-label={day.format('dddd, MMM D')}
              aria-pressed={isSelected}
              className={`flex flex-col items-center py-2.5 px-1 rounded-xl transition-all duration-200 cursor-pointer border ${
                isSelected
                  ? 'bg-[#2563EB] border-[#3B82F6] text-white shadow-[0_6px_20px_rgba(37,99,235,0.45)]'
                  : isToday
                    ? 'bg-white/10 border-white/25 text-white'
                    : 'bg-transparent border-transparent text-[#94A3B8] hover:bg-white/[0.06] hover:text-white'
              }`}
            >
              <span className="font-mono text-[10px] font-medium uppercase tracking-wider opacity-80">
                {day.format('ddd')}
              </span>
              <span className="text-sm font-bold mt-1 leading-none">
                {day.format('DD')}
              </span>
              <span
                className={`w-1.5 h-1.5 rounded-full mt-1.5 transition-opacity ${
                  hasEvents
                    ? isSelected
                      ? 'bg-white opacity-100'
                      : 'bg-[#60A5FA] opacity-100'
                    : 'opacity-0'
                }`}
              />
            </button>
          );
        })}
      </div>

      {/* Selected Day Detail */}
      {selectedDayEvents.length > 0 ? (
        <Link
          href={`/student/events/${selectedDayEvents[0].id}`}
          className="flex items-center justify-between gap-3 p-3.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.09] border border-white/10 transition-colors group"
        >
          <div className="flex items-center gap-3 min-w-0">
            <div className="w-9 h-9 rounded-lg bg-[#2563EB]/25 border border-[#3B82F6]/30 flex items-center justify-center text-[#93B4FF] shrink-0">
              <Calendar className="w-4 h-4" />
            </div>
            <div className="min-w-0">
              <div className="text-xs font-semibold text-white truncate">
                {selectedDayEvents[0].title}
              </div>
              <div className="text-[11px] text-[#94A3B8] mt-0.5">
                {selectedDayObj.format('ddd, MMM D')} &middot; {selectedDayEvents[0].time}
                {selectedDayEvents.length > 1 ? ` (+${selectedDayEvents.length - 1} more)` : ''}
              </div>
            </div>
          </div>
          <ArrowUpRight className="w-4 h-4 text-[#94A3B8] group-hover:text-white group-hover:translate-x-0.5 group-hover:-translate-y-0.5 transition-all shrink-0" />
        </Link>
      ) : (
        <Link
          href="/student/campus/discover"
          className="flex items-center justify-between gap-3 p-3.5 rounded-xl bg-white/[0.04] hover:bg-white/[0.08] border border-white/10 transition-colors group"
        >
          <div className="flex items-center gap-3 min-w-0">
            <div className="w-9 h-9 rounded-lg bg-[#2563EB]/20 border border-[#3B82F6]/25 flex items-center justify-center text-[#93B4FF] shrink-0">
              <Sparkles className="w-4 h-4" />
            </div>
            <div className="min-w-0">
              <div className="text-xs font-semibold text-white">
                Make room for something new.
              </div>
              <div className="text-[11px] text-[#94A3B8] mt-0.5">
                Discover campus events and upcoming sessions.
              </div>
            </div>
          </div>
          <ArrowUpRight className="w-4 h-4 text-[#94A3B8] group-hover:text-white group-hover:translate-x-0.5 group-hover:-translate-y-0.5 transition-all shrink-0" />
        </Link>
      )}
    </div>
  );
}

