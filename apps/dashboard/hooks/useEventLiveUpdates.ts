import { useEffect } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { getWebAuthStore } from '../lib/auth-store';
import { apiClient, API_BASE_URL, ApiError } from '../lib/api';
import { EventDetail } from './useEventDetail';

export function useEventLiveUpdates(eventId: string) {
  const queryClient = useQueryClient();

  useEffect(() => {
    const authStore = getWebAuthStore();
    const token = authStore.accessToken;

    if (!token || typeof EventSource === 'undefined') return;

    let cancelled = false;
    let eventSource: EventSource | null = null;

    const connect = async () => {
      let queryParam = `token=${encodeURIComponent(token)}`;
      try {
        const res = await apiClient<{ ticket: string }>('/v1/sse/ticket', {
          method: 'POST',
          body: JSON.stringify({ stream: 'event_live', event_id: eventId }),
        });
        if (res?.ticket) {
          queryParam = `ticket=${encodeURIComponent(res.ticket)}`;
        }
      } catch (err) {
        // Only fall back to token query param if talking to a pre-ticket Node instance (404).
        if (!(err instanceof ApiError && err.status === 404)) {
          return;
        }
      }

      if (cancelled) return;

      const sseUrl = `${API_BASE_URL}/v1/events/${eventId}/live?${queryParam}`;
      eventSource = new EventSource(sseUrl);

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
      eventSource?.close();
    };
  }, [eventId, queryClient]);
}
