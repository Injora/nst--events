/* eslint-disable @typescript-eslint/no-explicit-any */
import { useQuery, useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '../lib/api';

export interface Notification {
  id: string;
  title: string;
  body: string;
  type: string;
  metadata: any;
  readAt: string | null;
  createdAt: string;
}

type NotificationRow = Omit<Notification, 'readAt' | 'createdAt'> & {
  read_at: string | null;
  created_at: string;
};

export interface NotificationsResponse {
  data: Notification[];
  pagination: {
    next_cursor?: string;
    has_more: boolean;
  };
}

import { getWebAuthStore } from '../lib/auth-store';

export function useUnreadCount() {
  const authStore = getWebAuthStore();
  const isAuthenticated = !!authStore.accessToken;

  return useQuery<{ unread_count: number }, Error>({
    queryKey: ['notifications', 'unread-count'],
    queryFn: () => apiClient('/v1/notifications/unread-count'),
    enabled: isAuthenticated,
    staleTime: 5 * 60 * 1000,
  });
}

export function useNotifications(options?: { filter_read?: boolean }) {
  const authStore = getWebAuthStore();
  const isAuthenticated = !!authStore.accessToken;

  const filterParams = options?.filter_read !== undefined 
    ? `&filter_read=${options.filter_read}` 
    : '';

  return useInfiniteQuery<NotificationsResponse, Error>({
    queryKey: ['notifications', options?.filter_read],
    queryFn: ({ pageParam }) => {
      const url = pageParam 
        ? `/v1/notifications?limit=20&cursor=${pageParam}${filterParams}` 
        : `/v1/notifications?limit=20${filterParams}`;
      return apiClient<{ data: NotificationRow[]; pagination: NotificationsResponse['pagination'] }>(url)
        .then(({ data, pagination }) => ({
          pagination,
          data: data.map(({ read_at, created_at, ...notification }) => ({
            ...notification, readAt: read_at, createdAt: created_at,
          })),
        }));
    },
    initialPageParam: undefined,
    getNextPageParam: (lastPage) => lastPage.pagination.next_cursor,
    enabled: isAuthenticated,
    staleTime: 5 * 60 * 1000,
  });
}

export function useReadNotification() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (notificationId: string) => 
      apiClient(`/v1/notifications/${notificationId}/read`, { method: 'PATCH' }),
    onMutate: async (notificationId) => {
      await queryClient.cancelQueries({ queryKey: ['notifications'] });

      const previousNotifications = queryClient.getQueryData(['notifications', undefined]);
      const previousUnreadCount = queryClient.getQueryData(['notifications', 'unread-count']);

      queryClient.setQueryData(['notifications', undefined], (old: any) => {
        if (!old || !old.pages) return old;
        return {
          ...old,
          pages: old.pages.map((page: any) => ({
            ...page,
            data: page.data.map((notif: Notification) => 
              notif.id === notificationId ? { ...notif, readAt: new Date().toISOString() } : notif
            ),
          })),
        };
      });

      queryClient.setQueryData(['notifications', 'unread-count'], (old: any) => {
        if (!old) return old;
        return { unread_count: Math.max(0, old.unread_count - 1) };
      });

      return { previousNotifications, previousUnreadCount };
    },
    onError: (err, notificationId, context) => {
      if (context?.previousNotifications) {
        queryClient.setQueryData(['notifications', undefined], context.previousNotifications);
      }
      if (context?.previousUnreadCount) {
        queryClient.setQueryData(['notifications', 'unread-count'], context.previousUnreadCount);
      }
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: ['notifications'] });
      queryClient.invalidateQueries({ queryKey: ['notifications', 'unread-count'] });
    },
  });
}

export function useReadAllNotifications() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => apiClient(`/v1/notifications/read-all`, { method: 'PATCH' }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['notifications'] });
      queryClient.invalidateQueries({ queryKey: ['notifications', 'unread-count'] });
    },
  });
}
