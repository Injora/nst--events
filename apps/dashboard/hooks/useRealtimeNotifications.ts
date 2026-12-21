import { useEffect, useRef } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { getWebAuthStore } from '../lib/auth-store';
import { apiClient, API_BASE_URL } from '../lib/api';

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
          body: JSON.stringify({ stream: 'notifications_live' }),
        });
        if (!res?.ticket) return reconnect();
        queryParam = `ticket=${encodeURIComponent(res.ticket)}`;
      } catch {
        if (getWebAuthStore().accessToken) reconnect();
        return;
      }

      if (cancelled) return;

      const url = `${API_BASE_URL}/v1/notifications/live?${queryParam}`;
      const es = new EventSource(url);
      eventSourceRef.current = es;

      // RECONNECT RECONCILIATION
      // When the connection opens (or reconnects natively), we fetch from REST
      // to ensure no notifications were missed while the connection was down.
      es.onopen = () => {
        retries = 0;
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
        es.close();
        eventSourceRef.current = null;
        reconnect();
      };
    };

    void connect();

    return () => {
      cancelled = true;
      clearTimeout(timer);
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
        eventSourceRef.current = null;
      }
    };
  }, [queryClient]);
}
