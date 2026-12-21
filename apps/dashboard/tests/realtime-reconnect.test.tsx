// @vitest-environment jsdom
import React from 'react';
import { renderHook, act } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { expect, test, vi } from 'vitest';
import { useRealtimeNotifications } from '../hooks/useRealtimeNotifications';
import { apiClient } from '../lib/api';

vi.mock('../lib/api', () => ({ API_BASE_URL: '', apiClient: vi.fn() }));
vi.mock('../lib/auth-store', () => ({ getWebAuthStore: () => ({ accessToken: 'test' }) }));

test('stream retries mint new tickets and invalidate unread counts', async () => {
  const client = new QueryClient();
  const key = ['notifications', 'unread-count'];
  client.setQueryData(key, { unread_count: 0 });
  const streams: Stream[] = [];
  class Stream {
    close = vi.fn();
    onerror?: () => void;
    onmessage?: (event: { data: string }) => void;
    constructor(readonly url: string) { streams.push(this); }
  }
  vi.stubGlobal('EventSource', Stream);
  vi.useFakeTimers();
  vi.mocked(apiClient).mockResolvedValueOnce({ ticket: 'first' }).mockResolvedValueOnce({ ticket: 'second' });
  const hook = renderHook(useRealtimeNotifications, {
    wrapper: ({ children }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>,
  });
  try {
    await act(async () => { await vi.advanceTimersByTimeAsync(0); });
    expect(streams[0].url).toContain('ticket=first');
    streams[0].onmessage?.({ data: '{"type":"NOTIFICATION_CREATED"}' });
    expect(client.getQueryState(key)?.isInvalidated).toBe(true);
    streams[0].onerror?.();
    expect(streams[0].close).toHaveBeenCalled();
    await act(async () => { await vi.advanceTimersByTimeAsync(1000); });
    expect(streams[1].url).toContain('ticket=second');
  } finally {
    hook.unmount();
    client.clear();
    vi.useRealTimers();
    vi.unstubAllGlobals();
  }
});
