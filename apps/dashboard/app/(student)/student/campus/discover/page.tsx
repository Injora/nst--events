'use client';

import React, { useState, useEffect, useCallback } from 'react';
import { useRouter, useSearchParams, usePathname } from 'next/navigation';
import { Search, X, ArrowDown, Compass, RefreshCw } from 'lucide-react';
import { useInfiniteQuery } from '@tanstack/react-query';
import { apiClient } from '../../../../../lib/api';
import type { EventsResponse } from '../../../../../hooks/useEvents';
import { EVENT_TYPES as SHARED_EVENT_TYPES, type EventListItem } from '@nst/shared';
import { Skeleton } from '../../../../../components/ui/Skeleton';
import { PosterEventCard } from '../../../../../components/student/home/PosterEventCard';
import { EventPreviewModal } from '../../../../../components/student/home/EventPreviewModal';

const EVENT_TYPES = [
  { label: 'All events', value: '' },
  ...SHARED_EVENT_TYPES.map((t) => ({
    label:
      t.value === 'SPORTS' || t.value === 'CULTURAL' || t.value === 'OTHER'
        ? t.label
        : `${t.label}s`,
    value: t.value,
  })),
];

export default function DiscoverPage() {
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();

  const queryQ = searchParams.get('q') || '';
  const queryType = searchParams.get('type') || '';

  const [searchInput, setSearchInput] = useState(queryQ);
  const [previewEvent, setPreviewEvent] = useState<EventListItem | null>(null);

  // Sync URL q param when input changes (debounced)
  useEffect(() => {
    const handler = setTimeout(() => {
      const trimmed = searchInput.trim();
      const newParams = new URLSearchParams(searchParams.toString());
      if (trimmed) {
        newParams.set('q', trimmed);
      } else {
        newParams.delete('q');
      }
      if ((searchParams.get('q') || '') !== trimmed) {
        const qs = newParams.toString();
        router.replace(qs ? `${pathname}?${qs}` : pathname);
      }
    }, 300);
    return () => clearTimeout(handler);
  }, [searchInput, pathname, router, searchParams]);

  const {
    data: eventsPages,
    isLoading,
    isError,
    refetch,
    fetchNextPage,
    hasNextPage,
    isFetchingNextPage,
  } = useInfiniteQuery<EventsResponse>({
    queryKey: ['events', 'discover', queryQ, queryType],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => {
      const params = new URLSearchParams();
      params.set('limit', '12');
      params.set('filter_state', 'PUBLISHED');
      if (queryQ) params.set('q', queryQ);
      if (queryType) params.set('filter_event_type', queryType);
      if (typeof pageParam === 'string' && pageParam) params.set('cursor', pageParam);
      return apiClient<EventsResponse>(`/v1/events?${params.toString()}`);
    },
    getNextPageParam: (lastPage) =>
      lastPage.pagination?.has_more && lastPage.pagination?.next_cursor
        ? lastPage.pagination.next_cursor
        : undefined,
  });

  const handleTypeClick = useCallback(
    (typeVal: string) => {
      const newParams = new URLSearchParams(searchParams.toString());
      if (typeVal) {
        newParams.set('type', typeVal);
      } else {
        newParams.delete('type');
      }
      const qs = newParams.toString();
      router.push(qs ? `${pathname}?${qs}` : pathname);
    },
    [pathname, router, searchParams]
  );

  const handleClearFilters = useCallback(() => {
    setSearchInput('');
    router.push(pathname);
  }, [pathname, router]);

  const events = eventsPages?.pages.flatMap((page) => page.data || []) || [];
  const hasMore = Boolean(hasNextPage);
  const hasActiveFilters = Boolean(queryQ || queryType);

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
            <Compass className="w-3.5 h-3.5 text-[#7AA2FF]" />
            CAMPUS ARCHIVE // LIVE EVENTS
          </div>

          <div className="flex flex-col lg:flex-row lg:items-end justify-between gap-6">
            <div>
              <h1 className="font-display font-extrabold text-3xl sm:text-5xl tracking-tight leading-[1.05] text-white mb-3">
                Discover <span className="text-[#7AA2FF]">Campus Events.</span>
              </h1>
              <p className="text-sm sm:text-base text-[#94A3B8] max-w-xl leading-relaxed">
                Explore hackathons, workshops, seminars, and competitions happening across Newton School of Technology.
              </p>
            </div>

            {/* Integrated Search Input */}
            <div className="relative w-full lg:w-96 shrink-0">
              <Search className="w-4 h-4 text-[#94A3B8] absolute left-4 top-1/2 -translate-y-1/2 pointer-events-none" />
              <input
                id="discover-event-search"
                name="search"
                type="search"
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
                placeholder="Search events, clubs, topics..."
                aria-label="Search campus events"
                className="w-full pl-11 pr-10 py-3.5 rounded-xl bg-white/[0.08] border border-white/15 text-sm text-white placeholder:text-[#94A3B8] focus:outline-none focus:ring-2 focus:ring-[#3B82F6] focus:border-[#3B82F6] transition-all"
              />
              {searchInput && (
                <button
                  type="button"
                  onClick={() => setSearchInput('')}
                  aria-label="Clear search"
                  className="absolute right-3 top-1/2 -translate-y-1/2 text-[#94A3B8] hover:text-white cursor-pointer"
                >
                  <X className="w-4 h-4" />
                </button>
              )}
            </div>
          </div>
        </div>
      </section>

      {/* ====================================================================
          FILTERS & RESULTS
      ==================================================================== */}
      <section className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
        {/* Category Filter Pills & Result Count */}
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 pb-6 mb-8 border-b border-slate-200/80 dark:border-white/10">
          <div
            className="flex flex-wrap items-center gap-2"
            role="tablist"
            aria-label="Event categories"
          >
            {EVENT_TYPES.map((type) => {
              const active = queryType === type.value;
              return (
                <button
                  key={type.value || 'all'}
                  type="button"
                  role="tab"
                  aria-selected={active}
                  onClick={() => handleTypeClick(type.value)}
                  className={`px-3.5 py-2 rounded-xl text-xs font-semibold transition-all duration-200 cursor-pointer border ${
                    active
                      ? 'bg-[#0F172A] text-white border-[#0F172A] dark:bg-[#2563EB] dark:border-[#3B82F6] shadow-sm'
                      : 'bg-white dark:bg-[#111625] text-[#475467] dark:text-[#CBD5E1] border-slate-200 dark:border-white/10 hover:border-slate-300 dark:hover:border-white/25'
                  }`}
                >
                  {type.label}
                </button>
              );
            })}
          </div>

          <div className="flex items-center gap-3 shrink-0">
            {!isLoading && (
              <span className="font-mono text-xs font-medium text-[#64748B] dark:text-[#94A3B8]">
                {events.length} {events.length === 1 ? 'event' : 'events'}
              </span>
            )}
            {hasActiveFilters && (
              <button
                type="button"
                onClick={handleClearFilters}
                className="text-xs font-semibold text-[#0057FF] dark:text-[#7AA2FF] hover:underline cursor-pointer"
              >
                Clear filters
              </button>
            )}
          </div>
        </div>

        {/* Event Grid / Skeletons / Error / Empty */}
        {isLoading ? (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {[1, 2, 3, 4, 5, 6].map((i) => (
              <div
                key={i}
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
        ) : isError && events.length === 0 ? (
          <div className="rounded-2xl border border-red-200 dark:border-red-500/25 bg-red-50/70 dark:bg-red-950/20 p-10 text-center">
            <div className="font-mono text-[11px] font-bold tracking-widest uppercase text-red-600 dark:text-red-400 mb-2">
              DISCOVER // CONNECTION ERROR
            </div>
            <h2 className="font-display font-bold text-xl sm:text-2xl text-[#0F172A] dark:text-white mb-2">
              Could not load campus events
            </h2>
            <p className="text-sm text-[#475467] dark:text-[#94A3B8] max-w-md mx-auto mb-6">
              We couldn&apos;t connect to the server. Check your connection and try again.
            </p>
            <button
              type="button"
              onClick={() => refetch()}
              className="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors cursor-pointer"
            >
              <RefreshCw className="w-3.5 h-3.5" />
              Retry
            </button>
          </div>
        ) : events.length > 0 ? (
          <>
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
              {events.map((event, idx) => (
                <PosterEventCard
                  key={event.id}
                  event={event}
                  index={idx}
                  onNavigate={(id) => router.push(`/student/events/${id}`)}
                  onQuickPreview={(ev) => setPreviewEvent(ev)}
                />
              ))}
            </div>

            {hasMore && (
              <div className="mt-10 flex justify-center">
                <button
                  type="button"
                  disabled={isFetchingNextPage}
                  onClick={() => fetchNextPage()}
                  className="inline-flex items-center gap-2 px-6 py-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#111625] text-xs font-semibold text-[#0F172A] dark:text-white hover:border-[#0057FF]/40 dark:hover:border-[#7AA2FF]/40 shadow-xs transition-all cursor-pointer disabled:opacity-50"
                >
                  {isFetchingNextPage ? 'Loading more...' : 'Load more events'}
                  <ArrowDown className="w-3.5 h-3.5" />
                </button>
              </div>
            )}
          </>
        ) : (
          <div className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] p-12 text-center">
            <div className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#0057FF] dark:text-[#7AA2FF] mb-2">
              DISCOVER // 0 RESULTS
            </div>
            <h2 className="font-display font-bold text-xl sm:text-2xl text-[#0F172A] dark:text-white mb-2">
              No events found
            </h2>
            <p className="text-sm text-[#475467] dark:text-[#94A3B8] max-w-md mx-auto mb-6">
              {hasActiveFilters
                ? 'Try a different search query or clear your category filters to explore more events.'
                : 'There are currently no published campus events available.'}
            </p>
            {hasActiveFilters && (
              <button
                type="button"
                onClick={handleClearFilters}
                className="px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors cursor-pointer"
              >
                Clear filters
              </button>
            )}
          </div>
        )}
      </section>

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
