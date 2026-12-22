'use client';

import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import { useQueryClient } from '@tanstack/react-query';
import { tekronFetch, useTekronMe } from '../../lib/tekron';

function Emblem() {
  return (
    <svg viewBox="0 0 64 64" fill="none" stroke="#fff" strokeLinecap="round" aria-hidden="true">
      <circle cx="32" cy="32" r="29.5" strokeOpacity=".5" strokeWidth="2" />
      <path d="M11.14 11.14A29.5 29.5 0 0 1 52.86 11.14" strokeWidth="3.4" />
      <path d="M32 1v3M63 32h-3M32 63v-3M1 32h3" strokeWidth="3" />
      <path d="M32 7 54.5 46h-45Z" strokeWidth="4.8" strokeLinejoin="round" />
      <path d="M32 33 39.8 28.5" strokeWidth="2.4" />
      <path d="M32 33 26.6 29.9" strokeWidth="3.2" />
    </svg>
  );
}

export function TekronHeader() {
  const pathname = usePathname();
  const router = useRouter();
  const queryClient = useQueryClient();
  const isAdmin = pathname === '/tekron/admin';
  const { data: me } = useTekronMe();

  const signOut = async () => {
    await tekronFetch('/auth/logout', { method: 'POST' }).catch(() => undefined);
    await queryClient.invalidateQueries({ queryKey: ['tekron', 'me'] });
    router.push('/tekron');
  };

  return (
    <header className="tk-header">
      <Link href="/tekron" className="tk-lockup" aria-label="Tekron 3.0 home">
        <Emblem />
        <span className="tk-wordmark">TEKRON 3.0</span>
      </Link>
      <nav className="tk-nav" aria-label="Tekron">
        <Link href="/tekron" aria-current={pathname === '/tekron' ? 'page' : undefined}>Events</Link>
        {me && (
          <>
            <Link href="/tekron/profile" aria-current={pathname === '/tekron/profile' ? 'page' : undefined}>Profile</Link>
            <button type="button" onClick={signOut}>Sign out</button>
          </>
        )}
        {me === null && !isAdmin && pathname !== '/tekron/login' && (
          <Link href="/tekron/login" className="tk-btn">Sign in</Link>
        )}
      </nav>
    </header>
  );
}
