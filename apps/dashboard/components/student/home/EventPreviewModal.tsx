'use client';

import React, { useEffect } from 'react';
import dayjs from 'dayjs';
import { X, Calendar, MapPin, ArrowUpRight, Users, ShieldCheck } from 'lucide-react';
import { EVENT_TYPE_LABELS, type EventListItem } from '@nst/shared';

interface EventPreviewModalProps {
  event: EventListItem | null;
  onClose: () => void;
  onOpenEvent: (eventId: string) => void;
}

export function EventPreviewModal({
  event,
  onClose,
  onOpenEvent,
}: EventPreviewModalProps) {
  useEffect(() => {
    if (!event) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    document.addEventListener('keydown', onKeyDown);
    document.body.style.overflow = 'hidden';
    return () => {
      document.removeEventListener('keydown', onKeyDown);
      document.body.style.overflow = 'unset';
    };
  }, [event, onClose]);

  if (!event) return null;

  const meta = (event.metadata as Record<string, unknown> | null | undefined) || {};
  const bannerUrl =
    typeof meta.banner_url === 'string' && meta.banner_url.trim()
      ? meta.banner_url.trim()
      : null;
  const categoryLabel = EVENT_TYPE_LABELS[event.eventType] || event.eventType || 'Campus Event';
  const startStr = event.startTime ? dayjs(event.startTime).format('ddd, MMM D, YYYY · h:mm A') : 'TBA';
  const venue = event.locationName || 'Main Campus';
  const rawDescription =
    (typeof event.description === 'string' ? event.description.trim() : '') ||
    (typeof meta.description === 'string' ? meta.description.trim() : '');
  const description = rawDescription || null;

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="event-preview-title"
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-sm p-4 sm:p-6 nst-fade-in"
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div className="w-full max-w-lg rounded-2xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#111625] text-[#0F172A] dark:text-white shadow-[0_24px_60px_rgba(0,0,0,0.4)] overflow-hidden nst-scale-in">
        {/* Top Banner or Accent Strip */}
        {bannerUrl ? (
          <div className="relative h-44 w-full bg-slate-900">
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img src={bannerUrl} alt={event.title} className="w-full h-full object-cover" />
            <div className="absolute inset-0 bg-gradient-to-t from-black/75 via-black/20 to-transparent" />
            <button
              type="button"
              onClick={onClose}
              aria-label="Close preview"
              className="absolute top-3.5 right-3.5 w-8 h-8 rounded-full bg-black/55 hover:bg-black/80 text-white flex items-center justify-center border border-white/20 transition-colors cursor-pointer"
            >
              <X className="w-4 h-4" />
            </button>
            <span className="absolute bottom-3.5 left-5 font-mono text-[10px] font-bold tracking-widest uppercase text-white bg-black/45 backdrop-blur-md px-2.5 py-1 rounded-full border border-white/15">
              {categoryLabel}
            </span>
          </div>
        ) : (
          <div className="px-6 py-4 border-b border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/[0.03] flex items-center justify-between">
            <span className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#0057FF] dark:text-[#7AA2FF]">
              {categoryLabel}
            </span>
            <button
              type="button"
              onClick={onClose}
              aria-label="Close preview"
              className="w-8 h-8 rounded-lg border border-slate-200 dark:border-white/15 flex items-center justify-center text-[#475467] dark:text-[#94A3B8] hover:text-[#0F172A] dark:hover:text-white transition-colors cursor-pointer"
            >
              <X className="w-4 h-4" />
            </button>
          </div>
        )}

        {/* Body */}
        <div className="p-6">
          <h3
            id="event-preview-title"
            className="font-display font-bold text-xl sm:text-2xl text-[#0F172A] dark:text-white leading-tight mb-3"
          >
            {event.title}
          </h3>

          {description && (
            <p className="text-sm text-[#475467] dark:text-[#94A3B8] leading-relaxed mb-5">
              {description}
            </p>
          )}

          <div className="rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50/80 dark:bg-white/[0.03] p-4 space-y-2.5 text-xs mb-6">
            <div className="flex items-center gap-2.5 text-[#334155] dark:text-[#CBD5E1]">
              <Calendar className="w-4 h-4 text-[#0057FF] dark:text-[#7AA2FF] shrink-0" />
              <span>{startStr}</span>
            </div>
            <div className="flex items-center gap-2.5 text-[#334155] dark:text-[#CBD5E1]">
              <MapPin className="w-4 h-4 text-[#0057FF] dark:text-[#7AA2FF] shrink-0" />
              <span>{venue}</span>
            </div>
            <div className="flex items-center gap-2.5 text-[#334155] dark:text-[#CBD5E1]">
              <Users className="w-4 h-4 text-[#0057FF] dark:text-[#7AA2FF] shrink-0" />
              <span>
                {event.registrationType === 'TEAM' ? 'Team registration' : 'Individual registration'}
                {typeof event.maxCapacity === 'number' ? ` · Capacity: ${event.maxCapacity}` : ''}
              </span>
            </div>
            <div className="flex items-center gap-2.5 text-[#334155] dark:text-[#CBD5E1]">
              <ShieldCheck className="w-4 h-4 text-[#0057FF] dark:text-[#7AA2FF] shrink-0" />
              <span>Status: {event.registrationStatus}</span>
            </div>
          </div>

          <div className="flex items-center justify-end gap-3">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-xs font-semibold text-[#475467] dark:text-[#CBD5E1] hover:bg-slate-100 dark:hover:bg-white/5 transition-colors cursor-pointer"
            >
              Close
            </button>
            <button
              type="button"
              onClick={() => onOpenEvent(event.id)}
              className="inline-flex items-center gap-1.5 px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold shadow-[0_4px_14px_rgba(0,87,255,0.3)] transition-all cursor-pointer"
            >
              Open Event &amp; Register <ArrowUpRight className="w-4 h-4" />
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

