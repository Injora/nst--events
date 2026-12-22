'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { MyEvents } from '../../components/tekron/MyEvents';
import { LoadError } from '../../components/tekron/RequireStudent';
import { TimeDial } from '../../components/tekron/TimeDial';
import { formatRange, tekronFetch, useRefreshTekronMe, useTekronEvents, useTekronMe, type TekronEvent, type TekronMe } from '../../lib/tekron';

const DAY_MS = 86_400_000;

function nextEvent(events: TekronEvent[], now: number): TekronEvent | undefined {
  return events.find((e) => e.status !== 'cancelled' && new Date(e.start_time).getTime() > now);
}

function EventActions({ event, me }: { event: TekronEvent; me: TekronMe | null | undefined }) {
  const refreshMe = useRefreshTekronMe();
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const mine = me?.registrations.find((r) => r.event.id === event.id);

  const register = async () => {
    setSaving(true);
    setError(null);
    try {
      await tekronFetch(`/events/${event.id}/register`, { method: 'POST' });
      await refreshMe();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'That did not work. Try again.');
    } finally {
      setSaving(false);
    }
  };

  const directLabel = event.unstop_url ? 'Mark interest' : 'Register';
  return (
    <div className="tk-actions">
      {mine && <span className="tk-status">{mine.status === 'registered' ? 'Registered' : 'Interested'}</span>}
      {!mine && me && <button type="button" className="tk-btn" onClick={register} disabled={saving}>{directLabel}</button>}
      {!mine && me === null && <Link href="/tekron/login" className="tk-btn">{event.unstop_url ? 'Sign in to track' : 'Sign in to register'}</Link>}
      {event.unstop_url && mine?.status !== 'registered' && (
        <a className="tk-btn tk-btn-solid" href={event.unstop_url} target="_blank" rel="noopener noreferrer">Register on Unstop</a>
      )}
      {error && <p className="tk-error tk-small" role="alert">{error}</p>}
    </div>
  );
}

export default function TekronHubPage() {
  const router = useRouter();
  const { data: me, error: meError, refetch: refetchMe } = useTekronMe();
  const { data: events, error: eventsError, refetch: refetchEvents } = useTekronEvents();
  const [now] = useState(() => Date.now());
  const needsOnboarding = !!me && !me.profile.is_onboarded;

  useEffect(() => {
    if (needsOnboarding) router.replace('/tekron/onboarding');
  }, [needsOnboarding, router]);

  if (meError) return <LoadError message={meError.message} onRetry={refetchMe} />;
  if (me === undefined || needsOnboarding) return <p className="tk-soft" role="status">Loading…</p>;

  const mine = me?.registrations ?? [];
  const mineNext = nextEvent(mine.map((r) => r.event), now);
  const next = mineNext ?? nextEvent(events ?? [], now);
  const days = next ? Math.floor((new Date(next.start_time).getTime() - now) / DAY_MS) : 0;

  return (
    <>
      <section className="tk-hero">
        <div className="tk-hero-copy">
          {me ? (
            <>
              <h1>Welcome, {me.profile.name}</h1>
              <p className="tk-soft">
                {mineNext
                  ? `${mineNext.title} is next: ${formatRange(mineNext)} at ${mineNext.venue}.`
                  : 'You have no upcoming events. Pick one below to start your schedule.'}
              </p>
            </>
          ) : (
            <>
              <h1 className="tk-wordmark">TEKRON 3.0</h1>
              <p className="tk-tagline">A journey through time</p>
              <p className="tk-soft">
                The inter-college fest at Newton School of Technology, open to students from every college.
                Sign in with the email you used on Unstop to see your events, venues and submissions.
              </p>
              <div className="tk-actions">
                <Link href="/tekron/login" className="tk-btn tk-btn-solid">Sign in with email</Link>
                <a href="#explore" className="tk-btn">See events</a>
              </div>
            </>
          )}
        </div>
        {next && <TimeDial days={days} label={`${days === 1 ? 'day' : 'days'} to ${next.title}`} />}
      </section>

      {me && (
        <section className="tk-section" aria-labelledby="my-events">
          <h2 id="my-events">My events</h2>
          {mine.length > 0 ? (
            <MyEvents registrations={mine} />
          ) : (
            <p className="tk-soft">
              Nothing is linked to {me.email} yet. New Unstop registrations appear after the organisers import them.
              If you registered with a different email, sign in with that one.
            </p>
          )}
        </section>
      )}

      <section className="tk-section" id="explore" aria-labelledby="explore-title">
        <h2 id="explore-title">Explore events</h2>
        {eventsError && <LoadError message={eventsError.message} onRetry={refetchEvents} />}
        {events?.length === 0 && <p className="tk-soft">The line-up has not been announced yet. Check back soon.</p>}
        {!!events?.length && (
          <ul className="tk-list">
            {events.map((event) => (
              <li key={event.id}>
                <div className="tk-list-copy">
                  <h3>{event.title}</h3>
                  <p>{event.description}</p>
                  <p className="tk-soft tk-small">{formatRange(event)}<br />{event.venue}</p>
                </div>
                <EventActions event={event} me={me} />
              </li>
            ))}
          </ul>
        )}
      </section>
    </>
  );
}
