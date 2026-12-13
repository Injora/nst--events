import React from 'react';
import { Metadata } from 'next';
import Link from 'next/link';
import { notFound, redirect } from 'next/navigation';
import {
  ArrowLeft,
  ExternalLink,
  Globe,
  Award,
  GraduationCap,
  Calendar,
  Building2,
  Code2,
  Users,
  FolderGit2,
  ShieldCheck,
  Terminal,
  ArrowUpRight,
} from 'lucide-react';
import { studentsApi, PublicStudentProfile } from '../../../../lib/students-api';
import { StudentAppShell } from '../../../../components/layout/StudentAppShell';
import { ClubAdminProvider } from '../../../../components/layout/ClubAdminProvider';
import { StudentDossierOwnerBanner } from '../../../../components/student/StudentDossierOwnerBanner';
import { ProjectCoverBanner } from '../../../../components/projects/ProjectCoverBanner';

interface PageProps {
  params: Promise<{
    slug: string;
  }>;
}

export async function generateMetadata({ params }: PageProps): Promise<Metadata> {
  const { slug } = await params;
  const siteUrl = process.env.NEXT_PUBLIC_APP_URL || 'https://events.nstsdc.org';

  try {
    const student = await studentsApi.getPublicProfile(slug);
    if (student.redirect && student.canonical_slug) {
      return {
        title: `Redirecting to @${student.canonical_slug}`,
      };
    }

    const displayName = student.fullName || `@${student.slug}`;
    const title = `${displayName} — NST Student Portfolio`;
    const description =
      student.bio ||
      student.headline ||
      `Explore ${displayName}'s verified projects, technical skills, and official event honors at Newton School of Technology.`;

    return {
      title,
      description,
      alternates: {
        canonical: `${siteUrl}/students/${student.slug}`,
      },
      robots: student.isMinimal
        ? { index: false, follow: true }
        : { index: true, follow: true },
      openGraph: {
        title,
        description,
        url: `${siteUrl}/students/${student.slug}`,
        siteName: 'NST Events & Portfolios',
        type: 'profile',
        images: student.avatarUrl
          ? [{ url: student.avatarUrl, alt: displayName }]
          : [{ url: `${siteUrl}/icon.png`, width: 512, height: 512, alt: displayName }],
      },
      twitter: {
        card: 'summary',
        title,
        description,
      },
    };
  } catch {
    return {
      title: 'Student Profile — NST Events',
    };
  }
}

export default async function StudentProfilePage({ params }: PageProps) {
  const { slug } = await params;

  let student: PublicStudentProfile;
  try {
    student = await studentsApi.getPublicProfile(slug);
  } catch {
    notFound();
  }

  // Handle canonical historical slug redirects (301)
  if (student.redirect && student.canonical_slug) {
    redirect(`/students/${student.canonical_slug}`);
  }

  const displayName = student.fullName || `@${student.slug}`;
  const initials = (
    student.fullName
      ? student.fullName
          .split(' ')
          .map((n) => n[0])
          .join('')
      : student.slug
  )
    .slice(0, 2)
    .toUpperCase();

  // Structured JSON-LD representation (Person)
  const siteUrl = process.env.NEXT_PUBLIC_APP_URL || 'https://events.nstsdc.org';
  const jsonLd = {
    '@context': 'https://schema.org',
    '@type': 'Person',
    name: displayName,
    identifier: student.slug,
    url: `${siteUrl}/students/${student.slug}`,
    ...(student.headline && { jobTitle: student.headline }),
    ...(student.bio && { description: student.bio }),
    ...(student.avatarUrl && { image: student.avatarUrl }),
    ...(student.externalLinks && {
      sameAs: Object.values(student.externalLinks).filter(Boolean),
    }),
  };

  const hasExternalLinks =
    student.externalLinks && Object.values(student.externalLinks).some(Boolean);

  return (
    <ClubAdminProvider>
      <StudentAppShell>
        <div className="w-full min-h-screen bg-[#F8FAFC] dark:bg-[#070B14] text-slate-900 dark:text-slate-50 relative overflow-x-hidden selection:bg-[#0057FF] selection:text-white">
          <script
            type="application/ld+json"
            dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd).replace(/</g, '\\u003c') }}
          />

          <main className="relative z-10 max-w-6xl mx-auto px-4 sm:px-6 py-8 sm:py-10">
            {/* Top Owner / Share Controls Banner */}
            <StudentDossierOwnerBanner slug={student.slug} />

            {/* Breadcrumb Navigation & Status */}
            <div className="flex flex-wrap items-center justify-between gap-3 pb-4 mb-6 border-b border-slate-200 dark:border-white/10">
              <Link
                href="/students"
                className="inline-flex items-center gap-2 text-slate-600 dark:text-slate-400 hover:text-[#0057FF] dark:hover:text-blue-400 text-sm font-semibold transition-colors"
              >
                <ArrowLeft className="w-4 h-4" />
                <span>Student directory</span>
              </Link>

              <div className="flex items-center gap-2.5 text-xs font-mono text-slate-500 dark:text-slate-400">
                <span>@{student.slug}</span>
                <span>·</span>
                <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 dark:bg-emerald-500/15 border border-emerald-200 dark:border-emerald-500/30 px-2.5 py-0.5 text-emerald-700 dark:text-emerald-300 font-semibold">
                  <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 inline-block" />
                  Verified
                </span>
              </div>
            </div>

            {/* 1. STUDENT IDENTITY HERO */}
            <section className="relative overflow-hidden rounded-3xl border border-white/10 bg-gradient-to-br from-[#080D1A] via-[#0E162B] to-[#132042] p-6 sm:p-10 mb-10 shadow-xl text-white">
              <div className="pointer-events-none absolute -right-16 -top-16 h-64 w-64 rounded-full bg-[#0057FF]/20 blur-3xl" />

              <div className="relative flex flex-col md:flex-row gap-6 sm:gap-8 items-start">
                {/* Rounded Avatar with Verified Badge */}
                <div className="relative shrink-0">
                  <div className="w-24 h-24 sm:w-32 sm:h-32 rounded-2xl border border-white/20 bg-gradient-to-br from-[#0057FF] to-[#2563EB] flex items-center justify-center text-white font-extrabold text-3xl sm:text-4xl shadow-lg overflow-hidden">
                    {student.avatarUrl ? (
                      <img
                        src={student.avatarUrl}
                        alt={displayName}
                        className="w-full h-full object-cover"
                      />
                    ) : (
                      initials
                    )}
                  </div>
                  <div
                    title="Verified Institutional Scholar"
                    className="absolute -bottom-2 -right-2 rounded-full bg-emerald-500 text-slate-950 font-mono text-[10px] font-bold px-2.5 py-0.5 border-2 border-[#0E162B] shadow"
                  >
                    Verified
                  </div>
                </div>

                {/* Identity Information */}
                <div className="flex-1 min-w-0">
                  <div className="flex flex-wrap items-center gap-2.5 mb-2.5">
                    <span className="inline-flex items-center gap-1.5 rounded-full bg-blue-500/20 border border-blue-400/30 px-3 py-1 text-xs font-semibold text-blue-200">
                      <ShieldCheck className="w-3.5 h-3.5" />
                      <span>Institutional Scholar</span>
                    </span>
                    <span className="font-mono text-xs font-semibold text-slate-300">
                      @{student.slug}
                    </span>
                  </div>

                  <h1
                    className="text-3xl sm:text-5xl font-extrabold tracking-tight text-white leading-tight"
                    style={{ fontFamily: 'var(--font-display)' }}
                  >
                    {displayName}
                  </h1>

                  {/* Academic Credentials Badges */}
                  <div className="flex flex-wrap items-center gap-2 mt-4">
                    {student.program && (
                      <span className="inline-flex items-center gap-1.5 rounded-full bg-white/10 border border-white/15 px-3 py-1 text-xs font-medium text-slate-100">
                        <GraduationCap className="w-3.5 h-3.5 text-blue-300" />
                        <span>{student.program}</span>
                      </span>
                    )}
                    {student.batch && (
                      <span className="inline-flex items-center gap-1.5 rounded-full bg-white/10 border border-white/15 px-3 py-1 text-xs font-medium text-slate-100">
                        <Calendar className="w-3.5 h-3.5 text-emerald-300" />
                        <span>Batch {student.batch}</span>
                      </span>
                    )}
                    {student.campus && (
                      <span className="inline-flex items-center gap-1.5 rounded-full bg-white/10 border border-white/15 px-3 py-1 text-xs font-medium text-slate-100">
                        <Building2 className="w-3.5 h-3.5 text-amber-300" />
                        <span>{student.campus}</span>
                      </span>
                    )}
                  </div>

                  {/* Headline */}
                  {student.headline && (
                    <p className="mt-4 text-sm sm:text-base font-medium text-blue-200 leading-snug">
                      {student.headline}
                    </p>
                  )}

                  {/* Biography */}
                  {student.bio && (
                    <div className="mt-3.5 border-l-2 border-[#0057FF] pl-4">
                      <p className="text-sm text-slate-300 leading-relaxed max-w-3xl whitespace-pre-line">
                        {student.bio}
                      </p>
                    </div>
                  )}

                  {/* External Portfolio & Social Links */}
                  {hasExternalLinks && (
                    <div className="flex flex-wrap items-center gap-2.5 mt-5 pt-5 border-t border-white/10">
                      {student.externalLinks.github && (
                        <a
                          href={student.externalLinks.github}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="inline-flex items-center gap-2 rounded-xl border border-white/15 bg-white/10 px-3.5 py-2 text-xs font-semibold text-white hover:bg-white/20 transition-colors no-underline"
                        >
                          <svg className="w-3.5 h-3.5 fill-current" viewBox="0 0 24 24">
                            <path d="M12 0C5.37 0 0 5.37 0 12c0 5.31 3.435 9.795 8.205 11.385.6.105.825-.255.825-.57 0-.285-.015-1.23-.015-2.235-3.015.555-3.795-.735-4.035-1.41-.135-.345-.72-1.41-1.23-1.695-.42-.225-1.02-.78-.015-.795.945-.015 1.62.87 1.845 1.23 1.08 1.815 2.805 1.305 3.495.99.105-.78.42-1.305.765-1.605-2.67-.3-5.46-1.335-5.46-5.925 0-1.305.465-2.385 1.23-3.225-.12-.3-.54-1.53.12-3.18 0 0 1.005-.315 3.3 1.23.96-.27 1.98-.405 3-.405s2.04.135 3 .405c2.295-1.56 3.3-1.23 3.3-1.23.66 1.65.24 2.88.12 3.18.765.84 1.23 1.905 1.23 3.225 0 4.605-2.805 5.625-5.475 5.925.435.375.81 1.095.81 2.22 0 1.605-.015 2.895-.015 3.3 0 .315.225.69.825.57A12.02 12.02 0 0024 12c0-6.63-5.37-12-12-12z" />
                          </svg>
                          <span>GitHub</span>
                          <ArrowUpRight className="w-3.5 h-3.5 opacity-70" />
                        </a>
                      )}
                      {student.externalLinks.linkedin && (
                        <a
                          href={student.externalLinks.linkedin}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="inline-flex items-center gap-2 rounded-xl border border-white/15 bg-white/10 px-3.5 py-2 text-xs font-semibold text-white hover:bg-white/20 transition-colors no-underline"
                        >
                          <svg className="w-3.5 h-3.5 fill-current text-blue-300" viewBox="0 0 24 24">
                            <path d="M19 0h-14c-2.761 0-5 2.239-5 5v14c0 2.761 2.239 5 5 5h14c2.762 0 5-2.239 5-5v-14c0-2.761-2.238-5-5-5zm-11 19h-3v-11h3v11zm-1.5-12.268c-.966 0-1.75-.79-1.75-1.764s.784-1.764 1.75-1.764 1.75.79 1.75 1.764-.783 1.764-1.75 1.764zm13.5 12.268h-3v-5.604c0-3.368-4-3.113-4 0v5.604h-3v-11h3v1.765c1.396-2.586 7-2.777 7 2.476v6.759z" />
                          </svg>
                          <span>LinkedIn</span>
                          <ArrowUpRight className="w-3.5 h-3.5 opacity-70" />
                        </a>
                      )}
                      {student.externalLinks.portfolio && (
                        <a
                          href={student.externalLinks.portfolio}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="inline-flex items-center gap-2 rounded-xl border border-white/15 bg-white/10 px-3.5 py-2 text-xs font-semibold text-white hover:bg-white/20 transition-colors no-underline"
                        >
                          <Globe className="w-3.5 h-3.5 text-emerald-300" />
                          <span>Portfolio</span>
                          <ArrowUpRight className="w-3.5 h-3.5 opacity-70" />
                        </a>
                      )}
                      {student.externalLinks.other && (
                        <a
                          href={student.externalLinks.other}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="inline-flex items-center gap-2 rounded-xl border border-white/15 bg-white/10 px-3.5 py-2 text-xs font-semibold text-white hover:bg-white/20 transition-colors no-underline"
                        >
                          <ExternalLink className="w-3.5 h-3.5 text-amber-300" />
                          <span>Website</span>
                          <ArrowUpRight className="w-3.5 h-3.5 opacity-70" />
                        </a>
                      )}
                    </div>
                  )}
                </div>
              </div>
            </section>

            {/* 2. FEATURED PROJECTS */}
            {!student.isMinimal && (
              <section className="mb-10">
                <div className="flex items-center justify-between pb-3 mb-6 border-b border-slate-200 dark:border-white/10">
                  <div className="flex items-center gap-2.5">
                    <span className="flex h-8 w-8 items-center justify-center rounded-xl bg-blue-50 dark:bg-blue-500/15 text-[#0057FF] dark:text-blue-400">
                      <FolderGit2 className="w-4 h-4" />
                    </span>
                    <h2
                      className="text-xl sm:text-2xl font-extrabold tracking-tight text-slate-900 dark:text-white"
                      style={{ fontFamily: 'var(--font-display)' }}
                    >
                      Selected NST Projects
                    </h2>
                  </div>
                  <span className="font-mono text-xs font-semibold text-slate-500 dark:text-slate-400">
                    {student.projects?.length || 0} published
                  </span>
                </div>

                {student.projects && student.projects.length > 0 ? (
                  <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                    {student.projects.map((proj) => (
                      <Link
                        key={proj.id}
                        href={`/projects/${proj.slug}`}
                        className="group rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] shadow-sm hover:shadow-md hover:-translate-y-0.5 transition-all flex flex-col justify-between overflow-hidden text-inherit no-underline"
                      >
                        <div>
                          <div className="relative border-b border-slate-100 dark:border-white/10">
                            <ProjectCoverBanner
                              coverImageUrl={proj.cover_image_url}
                              title={proj.title}
                              category={proj.category}
                              tags={proj.tags}
                              size="sm"
                            />
                            {proj.featured && (
                              <div className="absolute top-3 right-3 px-2.5 py-1 rounded-full font-mono text-[10px] font-bold uppercase bg-amber-400 text-slate-950 shadow-sm">
                                ★ Pinned
                              </div>
                            )}
                          </div>

                          <div className="p-5">
                            <div className="flex items-center justify-between gap-2 mb-2.5">
                              <span className="text-[11px] font-semibold px-2.5 py-0.5 rounded-full bg-slate-100 dark:bg-white/10 text-slate-700 dark:text-slate-200">
                                {proj.category}
                              </span>
                              <span className="text-[11px] font-mono text-[#0057FF] dark:text-blue-400 font-semibold">
                                {proj.is_owner ? 'Project Lead' : proj.role}
                              </span>
                            </div>

                            <h3 className="text-base font-bold text-slate-900 dark:text-white group-hover:text-[#0057FF] dark:group-hover:text-blue-400 transition-colors line-clamp-1">
                              {proj.title}
                            </h3>

                            {proj.tagline && (
                              <p className="mt-1.5 text-xs text-slate-600 dark:text-slate-400 line-clamp-2 leading-relaxed">
                                {proj.tagline}
                              </p>
                            )}

                            {proj.tags && proj.tags.length > 0 && (
                              <div className="flex flex-wrap gap-1.5 mt-3.5 pt-3 border-t border-slate-100 dark:border-white/10">
                                {proj.tags.slice(0, 3).map((tag) => (
                                  <span
                                    key={tag}
                                    className="text-[11px] font-mono font-medium text-slate-600 dark:text-slate-300 bg-slate-100 dark:bg-white/5 px-2.5 py-0.5 rounded-full"
                                  >
                                    #{tag}
                                  </span>
                                ))}
                              </div>
                            )}
                          </div>
                        </div>

                        <div className="px-5 py-3 bg-slate-50 dark:bg-white/[0.03] border-t border-slate-100 dark:border-white/10 flex items-center justify-between text-xs font-semibold text-slate-600 dark:text-slate-300">
                          <span>View case study</span>
                          <ArrowUpRight className="w-4 h-4 text-[#0057FF] dark:text-blue-400 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 transition-transform" />
                        </div>
                      </Link>
                    ))}
                  </div>
                ) : (
                  <div className="rounded-2xl border border-dashed border-slate-300 dark:border-white/15 p-8 sm:p-12 text-center bg-white/60 dark:bg-[#111625]/60">
                    <Terminal className="w-8 h-8 text-slate-400 dark:text-slate-500 mx-auto mb-3" />
                    <h3 className="text-sm font-bold text-slate-900 dark:text-white mb-1">
                      No public projects published
                    </h3>
                    <p className="text-xs text-slate-600 dark:text-slate-400 max-w-md mx-auto leading-relaxed">
                      This scholar has not yet linked any public projects to their campus dossier. Once published, technical artifacts will appear here.
                    </p>
                  </div>
                )}
              </section>
            )}

            {/* 3. VERIFIED HONORS & ACHIEVEMENTS */}
            {!student.isMinimal && (
              <section className="mb-10">
                <div className="flex items-center justify-between pb-3 mb-6 border-b border-slate-200 dark:border-white/10">
                  <div className="flex items-center gap-2.5">
                    <span className="flex h-8 w-8 items-center justify-center rounded-xl bg-amber-50 dark:bg-amber-500/15 text-amber-600 dark:text-amber-400">
                      <Award className="w-4 h-4" />
                    </span>
                    <h2
                      className="text-xl sm:text-2xl font-extrabold tracking-tight text-slate-900 dark:text-white"
                      style={{ fontFamily: 'var(--font-display)' }}
                    >
                      Official Event Honors
                    </h2>
                  </div>
                  <span className="font-mono text-xs font-semibold text-amber-600 dark:text-amber-400">
                    Authoritative ledger
                  </span>
                </div>

                {student.achievements && student.achievements.length > 0 ? (
                  <div className="space-y-3">
                    {student.achievements.map((ach) => (
                      <div
                        key={ach.id}
                        className="rounded-2xl border border-amber-200 dark:border-amber-500/25 bg-white dark:bg-[#111625] p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4 shadow-sm"
                      >
                        <div className="flex items-start gap-3.5">
                          <div className="p-2.5 rounded-xl bg-amber-50 dark:bg-amber-500/15 text-amber-600 dark:text-amber-400 shrink-0">
                            <Award className="w-5 h-5" />
                          </div>
                          <div>
                            <div className="flex flex-wrap items-center gap-2 mb-1">
                              <span className="px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-amber-100 dark:bg-amber-500/20 text-amber-800 dark:text-amber-300">
                                {ach.placement ? `${ach.placement} Place` : 'Award'}
                              </span>
                              <h3 className="text-sm sm:text-base font-bold text-slate-900 dark:text-white">
                                {ach.award_name}
                              </h3>
                            </div>
                            <div className="text-xs text-slate-600 dark:text-slate-400 flex flex-wrap items-center gap-2">
                              <Link
                                href={`/event/${ach.event.slug}/results`}
                                className="text-[#0057FF] dark:text-blue-400 hover:underline inline-flex items-center gap-1 font-semibold"
                              >
                                <span>{ach.event.title}</span>
                                <ExternalLink className="w-3 h-3" />
                              </Link>
                              <span>·</span>
                              <span>{new Date(ach.awarded_at).toLocaleDateString()}</span>
                            </div>
                          </div>
                        </div>

                        {ach.certificate_url && (
                          <a
                            href={ach.certificate_url}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="inline-flex items-center gap-2 rounded-xl border border-amber-300 dark:border-amber-500/35 bg-amber-50 dark:bg-amber-500/10 px-3.5 py-2 text-xs font-semibold text-amber-800 dark:text-amber-300 hover:bg-amber-100 dark:hover:bg-amber-500/20 transition-colors shrink-0 no-underline"
                          >
                            <span>Verified credential</span>
                            <ExternalLink className="w-3.5 h-3.5" />
                          </a>
                        )}
                      </div>
                    ))}
                  </div>
                ) : (
                  <div className="rounded-2xl border border-dashed border-slate-300 dark:border-white/15 p-8 sm:p-12 text-center bg-white/60 dark:bg-[#111625]/60">
                    <Award className="w-8 h-8 text-slate-400 dark:text-slate-500 mx-auto mb-3" />
                    <h3 className="text-sm font-bold text-slate-900 dark:text-white mb-1">
                      No event honors recorded
                    </h3>
                    <p className="text-xs text-slate-600 dark:text-slate-400 max-w-md mx-auto leading-relaxed">
                      Authoritative competition placements, certifications, and awards verified by campus faculty will appear here.
                    </p>
                  </div>
                )}
              </section>
            )}

            {/* 4. TECHNICAL SKILLS & SPECIALIZATIONS */}
            {student.skills && student.skills.length > 0 && (
              <section className="mb-10 rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] p-6 sm:p-8 shadow-sm">
                <div className="flex items-center justify-between pb-3 mb-5 border-b border-slate-100 dark:border-white/10">
                  <div className="flex items-center gap-2.5">
                    <span className="flex h-8 w-8 items-center justify-center rounded-xl bg-emerald-50 dark:bg-emerald-500/15 text-emerald-600 dark:text-emerald-400">
                      <Code2 className="w-4 h-4" />
                    </span>
                    <h2
                      className="text-xl sm:text-2xl font-extrabold tracking-tight text-slate-900 dark:text-white"
                      style={{ fontFamily: 'var(--font-display)' }}
                    >
                      Technical Skills & Specializations
                    </h2>
                  </div>
                  <span className="font-mono text-xs font-semibold text-slate-500 dark:text-slate-400">
                    {student.skills.length} tags
                  </span>
                </div>

                <div className="flex flex-wrap gap-2">
                  {student.skills.map((skill) => (
                    <span
                      key={skill}
                      className="px-3.5 py-1.5 rounded-full font-mono text-xs font-semibold bg-blue-50 dark:bg-blue-500/15 text-[#0057FF] dark:text-blue-300 border border-blue-200 dark:border-blue-500/30"
                    >
                      #{skill}
                    </span>
                  ))}
                </div>

                {student.interests && student.interests.length > 0 && (
                  <div className="mt-6 pt-5 border-t border-slate-100 dark:border-white/10">
                    <p className="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400 mb-3">
                      Research & Domain Interests
                    </p>
                    <div className="flex flex-wrap gap-2">
                      {student.interests.map((interest) => (
                        <span
                          key={interest}
                          className="px-3 py-1 rounded-full font-mono text-xs font-medium text-slate-700 dark:text-slate-200 bg-slate-100 dark:bg-white/5 border border-slate-200 dark:border-white/10"
                        >
                          #{interest}
                        </span>
                      ))}
                    </div>
                  </div>
                )}
              </section>
            )}

            {/* 5. CLUBS & CAMPUS LEADERSHIP */}
            {!student.isMinimal && (
              <section className="mb-10">
                <div className="flex items-center justify-between pb-3 mb-6 border-b border-slate-200 dark:border-white/10">
                  <div className="flex items-center gap-2.5">
                    <span className="flex h-8 w-8 items-center justify-center rounded-xl bg-purple-50 dark:bg-purple-500/15 text-purple-600 dark:text-purple-400">
                      <Users className="w-4 h-4" />
                    </span>
                    <h2
                      className="text-xl sm:text-2xl font-extrabold tracking-tight text-slate-900 dark:text-white"
                      style={{ fontFamily: 'var(--font-display)' }}
                    >
                      Clubs & Campus Leadership
                    </h2>
                  </div>
                  <span className="font-mono text-xs font-semibold text-purple-600 dark:text-purple-400">
                    Chapter roles
                  </span>
                </div>

                {student.clubs && student.clubs.length > 0 ? (
                  <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-5">
                    {student.clubs.map((c) => (
                      <div
                        key={c.id}
                        className="rounded-2xl p-5 border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] shadow-sm hover:shadow-md transition-all"
                      >
                        <div className="inline-block rounded-full bg-purple-50 dark:bg-purple-500/15 border border-purple-200 dark:border-purple-500/30 px-2.5 py-0.5 font-mono text-[11px] text-purple-700 dark:text-purple-300 font-semibold uppercase tracking-wide mb-2">
                          {c.role.replace('_', ' ')}
                        </div>
                        <h3 className="text-base font-bold text-slate-900 dark:text-white">
                          {c.club_name}
                        </h3>
                        <p className="font-mono text-xs text-slate-500 dark:text-slate-400 mt-1.5">
                          Active since {new Date(c.joined_at).getFullYear()}
                        </p>
                      </div>
                    ))}
                  </div>
                ) : (
                  <div className="rounded-2xl border border-dashed border-slate-300 dark:border-white/15 p-8 sm:p-12 text-center bg-white/60 dark:bg-[#111625]/60">
                    <Users className="w-8 h-8 text-slate-400 dark:text-slate-500 mx-auto mb-3" />
                    <h3 className="text-sm font-bold text-slate-900 dark:text-white mb-1">
                      No campus roles listed
                    </h3>
                    <p className="text-xs text-slate-600 dark:text-slate-400 max-w-md mx-auto leading-relaxed">
                      Verified roles and memberships in accredited technical chapters and cultural societies will display here.
                    </p>
                  </div>
                )}
              </section>
            )}

            {/* 6. MINIMAL STATE */}
            {student.isMinimal && (
              <div className="rounded-2xl border border-slate-200 dark:border-white/10 p-8 sm:p-12 text-center bg-white dark:bg-[#111625] shadow-sm">
                <ShieldCheck className="w-10 h-10 text-[#0057FF] dark:text-blue-400 mx-auto mb-3" />
                <h3 className="text-lg font-bold text-slate-900 dark:text-white mb-2">
                  Restricted Dossier — Privacy Filter Active
                </h3>
                <p className="text-xs text-slate-600 dark:text-slate-400 max-w-md mx-auto leading-relaxed">
                  Detailed showcase sections, project registries, and competition records are currently masked in accordance with this scholar&apos;s privacy configuration.
                </p>
              </div>
            )}
          </main>
        </div>
      </StudentAppShell>
    </ClubAdminProvider>
  );
}
