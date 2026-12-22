// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import React from 'react';
import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import '@testing-library/jest-dom/vitest';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import TekronHubPage from '../app/tekron/page';
import TekronLoginPage from '../app/tekron/login/page';
import { ProfileForm } from '../components/tekron/ProfileForm';
import { formatRange, type TekronEvent, type TekronMe } from '../lib/tekron';

const router = { push: vi.fn(), replace: vi.fn() };
vi.mock('next/navigation', () => ({
  useRouter: () => router,
  useSearchParams: () => new URLSearchParams('email=meera@example.net'),
}));

const event = (over: Partial<TekronEvent>): TekronEvent => ({
  id: 'e1',
  title: 'Chrono Hack',
  slug: 'chrono-hack',
  description: 'A hackathon',
  venue: 'Innovation Lab',
  start_time: '2099-01-21T04:30:00Z',
  end_time: '2099-01-22T04:30:00Z',
  unstop_url: 'https://unstop.com/x',
  submission_instructions: 'Submit the repo',
  status: 'published',
  ...over,
});
const forum = event({ id: 'e2', title: 'Futures Forum', unstop_url: null });

const student = (over: Partial<TekronMe['profile']> = {}): TekronMe => ({
  email: 'meera@example.net',
  profile: { name: 'Meera', age: 21, gender: 'female', college: 'COEP', phone: '9800000004', avatar_url: null, is_onboarded: true, ...over },
  registrations: [{ status: 'registered', source: 'unstop_csv', team_name: 'Orbit', unstop_registration_id: 'UNS-1', event: event({}) }],
});

let me: TekronMe | null;
const calls: { path: string; method: string; credentials?: string; body?: unknown }[] = [];

beforeEach(() => {
  me = student();
  calls.length = 0;
  router.replace.mockClear();
  vi.stubGlobal('fetch', vi.fn(async (url: string, init: RequestInit) => {
    const path = String(url).split('/v1/tekron')[1];
    calls.push({ path, method: init.method!, credentials: init.credentials, body: init.body ? JSON.parse(String(init.body)) : undefined });
    if (path === '/me') return me ? Response.json(me) : Response.json({ detail: 'Sign in' }, { status: 401 });
    if (path === '/events') return Response.json({ data: [event({}), forum] });
    return new Response(null, { status: 204 });
  }));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.location.hash = '';
});

const show = (ui: React.ReactElement) =>
  render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>{ui}</QueryClientProvider>);

describe('Tekron hub', () => {
  it('shows a signed-in student their event with venue, team and submission details', async () => {
    show(<TekronHubPage />);
    expect(await screen.findByText('Innovation Lab')).toBeInTheDocument();
    expect(screen.getByText('Orbit')).toBeInTheDocument();
    expect(screen.getByText('Submit the repo')).toBeInTheDocument();
  });

  it('registers directly for events that are not on Unstop', async () => {
    show(<TekronHubPage />);
    await userEvent.click(await screen.findByRole('button', { name: 'Register' }));
    expect(calls).toContainEqual(expect.objectContaining({ path: '/events/e2/register', method: 'POST', credentials: 'include' }));
  });

  it('keeps signed-out visitors on the page instead of the campus login', async () => {
    me = null;
    show(<TekronHubPage />);
    expect(await screen.findByRole('link', { name: 'Sign in with email' })).toHaveAttribute('href', '/tekron/login');
    expect(await screen.findByText('Futures Forum')).toBeInTheDocument();
    expect(router.replace).not.toHaveBeenCalled();
  });

  it('sends a student without a profile to onboarding', async () => {
    me = student({ is_onboarded: false });
    show(<TekronHubPage />);
    await waitFor(() => expect(router.replace).toHaveBeenCalledWith('/tekron/onboarding'));
  });
});

describe('Tekron sign-in', () => {
  it('uses the emailed token once and removes it from the URL', async () => {
    me = null;
    window.location.hash = '#token=abc';
    show(<TekronLoginPage />);
    await waitFor(() => expect(calls).toContainEqual(expect.objectContaining({ path: '/auth/verify', body: { token: 'abc' } })));
    expect(window.location.hash).toBe('');
    expect(calls.filter((c) => c.path === '/auth/verify')).toHaveLength(1);
  });

  it('pre-fills the invited email', async () => {
    me = null;
    show(<TekronLoginPage />);
    expect(await screen.findByLabelText('Email')).toHaveValue('meera@example.net');
  });
});

it('locks the email and submits the edited profile', async () => {
  const onSaved = vi.fn();
  show(<ProfileForm me={student()} submitLabel="Save profile" onSaved={onSaved} />);
  expect(screen.getByLabelText('Email')).toHaveAttribute('readonly');
  await userEvent.clear(screen.getByLabelText('College'));
  await userEvent.type(screen.getByLabelText('College'), 'PICT');
  await userEvent.click(screen.getByRole('button', { name: 'Save profile' }));
  await waitFor(() => expect(onSaved).toHaveBeenCalled());
  expect(calls.find((c) => c.path === '/profile')?.body).toMatchObject({ college: 'PICT', age: 21, gender: 'female' });
});

it('shows times in campus time and omits a repeated date', () => {
  const range = formatRange({ start_time: '2027-01-22T05:30:00Z', end_time: '2027-01-22T11:30:00Z' });
  expect(range).toMatch(/22 Jan, 11:00\sam to 5:00\spm$/i);
});
