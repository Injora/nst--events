'use client';

import React, { useEffect, useState } from 'react';
import dayjs from 'dayjs';
import { ArrowUpRight, Calendar, MapPin, Eye } from 'lucide-react';
import { EVENT_TYPE_LABELS, type EventListItem } from '@nst/shared';

const POSTER_THEMES = [
  'from-[#1E3A8A] via-[#274690] to-[#3B5998]',
  'from-[#134E4A] via-[#115E59] to-[#2B8A82]',
  'from-[#4C1D95] via-[#5B21B6] to-[#7C3AED]',
  'from-[#9A3412] via-[#B45309] to-[#D97706]',
  'from-[#1E293B] via-[#334155] to-[#475569]',
  'from-[#14532D] via-[#166534] to-[#2E7D4F]',
];

function getStatusPill(event: EventListItem): { label: string; className: string } {
  const lockState = event.lock_state ?? (event.isLocked ? 'MANUALLY_LOCKED' : 'UNLOCKED');
  if (lockState !== 'UNLOCKED') {
    return {
      label: 'Locked',
      className: 'bg-red-50 text-red-700 border-red-200 dark:bg-red-500/15 dark:text-red-300 dark:border-red-500/25',
    };
  }
  switch (event.registrationStatus) {
    case 'OPEN':
      return {
        label: 'Open',
        className: 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/25',
      };
    case 'CLOSING_SOON':
      return {
        label: 'Closing soon',
        className: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/25',
      };
    case 'CLOSED':
      return {
        label: 'Closed',
        className: 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-white/10 dark:text-slate-300 dark:border-white/15',
      };
    default:
      return {
        label: 'Upcoming',
        className: 'bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/25',
      };
  }
}

interface PosterEventCardProps {
  event: EventListItem;
  index: number;
  onNavigate: (eventId: string) => void;
  onQuickPreview?: (event: EventListItem) => void;
}

export function PosterEventCard({
  event,
  index,
  onNavigate,
  onQuickPreview,
}: PosterEventCardProps) {
  const [imgFailed, setImgFailed] = useState(false);
  const meta = (event.metadata as Record<string, unknown> | null | undefined) || {};
  const rawBanner =
    typeof meta.banner_url === 'string' && meta.banner_url.trim()
      ? meta.banner_url.trim()
      : typeof meta.bannerUrl === 'string' && meta.bannerUrl.trim()
        ? meta.bannerUrl.trim()
        : null;
  const bannerUrl = rawBanner;

  useEffect(() => {
    setImgFailed(false);
  }, [bannerUrl]);

  const showImage = Boolean(bannerUrl && !imgFailed);
  const gradientClass = POSTER_THEMES[index % POSTER_THEMES.length];
  const categoryLabel = EVENT_TYPE_LABELS[event.eventType] || event.eventType || 'Campus Event';
  const statusPill = getStatusPill(event);
  const dateText = event.startTime ? dayjs(event.startTime).format('DD MMM · h:mm A') : 'TBA';
  const rawDescription =
    (typeof event.description === 'string' ? event.description.trim() : '') ||
    (typeof meta.description === 'string' ? meta.description.trim() : '');
  const description = rawDescription || null;
  const venue = event.locationName || 'Main Campus';
  const eventCode = `NST / EVENT ${String(index + 1).padStart(3, '0')}`;

  return (
    <article
      onClick={() => onNavigate(event.id)}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          onNavigate(event.id);
        }
      }}
      tabIndex={0}
      role="button"
      aria-label={`View ${event.title}`}
      className="group relative flex flex-col rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] overflow-hidden shadow-[0_4px_20px_rgba(15,23,42,0.05)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.35)] hover:shadow-[0_16px_38px_rgba(15,23,42,0.12)] dark:hover:shadow-[0_16px_38px_rgba(0,87,255,0.16)] hover:border-[#0057FF]/35 dark:hover:border-[#7AA2FF]/40 hover:-translate-y-1 transition-all duration-300 cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#0057FF]"
    >
      {/* Poster Visual Header */}
      <div className="relative h-48 w-full overflow-hidden bg-slate-900">
        {showImage ? (
          <>
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src={bannerUrl!}
              alt={event.title}
              loading="lazy"
              decoding="async"
              onError={() => setImgFailed(true)}
              className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
            />
            <div className="absolute inset-0 bg-gradient-to-t from-black/70 via-black/15 to-black/25" />
            <div className="absolute top-3.5 left-4 right-4 flex items-center justify-between">
              <span className="font-mono text-[10px] font-semibold tracking-[0.14em] uppercase text-white/90 bg-black/40 backdrop-blur-md px-2.5 py-1 rounded-full border border-white/15">
                {categoryLabel}
              </span>
              <span className="font-mono text-[10px] font-semibold tracking-wider text-white/80">
                {eventCode}
              </span>
            </div>
          </>
        ) : (
          <div
            className={`relative w-full h-full bg-gradient-to-br ${gradientClass} p-5 flex flex-col justify-between text-white overflow-hidden`}
          >
            {/* Subtle concentric arc decoration */}
            <div
              aria-hidden="true"
              className="absolute inset-0 pointer-events-none opacity-25 flex items-center justify-center"
            >
              <div className="w-44 h-44 rounded-full border border-white/40 transition-transform duration-500 group-hover:scale-110" />
              <div className="absolute w-64 h-64 rounded-full border border-white/25" />
            </div>

            <div className="relative z-10 flex items-center justify-between gap-2">
              <span className="font-mono text-[10px] font-semibold tracking-[0.14em] uppercase text-white/85">
                {categoryLabel}
              </span>
            </div>

            <div className="relative z-10 my-auto text-center px-2">
              <div className="font-display font-extrabold text-xl sm:text-2xl uppercase tracking-tight leading-[1.05] line-clamp-2 drop-shadow-sm">
                {event.title}
              </div>
            </div>

            <div className="relative z-10 flex items-center justify-between">
              <span className="font-mono text-[10px] font-medium tracking-[0.12em] uppercase text-white/75">
                {eventCode}
              </span>
            </div>
          </div>
        )}

        {/* Quick Preview Button */}
        {onQuickPreview && (
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              onQuickPreview(event);
            }}
            aria-label={`Quick preview ${event.title}`}
            className="absolute bottom-3 right-3 z-20 opacity-0 group-hover:opacity-100 focus:opacity-100 inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-black/60 hover:bg-black/80 backdrop-blur-md text-white text-[11px] font-medium border border-white/20 transition-all duration-200 cursor-pointer"
          >
            <Eye className="w-3 h-3" />
            Preview
          </button>
        )}
      </div>

      {/* Card Body */}
      <div className="p-5 flex-1 flex flex-col justify-between gap-4">
        <div>
          <div className="flex items-center justify-between gap-2 mb-2.5">
            <span className="font-mono text-[10px] font-bold tracking-[0.12em] uppercase text-[#0057FF] dark:text-[#7AA2FF]">
              {event.eventType || 'CAMPUS EVENT'}
            </span>
            <span
              className={`px-2.5 py-0.5 rounded-full text-[11px] font-semibold border ${statusPill.className}`}
            >
              {statusPill.label}
            </span>
          </div>

          <h3 className="font-display font-bold text-lg text-[#0F172A] dark:text-white leading-snug mb-2 group-hover:text-[#0057FF] dark:group-hover:text-[#93B4FF] transition-colors line-clamp-2">
            {event.title}
          </h3>

          {description && (
            <p className="text-[13px] text-[#475467] dark:text-[#94A3B8] leading-relaxed line-clamp-2">
              {description}
            </p>
          )}
        </div>

        {/* Footer Metadata */}
        <div className="pt-3.5 border-t border-slate-100 dark:border-white/10 flex items-center justify-between gap-3 text-xs">
          <div className="flex flex-col gap-1 min-w-0 text-[#667085] dark:text-[#94A3B8]">
            <span className="inline-flex items-center gap-1.5 truncate">
              <Calendar className="w-3.5 h-3.5 shrink-0 text-[#0057FF] dark:text-[#7AA2FF]" />
              <span className="truncate">{dateText}</span>
            </span>
            <span className="inline-flex items-center gap-1.5 truncate">
              <MapPin className="w-3.5 h-3.5 shrink-0" />
              <span className="truncate">{venue}</span>
            </span>
          </div>

          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              onNavigate(event.id);
            }}
            className="inline-flex items-center gap-1 font-semibold text-[#0057FF] dark:text-[#93B4FF] hover:underline shrink-0 cursor-pointer bg-transparent border-none p-0"
          >
            View event <ArrowUpRight className="w-3.5 h-3.5" />
          </button>
        </div>
      </div>
    </article>
  );
}

