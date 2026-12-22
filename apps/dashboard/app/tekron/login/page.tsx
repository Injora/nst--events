'use client';

import { Suspense, useEffect, useState, type FormEvent } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import { tekronFetch, useRefreshTekronMe, useTekronMe } from '../../../lib/tekron';

const messageOf = (err: unknown) => (err instanceof Error ? err.message : 'Something went wrong. Try again.');

function Login() {
  const router = useRouter();
  const invitedEmail = useSearchParams().get('email') ?? '';
  const { data: me } = useTekronMe();
  const refreshMe = useRefreshTekronMe();
  const [phase, setPhase] = useState<'form' | 'sending' | 'verifying'>('form');
  const [sentTo, setSentTo] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  // Also listens for hash changes: opening the emailed link in this same tab does not reload the page.
  useEffect(() => {
    const signInFromHash = async () => {
      const token = new URLSearchParams(window.location.hash.slice(1)).get('token');
      if (!token) return;
      // The link works once, so drop it from the URL before anything can submit it twice.
      window.history.replaceState(null, '', '/tekron/login');
      setPhase('verifying');
      setSentTo(null);
      setError(null);
      try {
        await tekronFetch('/auth/verify', { method: 'POST', body: { token } });
        await refreshMe();
      } catch (err) {
        setError(messageOf(err));
      }
      setPhase('form');
    };
    signInFromHash();
    window.addEventListener('hashchange', signInFromHash);
    return () => window.removeEventListener('hashchange', signInFromHash);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    if (me && phase !== 'verifying') router.replace(me.profile.is_onboarded ? '/tekron' : '/tekron/onboarding');
  }, [me, phase, router]);

  const requestLink = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const email = String(new FormData(e.currentTarget).get('email')).trim();
    setPhase('sending');
    setError(null);
    try {
      await tekronFetch('/auth/request-link', { method: 'POST', body: { email } });
      setSentTo(email);
    } catch (err) {
      setError(messageOf(err));
    }
    setPhase('form');
  };

  if (phase === 'verifying' || me) return <p className="tk-soft" role="status">Signing you in…</p>;

  if (sentTo) {
    return (
      <div className="tk-stack" role="status">
        <h1>Check your email</h1>
        <p className="tk-soft">We sent a sign-in link to {sentTo}. It works once and expires in 15 minutes.</p>
        {process.env.NODE_ENV === 'development' && (
          <p className="tk-soft tk-small">Local development: without Mailpit running, the link is printed in the API server console.</p>
        )}
        <p><button type="button" className="tk-link" onClick={() => setSentTo(null)}>Use a different email</button></p>
      </div>
    );
  }

  return (
    <div className="tk-stack">
      <h1>Sign in to Tekron</h1>
      <p className="tk-soft">Use the email you registered with on Unstop. Any college is welcome, and there is no password: we email you a link.</p>
      <form className="tk-form" onSubmit={requestLink}>
        <div className="tk-field">
          <label htmlFor="tk-login-email">Email</label>
          <input id="tk-login-email" name="email" type="email" required autoComplete="email" defaultValue={invitedEmail} />
        </div>
        {error && <p className="tk-error" role="alert">{error}</p>}
        <button className="tk-btn tk-btn-solid" disabled={phase === 'sending'}>{phase === 'sending' ? 'Sending…' : 'Email me a sign-in link'}</button>
      </form>
    </div>
  );
}

export default function TekronLoginPage() {
  return (
    <div className="tk-narrow tk-plate">
      <Suspense>
        <Login />
      </Suspense>
    </div>
  );
}
