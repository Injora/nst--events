import { useQuery, useQueryClient } from '@tanstack/react-query';
import { API_BASE_URL, ApiError, apiClient } from './api';

export interface TekronEvent {
  id: string;
  title: string;
  slug: string;
  description: string;
  venue: string;
  start_time: string;
  end_time: string;
  unstop_url: string | null;
  submission_instructions: string | null;
  status: 'draft' | 'published' | 'cancelled';
}

export interface TekronAdminEvent extends TekronEvent {
  registration_count: number;
}

export type TekronGender = 'female' | 'male' | 'non_binary' | 'undisclosed';

export interface TekronProfile {
  name: string | null;
  age: number | null;
  gender: TekronGender | null;
  college: string | null;
  phone: string | null;
  avatar_url: string | null;
  is_onboarded: boolean;
}

export interface TekronRegistration {
  status: 'registered' | 'interested';
  source: 'unstop_csv' | 'direct';
  team_name: string | null;
  unstop_registration_id: string | null;
  event: TekronEvent;
}

export interface TekronMe {
  email: string;
  profile: TekronProfile;
  registrations: TekronRegistration[];
}

export interface TekronEmail {
  id: string;
  recipient_email: string;
  subject: string;
  body_text: string | null;
  status: 'queued' | 'sent' | 'failed';
  sent_at: string | null;
  error_message: string | null;
}

export interface TekronImportSummary {
  total_rows: number;
  added: number;
  duplicates: number;
  invalid_rows: number;
  invalid_lines: number[];
  emails_queued: number;
}

export const GENDER_LABELS: Record<TekronGender, string> = {
  female: 'Female',
  male: 'Male',
  non_binary: 'Non-binary',
  undisclosed: 'Prefer not to say',
};

/**
 * Calls a student endpoint with the HttpOnly tekron_session cookie. Kept apart from apiClient because
 * that client drops cookies and sends any 401 to the campus login, which external students cannot use.
 */
export async function tekronFetch<T = void>(path: string, options: { method?: string; body?: unknown } = {}): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`${API_BASE_URL}/v1/tekron${path}`, {
      method: options.method ?? 'GET',
      headers: { 'Content-Type': 'application/json', 'X-Client-Platform': 'web' },
      credentials: 'include',
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
      signal: AbortSignal.timeout(15000),
    });
  } catch {
    throw new ApiError(0, 'Could not reach the server. Check your connection and try again.', null);
  }
  if (!res.ok) {
    const problem = await res.json().catch(() => null);
    throw new ApiError(res.status, problem?.detail ?? 'Something went wrong. Try again.', problem);
  }
  return (res.status === 204 ? undefined : await res.json()) as T;
}

/** The signed-in student, or null when signed out. */
export function useTekronMe() {
  return useQuery<TekronMe | null>({
    queryKey: ['tekron', 'me'],
    queryFn: () =>
      tekronFetch<TekronMe>('/me').catch((err) => {
        if (err instanceof ApiError && err.status === 401) return null;
        throw err;
      }),
  });
}

export function useRefreshTekronMe() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: ['tekron', 'me'] });
}

export function useTekronEvents() {
  return useQuery({
    queryKey: ['tekron', 'events'],
    queryFn: () => tekronFetch<{ data: TekronEvent[] }>('/events').then((r) => r.data),
  });
}

export function useTekronAdminEvents(enabled: boolean) {
  return useQuery({
    queryKey: ['tekron', 'admin', 'events'],
    queryFn: () => apiClient<{ data: TekronAdminEvent[] }>('/v1/tekron/admin/events').then((r) => r.data),
    enabled,
    retry: false,
  });
}

/** Polls while anything is still queued, so the log settles on its own after an import. */
export function useTekronEmails(enabled: boolean) {
  return useQuery({
    queryKey: ['tekron', 'admin', 'emails'],
    queryFn: () => apiClient<{ data: TekronEmail[] }>('/v1/tekron/admin/emails').then((r) => r.data),
    enabled,
    retry: false,
    refetchInterval: (query) => (query.state.data?.some((e) => e.status === 'queued') ? 1500 : false),
  });
}

// The fest runs on campus, so times always read in campus time.
const format = (options: Intl.DateTimeFormatOptions) => {
  const formatter = new Intl.DateTimeFormat('en-IN', { timeZone: 'Asia/Kolkata', ...options });
  // Non-breaking space keeps "5:00 pm" on one line.
  return (iso: string) => formatter.format(new Date(iso)).replace(/ (?=[ap]m)/i, '\u00a0');
};
export const formatDay = format({ day: '2-digit' });
export const formatMonth = format({ month: 'short' });
export const formatDate = format({ weekday: 'short', day: 'numeric', month: 'short' });
export const formatTime = format({ hour: 'numeric', minute: '2-digit' });

export function formatRange(event: Pick<TekronEvent, 'start_time' | 'end_time'>): string {
  const start = `${formatDate(event.start_time)}, ${formatTime(event.start_time)}`;
  const sameDay = formatDate(event.start_time) === formatDate(event.end_time);
  return `${start} to ${sameDay ? '' : `${formatDate(event.end_time)}, `}${formatTime(event.end_time)}`;
}
