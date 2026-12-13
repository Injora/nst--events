'use client';

import React, { useState, useEffect, Fragment } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import clsx from 'clsx';
import { Bell, ArrowUpRight, RefreshCw } from 'lucide-react';
import { useNotifications, useReadNotification, Notification } from '../../../../hooks/useNotifications';
import { resolveStudentNotificationTarget } from '../../../../lib/student-notification-utils';

export default function StudentNotificationsPage() {
  const router = useRouter();
  
  const { 
    data, 
    isLoading, 
    isError, 
    hasNextPage, 
    fetchNextPage, 
    isFetchingNextPage 
  } = useNotifications();
  
  const { mutate: markAsRead } = useReadNotification();

  const [now, setNow] = useState<number | null>(null);
  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setNow(Date.now());
    const interval = setInterval(() => setNow(Date.now()), 60000);
    return () => clearInterval(interval);
  }, []);

  const handleNotificationClick = (notif: Notification, targetHref: string | null) => {
    if (!notif.readAt) {
      markAsRead(notif.id);
    }
    if (targetHref) {
      router.push(targetHref);
    }
  };

  const formatRelativeTime = (isoString: string) => {
    if (!now) return '';
    const date = new Date(isoString);
    const diffMs = now - date.getTime();
    const diffMins = Math.floor(diffMs / 60000);
    if (diffMins < 60) return `${diffMins}m ago`;
    const diffHrs = Math.floor(diffMins / 60);
    if (diffHrs < 24) return `${diffHrs}h ago`;
    const diffDays = Math.floor(diffHrs / 24);
    if (diffDays < 7) return `${diffDays}d ago`;
    return date.toLocaleDateString();
  };

  const isEmpty = !isLoading && !isError && data?.pages[0]?.data.length === 0;

  return (
    <div className="w-full min-h-screen bg-[#F8FAFC] dark:bg-[#070B14] text-slate-900 dark:text-slate-50 font-sans">
      <div className="max-w-5xl mx-auto px-4 sm:px-6 py-8 md:px-10 md:py-10">

        {/* Header Section */}
        <section className="mb-8 p-6 sm:p-8 rounded-3xl bg-gradient-to-br from-[#080D1A] via-[#0E162B] to-[#132042] border border-white/10 shadow-xl relative overflow-hidden text-white">
          <div className="pointer-events-none absolute -right-12 -top-12 h-48 w-48 rounded-full bg-[#0057FF]/20 blur-3xl" />
          <div className="relative font-mono text-[11px] font-semibold tracking-wider uppercase mb-2 text-blue-300 flex items-center gap-2">
            <Bell className="w-3.5 h-3.5" />
            <span>Campus Inbox &amp; Alerts</span>
          </div>
          <h1 className="relative text-2xl sm:text-3xl md:text-4xl font-extrabold text-white tracking-tight">
            Notifications
          </h1>
          <p className="relative text-sm text-slate-300 mt-2 max-w-2xl leading-relaxed">
            Session reminders, registration updates, club invitations, and official campus announcements.
          </p>
        </section>

        {/* Loading Skeletons */}
        {isLoading && (
          <div className="space-y-3.5">
            {[1, 2, 3, 4].map((i) => (
              <div
                key={i}
                className="p-5 rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] animate-pulse space-y-3"
              >
                <div className="h-3 rounded bg-slate-200 dark:bg-white/10 w-28" />
                <div className="h-5 rounded bg-slate-200 dark:bg-white/15 w-2/3" />
                <div className="h-3.5 rounded bg-slate-100 dark:bg-white/5 w-4/5" />
              </div>
            ))}
          </div>
        )}

        {/* Error State */}
        {isError && (
          <div className="p-10 rounded-3xl border border-red-200 dark:border-red-500/30 bg-white dark:bg-[#111625] text-center shadow-sm">
            <div className="text-xs font-mono font-semibold uppercase tracking-wider text-red-600 dark:text-red-400 mb-2">
              Sync Error
            </div>
            <h2 className="text-2xl font-bold text-slate-900 dark:text-white mb-2">
              Failed to load notifications
            </h2>
            <p className="text-sm text-slate-500 dark:text-slate-400 mb-6 max-w-md mx-auto">
              Could not synchronize with the notifications service. Please try again.
            </p>
            <button
              onClick={() => window.location.reload()}
              className="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-[#0057FF] text-white text-xs font-semibold hover:bg-[#0042c7] transition-colors cursor-pointer"
            >
              <RefreshCw className="w-3.5 h-3.5" />
              <span>Retry</span>
            </button>
          </div>
        )}

        {/* Empty State */}
        {isEmpty && (
          <div className="p-12 rounded-3xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] text-center shadow-sm">
            <div className="w-12 h-12 rounded-2xl bg-blue-50 dark:bg-blue-500/15 text-[#0057FF] dark:text-blue-400 flex items-center justify-center mx-auto mb-4">
              <Bell className="w-6 h-6" />
            </div>
            <h2 className="text-xl font-bold text-slate-900 dark:text-white mb-2">
              You&apos;re all caught up
            </h2>
            <p className="text-sm text-slate-500 dark:text-slate-400 mb-6 max-w-md mx-auto leading-relaxed">
              No new alerts or campus notices right now. You will receive updates about event registrations, waitlist shifts, and club activity here.
            </p>
            <Link
              href="/student/campus/discover"
              className="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-[#0057FF] text-white text-xs font-semibold hover:bg-[#0042c7] transition-colors no-underline"
            >
              <span>Explore Campus Events</span>
              <ArrowUpRight className="w-3.5 h-3.5" />
            </Link>
          </div>
        )}

        {/* Populated List */}
        {!isLoading && !isError && !isEmpty && data && (
          <div className="space-y-3.5">
            {data.pages.map((page, pageIdx) => (
              <Fragment key={pageIdx}>
                {page.data.map((notif) => {
                  const isUnread = !notif.readAt;
                  const targetHref = resolveStudentNotificationTarget(notif);

                  return (
                    <div
                      key={notif.id}
                      onClick={() => handleNotificationClick(notif, targetHref)}
                      className={clsx(
                        "p-5 rounded-2xl border transition-all shadow-sm",
                        targetHref ? "cursor-pointer hover:-translate-y-0.5 hover:border-[#0057FF]/40" : "cursor-default",
                        isUnread
                          ? "bg-white dark:bg-[#111625] border-[#0057FF]/35 border-l-4 border-l-[#0057FF]"
                          : "bg-white dark:bg-[#111625] border-slate-200 dark:border-white/10"
                      )}
                    >
                      <div className="flex items-center justify-between gap-3 mb-2">
                        <span
                          className={clsx(
                            "px-2.5 py-0.5 rounded-full text-[11px] font-semibold",
                            isUnread
                              ? "bg-blue-50 dark:bg-blue-500/15 text-[#0057FF] dark:text-blue-300"
                              : "bg-slate-100 dark:bg-white/5 text-slate-500 dark:text-slate-400"
                          )}
                        >
                          {isUnread ? 'Unread' : 'Read'}
                        </span>
                        <span className="font-mono text-[11px] text-slate-400 dark:text-slate-500">
                          {formatRelativeTime(notif.createdAt)}
                        </span>
                      </div>

                      <h3 className="text-base font-bold text-slate-900 dark:text-white leading-snug">
                        {notif.title || notif.body}
                      </h3>

                      {notif.title && (
                        <p className="text-sm text-slate-600 dark:text-slate-300 mt-1.5 leading-relaxed">
                          {notif.body}
                        </p>
                      )}

                      {targetHref && (
                        <div className="mt-3 pt-3 border-t border-slate-100 dark:border-white/10 flex justify-end">
                          <span className="inline-flex items-center gap-1 text-xs font-semibold text-[#0057FF] dark:text-blue-400">
                            <span>Open details</span>
                            <ArrowUpRight className="w-3.5 h-3.5" />
                          </span>
                        </div>
                      )}
                    </div>
                  );
                })}
              </Fragment>
            ))}

            {/* Load More Pagination */}
            {hasNextPage && (
              <div className="flex justify-center pt-6">
                <button
                  onClick={() => fetchNextPage()}
                  disabled={isFetchingNextPage}
                  className="px-5 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#111625] text-xs font-semibold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-white/5 transition-colors disabled:opacity-50 cursor-pointer"
                >
                  {isFetchingNextPage ? 'Loading more...' : 'Load more notifications'}
                </button>
              </div>
            )}
          </div>
        )}

      </div>
    </div>
  );
}
