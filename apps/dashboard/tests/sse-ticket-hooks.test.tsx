import React from 'react';
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, cleanup, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useEventLiveUpdates } from '../hooks/useEventLiveUpdates';
import { useRealtimeNotifications } from '../hooks/useRealtimeNotifications';

const mockApiClient = vi.fn();
vi.mock('../lib/api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../lib/api')>();
  return {
    ...actual,
    API_BASE_URL: 'http://localhost:3001',
    apiClient: (...args: any[]) => mockApiClient(...args),
  };
});

vi.mock('../lib/auth-store', () => ({
  getWebAuthStore: () => ({ accessToken: 'long-lived-jwt-secret' }),
}));

class MockEventSource {
  static instances: MockEventSource[] = [];
  static CLOSED = 2;
  url: string;
  readyState = 1;
  onopen: (() => void) | null = null;
  onmessage: ((e: { data: string }) => void) | null = null;
  onerror: (() => void) | null = null;
  close = vi.fn(() => {
    this.readyState = MockEventSource.CLOSED;
  });

  constructor(url: string) {
    this.url = url;
    MockEventSource.instances.push(this);
  }
}

describe('Phase I SSE Ticket & Resync Hooks', () => {
  beforeEach(() => {
    MockEventSource.instances = [];
    mockApiClient.mockReset();
    (globalThis as any).EventSource = MockEventSource;
  });

  afterEach(() => {
    cleanup();
  });

  it('useEventLiveUpdates mints a scoped SSE ticket and never exposes the access JWT in URL', async () => {
    mockApiClient.mockResolvedValueOnce({ ticket: 'sse_v1.scoped.event', expires_in: 60 });
    const qc = new QueryClient();
    qc.setQueryData(['event', 'evt-1'], { id: 'evt-1', registrationCount: 5 });

    function TestComp() {
      useEventLiveUpdates('evt-1');
      return null;
    }

    render(
      <QueryClientProvider client={qc}>
        <TestComp />
      </QueryClientProvider>
    );

    await waitFor(() => expect(MockEventSource.instances.length).toBe(1));
    const es = MockEventSource.instances[0];
    expect(es.url).toBe('http://localhost:3001/v1/events/evt-1/live?ticket=sse_v1.scoped.event');
    expect(es.url).not.toContain('long-lived-jwt-secret');

    es.onmessage?.({ data: JSON.stringify({ type: 'registration_count', payload: { count: 9 } }) });
    expect((qc.getQueryData(['event', 'evt-1']) as any).registrationCount).toBe(9);
  });

  it('useRealtimeNotifications mints a scoped SSE ticket and invalidates on RESYNC_REQUIRED', async () => {
    mockApiClient.mockResolvedValueOnce({ ticket: 'sse_v1.scoped.notif', expires_in: 60 });
    const qc = new QueryClient();
    const invalidateSpy = vi.spyOn(qc, 'invalidateQueries');

    function TestComp() {
      useRealtimeNotifications();
      return null;
    }

    const { unmount } = render(
      <QueryClientProvider client={qc}>
        <TestComp />
      </QueryClientProvider>
    );

    await waitFor(() => expect(MockEventSource.instances.length).toBe(1));
    const es = MockEventSource.instances[0];
    expect(es.url).toBe('http://localhost:3001/v1/notifications/live?ticket=sse_v1.scoped.notif');
    expect(es.url).not.toContain('long-lived-jwt-secret');

    es.onmessage?.({ data: JSON.stringify({ type: 'RESYNC_REQUIRED', reason: 'cursor_not_found' }) });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['notifications'] });

    unmount();
    expect(es.close).toHaveBeenCalled();
  });
});

