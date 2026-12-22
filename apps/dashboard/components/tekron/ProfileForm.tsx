/* eslint-disable @next/next/no-img-element */
'use client';

import { useState, type ChangeEvent, type FormEvent } from 'react';
import { GENDER_LABELS, tekronFetch, useRefreshTekronMe, type TekronMe } from '../../lib/tekron';

const AVATAR_PX = 256;

/** Crops to a small square JPEG so the picture fits in the profile itself. */
async function toAvatarDataUrl(file: File): Promise<string> {
  const image = await createImageBitmap(file);
  const side = Math.min(image.width, image.height);
  const canvas = document.createElement('canvas');
  canvas.width = canvas.height = AVATAR_PX;
  canvas
    .getContext('2d')!
    .drawImage(image, (image.width - side) / 2, (image.height - side) / 2, side, side, 0, 0, AVATAR_PX, AVATAR_PX);
  return canvas.toDataURL('image/jpeg', 0.85);
}

export function ProfileForm({ me, submitLabel, onSaved }: { me: TekronMe; submitLabel: string; onSaved: () => void }) {
  const { profile } = me;
  const refreshMe = useRefreshTekronMe();
  const [avatar, setAvatar] = useState(profile.avatar_url);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const pickAvatar = async (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setError(null);
    try {
      setAvatar(await toAvatarDataUrl(file));
    } catch {
      setError('That picture could not be opened. Choose a JPEG, PNG or WebP image.');
    }
  };

  const save = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const data = new FormData(e.currentTarget);
    setSaving(true);
    setError(null);
    try {
      await tekronFetch('/profile', {
        method: 'PUT',
        body: {
          name: data.get('name'),
          age: Number(data.get('age')),
          gender: data.get('gender'),
          college: data.get('college'),
          phone: data.get('phone'),
          avatar_url: avatar,
        },
      });
      await refreshMe();
      onSaved();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Your profile could not be saved. Try again.');
    } finally {
      setSaving(false);
    }
  };

  return (
    <form className="tk-form" onSubmit={save}>
      <div className="tk-field">
        <label htmlFor="tk-email">Email</label>
        <input id="tk-email" type="email" value={me.email} readOnly aria-describedby="tk-email-note" />
        <span id="tk-email-note" className="tk-small tk-soft">Your registrations are matched to this email, so it can&apos;t be changed.</span>
      </div>
      <div className="tk-field">
        <label htmlFor="tk-name">Name</label>
        <input id="tk-name" name="name" required maxLength={120} autoComplete="name" defaultValue={profile.name ?? ''} />
      </div>
      <div className="tk-form-row">
        <div className="tk-field">
          <label htmlFor="tk-age">Age</label>
          <input id="tk-age" name="age" type="number" inputMode="numeric" required min={10} max={100} defaultValue={profile.age ?? ''} />
        </div>
        <div className="tk-field">
          <label htmlFor="tk-gender">Gender</label>
          <select id="tk-gender" name="gender" required defaultValue={profile.gender ?? ''}>
            <option value="" disabled>Choose one</option>
            {Object.entries(GENDER_LABELS).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
          </select>
        </div>
      </div>
      <div className="tk-field">
        <label htmlFor="tk-college">College</label>
        <input id="tk-college" name="college" required maxLength={200} autoComplete="organization" defaultValue={profile.college ?? ''} />
      </div>
      <div className="tk-field">
        <label htmlFor="tk-phone">Phone number</label>
        <input id="tk-phone" name="phone" type="tel" required autoComplete="tel" defaultValue={profile.phone ?? ''} />
      </div>
      <div className="tk-avatar-row">
        <div className="tk-avatar">
          {avatar ? <img src={avatar} alt="Your profile picture" /> : <span aria-hidden="true">{(profile.name ?? me.email).charAt(0).toUpperCase()}</span>}
        </div>
        <div className="tk-field">
          <label htmlFor="tk-avatar">Profile picture (optional)</label>
          <input id="tk-avatar" type="file" accept="image/jpeg,image/png,image/webp" onChange={pickAvatar} />
          {avatar && <button type="button" className="tk-link tk-small" style={{ justifySelf: 'start' }} onClick={() => setAvatar(null)}>Remove picture</button>}
        </div>
      </div>
      {error && <p className="tk-error" role="alert">{error}</p>}
      <button className="tk-btn tk-btn-solid" disabled={saving}>{saving ? 'Saving…' : submitLabel}</button>
    </form>
  );
}
