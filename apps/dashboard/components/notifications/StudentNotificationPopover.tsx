'use client';
/* eslint-disable react/no-unescaped-entities */

import React, { useState, useRef, useEffect } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import clsx from 'clsx';
import { useNotifications, useReadNotification, useUnreadCount, Notification } from '../../hooks/useNotifications';
import { resolveStudentNotificationTarget } from '../../lib/student-notification-utils';

export function StudentNotificationPopover() {
  const [isOpen, setIsOpen] = useState(false);
  const popoverRef = useRef<HTMLDivElement>(null);
  const router = useRouter();

  const { data: unreadData } = useUnreadCount();
  const { data, isLoading, isError } = useNotifications();
  const { mutate: markAsRead } = useReadNotification();

  const [now, setNow] = useState<number | null>(null);
  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setNow(Date.now());
    const interval = setInterval(() => setNow(Date.now()), 60000);
    return () => clearInterval(interval);
  }, []);

  // Close popover when clicking outside
  useEffect(() => {
    function handleClickOutside(event: MouseEvent) {
      if (popoverRef.current && !popoverRef.current.contains(event.target as Node)) {
        setIsOpen(false);
      }
    }
    if (isOpen) {
      document.addEventListener('mousedown', handleClickOutside);
    }
    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
    };
  }, [isOpen]);

  // Close on Escape
  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') setIsOpen(false);
    }
    if (isOpen) {
      document.addEventListener('keydown', handleKeyDown);
    }
    return () => {
      document.removeEventListener('keydown', handleKeyDown);
    };
  }, [isOpen]);

  const notifications = data?.pages[0]?.data.slice(0, 5) || [];
  const unreadCount = unreadData?.unread_count || 0;

  const handleNotificationClick = (notification: Notification, targetHref: string | null) => {
    if (!notification.readAt) {
      markAsRead(notification.id);
    }
    setIsOpen(false);
    if (targetHref) {
      router.push(targetHref);
    }
  };

  const formatRelativeTime = (isoString: string) => {
    if (!now) return '';
    const diffMs = now - new Date(isoString).getTime();
    const diffMins = Math.floor(diffMs / 60000);
    if (diffMins < 60) return `${diffMins}M AGO`;
    const diffHrs = Math.floor(diffMins / 60);
    if (diffHrs < 24) return `${diffHrs}H AGO`;
    return `${Math.floor(diffHrs / 24)}D AGO`;
  };

  return (
    <div className="relative" ref={popoverRef}>
      {/* Trigger: Bell Button */}
      <button
        type="button"
        onClick={() => setIsOpen(!isOpen)}
        aria-label="Notifications"
        aria-expanded={isOpen}
        className={clsx(
          "student-notification-btn relative w-9 h-9 rounded-lg border flex items-center justify-center cursor-pointer transition-colors",
          isOpen
            ? "bg-[#0057FF]/10 border-[#0057FF]/40 text-[#0057FF] dark:bg-[#7AA2FF]/15 dark:border-[#7AA2FF]/40 dark:text-[#93B4FF]"
            : "border-slate-200 dark:border-white/15 bg-slate-50/80 dark:bg-white/5 text-[#475467] dark:text-[#E2E8F0] hover:text-[#0A0D14] dark:hover:text-white hover:border-slate-300 dark:hover:border-white/25"
        )}
      >
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
          <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path>
          <path d="M13.73 21a2 2 0 0 1-3.46 0"></path>
        </svg>
        {unreadCount > 0 && (
          <span
            className="student-notification-dot absolute -top-1 -right-1 w-2.5 h-2.5 rounded-full bg-[#0057FF] border-2 border-white dark:border-[#050505]"
          />
        )}
      </button>

      {/* Popover Content */}
      {isOpen && (
        <div
          className="student-notification-popover absolute right-0 top-[calc(100%+10px)] w-[340px] max-w-[90vw] bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 rounded-2xl shadow-2xl z-[9999] flex flex-col overflow-hidden"
        >
          {/* Header */}
          <div className="student-notification-popover-header px-4 py-3 bg-slate-50 dark:bg-[#0B101D] border-b border-slate-100 dark:border-white/10 flex items-center justify-between">
            <span className="popover-title text-xs font-bold tracking-wide uppercase text-slate-900 dark:text-white">
              Notifications
            </span>
            {unreadCount > 0 ? (
              <span className="font-mono text-[10px] font-bold bg-[#0057FF] text-white px-2 py-0.5 rounded-full">
                {unreadCount} new
              </span>
            ) : (
              <span className="font-mono text-[10px] font-semibold text-emerald-600 dark:text-emerald-400">
                Synced
              </span>
            )}
          </div>

          {/* Notification List Container */}
          <div className="max-h-[340px] overflow-y-auto">
            {isLoading && (
              <div className="p-5 flex flex-col gap-3">
                <div className="h-3.5 rounded bg-slate-200 dark:bg-white/10 w-2/3 animate-pulse" />
                <div className="h-3 rounded bg-slate-100 dark:bg-white/5 w-5/6 animate-pulse" />
              </div>
            )}

            {isError && (
              <div className="py-8 px-4 text-center">
                <div className="text-xs font-semibold text-red-600 dark:text-red-400">
                  Failed to load notifications
                </div>
              </div>
            )}

            {!isLoading && !isError && notifications.length === 0 && (
              <div className="py-9 px-5 text-center">
                <div className="student-notification-empty-title text-sm font-bold text-slate-900 dark:text-white mb-1">
                  You&apos;re all caught up
                </div>
                <div className="text-xs text-slate-500 dark:text-slate-400">
                  No new campus notifications
                </div>
              </div>
            )}

            {!isLoading && !isError && notifications.length > 0 && (
              <div>
                {notifications.map((notif) => {
                  const isUnread = !notif.readAt;
                  const targetHref = resolveStudentNotificationTarget(notif);

                  return (
                    <div
                      key={notif.id}
                      onClick={() => handleNotificationClick(notif, targetHref)}
                      className={clsx(
                        "student-notification-item px-4 py-3.5 border-b border-slate-100 dark:border-white/5 border-l-2 cursor-pointer transition-colors hover:bg-slate-50 dark:hover:bg-white/5",
                        isUnread
                          ? "bg-blue-50/60 dark:bg-[#0057FF]/10 border-l-[#0057FF]"
                          : "border-l-transparent"
                      )}
                    >
                      <div className="flex justify-between items-baseline gap-2 mb-1">
                        <div
                          className={clsx(
                            "student-notification-item-title text-xs font-bold truncate",
                            isUnread ? "text-slate-900 dark:text-white" : "text-slate-700 dark:text-slate-300"
                          )}
                        >
                          {notif.title || notif.body}
                        </div>
                        <span
                          className={clsx(
                            "font-mono text-[10px] font-semibold shrink-0",
                            isUnread ? "text-[#0057FF] dark:text-blue-400" : "text-slate-400 dark:text-slate-500"
                          )}
                        >
                          {formatRelativeTime(notif.createdAt)}
                        </span>
                      </div>

                      {notif.title && (
                        <div className="text-xs text-slate-600 dark:text-slate-400 leading-snug line-clamp-2">
                          {notif.body}
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>
            )}
          </div>

          {/* Footer CTA */}
          <div className="student-notification-popover-footer border-t border-slate-100 dark:border-white/10 bg-slate-50 dark:bg-[#0B101D] px-4 py-2.5 text-center">
            <Link
              href="/student/notifications"
              onClick={() => setIsOpen(false)}
              className="block w-full text-xs font-semibold text-[#0057FF] dark:text-blue-400 hover:underline no-underline"
            >
              View all notifications →
            </Link>
          </div>
        </div>
      )}
    </div>
  );
}
