'use client';

import React, { useState } from 'react';
import { useRouter } from 'next/navigation';
import { Search, X, Users, ArrowUpRight, RefreshCw, Compass } from 'lucide-react';
import { useClubs, type ClubListItem } from '../../../../../hooks/useClubs';
import { useDebounce } from '../../../../../hooks/useDebounce';
import { Skeleton } from '../../../../../components/ui/Skeleton';

const CLUB_GRADIENTS = [
  'from-[#1E3A8A] via-[#274690] to-[#3B5998]',
  'from-[#134E4A] via-[#115E59] to-[#2B8A82]',
  'from-[#4C1D95] via-[#5B21B6] to-[#7C3AED]',
  'from-[#9A3412] via-[#B45309] to-[#D97706]',
  'from-[#1E293B] via-[#334155] to-[#475569]',
  'from-[#14532D] via-[#166534] to-[#2E7D4F]',
];

function formatNumber(num: number) {
  if (num >= 1000) {
    return (num / 1000).toFixed(1).replace(/\.0$/, '') + 'K';
  }
  return new Intl.NumberFormat('en-US').format(num);
}

function getInitials(name: string) {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 3)
    .map((part) => part[0])
    .join('')
    .toUpperCase();
}

function ClubCard({
  club,
  index,
  onOpen,
}: {
  club: ClubListItem;
  index: number;
  onOpen: (id: string) => void;
}) {
  const [failedBannerUrl, setFailedBannerUrl] = useState<string | null>(null);
  const bannerUrl =
    typeof club.banner_url === 'string' && club.banner_url.trim()
      ? club.banner_url.trim()
      : null;

  const imgFailed = Boolean(bannerUrl && failedBannerUrl === bannerUrl);
  const showImage = Boolean(bannerUrl && !imgFailed);
  const gradientClass = CLUB_GRADIENTS[index % CLUB_GRADIENTS.length];
  const description = typeof club.description === 'string' && club.description.trim() ? club.description.trim() : null;

  return (
    <article
      onClick={() => onOpen(club.id)}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          onOpen(club.id);
        }
      }}
      tabIndex={0}
      role="button"
      aria-label={`View ${club.name}`}
      className="group flex flex-col rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] overflow-hidden shadow-[0_4px_20px_rgba(15,23,42,0.05)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.35)] hover:shadow-[0_16px_38px_rgba(15,23,42,0.12)] dark:hover:shadow-[0_16px_38px_rgba(0,87,255,0.16)] hover:border-[#0057FF]/35 dark:hover:border-[#7AA2FF]/40 hover:-translate-y-1 transition-all duration-300 cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#0057FF]"
    >
      {/* Banner Header */}
      <div className="relative h-44 w-full overflow-hidden bg-slate-900">
        {showImage ? (
          <>
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src={bannerUrl!}
              alt={`${club.name} banner`}
              loading="lazy"
              decoding="async"
              onError={() => setFailedBannerUrl(bannerUrl)}
              className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
            />
            <div className="absolute inset-0 bg-gradient-to-t from-black/70 via-black/15 to-black/25" />
          </>
        ) : (
          <div
            className={`relative w-full h-full bg-gradient-to-br ${gradientClass} p-5 flex flex-col items-center justify-center text-white overflow-hidden`}
          >
            <div
              aria-hidden="true"
              className="absolute inset-0 pointer-events-none opacity-25 flex items-center justify-center"
            >
              <div className="w-40 h-40 rounded-full border border-white/40 transition-transform duration-500 group-hover:scale-110" />
              <div className="absolute w-60 h-60 rounded-full border border-white/25" />
            </div>
            <span className="relative z-10 font-display font-extrabold text-3xl sm:text-4xl tracking-tight">
              {getInitials(club.name)}
            </span>
            <span className="relative z-10 font-mono text-[10px] font-semibold tracking-[0.16em] uppercase text-white/75 mt-1.5">
              NST CHAPTER
            </span>
          </div>
        )}
      </div>

      {/* Body */}
      <div className="p-5 flex-1 flex flex-col justify-between gap-4">
        <div>
          <div className="flex items-center justify-between gap-2 mb-2.5">
            <span className="font-mono text-[10px] font-bold tracking-[0.12em] uppercase text-[#0057FF] dark:text-[#7AA2FF]">
              STUDENT CHAPTER
            </span>
            <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-slate-100 text-[#334155] border border-slate-200 dark:bg-white/10 dark:text-[#CBD5E1] dark:border-white/15">
              <Users className="w-3 h-3" />
              {formatNumber(club.member_count)} {club.member_count === 1 ? 'member' : 'members'}
            </span>
          </div>

          <h2 className="font-display font-bold text-lg text-[#0F172A] dark:text-white leading-snug mb-2 group-hover:text-[#0057FF] dark:group-hover:text-[#93B4FF] transition-colors line-clamp-2">
            {club.name}
          </h2>

          {description && (
            <p className="text-[13px] text-[#475467] dark:text-[#94A3B8] leading-relaxed line-clamp-2">
              {description}
            </p>
          )}
        </div>

        {/* Footer */}
        <div className="pt-3.5 border-t border-slate-100 dark:border-white/10 flex items-center justify-between gap-3 text-xs">
          <span className="font-mono text-[11px] font-medium text-[#64748B] dark:text-[#94A3B8]">
            Active community
          </span>
          <span className="inline-flex items-center gap-1 font-semibold text-[#0057FF] dark:text-[#93B4FF] group-hover:underline">
            View club <ArrowUpRight className="w-3.5 h-3.5" />
          </span>
        </div>
      </div>
    </article>
  );
}

export default function CampusClubsPage() {
  const router = useRouter();
  const [searchTerm, setSearchTerm] = useState('');
  const [debouncedSearch] = useDebounce(searchTerm.trim(), 300);

  const { data: clubsResponse, isLoading, isError, refetch } = useClubs(debouncedSearch);
  const clubs = clubsResponse?.data || [];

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
            CAMPUS DIRECTORY // STUDENT COLLECTIVES
          </div>

          <div className="flex flex-col lg:flex-row lg:items-end justify-between gap-6">
            <div>
              <h1 className="font-display font-extrabold text-3xl sm:text-5xl tracking-tight leading-[1.05] text-white mb-3">
                Campus <span className="text-[#7AA2FF]">Clubs.</span>
              </h1>
              <p className="text-sm sm:text-base text-[#94A3B8] max-w-xl leading-relaxed">
                Discover student developer groups, technical societies, and creative collectives shaping campus culture at NST.
              </p>
            </div>

            {/* Integrated Search Input */}
            <div className="relative w-full lg:w-96 shrink-0">
              <Search className="w-4 h-4 text-[#94A3B8] absolute left-4 top-1/2 -translate-y-1/2 pointer-events-none" />
              <input
                id="clubs-search-input"
                name="search"
                type="search"
                value={searchTerm}
                onChange={(e) => setSearchTerm(e.target.value)}
                placeholder="Search clubs by name, domain, keywords..."
                aria-label="Search campus clubs"
                className="w-full pl-11 pr-10 py-3.5 rounded-xl bg-white/[0.08] border border-white/15 text-sm text-white placeholder:text-[#94A3B8] focus:outline-none focus:ring-2 focus:ring-[#3B82F6] focus:border-[#3B82F6] transition-all"
              />
              {searchTerm && (
                <button
                  type="button"
                  onClick={() => setSearchTerm('')}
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
          CLUBS GRID
      ==================================================================== */}
      <section className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
        {/* Meta Row */}
        <div className="flex flex-wrap items-center justify-between gap-3 pb-5 mb-8 border-b border-slate-200/80 dark:border-white/10">
          <span className="font-mono text-xs font-medium text-[#64748B] dark:text-[#94A3B8]">
            {isLoading
              ? 'Loading clubs...'
              : `${clubs.length} ${clubs.length === 1 ? 'registered community' : 'registered communities'}`}
          </span>

          {searchTerm && (
            <button
              type="button"
              onClick={() => setSearchTerm('')}
              className="text-xs font-semibold text-[#0057FF] dark:text-[#7AA2FF] hover:underline cursor-pointer"
            >
              Reset search
            </button>
          )}
        </div>

        {/* Content */}
        {isLoading ? (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {[1, 2, 3, 4, 5, 6].map((i) => (
              <div
                key={i}
                className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] overflow-hidden"
              >
                <Skeleton className="h-44 w-full rounded-none" />
                <div className="p-5 space-y-3">
                  <Skeleton className="h-4 w-28 rounded-full" />
                  <Skeleton className="h-6 w-3/4 rounded-lg" />
                  <Skeleton className="h-4 w-full rounded-lg" />
                  <Skeleton className="h-4 w-1/2 rounded-lg" />
                </div>
              </div>
            ))}
          </div>
        ) : isError ? (
          <div className="rounded-2xl border border-red-200 dark:border-red-500/25 bg-red-50/70 dark:bg-red-950/20 p-10 text-center">
            <div className="font-mono text-[11px] font-bold tracking-widest uppercase text-red-600 dark:text-red-400 mb-2">
              CLUBS DIRECTORY // CONNECTION ERROR
            </div>
            <h2 className="font-display font-bold text-xl sm:text-2xl text-[#0F172A] dark:text-white mb-2">
              Couldn&apos;t load campus clubs
            </h2>
            <p className="text-sm text-[#475467] dark:text-[#94A3B8] max-w-md mx-auto mb-6">
              Something interrupted synchronization with the campus directory.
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
        ) : clubs.length === 0 ? (
          <div className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] p-12 text-center">
            <div className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#0057FF] dark:text-[#7AA2FF] mb-2">
              DIRECTORY QUERY // 0 MATCHES
            </div>
            <h2 className="font-display font-bold text-xl sm:text-2xl text-[#0F172A] dark:text-white mb-2">
              No clubs found
            </h2>
            <p className="text-sm text-[#475467] dark:text-[#94A3B8] max-w-md mx-auto mb-6">
              {searchTerm
                ? 'Try searching with different keywords or reset the search filter.'
                : 'No campus clubs are currently listed.'}
            </p>
            {searchTerm && (
              <button
                type="button"
                onClick={() => setSearchTerm('')}
                className="px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors cursor-pointer"
              >
                Reset search filter
              </button>
            )}
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {clubs.map((club, idx) => (
              <ClubCard
                key={club.id}
                club={club}
                index={idx}
                onOpen={(id) => router.push(`/student/campus/clubs/${id}`)}
              />
            ))}
          </div>
        )}
      </section>
    </main>
  );
}
