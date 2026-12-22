'use client';

import { useEffect, useState, type FormEvent } from 'react';
import Link from 'next/link';
import { useQueryClient } from '@tanstack/react-query';
import { ApiError, apiClient, refreshToken } from '../../../lib/api';
import { getWebAuthStore } from '../../../lib/auth-store';
import { LoadError } from '../../../components/tekron/RequireStudent';
import { formatDate, tekronFetch, useTekronAdminEvents, useTekronEmails, type TekronImportSummary } from '../../../lib/tekron';

function SignInGate({ denied = false, onSignedIn }: { denied?: boolean; onSignedIn: () => void }) {
  const [error, setError] = useState<string | null>(null);

  const devSignIn = async () => {
    try {
      const { access_token } = await tekronFetch<{ access_token: string }>('/admin/dev-login', { method: 'POST' });
      getWebAuthStore().setAccessToken(access_token);
      onSignedIn();
    } catch {
      setError('Local admin sign-in is off. Run scripts/seed-tekron.js and start the API with TEKRON_DEV_ADMIN_ID set.');
    }
  };

  return (
    <div className="tk-narrow tk-plate tk-stack">
      <h1>Tekron admin</h1>
      <p className="tk-soft">
        {denied
          ? 'Your campus account does not have access. Tekron admin is for platform, faculty and club admins.'
          : 'Sign in with a campus account that is a platform, faculty or club admin.'}
      </p>
      <div className="tk-actions">
        {!denied && <Link className="tk-btn tk-btn-solid" href="/login?return_to=/tekron/admin">Sign in with campus account</Link>}
        {process.env.NODE_ENV === 'development' && (
          <button type="button" className="tk-btn" onClick={devSignIn}>Use local dev admin</button>
        )}
      </div>
      {error && <p className="tk-error" role="alert">{error}</p>}
    </div>
  );
}

function ImportSummary({ summary }: { summary: TekronImportSummary }) {
  const cells: [string, number][] = [
    ['Total rows', summary.total_rows],
    ['Newly added', summary.added],
    ['Duplicates skipped', summary.duplicates],
    ['Emails triggered', summary.emails_queued],
    ['Rows without a valid email', summary.invalid_rows],
  ];
  return (
    <div className="tk-stack" role="status">
      <h3>Import finished</h3>
      <dl className="tk-summary">
        {cells.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}
      </dl>
      {summary.invalid_lines.length > 0 && (
        <p className="tk-soft tk-small">Fix the email on line {summary.invalid_lines.join(', ')} of the file and import it again. Rows already added will be skipped.</p>
      )}
    </div>
  );
}

function AdminConsole() {
  const queryClient = useQueryClient();
  const events = useTekronAdminEvents(true);
  const emails = useTekronEmails(events.isSuccess);
  const [importing, setImporting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [summary, setSummary] = useState<TekronImportSummary | null>(null);

  const importCsv = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const upload = new FormData();
    upload.set('file', form.get('file') as File);
    setImporting(true);
    setError(null);
    setSummary(null);
    try {
      setSummary(await apiClient<TekronImportSummary>(`/v1/tekron/admin/events/${form.get('event')}/import`, { method: 'POST', body: upload }));
      await queryClient.invalidateQueries({ queryKey: ['tekron', 'admin'] });
    } catch (err) {
      setError(err instanceof Error ? err.message : 'The import failed. Try again.');
    } finally {
      setImporting(false);
    }
  };

  if (events.error) {
    if (events.error instanceof ApiError && events.error.status === 403) {
      return <SignInGate denied onSignedIn={events.refetch} />;
    }
    return <LoadError message={events.error.message} onRetry={events.refetch} />;
  }
  if (!events.data) return <p className="tk-soft" role="status">Loading…</p>;

  return (
    <>
      <h1>Tekron admin</h1>
      <section className="tk-section" style={{ marginTop: 40 }} aria-labelledby="import-title">
        <h2 id="import-title">Import Unstop registrations</h2>
        <p className="tk-soft">Each new student gets one welcome email. Importing the same file again adds nothing twice and only retries emails that failed.</p>
        <form className="tk-plate tk-form" onSubmit={importCsv}>
          <div className="tk-form-row">
            <div className="tk-field">
              <label htmlFor="tk-event">Event</label>
              <select id="tk-event" name="event" required defaultValue="">
                <option value="" disabled>Choose an event</option>
                {events.data.map((ev) => (
                  <option key={ev.id} value={ev.id}>{ev.title}, {formatDate(ev.start_time)} ({ev.registration_count} on the list{ev.status === 'published' ? '' : `, ${ev.status}`})</option>
                ))}
              </select>
            </div>
            <div className="tk-field">
              <label htmlFor="tk-file">Registrations CSV</label>
              <input id="tk-file" name="file" type="file" accept=".csv,text/csv" required />
            </div>
          </div>
          {error && <p className="tk-error" role="alert">{error}</p>}
          <button className="tk-btn tk-btn-solid" style={{ justifySelf: 'start' }} disabled={importing}>{importing ? 'Importing…' : 'Import registrations'}</button>
        </form>
        {summary && <ImportSummary summary={summary} />}
      </section>

      <section className="tk-section" aria-labelledby="emails-title">
        <h2 id="emails-title">Welcome emails</h2>
        {emails.error && <LoadError message={emails.error.message} onRetry={emails.refetch} />}
        {emails.data?.length === 0 && <p className="tk-soft">No emails yet. They appear here after an import.</p>}
        {!!emails.data?.length && (
          <div className="tk-table-wrap">
            <table className="tk-table">
              <thead><tr><th scope="col">Recipient</th><th scope="col">Status</th><th scope="col">Email</th></tr></thead>
              <tbody>
                {emails.data.map((mail) => (
                  <tr key={mail.id}>
                    <td>{mail.recipient_email}</td>
                    <td className={mail.status === 'failed' ? 'tk-error' : undefined}>
                      {{ queued: 'Queued', sent: 'Sent', failed: 'Failed' }[mail.status]}
                      {mail.error_message && <span className="tk-small"><br />{mail.error_message}</span>}
                    </td>
                    <td>{mail.body_text ? <details><summary>{mail.subject}</summary><p>{mail.body_text}</p></details> : mail.subject}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </>
  );
}

export default function TekronAdminPage() {
  const [session, setSession] = useState<'checking' | 'signed-in' | 'signed-out'>('checking');

  useEffect(() => {
    const restore = async () => {
      const store = getWebAuthStore();
      if (!store.accessToken) {
        const result = await refreshToken();
        if (result.status === 'SUCCESS') store.setAccessToken(result.token);
      }
      setSession(store.accessToken ? 'signed-in' : 'signed-out');
    };
    restore();
  }, []);

  if (session === 'checking') return <p className="tk-soft" role="status">Loading…</p>;
  return session === 'signed-in' ? <AdminConsole /> : <SignInGate onSignedIn={() => setSession('signed-in')} />;
}
