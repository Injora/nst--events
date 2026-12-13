import React from 'react';
import type { Metadata } from 'next';
import Link from 'next/link';
import dayjs from 'dayjs';
import { API_BASE_URL } from '@/lib/api';
import { NstLogoMark } from '@/components/brand/NstLogo';
import {
  MapPin,
  ArrowRight,
  ArrowUpRight,
  QrCode,
  Users,
  Award,
  Calendar,
  ExternalLink,
  Compass,
} from 'lucide-react';

const siteUrl = process.env.NEXT_PUBLIC_APP_URL || 'https://events.nstsdc.org';

export const metadata: Metadata = {
  title: 'NST Events — Official Campus Events Portal | Newton School of Technology',
  description:
    'Official campus events, registration, QR attendance, and student portfolio portal for Newton School of Technology (NST) at ADYPU Pune.',
  keywords: [
    'NST Events',
    'Newton School of Technology',
    'NST SDC',
    'NST ADYPU',
    'Campus Events',
  ],
  alternates: {
    canonical: '/',
  },
  openGraph: {
    title: 'NST Events — Official Campus Events Portal | Newton School of Technology',
    description:
      'Official campus events, registration, QR attendance, and student portfolio portal for Newton School of Technology.',
    url: siteUrl,
    siteName: 'NST Events',
    images: [{ url: '/icon.png', width: 512, height: 512, alt: 'NST Events — Newton School of Technology' }],
    type: 'website',
    locale: 'en_IN',
  },
};

interface PublicEvent {
  id: string;
  slug?: string;
  title: string;
  description?: string | null;
  start_time?: string;
  end_time?: string;
  location_name?: string | null;
  event_type?: string;
  metadata?: Record<string, unknown> | null;
}

async function getPublicEvents(): Promise<PublicEvent[]> {
  const apiBase =
    API_BASE_URL && API_BASE_URL.startsWith('http')
      ? API_BASE_URL
      : process.env.INTERNAL_API_URL && process.env.INTERNAL_API_URL.startsWith('http')
        ? process.env.INTERNAL_API_URL
        : process.env.NODE_ENV === 'production'
          ? (process.env.INTERNAL_SERVICE_URL || 'http://nst-api-service')
          : 'http://localhost:3001';

  try {
    const res = await fetch(`${apiBase}/v1/events/public?limit=6`, {
      next: { revalidate: 60 },
      signal: AbortSignal.timeout(3000),
    });
    if (!res.ok) return [];
    const data = await res.json();
    return data?.data || [];
  } catch {
    return [];
  }
}

const PLATFORM_CAPABILITIES = [
  {
    step: '01',
    title: 'Event Discovery & Registration',
    detail: 'Browse campus events, register individually or as a team, and manage squad invitations.',
    icon: Compass,
  },
  {
    step: '02',
    title: 'QR & Geofence Attendance',
    detail: 'Check in to active event sessions using rotating QR codes with campus location verification.',
    icon: QrCode,
  },
  {
    step: '03',
    title: 'Portfolios & Event Results',
    detail: 'Publish student projects, view official competition results, and share your NST student profile.',
    icon: Award,
  },
];

export default async function HomePage() {
  const events = await getPublicEvents();
  const featuredEvents = events.slice(0, 3);

  const homeJsonLd = {
    '@context': 'https://schema.org',
    '@type': 'ItemList',
    name: 'NST Campus Events',
    description: 'Public events hosted at Newton School of Technology.',
    itemListElement: events.map((ev, idx) => ({
      '@type': 'ListItem',
      position: idx + 1,
      item: {
        '@type': 'Event',
        name: ev.title,
        description: ev.description || undefined,
        startDate: ev.start_time,
        endDate: ev.end_time || ev.start_time,
        url: ev.slug ? `${siteUrl}/event/${ev.slug}` : undefined,
        location: {
          '@type': 'Place',
          name: ev.location_name || 'Newton School of Technology, ADYPU Campus, Pune',
        },
      },
    })),
  };

  return (
    <div className="min-h-screen bg-[#fbfbfb] text-[#131313] dark:bg-[#131313] dark:text-[#e2e2e2] font-sans selection:bg-[#0046d1] selection:text-white dark:selection:bg-[#b7c4ff] dark:selection:text-[#002682] relative overflow-x-hidden">
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(homeJsonLd).replace(/</g, '\\u003c') }}
      />

      {/* Subtle Technical Grid Backdrop */}
      <div
        aria-hidden="true"
        className="fixed inset-0 pointer-events-none z-0 opacity-[0.35] dark:opacity-[0.18]"
        style={{
          backgroundImage:
            'linear-gradient(to right, rgba(67, 70, 86, 0.08) 1px, transparent 1px), linear-gradient(to bottom, rgba(67, 70, 86, 0.08) 1px, transparent 1px)',
          backgroundSize: '48px 48px',
        }}
      />

      {/* Sticky Top Navigation */}
      <header className="sticky top-0 z-30 border-b border-[#d1d3df] dark:border-[#434656] bg-[#ffffff]/90 dark:bg-[#0e0e0e]/90 backdrop-blur-xl">
        <div className="max-w-[1320px] mx-auto px-4 sm:px-6 h-16 flex items-center justify-between gap-4">
          <Link
            href="/"
            className="flex items-center gap-3 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#0046d1] dark:focus-visible:ring-[#b7c4ff]"
          >
            <div className="w-8 h-8 bg-[#0046d1] dark:bg-[#b7c4ff] text-white dark:text-[#002682] flex items-center justify-center border border-[#0046d1] dark:border-[#b7c4ff]">
              <NstLogoMark size={18} color="currentColor" />
            </div>
            <div className="flex items-baseline gap-1.5">
              <span className="font-display font-extrabold text-base tracking-tight uppercase text-[#131313] dark:text-[#e2e2e2]">
                NST EVENTS
              </span>
              <span className="font-mono text-[11px] font-bold tracking-widest text-[#0046d1] dark:text-[#b7c4ff] hidden sm:inline">
                {'//'} SDC
              </span>
            </div>
          </Link>

          <nav
            aria-label="Primary Navigation"
            className="hidden md:flex items-center gap-7 font-mono text-xs font-bold tracking-wider uppercase text-[#434656] dark:text-[#c3c5d9]"
          >
            <Link
              href="/student/campus/discover"
              className="text-[#434656] dark:text-[#c3c5d9] hover:text-[#0046d1] dark:hover:text-[#b7c4ff] transition-colors focus-visible:outline-none focus-visible:underline"
            >
              Events
            </Link>
            <Link
              href="/projects"
              className="text-[#434656] dark:text-[#c3c5d9] hover:text-[#0046d1] dark:hover:text-[#b7c4ff] transition-colors focus-visible:outline-none focus-visible:underline"
            >
              Projects
            </Link>
            <Link
              href="/students"
              className="text-[#434656] dark:text-[#c3c5d9] hover:text-[#0046d1] dark:hover:text-[#b7c4ff] transition-colors focus-visible:outline-none focus-visible:underline"
            >
              Directory
            </Link>
          </nav>

          <div className="flex items-center gap-3">
            <Link
              href="/student/campus/discover"
              className="hidden sm:inline-flex items-center gap-1.5 px-3.5 py-2 font-mono text-xs font-bold uppercase tracking-wider border border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#1b1b1b] text-[#131313] dark:text-[#e2e2e2] hover:border-[#0046d1] dark:hover:border-[#b7c4ff] transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#0046d1]"
            >
              Explore
            </Link>
            <Link
              href="/login"
              className="inline-flex items-center gap-1.5 px-4 py-2 font-mono text-xs font-bold uppercase tracking-wider bg-[#0046d1] text-white dark:bg-[#b7c4ff] dark:text-[#002682] border border-[#0046d1] dark:border-[#b7c4ff] hover:opacity-90 active:translate-y-px transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-offset-2 focus-visible:ring-[#0046d1]"
            >
              Portal Login <ArrowUpRight className="w-3.5 h-3.5" />
            </Link>
          </div>
        </div>
      </header>

      <main className="relative z-10 max-w-[1320px] mx-auto px-4 sm:px-6 pt-12 sm:pt-16 pb-24">
        {/* HERO SECTION */}
        <section className="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-10 items-start pb-16 sm:pb-20 border-b border-[#d1d3df] dark:border-[#434656]">
          {/* Left Hero Copy */}
          <div className="lg:col-span-7 flex flex-col justify-between">
            <div>
              <div className="inline-flex items-center gap-2.5 px-3 py-1.5 border border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#1b1b1b] font-mono text-[11px] font-bold tracking-widest uppercase text-[#0046d1] dark:text-[#b7c4ff] mb-6">
                NEWTON SCHOOL OF TECHNOLOGY &bull; ADYPU PUNE
              </div>

              <h1 className="font-display text-4xl sm:text-6xl xl:text-7xl font-extrabold uppercase tracking-tight leading-[0.95] text-[#131313] dark:text-[#e2e2e2] mb-6">
                NST Events{' '}
                <span className="text-[#0046d1] dark:text-[#b7c4ff]">
                  Campus Hub.
                </span>
              </h1>

              <p className="max-w-2xl text-base sm:text-lg text-[#434656] dark:text-[#c3c5d9] leading-relaxed mb-8 font-body">
                The official campus events portal for{' '}
                <strong className="text-[#131313] dark:text-[#e2e2e2] font-semibold">
                  Newton School of Technology (NST)
                </strong>
                . Discover campus events, register solo or with a team, mark QR attendance, and explore student projects.
              </p>

              {/* Primary & Secondary CTAs */}
              <div className="flex flex-wrap items-center gap-3 sm:gap-4 font-mono text-xs font-bold uppercase tracking-wider">
                <Link
                  href="/student/campus/discover"
                  className="inline-flex items-center gap-2 px-7 py-4 bg-[#0046d1] text-white dark:bg-[#b7c4ff] dark:text-[#002682] border border-[#0046d1] dark:border-[#b7c4ff] hover:opacity-90 active:translate-y-px transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-offset-2 focus-visible:ring-[#0046d1]"
                >
                  Go to Events <ArrowRight className="w-4 h-4" />
                </Link>
                <Link
                  href="/login"
                  className="inline-flex items-center gap-2 px-7 py-4 bg-[#f7f7f7] dark:bg-[#1b1b1b] text-[#131313] dark:text-[#e2e2e2] border border-[#d1d3df] dark:border-[#434656] hover:border-[#0046d1] dark:hover:border-[#b7c4ff] active:translate-y-px transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#0046d1]"
                >
                  Student Portal Login <ArrowUpRight className="w-4 h-4" />
                </Link>
                <Link
                  href="/projects"
                  className="inline-flex items-center gap-1.5 px-4 py-4 text-[#434656] dark:text-[#c3c5d9] hover:text-[#0046d1] dark:hover:text-[#b7c4ff] transition-colors focus-visible:outline-none focus-visible:underline"
                >
                  View Student Projects
                </Link>
              </div>
            </div>
          </div>

          {/* Right Hero Column — Live Public Events Panel */}
          <div className="lg:col-span-5">
            <div className="border border-[#d1d3df] dark:border-[#434656] bg-[#ffffff] dark:bg-[#1b1b1b]">
              <div className="px-5 py-3.5 border-b border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#1f1f1f] flex items-center justify-between">
                <div className="font-mono text-[11px] font-bold uppercase tracking-widest text-[#131313] dark:text-[#e2e2e2]">
                  PUBLIC EVENTS
                </div>
                <span className="font-mono text-[10px] font-bold uppercase tracking-widest text-[#0046d1] dark:text-[#b7c4ff]">
                  {events.length} LISTED
                </span>
              </div>

              {featuredEvents.length > 0 ? (
                <div className="divide-y divide-[#d1d3df] dark:divide-[#434656]">
                  {featuredEvents.map((ev) => {
                    const dateStr = ev.start_time
                      ? dayjs(ev.start_time).format('DD MMM • HH:mm').toUpperCase()
                      : 'TBA';
                    const href = ev.slug ? `/event/${ev.slug}` : '/student/campus/discover';
                    return (
                      <Link
                        key={ev.id}
                        href={href}
                        className="block p-5 hover:bg-[#f0f0f0] dark:hover:bg-[#2a2a2a] transition-colors group focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-[#0046d1]"
                      >
                        <div className="flex items-center justify-between gap-2 mb-2 font-mono text-[11px]">
                          <span className="text-[#0046d1] dark:text-[#b7c4ff] font-bold">
                            {dateStr}
                          </span>
                          {ev.event_type && (
                            <span className="text-[#434656] dark:text-[#c3c5d9] border border-[#d1d3df] dark:border-[#434656] px-1.5 py-0.5 text-[10px] font-bold uppercase">
                              [{ev.event_type}]
                            </span>
                          )}
                        </div>
                        <div className="flex items-start justify-between gap-3">
                          <h2 className="font-display font-bold text-base uppercase tracking-tight text-[#131313] dark:text-[#e2e2e2] group-hover:text-[#0046d1] dark:group-hover:text-[#b7c4ff] transition-colors line-clamp-1">
                            {ev.title}
                          </h2>
                          <ArrowUpRight className="w-4 h-4 shrink-0 text-[#74777f] dark:text-[#8d90a2] group-hover:text-[#0046d1] dark:group-hover:text-[#b7c4ff] transition-colors" />
                        </div>
                        {ev.location_name && (
                          <div className="mt-2 flex items-center gap-1.5 font-mono text-[11px] text-[#434656] dark:text-[#c3c5d9]">
                            <MapPin className="w-3.5 h-3.5 text-[#006a8f] dark:text-[#7bd0ff] shrink-0" />
                            <span className="truncate">{ev.location_name}</span>
                          </div>
                        )}
                      </Link>
                    );
                  })}
                </div>
              ) : (
                <div className="p-6 sm:p-8">
                  <p className="font-display text-base font-bold uppercase text-[#131313] dark:text-[#e2e2e2] mb-2">
                    No public events listed right now
                  </p>
                  <p className="text-sm text-[#434656] dark:text-[#c3c5d9] leading-relaxed mb-5">
                    Sign in with your institutional account to view campus-restricted events, or explore student projects and profiles.
                  </p>
                  <Link
                    href="/student/campus/discover"
                    className="inline-flex items-center gap-2 font-mono text-xs font-bold uppercase tracking-wider text-[#0046d1] dark:text-[#b7c4ff] hover:underline"
                  >
                    Open Event Discovery <ArrowRight className="w-3.5 h-3.5" />
                  </Link>
                </div>
              )}

              <div className="px-5 py-3 border-t border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#0e0e0e] flex items-center justify-between font-mono text-[11px]">
                <span className="text-[#434656] dark:text-[#8d90a2]">
                  NST CAMPUS EVENTS
                </span>
                <Link
                  href="/student/campus/discover"
                  className="font-bold text-[#0046d1] dark:text-[#b7c4ff] hover:underline inline-flex items-center gap-1"
                >
                  VIEW ALL <ArrowRight className="w-3 h-3" />
                </Link>
              </div>
            </div>
          </div>
        </section>

        {/* PLATFORM WORKFLOW */}
        <section className="py-16 sm:py-20 border-b border-[#d1d3df] dark:border-[#434656]">
          <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-4 mb-10">
            <div>
              <span className="font-mono text-xs font-bold tracking-widest uppercase text-[#0046d1] dark:text-[#b7c4ff] block mb-2">
                [PLATFORM]
              </span>
              <h2 className="font-display text-3xl sm:text-4xl font-extrabold uppercase tracking-tight text-[#131313] dark:text-[#e2e2e2]">
                How NST Events Works
              </h2>
            </div>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 border border-[#d1d3df] dark:border-[#434656] bg-[#ffffff] dark:bg-[#1b1b1b] divide-y md:divide-y-0 md:divide-x divide-[#d1d3df] dark:divide-[#434656]">
            {PLATFORM_CAPABILITIES.map((item) => {
              const Icon = item.icon;
              return (
                <div key={item.step} className="p-6 sm:p-8 flex flex-col justify-between gap-6">
                  <div>
                    <div className="flex items-center justify-between mb-6">
                      <span className="font-mono text-xs font-bold tracking-widest text-[#0046d1] dark:text-[#b7c4ff]">
                        {item.step}
                      </span>
                      <div className="w-9 h-9 border border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#2a2a2a] flex items-center justify-center text-[#0046d1] dark:text-[#b7c4ff]">
                        <Icon className="w-4 h-4" />
                      </div>
                    </div>
                    <h3 className="font-display text-xl font-bold uppercase tracking-tight text-[#131313] dark:text-[#e2e2e2] mb-2.5">
                      {item.title}
                    </h3>
                    <p className="text-sm text-[#434656] dark:text-[#c3c5d9] leading-relaxed">
                      {item.detail}
                    </p>
                  </div>
                </div>
              );
            })}
          </div>
        </section>

        {/* PUBLIC CAMPUS EVENTS WALL */}
        {events.length > 0 && (
          <section className="py-16 sm:py-20 border-b border-[#d1d3df] dark:border-[#434656]">
            <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-4 mb-10">
              <div>
                <span className="font-mono text-xs font-bold tracking-widest uppercase text-[#0046d1] dark:text-[#b7c4ff] block mb-2">
                  [UPCOMING &amp; RECENT]
                </span>
                <h2 className="font-display text-3xl sm:text-4xl font-extrabold uppercase tracking-tight text-[#131313] dark:text-[#e2e2e2]">
                  Public Campus Events
                </h2>
              </div>
              <Link
                href="/student/campus/discover"
                className="font-mono text-xs font-bold tracking-wider uppercase text-[#0046d1] dark:text-[#b7c4ff] hover:underline inline-flex items-center gap-1.5"
              >
                View All in Discovery <ArrowRight className="w-3.5 h-3.5" />
              </Link>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
              {events.map((ev) => {
                const date = ev.start_time
                  ? dayjs(ev.start_time).format('DD MMM YYYY').toUpperCase()
                  : 'TBA';
                const eventLink = ev.slug ? `/event/${ev.slug}` : '/student/campus/discover';
                return (
                  <Link
                    key={ev.id}
                    href={eventLink}
                    className="group bg-[#f7f7f7] dark:bg-[#1b1b1b] border border-[#d1d3df] dark:border-[#434656] p-6 flex flex-col justify-between hover:border-[#0046d1] dark:hover:border-[#b7c4ff] transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#0046d1]"
                  >
                    <div>
                      <div className="flex items-center justify-between gap-2 pb-3 mb-4 border-b border-[#d1d3df] dark:border-[#434656] font-mono text-[11px]">
                        <span className="inline-flex items-center gap-1.5 font-bold text-[#131313] dark:text-[#e2e2e2]">
                          <Calendar className="w-3.5 h-3.5 text-[#0046d1] dark:text-[#b7c4ff]" />
                          {date}
                        </span>
                        {ev.event_type && (
                          <span className="px-2 py-0.5 border border-[#0046d1] dark:border-[#b7c4ff] text-[#0046d1] dark:text-[#b7c4ff] font-bold text-[10px] uppercase">
                            [{ev.event_type}]
                          </span>
                        )}
                      </div>

                      <h3 className="font-display text-xl font-bold uppercase tracking-tight text-[#131313] dark:text-[#e2e2e2] mb-2.5 group-hover:text-[#0046d1] dark:group-hover:text-[#b7c4ff] transition-colors line-clamp-2">
                        {ev.title}
                      </h3>

                      {ev.description && (
                        <p className="text-sm text-[#434656] dark:text-[#c3c5d9] leading-relaxed mb-6 line-clamp-3">
                          {ev.description}
                        </p>
                      )}
                    </div>

                    <div className="flex items-center justify-between pt-4 border-t border-[#d1d3df] dark:border-[#434656] font-mono text-xs text-[#434656] dark:text-[#c3c5d9]">
                      <span className="flex items-center gap-1.5 truncate">
                        <MapPin className="w-3.5 h-3.5 text-[#006a8f] dark:text-[#7bd0ff] shrink-0" />
                        <span className="truncate">{ev.location_name || 'NST Campus'}</span>
                      </span>
                      <span className="font-bold text-[#0046d1] dark:text-[#b7c4ff] inline-flex items-center gap-1 shrink-0">
                        DETAILS <ArrowRight className="w-3.5 h-3.5 group-hover:translate-x-0.5 transition-transform" />
                      </span>
                    </div>
                  </Link>
                );
              })}
            </div>
          </section>
        )}

        {/* ECOSYSTEM GATEWAYS */}
        <section className="pt-16 sm:pt-20">
          <div className="grid grid-cols-1 md:grid-cols-3 border border-[#d1d3df] dark:border-[#434656] bg-[#ffffff] dark:bg-[#1b1b1b] divide-y md:divide-y-0 md:divide-x divide-[#d1d3df] dark:divide-[#434656]">
            <div className="p-8 flex flex-col justify-between gap-6">
              <div>
                <span className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#0046d1] dark:text-[#b7c4ff] block mb-2">
                  [PORTAL]
                </span>
                <h3 className="font-display text-2xl font-bold uppercase text-[#131313] dark:text-[#e2e2e2] mb-2.5">
                  Student Gateway
                </h3>
                <p className="text-sm text-[#434656] dark:text-[#c3c5d9] leading-relaxed">
                  Sign in with your institutional Google account to register for events, manage teams, and mark attendance.
                </p>
              </div>
              <Link
                href="/login"
                className="font-mono text-xs font-bold uppercase tracking-wider text-[#0046d1] dark:text-[#b7c4ff] hover:underline inline-flex items-center gap-1.5"
              >
                Sign in with NST Account <ArrowRight className="w-3.5 h-3.5" />
              </Link>
            </div>

            <div className="p-8 flex flex-col justify-between gap-6">
              <div>
                <span className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#006a8f] dark:text-[#7bd0ff] block mb-2">
                  [SHOWCASE]
                </span>
                <h3 className="font-display text-2xl font-bold uppercase text-[#131313] dark:text-[#e2e2e2] mb-2.5">
                  Student Projects
                </h3>
                <p className="text-sm text-[#434656] dark:text-[#c3c5d9] leading-relaxed">
                  Browse published student projects and technical case studies from NST.
                </p>
              </div>
              <Link
                href="/projects"
                className="font-mono text-xs font-bold uppercase tracking-wider text-[#0046d1] dark:text-[#b7c4ff] hover:underline inline-flex items-center gap-1.5"
              >
                Explore Projects <ArrowRight className="w-3.5 h-3.5" />
              </Link>
            </div>

            <div className="p-8 flex flex-col justify-between gap-6">
              <div>
                <span className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#0046d1] dark:text-[#b7c4ff] block mb-2">
                  [DIRECTORY]
                </span>
                <h3 className="font-display text-2xl font-bold uppercase text-[#131313] dark:text-[#e2e2e2] mb-2.5">
                  Student Directory
                </h3>
                <p className="text-sm text-[#434656] dark:text-[#c3c5d9] leading-relaxed">
                  Explore public student profiles, club memberships, and verified event achievements.
                </p>
              </div>
              <Link
                href="/students"
                className="font-mono text-xs font-bold uppercase tracking-wider text-[#0046d1] dark:text-[#b7c4ff] hover:underline inline-flex items-center gap-1.5"
              >
                <Users className="w-3.5 h-3.5" /> Browse Students <ArrowRight className="w-3.5 h-3.5" />
              </Link>
            </div>
          </div>
        </section>
      </main>

      {/* Footer */}
      <footer className="relative z-10 border-t border-[#d1d3df] dark:border-[#434656] bg-[#ffffff] dark:bg-[#0e0e0e] py-10 text-[#434656] dark:text-[#c3c5d9] font-mono text-xs">
        <div className="max-w-[1320px] mx-auto px-4 sm:px-6 flex flex-col md:flex-row items-center justify-between gap-6">
          <div className="flex items-center gap-3 text-center md:text-left">
            <div className="w-7 h-7 bg-[#0046d1] dark:bg-[#b7c4ff] text-white dark:text-[#002682] flex items-center justify-center shrink-0">
              <NstLogoMark size={15} color="currentColor" />
            </div>
            <div>
              <div className="font-bold text-[#131313] dark:text-[#e2e2e2] tracking-wider uppercase">
                Newton School of Technology (NST)
              </div>
              <div className="text-[11px] text-[#74777f] dark:text-[#8d90a2]">
                NST Student Developer Club (SDC) &bull; ADYPU Campus, Pune
              </div>
            </div>
          </div>

          <div className="flex flex-wrap items-center justify-center gap-6 uppercase">
            <Link href="/privacy-policy" className="text-[#434656] dark:text-[#c3c5d9] hover:text-[#0046d1] dark:hover:text-[#b7c4ff] transition-colors">
              Privacy Policy
            </Link>
            <Link href="/projects" className="text-[#434656] dark:text-[#c3c5d9] hover:text-[#0046d1] dark:hover:text-[#b7c4ff] transition-colors">
              Projects
            </Link>
            <Link href="/students" className="text-[#434656] dark:text-[#c3c5d9] hover:text-[#0046d1] dark:hover:text-[#b7c4ff] transition-colors">
              Directory
            </Link>
            <a
              href="https://github.com/nst-sdc"
              target="_blank"
              rel="noopener noreferrer"
              className="text-[#434656] dark:text-[#c3c5d9] hover:text-[#0046d1] dark:hover:text-[#b7c4ff] transition-colors inline-flex items-center gap-1"
            >
              GitHub <ExternalLink className="w-3 h-3" />
            </a>
            <Link
              href="/login"
              className="text-[#0046d1] dark:text-[#b7c4ff] font-bold hover:underline"
            >
              Login ↗
            </Link>
          </div>
        </div>
      </footer>
    </div>
  );
}
