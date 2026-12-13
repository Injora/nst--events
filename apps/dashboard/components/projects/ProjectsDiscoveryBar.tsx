'use client';

import React, { useState, useTransition } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import { Search, X, Sparkles, Flame, ThumbsUp, Clock, Filter } from 'lucide-react';
import { ProjectCategoryItem } from '../../lib/projects-api';

const CONTROLLED_CATEGORIES = [
  'All',
  'AI / Machine Learning',
  'Web Development',
  'Mobile Applications',
  'Developer Tools',
  'Open Source',
  'Data Science',
  'Cybersecurity',
  'Cloud / DevOps',
  'Robotics / Hardware',
  'Research',
  'UI / UX and Design',
  'Other',
];

const STATUS_OPTIONS = [
  { value: '', label: 'All statuses' },
  { value: 'LIVE', label: 'Live / Usable' },
  { value: 'PROTOTYPE', label: 'Prototype' },
  { value: 'IN_PROGRESS', label: 'In Progress' },
  { value: 'IDEA', label: 'Idea / Concept' },
  { value: 'COMPLETED', label: 'Completed' },
  { value: 'ARCHIVED', label: 'Archived' },
];

interface ProjectsDiscoveryBarProps {
  currentView: string;
  currentCategory?: string;
  currentTag?: string;
  currentStatus?: string;
  currentSearch?: string;
  currentTimeRange?: string;
  categories: ProjectCategoryItem[];
}

export function ProjectsDiscoveryBar({
  currentView,
  currentCategory,
  currentStatus,
  currentSearch,
  currentTimeRange,
}: ProjectsDiscoveryBarProps) {
  const router = useRouter();
  const searchParams = useSearchParams();
  const [, startTransition] = useTransition();

  const [searchTerm, setSearchTerm] = useState(currentSearch || '');

  const updateFilters = (newParams: Record<string, string | null | undefined>) => {
    const params = new URLSearchParams(searchParams.toString());
    params.delete('page');

    for (const [key, value] of Object.entries(newParams)) {
      if (value === null || value === undefined || value === '') {
        params.delete(key);
      } else {
        params.set(key, value);
      }
    }

    startTransition(() => {
      const qs = params.toString();
      router.push(qs ? `/projects?${qs}` : '/projects', { scroll: false });
    });
  };

  const handleSearchSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    updateFilters({ search: searchTerm.trim() || null });
  };

  const handleClearSearch = () => {
    setSearchTerm('');
    updateFilters({ search: null });
  };

  const viewTabs = [
    { id: 'explore', label: 'Explore', icon: Sparkles },
    { id: 'trending', label: 'Trending', icon: Flame },
    { id: 'most_liked', label: 'Most Liked', icon: ThumbsUp },
    { id: 'recent', label: 'Recently Added', icon: Clock },
  ];

  return (
    <div className="space-y-4 mb-6">
      {/* Controls Row: View Tabs + Search */}
      <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
        <div className="flex flex-wrap items-center gap-2">
          {viewTabs.map((tab) => {
            const Icon = tab.icon;
            const active = currentView === tab.id;
            return (
              <button
                key={tab.id}
                onClick={() => updateFilters({ view: tab.id })}
                type="button"
                className={`inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl text-xs font-semibold transition-all cursor-pointer border ${
                  active
                    ? 'bg-[#0F172A] text-white border-[#0F172A] dark:bg-[#2563EB] dark:border-[#3B82F6] shadow-sm'
                    : 'bg-white dark:bg-[#111625] text-[#475467] dark:text-[#CBD5E1] border-slate-200 dark:border-white/10 hover:border-slate-300 dark:hover:border-white/25'
                }`}
              >
                <Icon size={14} />
                <span>{tab.label}</span>
              </button>
            );
          })}
        </div>

        {/* Search Input Bar */}
        <form
          onSubmit={handleSearchSubmit}
          className="relative w-full lg:w-80 shrink-0"
        >
          <Search
            size={15}
            className="absolute left-3.5 top-1/2 -translate-y-1/2 text-[#64748B] dark:text-[#94A3B8] pointer-events-none"
          />
          <input
            id="projects-search-input"
            name="search"
            type="search"
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            placeholder="Search projects, tags, tech..."
            aria-label="Search projects"
            className="w-full pl-10 pr-9 py-2.5 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] text-sm text-[#0F172A] dark:text-white placeholder:text-[#94A3B8] focus:outline-none focus:ring-2 focus:ring-[#0057FF]/40 focus:border-[#0057FF] transition-all"
          />
          {searchTerm && (
            <button
              type="button"
              onClick={handleClearSearch}
              className="absolute right-2.5 top-1/2 -translate-y-1/2 bg-transparent border-0 text-[#64748B] hover:text-[#0F172A] dark:hover:text-white cursor-pointer p-0"
              aria-label="Clear search"
            >
              <X size={14} />
            </button>
          )}
        </form>
      </div>

      {/* Most Liked Time-Range Filter */}
      {currentView === 'most_liked' && (
        <div className="flex items-center gap-2 flex-wrap">
          <span className="font-mono text-[11px] font-bold uppercase tracking-wider text-[#0057FF] dark:text-[#7AA2FF]">
            Time range:
          </span>
          {(['all', 'month', 'week'] as const).map((t) => (
            <button
              key={t}
              onClick={() => updateFilters({ timeRange: t })}
              type="button"
              className={`px-3 py-1.5 rounded-lg text-xs font-semibold transition-all cursor-pointer border ${
                (currentTimeRange || 'all') === t
                  ? 'bg-[#0057FF] text-white border-[#0057FF]'
                  : 'bg-white dark:bg-[#111625] text-[#475467] dark:text-[#CBD5E1] border-slate-200 dark:border-white/10'
              }`}
            >
              {t === 'all' ? 'All Time' : t === 'month' ? 'This Month' : 'This Week'}
            </button>
          ))}
        </div>
      )}

      {/* Category Pills & Development Status Dropdown */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 w-full">
        <div
          className="flex gap-2 overflow-x-auto overscroll-x-contain touch-pan-x pb-1 no-scrollbar w-full min-w-0"
          style={{ WebkitOverflowScrolling: 'touch' }}
        >
          {CONTROLLED_CATEGORIES.map((cat) => {
            const isAll = cat === 'All';
            const isSelected = isAll ? !currentCategory : currentCategory === cat;
            return (
              <button
                key={cat}
                onClick={() => updateFilters({ category: isAll ? null : cat })}
                type="button"
                className={`px-3.5 py-2 rounded-xl text-xs font-semibold transition-all cursor-pointer whitespace-nowrap shrink-0 border ${
                  isSelected
                    ? 'bg-[#0057FF] text-white border-[#0057FF] shadow-xs'
                    : 'bg-white dark:bg-[#111625] text-[#475467] dark:text-[#CBD5E1] border-slate-200 dark:border-white/10 hover:border-slate-300 dark:hover:border-white/25'
                }`}
              >
                {cat}
              </button>
            );
          })}
        </div>

        {/* Development Status Filter Dropdown */}
        <div className="flex items-center gap-2 shrink-0 self-start md:self-auto">
          <Filter size={14} className="text-[#64748B] dark:text-[#94A3B8] shrink-0" />
          <select
            id="projects-status-filter"
            name="status"
            aria-label="Filter by development status"
            value={currentStatus || ''}
            onChange={(e) => updateFilters({ status: e.target.value || null })}
            className="rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] text-xs font-semibold text-[#0F172A] dark:text-white px-3.5 py-2 outline-none cursor-pointer focus:border-[#0057FF] transition-colors"
          >
            {STATUS_OPTIONS.map((opt) => (
              <option
                key={opt.value}
                value={opt.value}
                className="bg-white dark:bg-[#111625] text-[#0F172A] dark:text-white"
              >
                {opt.label}
              </option>
            ))}
          </select>
        </div>
      </div>
    </div>
  );
}
