import { describe, it, expect } from 'vitest';
import type { paths, components } from '../src/generated/openapi';

describe('DEC-10 OpenAPI 3.1 TypeScript Contract Parity', () => {
  it('includes all core dashboard, mobile, and SSE endpoints in generated paths', () => {
    // Compile-time assertions: every migrated endpoint key must exist on paths.
    const expectedPaths: Array<keyof paths> = [
      '/health',
      '/ready',
      '/auth/refresh',
      '/auth/logout',
      '/auth/mobile/login-id-token',
      '/v1/users/me',
      '/v1/users/me/push-token',
      '/v1/users/me/registrations',
      '/v1/users/me/attendance',
      '/v1/academic-batches',
      '/v1/academic-programs',
      '/clubs',
      '/clubs/search',
      '/clubs/{id}',
      '/clubs/{id}/analytics',
      '/clubs/{id}/activity',
      '/v1/events',
      '/v1/events/public',
      '/v1/events/{id}',
      '/v1/events/{id}/register',
      '/v1/events/{id}/teams',
      '/v1/teams/{id}',
      '/v1/teams/{id}/join',
      '/v1/teams/{id}/leave',
      '/v1/attendance/generate-qr',
      '/v1/attendance/mark',
      '/v1/attendance/sync-offline',
      '/v1/attendance/disputes',
      '/v1/notifications',
      '/v1/notifications/unread-count',
      '/v1/notifications/{id}/read',
      '/v1/notifications/read-all',
      '/v1/notifications/preferences',
      '/v1/sse/ticket',
      '/v1/events/{id}/live',
      '/v1/notifications/live',
      '/v1/dashboard/summary',
      '/v1/policies/privacy-policy',
      '/v1/projects',
      '/v1/students',
      '/v1/admin/analytics/overview',
      '/v1/admin/queue/monitoring',
      '/v1/admin/rate-limits',
    ];

    expect(expectedPaths.length).toBe(43);
  });

  it('validates golden RFC 7807 ProblemDetails and domain schema shapes', () => {
    const goldenError: components['schemas']['ProblemDetails'] = {
      type: 'https://api.nstsdc.org/errors/forbidden',
      title: 'Forbidden',
      status: 403,
      detail: 'Offline attendance sync is disabled in V1.',
      code: 'OFFLINE_SYNC_DISABLED',
    };
    const goldenProfile: components['schemas']['UserProfile'] = {
      id: '11111111-1111-1111-1111-111111111111',
      email: 'student@adypu.edu.in',
      full_name: 'Test Student',
      global_role: 'STUDENT',
      avatar_url: null,
      club_memberships: [{ club_id: '22222222-2222-2222-2222-222222222222', role: 'FACULTY_MENTOR' }],
    };
    const goldenTicket: components['schemas']['SSETicketResponse'] = {
      ticket: 'sse_v1.abc.def',
      expires_in: 60,
    };

    expect(goldenError.code).toBe('OFFLINE_SYNC_DISABLED');
    expect(goldenProfile.avatar_url).toBeNull();
    expect(goldenTicket.expires_in).toBe(60);
  });
});

