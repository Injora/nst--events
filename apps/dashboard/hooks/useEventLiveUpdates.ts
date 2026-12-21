import { useEffect } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { getWebAuthStore } from '../lib/auth-store';
import { apiClient, API_BASE_URL } from '../lib/api';
import { EventDetail } from './useEventDetail';

export function useEventLiveUpdates(eventId: string) {
  const queryClient = useQueryClient();

  useEffect(() => {
    const authStore = getWebAuthStore();
    const token = authStore.accessToken;

    if (!token || typeof EventSource === 'undefined') return;

    let cancelled = false;
    let eventSource: EventSource | null = null;

    let timer: ReturnType<typeof setTimeout> | undefined;
    let retries = 0;
    const reconnect = () => {
      if (cancelled || timer !== undefined) return;
      timer = setTimeout(() => {
        timer = undefined;
        void connect();
      }, Math.min(30000, 1000 * 2 ** retries++));
    };
    const connect = async () => {
      let queryParam: string;
      try {
        const res = await apiClient<{ ticket: string }>('/v1/sse/ticket', {
          method: 'POST',
          body: JSON.stringify({ stream: 'event_live', event_id: eventId }),
        });
        if (!res?.ticket) return reconnect();
        queryParam = `ticket=${encodeURIComponent(res.ticket)}`;
      } catch {
        if (getWebAuthStore().accessToken) reconnect();
        return;
      }

      if (cancelled) return;

      const sseUrl = `${API_BASE_URL}/v1/events/${eventId}/live?${queryParam}`;
      eventSource = new EventSource(sseUrl);

      eventSource.onerror = () => {
        eventSource?.close();
        reconnect();
      };
      eventSource.onopen = () => {
        if (retries) void queryClient.invalidateQueries({ queryKey: ['event', eventId] });
        retries = 0;
      };
      eventSource.onmessage = (e) => {
        try {
          const data = JSON.parse(e.data);

          if (data.type === 'registration_count' && data.payload && typeof data.payload.count === 'number') {
            // Immutably update the query cache, preserving other fields
            queryClient.setQueryData<EventDetail>(['event', eventId], (oldEvent) => {
              if (!oldEvent) return oldEvent;
              return {
                ...oldEvent,
                registrationCount: data.payload.count,
              };
            });
          } else if (data.type === 'RESYNC_REQUIRED') {
            queryClient.invalidateQueries({ queryKey: ['event', eventId] });
          }
          // waitlist_update and heartbeat are acknowledged per contract but require no UX change here.
        } catch {
          // Silent catch for JSON parse errors
        }
      };
    };

    void connect();

    return () => {
      cancelled = true;
      clearTimeout(timer);
      eventSource?.close();
    };
  }, [eventId, queryClient]);
}
