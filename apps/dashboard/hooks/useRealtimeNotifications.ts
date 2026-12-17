import { useEffect, useRef } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { getWebAuthStore } from '../lib/auth-store';
import { apiClient, API_BASE_URL, ApiError } from '../lib/api';

export function useRealtimeNotifications() {
  const queryClient = useQueryClient();
  const eventSourceRef = useRef<EventSource | null>(null);

  useEffect(() => {
    const accessToken = getWebAuthStore().accessToken;

    // Only connect if the user is authenticated
    if (!accessToken || typeof EventSource === 'undefined') {
      return;
    }

    // React Strict Mode protection: avoid multiple connections
    if (eventSourceRef.current) {
      return;
    }

    let cancelled = false;

    const connect = async () => {
      let queryParam = `token=${encodeURIComponent(accessToken)}`;
      try {
        const res = await apiClient<{ ticket: string }>('/v1/sse/ticket', {
          method: 'POST',
          body: JSON.stringify({ stream: 'notifications_live' }),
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

      const url = `${API_BASE_URL}/v1/notifications/live?${queryParam}`;
      const es = new EventSource(url);
      eventSourceRef.current = es;

      // RECONNECT RECONCILIATION
      // When the connection opens (or reconnects natively), we fetch from REST
      // to ensure no notifications were missed while the connection was down.
      es.onopen = () => {
        queryClient.invalidateQueries({ queryKey: ['notifications'] });
      };

      es.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data);

          // Disconnect immediately on system instruction to force reconnection/refresh
          if (data.type === 'system:disconnect') {
            es.close();
            eventSourceRef.current = null;
            return;
          }

          if (data.type === 'heartbeat') {
            return;
          }

          if (data.type === 'RESYNC_REQUIRED') {
            queryClient.invalidateQueries({ queryKey: ['notifications'] });
            return;
          }

          if (data.type === 'NOTIFICATION_CREATED') {
            // Refresh notifications and unread counts
            queryClient.invalidateQueries({ queryKey: ['notifications'] });

            // Action Center invalidation optimizations
            const notif = data.notification;
            if (notif?.type === 'TEAM_WAITLISTED' || notif?.type === 'REGISTRATION_STATUS_CHANGED') {
              queryClient.invalidateQueries({ queryKey: ['events'] });
            } else if (notif?.type === 'QUEUE_STALLED' || notif?.type === 'QUEUE_DEAD_LETTER') {
              queryClient.invalidateQueries({ queryKey: ['admin-queues'] });
            }
          } else if (data.type === 'NOTIFICATION_READ' || data.type === 'NOTIFICATIONS_READ_ALL') {
            // Read state changed across sessions, sync authoritative counts
            queryClient.invalidateQueries({ queryKey: ['notifications'] });
          }
        } catch {
          console.error('Failed to parse realtime notification event');
        }
      };

      es.onerror = () => {
        // EventSource automatically attempts to reconnect on error.
        // We don't implement a custom reconnect loop to avoid aggressive polling.
        // However, if authentication fails (401), we should close it to prevent infinite loops.
        if (es.readyState === EventSource.CLOSED) {
          eventSourceRef.current = null;
        }
      };
    };

    void connect();

    return () => {
      cancelled = true;
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
        eventSourceRef.current = null;
      }
    };
  }, [queryClient]);
}
