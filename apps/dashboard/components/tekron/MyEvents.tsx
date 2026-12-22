import { formatDay, formatMonth, formatRange, type TekronRegistration } from '../../lib/tekron';

function statusLabel({ status, event }: TekronRegistration): string {
  if (event.status === 'cancelled') return 'Cancelled';
  return status === 'registered' ? 'Registered' : 'Interested, not registered yet';
}

export function MyEvents({ registrations }: { registrations: TekronRegistration[] }) {
  return (
    <ol className="tk-rail">
      {registrations.map((reg) => (
        <li key={reg.event.id}>
          <div className="tk-date" aria-hidden="true">
            <b>{formatDay(reg.event.start_time)}</b>
            <span>{formatMonth(reg.event.start_time)}</span>
          </div>
          <article className="tk-plate tk-stack">
            <div className="tk-event-head">
              <h3>{reg.event.title}</h3>
              <span className={`tk-status ${reg.status === 'interested' ? 'tk-status-quiet' : ''}`}>{statusLabel(reg)}</span>
            </div>
            <dl className="tk-facts">
              <div><dt>Venue</dt><dd>{reg.event.venue}</dd></div>
              <div><dt>When</dt><dd>{formatRange(reg.event)}</dd></div>
              {reg.team_name && <div><dt>Team</dt><dd>{reg.team_name}</dd></div>}
              {reg.unstop_registration_id && <div><dt>Unstop registration</dt><dd>{reg.unstop_registration_id}</dd></div>}
            </dl>
            <div className="tk-submission">
              <h4>Submissions and updates</h4>
              <p>{reg.event.submission_instructions ?? 'Nothing to submit yet. Updates from the organisers will show up here.'}</p>
              {reg.event.unstop_url && (
                <p><a className="tk-link" href={reg.event.unstop_url} target="_blank" rel="noopener noreferrer">Open on Unstop</a></p>
              )}
            </div>
          </article>
        </li>
      ))}
    </ol>
  );
}
