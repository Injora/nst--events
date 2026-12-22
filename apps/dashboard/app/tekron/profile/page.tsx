/* eslint-disable @next/next/no-img-element */
'use client';

import { useState } from 'react';
import Link from 'next/link';
import { MyEvents } from '../../../components/tekron/MyEvents';
import { ProfileForm } from '../../../components/tekron/ProfileForm';
import { RequireStudent } from '../../../components/tekron/RequireStudent';
import { GENDER_LABELS, type TekronMe } from '../../../lib/tekron';

function Profile({ me }: { me: TekronMe }) {
  const { profile } = me;
  const [editing, setEditing] = useState(!profile.is_onboarded);
  const facts = [
    ['Email', me.email],
    ['Phone number', profile.phone],
    ['College', profile.college],
    ['Age', profile.age],
    ['Gender', profile.gender && GENDER_LABELS[profile.gender]],
  ];

  return (
    <>
      <div className="tk-narrow tk-plate tk-stack">
        {editing ? (
          <>
            <h1>Edit profile</h1>
            <ProfileForm me={me} submitLabel="Save profile" onSaved={() => setEditing(false)} />
            {profile.is_onboarded && <p><button type="button" className="tk-link" onClick={() => setEditing(false)}>Cancel</button></p>}
          </>
        ) : (
          <>
            <div className="tk-avatar-row">
              <div className="tk-avatar">
                {profile.avatar_url ? <img src={profile.avatar_url} alt="" /> : <span aria-hidden="true">{profile.name?.charAt(0).toUpperCase()}</span>}
              </div>
              <h1>{profile.name}</h1>
            </div>
            <dl className="tk-facts">
              {facts.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}
            </dl>
            <button type="button" className="tk-btn" style={{ justifySelf: 'start' }} onClick={() => setEditing(true)}>Edit profile</button>
          </>
        )}
      </div>
      <section className="tk-section" aria-labelledby="profile-events">
        <h2 id="profile-events">Registered events</h2>
        {me.registrations.length > 0
          ? <MyEvents registrations={me.registrations} />
          : <p className="tk-soft">No events yet. <Link className="tk-link" href="/tekron#explore">Explore the line-up</Link></p>}
      </section>
    </>
  );
}

export default function TekronProfilePage() {
  return <RequireStudent>{(me) => <Profile me={me} />}</RequireStudent>;
}
