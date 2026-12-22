'use client';

import { useRouter } from 'next/navigation';
import { ProfileForm } from '../../../components/tekron/ProfileForm';
import { RequireStudent } from '../../../components/tekron/RequireStudent';

export default function TekronOnboardingPage() {
  const router = useRouter();
  return (
    <div className="tk-narrow tk-plate">
      <RequireStudent>
        {(me) => (
          <div className="tk-stack">
            <h1>Complete your profile</h1>
            <p className="tk-soft">Organisers use this to check you in and reach you about your events.{me.profile.name && ' We filled in what you gave Unstop, so check it before you save.'}</p>
            <ProfileForm me={me} submitLabel="Save and see my events" onSaved={() => router.replace('/tekron')} />
          </div>
        )}
      </RequireStudent>
    </div>
  );
}
