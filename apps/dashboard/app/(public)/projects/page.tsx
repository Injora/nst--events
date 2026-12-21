import React from 'react';
import { Metadata } from 'next';
import Link from 'next/link';
import { ArrowUpRight, FolderGit2, ChevronLeft, ChevronRight } from 'lucide-react';
import {
  projectsApi,
  ProjectsListResponse,
  ProjectCategoryItem,
  ProjectCardItem,
} from '../../../lib/projects-api';
import { ProjectCard } from '../../../components/projects/ProjectCard';
import { ProjectsDiscoveryBar } from '../../../components/projects/ProjectsDiscoveryBar';
import { StudentAppShell } from '../../../components/layout/StudentAppShell';
import { ClubAdminProvider } from '../../../components/layout/ClubAdminProvider';

interface PageProps {
  searchParams: Promise<{
    view?: 'explore' | 'trending' | 'most_liked' | 'recent';
    category?: string;
    tag?: string;
    status?: string;
    search?: string;
    page?: string;
    timeRange?: 'all' | 'week' | 'month';
  }>;
}

export async function generateMetadata({ searchParams }: PageProps): Promise<Metadata> {
  const params = await searchParams;
  const siteUrl = process.env.NEXT_PUBLIC_APP_URL || 'https://events.nstsdc.org';
  const categoryStr = params.category ? ` in ${params.category}` : '';

  return {
    title: `NST Projects — Built at NST. Shared with the world.${categoryStr}`,
    description:
      'Discover cutting-edge student software, open-source repositories, machine learning models, and engineering prototypes built by verified students at Newton School of Technology.',
    alternates: {
      canonical: `${siteUrl}/projects`,
    },
    openGraph: {
      title: 'NST Projects — Student Showcase & Innovation Directory',
      description: 'Explore student-built software, web apps, mobile tools, and research from NST.',
      url: `${siteUrl}/projects`,
      siteName: 'NST Projects',
      type: 'website',
      images: [
        {
          url: `${siteUrl}/icon.png`,
          width: 512,
          height: 512,
          alt: 'NST Projects Logo',
        },
      ],
    },
    twitter: {
      card: 'summary_large_image',
      title: 'NST Projects — Built at NST. Shared with the world.',
      description: 'Discover student innovations, open-source repositories, and technical case studies.',
    },
  };
}

export default async function ProjectsDirectoryPage({ searchParams }: PageProps) {
  const params = await searchParams;
  const view = params.view || 'explore';
  const category = params.category;
  const tag = params.tag;
  const status = params.status;
  const search = params.search;
  const page = Number(params.page) || 1;
  const timeRange = params.timeRange || 'all';

  let projectsData: ProjectsListResponse = {
    items: [],
    pagination: { total: 0, totalPages: 1, page: 1, limit: 12 },
  };
  let categories: ProjectCategoryItem[] = [];

  try {
    const [projRes, catRes] = await Promise.all([
      projectsApi.listPublic({
        view,
        category,
        tag,
        status,
        search,
        page,
        limit: 12,
        timeRange,
      }),
      projectsApi.getCategories(),
    ]);
    projectsData = projRes;
    categories = catRes;
  } catch (err) {
    console.error('Failed to load projects on server:', err);
  }

  const items = projectsData.items || projectsData.data || [];
  const total = projectsData.pagination?.total ?? items.length;
  const totalPages = projectsData.pagination?.totalPages ?? 1;
  const hasFilters = Boolean(category || tag || search || status);

  return (
    <ClubAdminProvider>
      <StudentAppShell>
        <main className="min-h-screen bg-[#F8FAFC] dark:bg-[#070B14] text-[#0F172A] dark:text-[#F8FAFC] overflow-x-clip">
          {/* ================================================================
              HERO HEADER
          ================================================================ */}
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
                <FolderGit2 className="w-3.5 h-3.5 text-[#7AA2FF]" />
                NST PROJECTS // BUILT AT NST. SHARED WITH THE WORLD.
              </div>

              <div className="flex flex-col lg:flex-row lg:items-end justify-between gap-6">
                <div>
                  <h1 className="font-display font-extrabold text-3xl sm:text-5xl tracking-tight leading-[1.05] text-white mb-3">
                    Student <span className="text-[#7AA2FF]">Projects.</span>
                  </h1>
                  <p className="text-sm sm:text-base text-[#94A3B8] max-w-xl leading-relaxed">
                    Discover student software, mobile apps, AI systems, open-source tools, and engineering prototypes built across Newton School of Technology.
                  </p>
                </div>

                <div className="flex flex-wrap items-center gap-3 shrink-0">
                  <Link
                    href="/projects/submit"
                    className="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-[#2563EB] hover:bg-[#1D4ED8] text-white text-xs sm:text-sm font-semibold shadow-[0_8px_24px_rgba(37,99,235,0.4)] transition-all"
                  >
                    Submit a project <ArrowUpRight className="w-4 h-4" />
                  </Link>
                  <Link
                    href="/my/projects"
                    className="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-white/[0.06] hover:bg-white/[0.12] text-white text-xs sm:text-sm font-semibold border border-white/15 transition-all"
                  >
                    My projects
                  </Link>
                </div>
              </div>
            </div>
          </section>

          {/* ================================================================
              DISCOVERY & GRID
          ================================================================ */}
          <section className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
            <ProjectsDiscoveryBar
              currentView={view}
              currentCategory={category}
              currentTag={tag}
              currentStatus={status}
              currentSearch={search}
              currentTimeRange={timeRange}
              categories={categories}
            />

            {/* Results Meta Row */}
            <div className="flex flex-wrap items-center justify-between gap-3 pb-5 mb-8 border-b border-slate-200/80 dark:border-white/10">
              <div className="font-mono text-xs text-[#64748B] dark:text-[#94A3B8]">
                Showing <span className="font-bold text-[#0F172A] dark:text-white">{items.length}</span> of{' '}
                <span className="font-bold text-[#0F172A] dark:text-white">{total}</span> verified projects
                {category && (
                  <span>
                    {' '}
                    &middot; in <strong className="text-[#0057FF] dark:text-[#7AA2FF]">{category}</strong>
                  </span>
                )}
                {tag && (
                  <span>
                    {' '}
                    &middot; tagged <strong className="text-[#0057FF] dark:text-[#7AA2FF]">#{tag}</strong>
                  </span>
                )}
                {search && (
                  <span>
                    {' '}
                    &middot; query &ldquo;<strong className="text-[#0F172A] dark:text-white">{search}</strong>&rdquo;
                  </span>
                )}
              </div>

              {hasFilters && (
                <Link
                  href="/projects"
                  scroll={false}
                  className="text-xs font-semibold text-[#0057FF] dark:text-[#7AA2FF] hover:underline shrink-0"
                >
                  Clear all filters
                </Link>
              )}
            </div>

            {/* Projects Grid or Empty State */}
            {items.length > 0 ? (
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                {items.map((project: ProjectCardItem) => (
                  <ProjectCard key={project.id} project={project} />
                ))}
              </div>
            ) : (
              <div className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] p-12 text-center">
                <div className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#0057FF] dark:text-[#7AA2FF] mb-2">
                  DIRECTORY STATUS // 0 MATCHES
                </div>
                <h2 className="font-display font-bold text-xl sm:text-2xl text-[#0F172A] dark:text-white mb-2">
                  No projects found
                </h2>
                <p className="text-sm text-[#475467] dark:text-[#94A3B8] max-w-md mx-auto mb-6">
                  No published projects match your current filter criteria. Try adjusting your search or submitting your own project.
                </p>
                <div className="flex flex-wrap items-center justify-center gap-3">
                  {hasFilters && (
                    <Link
                      href="/projects"
                      scroll={false}
                      className="px-5 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-xs font-semibold text-[#0F172A] dark:text-white hover:bg-slate-50 dark:hover:bg-white/5 transition-colors"
                    >
                      Reset filters
                    </Link>
                  )}
                  <Link
                    href="/projects/submit"
                    className="inline-flex items-center gap-1.5 px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors"
                  >
                    Submit a project <ArrowUpRight className="w-3.5 h-3.5" />
                  </Link>
                </div>
              </div>
            )}

            {/* Pagination */}
            {totalPages > 1 && (
              <div className="mt-10 flex justify-center items-center gap-3 flex-wrap">
                {page > 1 && (
                  <Link
                    href={`/projects?page=${page - 1}${view ? `&view=${view}` : ''}${category ? `&category=${encodeURIComponent(category)}` : ''}${search ? `&search=${encodeURIComponent(search)}` : ''}`}
                    scroll={false}
                    className="inline-flex items-center gap-1 px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#111625] text-xs font-semibold text-[#0F172A] dark:text-white hover:border-[#0057FF]/40 transition-colors"
                  >
                    <ChevronLeft className="w-3.5 h-3.5" />
                    Previous
                  </Link>
                )}
                <span className="font-mono text-xs text-[#64748B] dark:text-[#94A3B8] px-2">
                  Page {page} of {totalPages}
                </span>
                {page < totalPages && (
                  <Link
                    href={`/projects?page=${page + 1}${view ? `&view=${view}` : ''}${category ? `&category=${encodeURIComponent(category)}` : ''}${search ? `&search=${encodeURIComponent(search)}` : ''}`}
                    scroll={false}
                    className="inline-flex items-center gap-1 px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#111625] text-xs font-semibold text-[#0F172A] dark:text-white hover:border-[#0057FF]/40 transition-colors"
                  >
                    Next
                    <ChevronRight className="w-3.5 h-3.5" />
                  </Link>
                )}
              </div>
            )}
          </section>
        </main>
      </StudentAppShell>
    </ClubAdminProvider>
  );
}
