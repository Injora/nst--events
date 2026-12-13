import React from 'react';
import { Metadata } from 'next';
import { notFound, permanentRedirect } from 'next/navigation';
import Link from 'next/link';
import dayjs from 'dayjs';
import {
  Calendar,
  Clock,
  MapPin,
  Lock,
  ArrowLeft,
  Building2,
  Trophy,
  AlertTriangle,
} from 'lucide-react';
import { API_BASE_URL } from '@/lib/api';
import { EventRegistrationHandoff } from '@/components/public/EventRegistrationHandoff';

interface PageProps {
  params: Promise<{ slug: string }>;
}

async function fetchPublicEvent(slug: string) {
  const apiBase =
    API_BASE_URL && API_BASE_URL.startsWith('http')
      ? API_BASE_URL
      : process.env.INTERNAL_API_URL && process.env.INTERNAL_API_URL.startsWith('http')
        ? process.env.INTERNAL_API_URL
        : '';
  if (!apiBase) return null;

  try {
    const res = await fetch(`${apiBase}/v1/events/public/${encodeURIComponent(slug)}`, {
      next: { revalidate: 60 },
      signal: AbortSignal.timeout(5000),
    });

    if (res.status === 404) return null;
    if (res.status === 401) return { status: 'UNAUTHENTICATED_RESTRICTED' as const };
    if (res.status === 403) return { status: 'FORBIDDEN_RESTRICTED' as const };
    if (!res.ok) return null;

    const data = await res.json();
    return data;
  } catch (err) {
    console.error('Error fetching public event:', err);
    return null;
  }
}

export async function generateMetadata({ params }: PageProps): Promise<Metadata> {
  const { slug } = await params;
  const siteUrl = process.env.NEXT_PUBLIC_APP_URL || 'https://events.nstsdc.org';
  const event = await fetchPublicEvent(slug);

  if (!event || event.redirect || event.status === 'UNAUTHENTICATED_RESTRICTED' || event.status === 'FORBIDDEN_RESTRICTED') {
    return {
      title: 'Event Not Found — NST Events',
      robots: { index: false, follow: false },
    };
  }

  const isUnlisted = event.visibility === 'UNLISTED';
  const canonicalUrl = `${siteUrl}/event/${event.slug || slug}`;
  const banner = event.banner_url || `${siteUrl}/icon.png`;

  return {
    title: `${event.title} — NST Events`,
    description: event.description || `Attend ${event.title} organized by ${event.primary_club?.name || 'NST Student Club'}.`,
    alternates: {
      canonical: canonicalUrl,
    },
    robots: isUnlisted
      ? { index: false, follow: false }
      : { index: true, follow: true },
    openGraph: {
      title: `${event.title} — NST Events`,
      description: event.description || `Campus event at Newton School of Technology`,
      url: canonicalUrl,
      siteName: 'NST Events',
      images: [
        {
          url: banner,
          width: 1200,
          height: 630,
          alt: event.title,
        },
      ],
      type: 'article',
      publishedTime: event.start_time,
    },
    twitter: {
      card: 'summary_large_image',
      title: event.title,
      description: event.description || `Campus event at Newton School of Technology`,
      images: [banner],
    },
  };
}

export default async function PublicEventPage({ params }: PageProps) {
  const { slug } = await params;
  const event = await fetchPublicEvent(slug);

  if (!event) {
    notFound();
  }

  // Handle permanent direct redirect (HTTP 308)
  if (event.redirect && event.canonical_slug) {
    permanentRedirect(`/event/${event.canonical_slug}`);
  }

  // Handle restricted event gating
  if (event.status === 'UNAUTHENTICATED_RESTRICTED' || event.status === 'FORBIDDEN_RESTRICTED') {
    return (
      <div className="min-h-screen bg-[#F8F9FA] dark:bg-[#050505] text-zinc-950 dark:text-[#F5F5F2] flex flex-col justify-between selection:bg-[#C8FF00] selection:text-black">
        <header className="border-b border-zinc-200 dark:border-zinc-800 px-6 py-4">
          <div className="max-w-6xl mx-auto flex items-center justify-between">
            <Link href="/student/home" className="font-mono font-bold text-xl text-zinc-950 dark:text-[#F5F5F2] hover:text-[#0057FF]">
              NST_EVENTS
            </Link>
            <Link href="/projects" className="text-zinc-600 dark:text-[#a0a4b8] hover:text-[#0057FF] font-['JetBrains_Mono',monospace] text-xs font-bold uppercase tracking-wider transition-colors">
              PROJECTS
            </Link>
          </div>
        </header>

        <div className="max-w-md mx-auto my-auto px-6 py-16 text-center">
          <div className="w-16 h-16 rounded-2xl bg-amber-50 dark:bg-amber-500/15 border border-amber-200 dark:border-amber-500/30 flex items-center justify-center mx-auto mb-6 text-amber-600 dark:text-amber-400 shadow-sm">
            <Lock className="w-8 h-8" />
          </div>
          <span className="px-3 py-1 text-xs font-semibold rounded-full bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-500/30">
            Restricted Event
          </span>
          <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight mt-5 text-slate-900 dark:text-white">
            Institutional access required
          </h1>
          <p className="text-sm text-slate-600 dark:text-slate-400 mt-3 leading-relaxed">
            This event is restricted to verified Newton School of Technology / ADYPU students and faculty. Please sign in with your institutional Google account (@adypu.edu.in or @newtonschool.co) to view event details and register.
          </p>
          <div className="mt-8 flex flex-col sm:flex-row gap-3 justify-center">
            <Link
              href={`/login?redirect=/event/${encodeURIComponent(slug)}`}
              className="px-6 py-3 bg-[#0057FF] text-white font-semibold text-xs rounded-xl hover:bg-[#0042c7] transition-colors shadow-sm no-underline"
            >
              Sign in with Google
            </Link>
            <Link
              href="/student/campus/discover"
              className="px-6 py-3 bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/15 text-slate-700 dark:text-slate-200 font-semibold text-xs rounded-xl hover:bg-slate-50 dark:hover:bg-white/10 transition-colors no-underline"
            >
              Back to Events
            </Link>
          </div>
        </div>

        <footer className="border-t border-zinc-200 dark:border-zinc-900 py-6 text-center text-xs font-mono text-zinc-500 dark:text-zinc-600">
          NST Events &copy; {new Date().getFullYear()}
        </footer>
      </div>
    );
  }

  const startDate = dayjs(event.start_time);
  const endDate = dayjs(event.end_time);
  const formattedDate = startDate.format('dddd, MMMM D, YYYY');
  const formattedTimeRange = `${startDate.format('h:mm A')} – ${endDate.format('h:mm A')}`;

  const siteUrl = process.env.NEXT_PUBLIC_APP_URL || 'https://events.nstsdc.org';
  const canonicalUrl = `${siteUrl}/event/${event.slug || slug}`;
  const banner = event.banner_url || `${siteUrl}/icon.png`;

  const eventJsonLd = {
    '@context': 'https://schema.org',
    '@type': 'Event',
    name: event.title,
    description: event.description || `Attend ${event.title} organized by ${event.primary_club?.name || 'NST Student Club'}.`,
    startDate: event.start_time,
    endDate: event.end_time || event.start_time,
    eventAttendanceMode: 'https://schema.org/OfflineEventAttendanceMode',
    eventStatus: 'https://schema.org/EventScheduled',
    location: {
      '@type': 'Place',
      name: event.location_name || 'Newton School of Technology, ADYPU Campus',
      address: {
        '@type': 'PostalAddress',
        addressLocality: 'Pune',
        addressRegion: 'Maharashtra',
        addressCountry: 'IN',
      },
    },
    image: [banner],
    organizer: {
      '@type': 'Organization',
      name: event.primary_club?.name || 'Newton School of Technology (NST SDC)',
      url: siteUrl,
    },
    offers: {
      '@type': 'Offer',
      price: '0',
      priceCurrency: 'INR',
      availability: 'https://schema.org/InStock',
      url: canonicalUrl,
    },
  };

  return (
    <div className="min-h-screen bg-[#F8FAFC] dark:bg-[#070B14] text-slate-900 dark:text-slate-50 font-sans relative selection:bg-[#0057FF] selection:text-white">
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(eventJsonLd).replace(/</g, '\\u003c') }}
      />

      {/* Navigation Header */}
      <header className="z-10 border-b border-slate-200 dark:border-white/10 bg-white/90 dark:bg-[#070B14]/90 backdrop-blur-md sticky top-0 px-6 py-4">
        <div className="max-w-6xl mx-auto flex items-center justify-between">
          <div className="flex items-center space-x-6">
            <Link
              href="/student/campus/discover"
              className="flex items-center space-x-2 text-slate-600 dark:text-slate-400 hover:text-[#0057FF] dark:hover:text-blue-400 text-xs font-semibold transition-colors no-underline"
            >
              <ArrowLeft className="w-4 h-4" />
              <span>All events</span>
            </Link>
            <Link
              href="/projects"
              className="text-slate-600 dark:text-slate-400 hover:text-[#0057FF] dark:hover:text-blue-400 text-xs font-semibold transition-colors no-underline"
            >
              Projects
            </Link>
          </div>
          <div className="flex items-center space-x-3">
            <span className="text-xs font-mono text-slate-500 hidden sm:inline-block">
              {`${event.event_type} · ${event.registration_type}`}
            </span>
            <Link
              href="/login"
              className="px-4 py-1.5 text-xs font-semibold bg-[#0057FF] hover:bg-[#0042c7] rounded-xl text-white transition-colors no-underline"
            >
              Sign in
            </Link>
          </div>
        </div>
      </header>

      {/* Main Content Layout */}
      <main className="relative z-10 max-w-6xl mx-auto px-4 sm:px-6 py-8 sm:py-10">
        {/* Banner Section */}
        {event.banner_url && (
          <div className="w-full h-64 sm:h-96 rounded-3xl overflow-hidden border border-slate-200 dark:border-white/10 mb-8 relative shadow-lg">
            <img
              src={event.banner_url}
              alt={event.title}
              className="w-full h-full object-cover"
            />
            <div className="absolute inset-0 bg-gradient-to-t from-[#070B14]/60 via-transparent to-transparent" />
          </div>
        )}

        {/* Header Details */}
        <div className="rounded-3xl border border-white/10 bg-gradient-to-br from-[#080D1A] via-[#0E162B] to-[#132042] p-6 sm:p-10 mb-8 shadow-xl text-white">
          <div className="flex flex-wrap items-center gap-2 mb-4">
            <span className="px-3 py-1 text-xs font-semibold rounded-full bg-white/10 text-blue-200 border border-white/15">
              {event.event_type}
            </span>
            <span className="px-3 py-1 text-xs font-semibold rounded-full bg-white/10 text-slate-200 border border-white/15">
              {event.registration_type} Entry
            </span>
            {event.primary_club && (
              <span className="px-3 py-1 text-xs font-semibold rounded-full bg-white/10 text-white border border-white/15 flex items-center space-x-1.5">
                <Building2 className="w-3.5 h-3.5 text-blue-300" />
                <span>{event.primary_club.name}</span>
              </span>
            )}
            {event.state === 'CANCELLED' && (
              <span className="px-3 py-1 text-xs font-semibold rounded-full bg-rose-500/20 text-rose-300 border border-rose-500/30">
                Cancelled
              </span>
            )}
            {event.state === 'ARCHIVED' && (
              <span className="px-3 py-1 text-xs font-semibold rounded-full bg-white/10 text-slate-300 border border-white/15">
                Archived
              </span>
            )}
            <Link
              href={`/event/${event.slug || slug}/results`}
              className="ml-auto px-4 py-1.5 text-xs font-semibold rounded-xl bg-amber-400 text-slate-950 hover:bg-amber-300 flex items-center gap-1.5 shadow-sm transition-colors no-underline"
            >
              <Trophy className="w-3.5 h-3.5" />
              <span>Official results</span>
            </Link>
          </div>

          {event.state === 'CANCELLED' && (
            <div className="mb-6 p-4 rounded-2xl bg-rose-500/15 border border-rose-400/30 flex items-start space-x-3">
              <AlertTriangle className="w-5 h-5 text-rose-400 shrink-0 mt-0.5" />
              <div>
                <h3 className="text-sm font-bold text-rose-300">
                  Event Cancelled
                </h3>
                <p className="text-xs text-rose-200/80 mt-1">
                  {event.cancellation_reason || 'This event has been cancelled by the organizers.'}
                </p>
              </div>
            </div>
          )}

          {event.state === 'ARCHIVED' && (
            <div className="mb-6 p-4 rounded-2xl bg-white/5 border border-white/15 flex items-start space-x-3">
              <Clock className="w-5 h-5 text-slate-300 shrink-0 mt-0.5" />
              <div>
                <h3 className="text-sm font-bold text-slate-200">
                  Archived Event
                </h3>
                <p className="text-xs text-slate-400 mt-1">
                  This event has concluded and its records are preserved for historical reference.
                </p>
              </div>
            </div>
          )}

          <h1 className="text-3xl sm:text-5xl font-extrabold tracking-tight text-white leading-tight">
            {event.title}
          </h1>

          {/* Quick Info Grid */}
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 mt-6 pt-6 border-t border-white/10">
            <div className="flex items-start space-x-3">
              <Calendar className="w-5 h-5 text-blue-300 shrink-0 mt-0.5" />
              <div>
                <p className="text-[11px] font-mono text-slate-400 uppercase">Date</p>
                <p className="text-sm font-semibold text-white">{formattedDate}</p>
              </div>
            </div>

            <div className="flex items-start space-x-3">
              <Clock className="w-5 h-5 text-blue-300 shrink-0 mt-0.5" />
              <div>
                <p className="text-[11px] font-mono text-slate-400 uppercase">Time</p>
                <p className="text-sm font-semibold text-white">{formattedTimeRange}</p>
              </div>
            </div>

            <div className="flex items-start space-x-3">
              <MapPin className="w-5 h-5 text-blue-300 shrink-0 mt-0.5" />
              <div>
                <p className="text-[11px] font-mono text-slate-400 uppercase">Venue</p>
                <p className="text-sm font-semibold text-white">
                  {event.location_name || 'NST Campus'}
                </p>
              </div>
            </div>
          </div>
        </div>

        {/* Registration CTA Module */}
        <section className="mb-10">
          <EventRegistrationHandoff
            eventId={event.id}
            eventSlug={event.slug}
            eventTitle={event.title}
            registrationStatus={event.registration_status}
            registrationMode={event.registration_mode || event.registrationMode}
            registrationType={event.registration_type}
          />
        </section>

        {/* Description & About Content */}
        <section className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] p-6 sm:p-8 shadow-sm">
          <h2 className="text-lg font-bold text-slate-900 dark:text-white mb-4 pb-3 border-b border-slate-100 dark:border-white/10">
            About the event
          </h2>
          <div className="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed whitespace-pre-wrap">
            {event.description || 'No detailed description provided for this event.'}
          </div>
        </section>
      </main>

      {/* Footer */}
      <footer className="relative z-10 border-t border-zinc-200 dark:border-zinc-900 mt-20 py-10 px-6">
        <div className="max-w-6xl mx-auto flex flex-col sm:flex-row items-center justify-between gap-4 text-xs font-mono text-zinc-500">
          <div>
            <span>NST Events &copy; {new Date().getFullYear()} &mdash; Newton School of Technology</span>
          </div>
          <div className="flex items-center space-x-4">
            <Link href="/student/campus/discover" className="hover:text-zinc-950 dark:hover:text-zinc-300 transition-colors">
              Browse More Events
            </Link>
            <Link href="/privacy-policy" className="hover:text-zinc-950 dark:hover:text-zinc-300 transition-colors">
              Privacy Policy
            </Link>
          </div>
        </div>
      </footer>
    </div>
  );
}
