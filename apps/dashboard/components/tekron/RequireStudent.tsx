'use client';

import { useEffect, type ReactNode } from 'react';
import { useRouter } from 'next/navigation';
import { useTekronMe, type TekronMe } from '../../lib/tekron';

export function LoadError({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <div className="tk-stack" role="alert" style={{ justifyItems: 'start' }}>
      <p className="tk-error">{message}</p>
      <button type="button" className="tk-btn" onClick={onRetry}>Try again</button>
    </div>
  );
}

/** Renders children for a signed-in student; sends everyone else to sign in. */
export function RequireStudent({ children }: { children: (me: TekronMe) => ReactNode }) {
  const router = useRouter();
  const { data: me, error, refetch } = useTekronMe();

  useEffect(() => {
    if (me === null) router.replace('/tekron/login');
  }, [me, router]);

  if (error) return <LoadError message={error.message} onRetry={refetch} />;
  if (!me) return <p className="tk-soft" role="status">Loading…</p>;
  return children(me);
}
