'use client';

import React, { use, useState } from 'react';
import { useRegistrationsList } from '../../../../../../../hooks/useRegistrations';
import { useEventDetail } from '../../../../../../../hooks/useEventDetail';
import { StudentRegistrationResponsesModal } from '../../../../../../../components/student/StudentRegistrationResponsesModal';
import clsx from 'clsx';
import { Search } from 'lucide-react';

export default function ManageRegistrationsPage({ params }: { params: Promise<{ id: string }> }) {
  const { id: eventId } = use(params);
  const { isLoading: isLoadingEvent } = useEventDetail(eventId);
  
  const [filterStatus, setFilterStatus] = useState<string>('');
  const [searchQuery, setSearchQuery] = useState<string>('');
  const [selectedRegistrationId, setSelectedRegistrationId] = useState<string | null>(null);

  const { data, fetchNextPage, hasNextPage, isFetchingNextPage, isLoading } = useRegistrationsList(
    eventId, 
    filterStatus || undefined
  );

  const registrations = data?.pages.flatMap(p => p.data) || [];

  const filteredRegistrations = registrations.filter(reg => {
    if (!searchQuery.trim()) return true;
    const q = searchQuery.toLowerCase();
    const name = (reg.user.fullName || '').toLowerCase();
    const email = (reg.user.email || '').toLowerCase();
    return name.includes(q) || email.includes(q);
  });

  if (isLoadingEvent || isLoading) {
    return (
      <div className="w-full h-36 flex items-center justify-center rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625]">
        <div className="flex items-center gap-2.5">
          <div className="w-4 h-4 border-2 border-[#0057FF] border-t-transparent rounded-full animate-spin" />
          <span className="text-xs font-mono uppercase tracking-wider text-slate-500 dark:text-slate-400">
            Loading registrations...
          </span>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-6 font-sans">
      {/* Controls */}
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div className="flex items-center bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 rounded-xl w-full sm:w-80 relative shadow-sm">
          <Search className="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
          <input 
            type="text" 
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search by student name or email..."
            className="w-full bg-transparent pl-10 pr-3.5 py-2.5 text-sm text-slate-900 dark:text-slate-100 placeholder-slate-400 dark:placeholder-slate-500 rounded-xl focus:outline-none focus-visible:ring-2 focus-visible:ring-[#0057FF]"
          />
        </div>

        <div className="flex items-center gap-2.5 w-full sm:w-auto">
          <span className="text-[11px] font-mono uppercase tracking-wider text-slate-500 dark:text-slate-400 hidden sm:inline">
            Filter
          </span>
          <select 
            value={filterStatus}
            onChange={(e) => setFilterStatus(e.target.value)}
            className="bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 rounded-xl px-3.5 py-2.5 text-xs font-semibold text-slate-700 dark:text-slate-200 shadow-sm focus:outline-none focus-visible:ring-2 focus-visible:ring-[#0057FF] w-full sm:w-auto"
          >
            <option value="">All Registrations</option>
            <option value="REGISTERED">Registered</option>
            <option value="WAITLISTED">Waitlisted</option>
            <option value="CANCELLED">Cancelled</option>
          </select>
        </div>
      </div>

      {/* Table Area */}
      <div className="overflow-x-auto rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] shadow-sm">
        <table className="w-full text-left border-collapse font-sans">
          <thead>
            <tr className="border-b border-slate-200 dark:border-white/10 bg-slate-50/80 dark:bg-white/[0.03]">
              <th className="px-5 py-3.5 text-[11px] font-mono font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                Student
              </th>
              <th className="px-5 py-3.5 text-[11px] font-mono font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                Status
              </th>
              <th className="px-5 py-3.5 text-[11px] font-mono font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                Registered At
              </th>
              <th className="px-5 py-3.5 text-[11px] font-mono font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400 text-right">
                Actions
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100 dark:divide-white/5">
            {filteredRegistrations.length === 0 ? (
              <tr>
                <td colSpan={4} className="px-5 py-14 text-center text-slate-500 dark:text-slate-400 text-sm">
                  No student registrations found matching your query.
                </td>
              </tr>
            ) : (
              filteredRegistrations.map((reg) => (
                <tr key={reg.id} className="hover:bg-slate-50/70 dark:hover:bg-white/[0.03] transition-colors">
                  <td className="px-5 py-4">
                    <div className="text-sm font-semibold text-slate-900 dark:text-white">
                      {reg.user.fullName || 'Unknown Student'}
                    </div>
                    <div className="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
                      {reg.user.email}
                    </div>
                  </td>
                  <td className="px-5 py-4">
                    <span className={clsx(
                      "inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-semibold uppercase tracking-wide border",
                      reg.registrationStatus === 'REGISTERED'
                        ? "bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30"
                        : reg.registrationStatus === 'WAITLISTED'
                          ? "bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-500/30"
                          : "bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-400 border-slate-200 dark:border-white/15"
                    )}>
                      {reg.registrationStatus}
                    </span>
                  </td>
                  <td className="px-5 py-4 text-xs text-slate-500 dark:text-slate-400 tabular-nums">
                    {new Intl.DateTimeFormat('en-US', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(reg.registeredAt))}
                  </td>
                  <td className="px-5 py-4 text-right">
                    <button
                      onClick={() => setSelectedRegistrationId(reg.id)}
                      className="px-3.5 py-1.5 rounded-lg border border-slate-200 dark:border-white/15 bg-slate-50 dark:bg-white/5 text-slate-700 dark:text-slate-200 text-xs font-semibold hover:border-[#0057FF] hover:text-[#0057FF] dark:hover:border-blue-400 dark:hover:text-blue-400 transition-colors cursor-pointer"
                    >
                      View responses
                    </button>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {hasNextPage && (
        <div className="flex justify-center mt-6">
          <button
            onClick={() => fetchNextPage()}
            disabled={isFetchingNextPage}
            className="px-5 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#111625] text-slate-700 dark:text-slate-200 text-xs font-semibold hover:bg-slate-50 dark:hover:bg-white/5 transition-colors disabled:opacity-50 cursor-pointer"
          >
            {isFetchingNextPage ? 'Loading more...' : 'Load more registrations'}
          </button>
        </div>
      )}
      
      <StudentRegistrationResponsesModal 
        eventId={eventId}
        registrationId={selectedRegistrationId}
        onClose={() => setSelectedRegistrationId(null)}
      />
    </div>
  );
}
