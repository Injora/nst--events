import React from 'react';
import { Metadata } from 'next';
import Link from 'next/link';
import {
  Users,
  Search,
  ArrowUpRight,
  Award,
  FolderGit2,
  ChevronLeft,
  ChevronRight,
  Settings,
} from 'lucide-react';
import {
  studentsApi,
  StudentDirectoryResponse,
  PublicStudentCard,
  PublicStudentProfile,
} from '../../../lib/students-api';
import { StudentAppShell } from '../../../components/layout/StudentAppShell';
import { ClubAdminProvider } from '../../../components/layout/ClubAdminProvider';

interface PageProps {
  searchParams: Promise<{
    search?: string;
    program?: string;
    batch?: string;
    skill?: string;
    page?: string;
  }>;
}

export async function generateMetadata({ searchParams }: PageProps): Promise<Metadata> {
  const params = await searchParams;
  const siteUrl = process.env.NEXT_PUBLIC_APP_URL || 'https://events.nstsdc.org';
  const filterStr = params.skill
    ? ` Skilled in ${params.skill}`
    : params.program
      ? ` in ${params.program}`
      : '';

  return {
    title: `Student Directory — Newton School of Technology${filterStr}`,
    description:
      'Explore verified student portfolios, technical skills, projects, and official event achievements from Newton School of Technology.',
    alternates: {
      canonical: `${siteUrl}/students`,
    },
    openGraph: {
      title: 'NST Student Directory — Portfolios & Campus Talent',
      description: 'Discover software engineers, researchers, and campus innovators from NST.',
      url: `${siteUrl}/students`,
      siteName: 'NST Events',
      type: 'website',
      images: [
        {
          url: `${siteUrl}/icon.png`,
          width: 512,
          height: 512,
          alt: 'NST Student Directory',
        },
      ],
    },
    twitter: {
      card: 'summary_large_image',
      title: 'NST Student Directory — Newton School of Technology',
      description:
        'Browse verified student engineering portfolios, competition honors, and tech projects.',
    },
  };
}

const ROLE_PRIORITY: Record<string, number> = {
  CLUB_ADMIN: 4,
  CORE_MEMBER: 3,
  MEMBER: 2,
  FACULTY_MENTOR: 1,
};

function getStudentClubMeta(profile: PublicStudentProfile | undefined): {
  clubName: string;
  role: string;
} {
  if (profile?.clubs && profile.clubs.length > 0) {
    const sorted = [...profile.clubs].sort((a, b) => {
      const pA = ROLE_PRIORITY[a.role] || 0;
      const pB = ROLE_PRIORITY[b.role] || 0;
      return pB - pA;
    });
    const primary = sorted[0];
    return {
      clubName: primary.club_name || primary.clubName || 'Campus Club',
      role: primary.role || 'MEMBER',
    };
  }

  return {
    clubName: 'Newton School of Technology',
    role: 'STUDENT',
  };
}

function getRolePillClass(role: string): string {
  if (role === 'CLUB_ADMIN') {
    return 'bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/25';
  }
  if (role === 'CORE_MEMBER') {
    return 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/25';
  }
  if (role === 'MEMBER') {
    return 'bg-violet-50 text-violet-700 border-violet-200 dark:bg-violet-500/15 dark:text-violet-300 dark:border-violet-500/25';
  }
  return 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-white/10 dark:text-slate-300 dark:border-white/15';
}

export default async function StudentDirectoryPage({ searchParams }: PageProps) {
  const params = await searchParams;
  const search = params.search || '';
  const program = params.program || '';
  const batch = params.batch || '';
  const skill = params.skill || '';
  const page = Number(params.page) || 1;
  const limit = 12;

  let directoryData: StudentDirectoryResponse = {
    items: [],
    pagination: { total: 0, page: 1, limit: 12, totalPages: 1 },
    facets: { programs: [], batches: [], skills: [] },
  };

  try {
    directoryData = await studentsApi.getDirectory({
      search,
      program,
      batch,
      skill,
      page,
      limit,
    });
  } catch (err) {
    console.error('Failed to load student directory:', err);
  }

  const items = directoryData?.items ?? [];
  const pagination = directoryData?.pagination ?? { total: 0, page: 1, limit: 12, totalPages: 1 };
  const facets = directoryData?.facets ?? { programs: [], batches: [], skills: [] };

  const profileResults = await Promise.allSettled(
    items.map((item) => studentsApi.getPublicProfile(item.slug))
  );

  const profileMap = new Map<string, PublicStudentProfile>();
  profileResults.forEach((res) => {
    if (res.status === 'fulfilled' && res.value?.slug) {
      profileMap.set(res.value.slug, res.value);
    }
  });

  const hasFilters = Boolean(search || program || batch || skill);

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
                <Users className="w-3.5 h-3.5 text-[#7AA2FF]" />
                NST STUDENTS // VERIFIED TALENT &amp; PORTFOLIOS
              </div>

              <div className="flex flex-col lg:flex-row lg:items-end justify-between gap-6">
                <div>
                  <h1 className="font-display font-extrabold text-3xl sm:text-5xl tracking-tight leading-[1.05] text-white mb-3">
                    Student <span className="text-[#7AA2FF]">Directory.</span>
                  </h1>
                  <p className="text-sm sm:text-base text-[#94A3B8] max-w-xl leading-relaxed">
                    Discover verified engineers, creators, researchers, and campus club leaders across Newton School of Technology.
                  </p>
                </div>

                <div className="flex flex-wrap items-center gap-3 shrink-0">
                  <Link
                    href="/my/profile"
                    className="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-[#2563EB] hover:bg-[#1D4ED8] text-white text-xs sm:text-sm font-semibold shadow-[0_8px_24px_rgba(37,99,235,0.4)] transition-all"
                  >
                    <Settings className="w-4 h-4" />
                    Manage my profile
                  </Link>
                  <Link
                    href="/projects"
                    className="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-white/[0.06] hover:bg-white/[0.12] text-white text-xs sm:text-sm font-semibold border border-white/15 transition-all"
                  >
                    Explore projects <ArrowUpRight className="w-4 h-4" />
                  </Link>
                </div>
              </div>
            </div>
          </section>

          {/* ================================================================
              FILTERS & DIRECTORY GRID
          ================================================================ */}
          <section className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
            {/* Filter & Search Bar */}
            <form
              method="GET"
              action="/students"
              className="rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] p-4 shadow-[0_4px_20px_rgba(15,23,42,0.04)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.3)] mb-6"
            >
              <div className="flex flex-col lg:flex-row gap-3">
                <div className="relative flex-1 min-w-0">
                  <Search className="w-4 h-4 text-[#64748B] dark:text-[#94A3B8] absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                  <input
                    id="students-search-input"
                    type="search"
                    name="search"
                    defaultValue={search}
                    placeholder="Search by name, handle (@slug), or headline..."
                    aria-label="Search students"
                    className="w-full pl-10 pr-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50/70 dark:bg-white/[0.04] text-sm text-[#0F172A] dark:text-white placeholder:text-[#94A3B8] focus:outline-none focus:ring-2 focus:ring-[#0057FF]/40 focus:border-[#0057FF]"
                  />
                </div>

                <div className="flex flex-wrap items-center gap-2.5">
                  {facets?.programs && facets.programs.length > 0 && (
                    <select
                      id="students-program-filter"
                      name="program"
                      aria-label="Filter by program"
                      defaultValue={program}
                      className="rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50/70 dark:bg-white/[0.04] text-xs font-semibold text-[#0F172A] dark:text-white px-3.5 py-2.5 outline-none cursor-pointer focus:border-[#0057FF]"
                    >
                      <option value="" className="bg-white dark:bg-[#111625]">
                        All Programs
                      </option>
                      {facets.programs.map((p) => (
                        <option key={p} value={p} className="bg-white dark:bg-[#111625]">
                          {p}
                        </option>
                      ))}
                    </select>
                  )}

                  {facets?.batches && facets.batches.length > 0 && (
                    <select
                      id="students-batch-filter"
                      name="batch"
                      aria-label="Filter by batch"
                      defaultValue={batch}
                      className="rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50/70 dark:bg-white/[0.04] text-xs font-semibold text-[#0F172A] dark:text-white px-3.5 py-2.5 outline-none cursor-pointer focus:border-[#0057FF]"
                    >
                      <option value="" className="bg-white dark:bg-[#111625]">
                        All Batches
                      </option>
                      {facets.batches.map((b) => (
                        <option key={b} value={b} className="bg-white dark:bg-[#111625]">
                          Batch {b}
                        </option>
                      ))}
                    </select>
                  )}

                  {facets?.skills && facets.skills.length > 0 && (
                    <select
                      id="students-skill-filter"
                      name="skill"
                      aria-label="Filter by skill"
                      defaultValue={skill}
                      className="rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50/70 dark:bg-white/[0.04] text-xs font-semibold text-[#0F172A] dark:text-white px-3.5 py-2.5 outline-none cursor-pointer focus:border-[#0057FF]"
                    >
                      <option value="" className="bg-white dark:bg-[#111625]">
                        All Skills
                      </option>
                      {facets.skills.map((s) => (
                        <option key={s} value={s} className="bg-white dark:bg-[#111625]">
                          {s}
                        </option>
                      ))}
                    </select>
                  )}

                  <button
                    type="submit"
                    className="px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors cursor-pointer"
                  >
                    Filter
                  </button>
                </div>
              </div>
            </form>

            {/* Filter summary */}
            <div className="flex flex-wrap items-center justify-between gap-3 pb-5 mb-8 border-b border-slate-200/80 dark:border-white/10">
              <div className="font-mono text-xs text-[#64748B] dark:text-[#94A3B8]">
                Showing{' '}
                <span className="font-bold text-[#0F172A] dark:text-white">{items.length}</span> of{' '}
                <span className="font-bold text-[#0F172A] dark:text-white">{pagination.total}</span>{' '}
                verified students
                {search && (
                  <span>
                    {' '}
                    &middot; query &ldquo;
                    <strong className="text-[#0F172A] dark:text-white">{search}</strong>&rdquo;
                  </span>
                )}
                {program && (
                  <span>
                    {' '}
                    &middot;{' '}
                    <strong className="text-[#0057FF] dark:text-[#7AA2FF]">{program}</strong>
                  </span>
                )}
                {batch && (
                  <span>
                    {' '}
                    &middot; Batch{' '}
                    <strong className="text-[#0057FF] dark:text-[#7AA2FF]">{batch}</strong>
                  </span>
                )}
                {skill && (
                  <span>
                    {' '}
                    &middot; <strong className="text-emerald-600 dark:text-emerald-400">#{skill}</strong>
                  </span>
                )}
              </div>

              {hasFilters && (
                <Link
                  href="/students"
                  className="text-xs font-semibold text-[#0057FF] dark:text-[#7AA2FF] hover:underline"
                >
                  Clear all filters
                </Link>
              )}
            </div>

            {/* Cards Grid */}
            {items.length === 0 ? (
              <div className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] p-12 text-center">
                <div className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#0057FF] dark:text-[#7AA2FF] mb-2">
                  ZERO MATCHES FOUND
                </div>
                <h2 className="font-display font-bold text-xl sm:text-2xl text-[#0F172A] dark:text-white mb-2">
                  No students matched your search criteria
                </h2>
                <p className="text-sm text-[#475467] dark:text-[#94A3B8] max-w-md mx-auto mb-6">
                  Try adjusting your filters, clearing your search query, or checking back as more students make their portfolios public.
                </p>
                <Link
                  href="/students"
                  className="inline-flex items-center px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors"
                >
                  Reset filters
                </Link>
              </div>
            ) : (
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                {items.map((student: PublicStudentCard) => {
                  const profile = profileMap.get(student.slug);
                  const clubMeta = getStudentClubMeta(profile);
                  const initials = student.fullName
                    ? student.fullName
                        .split(' ')
                        .map((n: string) => n[0])
                        .join('')
                        .slice(0, 2)
                        .toUpperCase()
                    : student.slug.slice(0, 2).toUpperCase();

                  const intro =
                    profile?.headline?.trim() ||
                    student.headline?.trim() ||
                    profile?.bio?.trim() ||
                    student.bio?.trim() ||
                    null;

                  const skills =
                    profile?.skills && profile.skills.length > 0
                      ? profile.skills
                      : student.skills || [];

                  const projectsCount =
                    profile?.projects !== undefined
                      ? profile.projects.length
                      : student.projectsCount;

                  const achievementsCount =
                    profile?.achievements !== undefined
                      ? profile.achievements.length
                      : student.achievementsCount;

                  return (
                    <Link
                      key={student.id}
                      href={`/students/${student.slug}`}
                      className="group flex flex-col justify-between rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] p-5 shadow-[0_4px_20px_rgba(15,23,42,0.05)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.35)] hover:shadow-[0_16px_38px_rgba(15,23,42,0.12)] dark:hover:shadow-[0_16px_38px_rgba(0,87,255,0.16)] hover:border-[#0057FF]/35 dark:hover:border-[#7AA2FF]/40 hover:-translate-y-1 transition-all duration-300"
                    >
                      <div>
                        {/* Top Club & Role Row */}
                        <div className="flex items-center justify-between gap-2 pb-3 mb-4 border-b border-slate-100 dark:border-white/10">
                          <span
                            className="font-mono text-[10px] font-bold tracking-wider uppercase text-[#0057FF] dark:text-[#7AA2FF] truncate"
                            title={clubMeta.clubName}
                          >
                            {clubMeta.clubName}
                          </span>
                          <span
                            className={`px-2 py-0.5 rounded-full text-[10px] font-semibold border shrink-0 ${getRolePillClass(
                              clubMeta.role
                            )}`}
                          >
                            {clubMeta.role}
                          </span>
                        </div>

                        {/* Identity Row */}
                        <div className="flex items-center gap-3.5 mb-3.5">
                          <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-[#2563EB] to-[#0047FF] text-white font-display font-bold text-base flex items-center justify-center overflow-hidden shrink-0">
                            {student.avatarUrl ? (
                              /* eslint-disable-next-line @next/next/no-img-element */
                              <img
                                src={student.avatarUrl}
                                alt={student.fullName}
                                className="w-full h-full object-cover"
                              />
                            ) : (
                              initials
                            )}
                          </div>
                          <div className="min-w-0 flex-1">
                            <h2
                              className="font-display font-bold text-base text-[#0F172A] dark:text-white truncate group-hover:text-[#0057FF] dark:group-hover:text-[#93B4FF] transition-colors"
                              title={student.fullName}
                            >
                              {student.fullName}
                            </h2>
                            <div className="font-mono text-xs text-[#64748B] dark:text-[#94A3B8] truncate">
                              @{student.slug}
                            </div>
                          </div>
                        </div>

                        {/* Intro */}
                        {intro && (
                          <p
                            className="text-[13px] text-[#475467] dark:text-[#94A3B8] leading-relaxed line-clamp-2 mb-3.5"
                            title={intro}
                          >
                            {intro}
                          </p>
                        )}

                        {/* Skills */}
                        {skills && skills.length > 0 && (
                          <div className="flex flex-wrap items-center gap-1.5 mb-4">
                            {skills.slice(0, 4).map((sk: string) => (
                              <span
                                key={sk}
                                className="px-2 py-0.5 rounded-md bg-slate-100 dark:bg-white/[0.06] text-[#334155] dark:text-[#CBD5E1] font-mono text-[10px] font-medium"
                              >
                                #{sk}
                              </span>
                            ))}
                            {skills.length > 4 && (
                              <span className="font-mono text-[10px] font-medium text-[#64748B] dark:text-[#94A3B8]">
                                +{skills.length - 4}
                              </span>
                            )}
                          </div>
                        )}
                      </div>

                      {/* Footer */}
                      <div className="pt-3.5 border-t border-slate-100 dark:border-white/10 flex items-center justify-between gap-3 text-xs">
                        <div className="flex items-center gap-3 font-mono text-[11px] font-semibold text-[#64748B] dark:text-[#94A3B8]">
                          <span className="inline-flex items-center gap-1">
                            <FolderGit2 className="w-3.5 h-3.5 text-[#0057FF] dark:text-[#7AA2FF]" />
                            {projectsCount}
                          </span>
                          <span className="inline-flex items-center gap-1">
                            <Award
                              className={`w-3.5 h-3.5 ${
                                achievementsCount > 0
                                  ? 'text-amber-500'
                                  : 'text-[#64748B] dark:text-[#94A3B8]'
                              }`}
                            />
                            {achievementsCount}
                          </span>
                        </div>

                        <span className="inline-flex items-center gap-1 font-semibold text-[#0057FF] dark:text-[#93B4FF] group-hover:underline">
                          View profile <ArrowUpRight className="w-3.5 h-3.5" />
                        </span>
                      </div>
                    </Link>
                  );
                })}
              </div>
            )}

            {/* Pagination */}
            {pagination.totalPages > 1 && (
              <div className="mt-10 flex justify-center items-center gap-3 flex-wrap">
                {page > 1 ? (
                  <Link
                    href={`/students?${new URLSearchParams({
                      ...(search && { search }),
                      ...(program && { program }),
                      ...(batch && { batch }),
                      ...(skill && { skill }),
                      page: String(page - 1),
                    }).toString()}`}
                    className="inline-flex items-center gap-1 px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#111625] text-xs font-semibold text-[#0F172A] dark:text-white hover:border-[#0057FF]/40 transition-colors"
                  >
                    <ChevronLeft className="w-3.5 h-3.5" />
                    Previous
                  </Link>
                ) : (
                  <span className="inline-flex items-center gap-1 px-4 py-2 rounded-xl border border-slate-200 dark:border-white/10 text-xs font-semibold text-[#94A3B8] opacity-50 cursor-not-allowed">
                    <ChevronLeft className="w-3.5 h-3.5" />
                    Previous
                  </span>
                )}
                <span className="font-mono text-xs text-[#64748B] dark:text-[#94A3B8] px-2">
                  Page {page} of {pagination.totalPages}
                </span>
                {page < pagination.totalPages ? (
                  <Link
                    href={`/students?${new URLSearchParams({
                      ...(search && { search }),
                      ...(program && { program }),
                      ...(batch && { batch }),
                      ...(skill && { skill }),
                      page: String(page + 1),
                    }).toString()}`}
                    className="inline-flex items-center gap-1 px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#111625] text-xs font-semibold text-[#0F172A] dark:text-white hover:border-[#0057FF]/40 transition-colors"
                  >
                    Next
                    <ChevronRight className="w-3.5 h-3.5" />
                  </Link>
                ) : (
                  <span className="inline-flex items-center gap-1 px-4 py-2 rounded-xl border border-slate-200 dark:border-white/10 text-xs font-semibold text-[#94A3B8] opacity-50 cursor-not-allowed">
                    Next
                    <ChevronRight className="w-3.5 h-3.5" />
                  </span>
                )}
              </div>
            )}
          </section>
        </main>
      </StudentAppShell>
    </ClubAdminProvider>
  );
}
