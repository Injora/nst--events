'use client';

import React from 'react';
import Link from 'next/link';
import { Heart, Eye, ArrowUpRight, ExternalLink, GitBranch, Video, BookOpen } from 'lucide-react';
import { ProjectCardItem } from '../../lib/projects-api';
import { isWatermarkedStockImage } from './ProjectCoverBanner';

const STATUS_CONFIG: Record<string, { label: string; className: string }> = {
  LIVE: {
    label: 'Live',
    className:
      'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/25',
  },
  PROTOTYPE: {
    label: 'Prototype',
    className:
      'bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/25',
  },
  IN_PROGRESS: {
    label: 'In progress',
    className:
      'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/25',
  },
  COMPLETED: {
    label: 'Completed',
    className:
      'bg-slate-100 text-slate-700 border-slate-200 dark:bg-white/10 dark:text-slate-200 dark:border-white/15',
  },
  IDEA: {
    label: 'Concept',
    className:
      'bg-violet-50 text-violet-700 border-violet-200 dark:bg-violet-500/15 dark:text-violet-300 dark:border-violet-500/25',
  },
  ARCHIVED: {
    label: 'Archived',
    className:
      'bg-slate-100 text-slate-500 border-slate-200 dark:bg-white/5 dark:text-slate-400 dark:border-white/10',
  },
};

export function ProjectCard({ project }: { project: ProjectCardItem }) {
  const [imageError, setImageError] = React.useState(false);
  const isStock = isWatermarkedStockImage(project.cover_image_url);
  const hasValidImage = Boolean(project.cover_image_url && !isStock && !imageError);

  const status = STATUS_CONFIG[project.development_status] || {
    label: project.development_status,
    className:
      'bg-slate-100 text-slate-700 border-slate-200 dark:bg-white/10 dark:text-slate-200 dark:border-white/15',
  };

  const hasDemo = project.links?.some((l) => l.type === 'DEMO');
  const hasRepo = project.links?.some((l) => l.type === 'REPOSITORY');
  const hasVideo = project.links?.some((l) => l.type === 'VIDEO');
  const hasDocs = project.links?.some((l) => l.type === 'DOCUMENTATION');
  const hasArtifacts = hasDemo || hasRepo || hasVideo || hasDocs;

  const monogram = (project.title || 'PR')
    .split(/\s+/)
    .filter(Boolean)
    .map((w) => w[0])
    .join('')
    .slice(0, 2)
    .toUpperCase();

  return (
    <Link
      href={`/projects/${project.slug}`}
      className="group flex flex-col rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] overflow-hidden shadow-[0_4px_20px_rgba(15,23,42,0.05)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.35)] hover:shadow-[0_16px_38px_rgba(15,23,42,0.12)] dark:hover:shadow-[0_16px_38px_rgba(0,87,255,0.16)] hover:border-[#0057FF]/35 dark:hover:border-[#7AA2FF]/40 hover:-translate-y-1 transition-all duration-300 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#0057FF]"
    >
      {/* Cover Header */}
      <div className="relative h-44 w-full overflow-hidden bg-slate-900">
        {hasValidImage ? (
          <>
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src={project.cover_image_url}
              alt={project.title}
              loading="lazy"
              decoding="async"
              onError={() => setImageError(true)}
              className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
            />
            <div className="absolute inset-0 bg-gradient-to-t from-black/65 via-black/10 to-black/20" />
          </>
        ) : (
          <div className="relative w-full h-full bg-gradient-to-br from-[#0F172A] via-[#1E293B] to-[#1E3A8A] p-5 flex flex-col items-center justify-center text-white overflow-hidden">
            <div
              aria-hidden="true"
              className="absolute inset-0 pointer-events-none opacity-25 flex items-center justify-center"
            >
              <div className="w-40 h-40 rounded-full border border-white/40 transition-transform duration-500 group-hover:scale-110" />
              <div className="absolute w-60 h-60 rounded-full border border-white/25" />
            </div>
            <div className="relative z-10 w-11 h-11 rounded-xl bg-[#2563EB] text-white flex items-center justify-center font-display font-extrabold text-lg shadow-[0_6px_18px_rgba(37,99,235,0.45)]">
              {monogram}
            </div>
            <span className="relative z-10 font-mono text-[10px] font-semibold tracking-[0.14em] uppercase text-white/75 mt-2">
              {project.category || 'PROJECT'}
            </span>
          </div>
        )}

        {/* Quick Artifact Badges */}
        {hasArtifacts && (
          <div className="absolute bottom-3 right-3 z-10 flex items-center gap-2 px-2.5 py-1.5 rounded-lg bg-black/60 backdrop-blur-md border border-white/15 text-white">
            {hasDemo && (
              <span title="Live Demo">
                <ExternalLink size={12} className="text-emerald-400" />
              </span>
            )}
            {hasRepo && (
              <span title="Source Code">
                <GitBranch size={12} className="text-white" />
              </span>
            )}
            {hasVideo && (
              <span title="Video Showcase">
                <Video size={12} className="text-rose-400" />
              </span>
            )}
            {hasDocs && (
              <span title="Documentation">
                <BookOpen size={12} className="text-blue-400" />
              </span>
            )}
          </div>
        )}
      </div>

      {/* Card Body */}
      <div className="p-5 flex-1 flex flex-col justify-between gap-4">
        <div>
          <div className="flex items-center justify-between gap-2 mb-2.5">
            <span className="font-mono text-[10px] font-bold tracking-[0.12em] uppercase text-[#0057FF] dark:text-[#7AA2FF] truncate">
              {project.category || 'PROJECT'}
            </span>
            <span
              className={`px-2.5 py-0.5 rounded-full text-[11px] font-semibold border shrink-0 ${status.className}`}
            >
              {status.label}
            </span>
          </div>

          <h2 className="font-display font-bold text-lg text-[#0F172A] dark:text-white leading-snug mb-1 group-hover:text-[#0057FF] dark:group-hover:text-[#93B4FF] transition-colors line-clamp-2">
            {project.title}
          </h2>

          <div className="text-xs text-[#64748B] dark:text-[#94A3B8] mb-2.5">
            By{' '}
            <span className="font-semibold text-[#334155] dark:text-[#CBD5E1]">
              {project.author?.name || 'NST Student'}
            </span>
          </div>

          {project.tagline && (
            <p className="text-[13px] text-[#475467] dark:text-[#94A3B8] leading-relaxed line-clamp-2 mb-3">
              {project.tagline}
            </p>
          )}

          {/* Tags */}
          {project.tags && project.tags.length > 0 && (
            <div className="flex flex-wrap items-center gap-1.5">
              {project.tags.slice(0, 3).map((tag) => (
                <span
                  key={tag}
                  className="px-2 py-0.5 rounded-md bg-slate-100 dark:bg-white/[0.06] text-[#334155] dark:text-[#CBD5E1] font-mono text-[10px] font-medium"
                >
                  #{tag}
                </span>
              ))}
              {project.tags.length > 3 && (
                <span className="font-mono text-[10px] font-medium text-[#64748B] dark:text-[#94A3B8]">
                  +{project.tags.length - 3}
                </span>
              )}
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="pt-3.5 border-t border-slate-100 dark:border-white/10 flex items-center justify-between gap-3 text-xs">
          <div className="flex items-center gap-3.5 font-mono text-[11px] font-semibold">
            <span className="inline-flex items-center gap-1 text-rose-500">
              <Heart size={13} className="fill-rose-500" />
              <span>{project.like_count}</span>
            </span>
            <span className="inline-flex items-center gap-1 text-[#64748B] dark:text-[#94A3B8]">
              <Eye size={13} />
              <span>{project.view_count || 0}</span>
            </span>
          </div>

          <span className="inline-flex items-center gap-1 font-semibold text-[#0057FF] dark:text-[#93B4FF] group-hover:underline">
            View project <ArrowUpRight className="w-3.5 h-3.5" />
          </span>
        </div>
      </div>
    </Link>
  );
}
