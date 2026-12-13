'use client';
/* eslint-disable @typescript-eslint/no-explicit-any */

import React, { use, useState } from 'react';
import { useTeamsList, TeamMember } from '../../../../../../../hooks/useTeams';
import { useEventDetail } from '../../../../../../../hooks/useEventDetail';
import { 
  useAdminCancelTeam, 
  useAdminPromoteWaitlist, 
  useAdminRemoveMember, 
  useAdminTransferLeadership 
} from '../../../../../../../hooks/useAdminTeams';
import { resolveEventLockState } from '../../../../../../../lib/event-utils';
import { Modal } from '../../../../../../../components/ui/Modal';
import clsx from 'clsx';
import { Search, Users, ChevronDown, ChevronUp, ShieldAlert, AlertCircle } from 'lucide-react';

export default function ManageTeamsPage({ params }: { params: Promise<{ id: string }> }) {
  const { id: eventId } = use(params);
  const { data: event, isLoading: isLoadingEvent } = useEventDetail(eventId);
  
  const { data, fetchNextPage, hasNextPage, isFetchingNextPage, isLoading } = useTeamsList(eventId);
  
  // Admin Mutations
  const { mutate: cancelTeam, isPending: isCanceling } = useAdminCancelTeam(eventId);
  const { mutate: promoteWaitlist, isPending: isPromoting } = useAdminPromoteWaitlist(eventId);
  const { mutate: removeMember, isPending: isRemoving } = useAdminRemoveMember(eventId);
  const { mutate: transferLeadership, isPending: isTransferring } = useAdminTransferLeadership(eventId);

  const [expandedTeamId, setExpandedTeamId] = useState<string | null>(null);
  const [searchQuery, setSearchQuery] = useState<string>('');
  
  // Modal states
  const [cancelModal, setCancelModal] = useState<{ isOpen: boolean, teamId: string | null }>({ isOpen: false, teamId: null });
  const [removeModal, setRemoveModal] = useState<{ isOpen: boolean, teamId: string | null, member: TeamMember | null }>({ isOpen: false, teamId: null, member: null });
  const [transferModal, setTransferModal] = useState<{ isOpen: boolean, teamId: string | null, member: TeamMember | null }>({ isOpen: false, teamId: null, member: null });
  
  // Error state for mutations
  const [actionError, setActionError] = useState<string | null>(null);

  const teams = data?.pages.flatMap(p => p.data) || [];

  const filteredTeams = teams.filter(team => {
    if (!searchQuery.trim()) return true;
    const q = searchQuery.toLowerCase();
    const name = (team.name || '').toLowerCase();
    const leader = (team.leader_name || '').toLowerCase();
    return name.includes(q) || leader.includes(q);
  });

  const lockState = event ? resolveEventLockState(event) : 'UNLOCKED';
  const isEffectivelyLocked = lockState !== 'UNLOCKED';

  const extractError = (err: any) => err?.data?.detail || err?.message || 'An unexpected error occurred.';

  const toggleExpand = (teamId: string) => {
    setExpandedTeamId(prev => prev === teamId ? null : teamId);
  };

  const handleCancelTeam = () => {
    if (!cancelModal.teamId) return;
    setActionError(null);
    cancelTeam(cancelModal.teamId, {
      onSuccess: () => {
        setCancelModal({ isOpen: false, teamId: null });
      },
      onError: (err: any) => {
        setActionError(extractError(err));
        setCancelModal({ isOpen: false, teamId: null });
      }
    });
  };

  const handlePromoteTeam = (teamId: string) => {
    if (isEffectivelyLocked) return;
    setActionError(null);
    promoteWaitlist(teamId, {
      onError: (err: any) => {
        setActionError(extractError(err));
      }
    });
  };

  const handleRemoveMember = () => {
    if (!removeModal.teamId || !removeModal.member) return;
    setActionError(null);
    removeMember({ teamId: removeModal.teamId, userId: removeModal.member.user_id }, {
      onSuccess: () => {
        setRemoveModal({ isOpen: false, teamId: null, member: null });
      },
      onError: (err: any) => {
        setActionError(extractError(err));
        setRemoveModal({ isOpen: false, teamId: null, member: null });
      }
    });
  };

  const handleTransferLeadership = () => {
    if (!transferModal.teamId || !transferModal.member) return;
    setActionError(null);
    transferLeadership({ teamId: transferModal.teamId, newLeaderId: transferModal.member.user_id }, {
      onSuccess: () => {
        setTransferModal({ isOpen: false, teamId: null, member: null });
      },
      onError: (err: any) => {
        setActionError(extractError(err));
        setTransferModal({ isOpen: false, teamId: null, member: null });
      }
    });
  };

  if (isLoadingEvent || isLoading) {
    return (
      <div className="w-full h-36 flex items-center justify-center rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625]">
        <div className="flex items-center gap-2.5">
          <div className="w-4 h-4 border-2 border-[#0057FF] border-t-transparent rounded-full animate-spin" />
          <span className="text-xs font-mono uppercase tracking-wider text-slate-500 dark:text-slate-400">
            Loading teams...
          </span>
        </div>
      </div>
    );
  }

  if (event?.registrationType !== 'TEAM') {
    return (
      <div className="p-8 text-center rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625]">
        <p className="text-sm text-slate-500 dark:text-slate-400">This is not a team event.</p>
      </div>
    );
  }

  return (
    <div className="space-y-6 font-sans">
      
      {/* Locked Banner */}
      {isEffectivelyLocked && (
        <div className="p-4 rounded-2xl border border-amber-200 dark:border-amber-500/30 bg-amber-50 dark:bg-amber-500/10 flex items-start gap-3">
          <ShieldAlert className="w-5 h-5 text-amber-600 dark:text-amber-400 flex-shrink-0 mt-0.5" />
          <div>
            <h3 className="text-sm font-bold text-amber-800 dark:text-amber-300 mb-0.5">
              Event Locked ({lockState})
            </h3>
            <p className="text-xs text-amber-700/90 dark:text-amber-200/80">
              Team management actions are disabled because this event is locked.
            </p>
          </div>
        </div>
      )}

      {/* Action Error Banner */}
      {actionError && (
        <div className="p-4 rounded-2xl border border-red-200 dark:border-red-500/30 bg-red-50 dark:bg-red-500/10 flex items-start gap-3">
          <AlertCircle className="w-5 h-5 text-red-600 dark:text-red-400 flex-shrink-0 mt-0.5" />
          <div>
            <h3 className="text-sm font-bold text-red-700 dark:text-red-300 mb-0.5">
              Action Failed
            </h3>
            <p className="text-xs text-red-600 dark:text-red-300/90">
              {actionError}
            </p>
          </div>
        </div>
      )}

      {/* Controls */}
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div className="flex items-center bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 rounded-xl w-full sm:w-80 relative shadow-sm">
          <Search className="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
          <input 
            type="text" 
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search teams by name or leader..."
            className="w-full bg-transparent pl-10 pr-3.5 py-2.5 text-sm text-slate-900 dark:text-slate-100 placeholder-slate-400 dark:placeholder-slate-500 rounded-xl focus:outline-none focus-visible:ring-2 focus-visible:ring-[#0057FF]"
          />
        </div>
      </div>

      {/* Teams Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {filteredTeams.length === 0 ? (
          <div className="col-span-full p-12 text-center rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625]">
            <p className="text-sm text-slate-500 dark:text-slate-400">No teams registered matching criteria.</p>
          </div>
        ) : (
          filteredTeams.map((team) => {
            const minTeamSize = typeof event?.metadata?.minimum_team_size === 'number' ? event.metadata.minimum_team_size : 1;
            const effectiveStatus = (team.status === 'FORMING' && team.member_count >= minTeamSize)
              ? 'REGISTERED'
              : (team.status || 'UNKNOWN');
            const isBelowMin = (effectiveStatus === 'REGISTERED' && team.member_count < minTeamSize) || team.below_minimum === true;

            return (
              <div key={team.id} className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] flex flex-col group shadow-sm overflow-hidden">
                <div className="p-5 flex-grow">
                  <div className="flex items-center justify-between mb-3">
                    <span className={clsx(
                      "text-[11px] font-semibold uppercase tracking-wide px-2.5 py-0.5 rounded-full border",
                      effectiveStatus === 'READY' || effectiveStatus === 'REGISTERED'
                        ? "bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30"
                        : effectiveStatus === 'WAITLISTED'
                          ? "bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-500/30"
                          : effectiveStatus === 'CANCELLED'
                            ? "bg-red-50 dark:bg-red-500/15 text-red-700 dark:text-red-300 border-red-200 dark:border-red-500/30"
                            : "bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-white/15"
                    )}>
                      {effectiveStatus}
                    </span>
                    {isBelowMin && effectiveStatus !== 'CANCELLED' && (
                      <span className="text-[11px] font-semibold uppercase tracking-wide bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-500/30 px-2.5 py-0.5 rounded-full">
                        Undersized
                      </span>
                    )}
                  </div>
                
                <h3 className="text-lg font-bold text-slate-900 dark:text-white leading-tight mb-4 group-hover:text-[#0057FF] dark:group-hover:text-blue-400 transition-colors truncate">
                  {team.name}
                </h3>
                
                <div className="space-y-2 mt-auto">
                  <div className="flex items-center gap-2">
                    <Users className="w-4 h-4 text-slate-400" />
                    <span className="text-xs font-medium text-slate-600 dark:text-slate-300">
                      {team.member_count} Members
                    </span>
                  </div>
                  <div className="text-xs text-slate-500 dark:text-slate-400 truncate mt-1">
                    Leader: <span className="font-semibold text-slate-900 dark:text-white">{team.leader_name}</span>
                  </div>
                </div>

                {/* Team Actions */}
                {!isEffectivelyLocked && team.status !== 'CANCELLED' && (
                  <div className="mt-4 pt-4 border-t border-slate-100 dark:border-white/10 flex flex-wrap gap-2">
                    {team.status === 'WAITLISTED' && (
                      <button
                        onClick={() => handlePromoteTeam(team.id)}
                        disabled={isPromoting}
                        className="px-3.5 py-1.5 rounded-lg bg-[#0057FF] text-white font-semibold text-xs hover:bg-[#0042c7] transition-colors disabled:opacity-50 cursor-pointer"
                      >
                        {isPromoting ? 'Promoting...' : 'Promote'}
                      </button>
                    )}
                    <button
                      onClick={() => setCancelModal({ isOpen: true, teamId: team.id })}
                      disabled={isCanceling}
                      className="px-3.5 py-1.5 rounded-lg border border-red-200 dark:border-red-500/30 text-red-600 dark:text-red-400 font-semibold text-xs hover:bg-red-50 dark:hover:bg-red-500/15 transition-colors disabled:opacity-50 cursor-pointer"
                    >
                      Cancel Team
                    </button>
                  </div>
                )}
              </div>

              {/* Expand Members */}
              <div className="border-t border-slate-100 dark:border-white/10">
                <button 
                  onClick={() => toggleExpand(team.id)}
                  className="w-full px-5 py-3 flex justify-between items-center text-xs font-semibold text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/[0.03] transition-colors cursor-pointer"
                >
                  <span>View Members</span>
                  {expandedTeamId === team.id ? <ChevronUp className="w-4 h-4" /> : <ChevronDown className="w-4 h-4" />}
                </button>
                
                {expandedTeamId === team.id && (
                  <div className="divide-y divide-slate-100 dark:divide-white/10 border-t border-slate-100 dark:border-white/10 bg-slate-50/70 dark:bg-white/[0.02]">
                    {team.members?.length > 0 ? (
                      team.members.map((member) => (
                        <div key={member.user_id} className="p-4">
                          <div className="flex justify-between items-start mb-1">
                            <div>
                              <div className="text-sm font-semibold text-slate-900 dark:text-white">{member.full_name}</div>
                              <div className="text-[11px] font-mono uppercase tracking-wider text-slate-500 dark:text-slate-400 mt-0.5">
                                {member.user_id === team.leader_id ? (
                                   <span className="text-[#0057FF] dark:text-blue-400 font-bold">Leader</span>
                                 ) : (
                                   'Member'
                                 )}
                              </div>
                            </div>
                          </div>
                          
                          {/* Member Actions */}
                          {!isEffectivelyLocked && team.status !== 'CANCELLED' && (
                            <div className="flex flex-wrap gap-2 mt-2.5">
                              {member.user_id !== team.leader_id && (
                                <button
                                  onClick={() => setTransferModal({ isOpen: true, teamId: team.id, member })}
                                  disabled={isTransferring}
                                  className="px-2.5 py-1 rounded-lg border border-slate-200 dark:border-white/15 bg-white dark:bg-[#111625] text-slate-600 dark:text-slate-300 hover:text-[#0057FF] dark:hover:text-blue-400 hover:border-[#0057FF] text-xs font-semibold transition-colors disabled:opacity-50 cursor-pointer"
                                >
                                  Transfer Leadership
                                </button>
                              )}
                              <button
                                onClick={() => setRemoveModal({ isOpen: true, teamId: team.id, member })}
                                disabled={isRemoving}
                                className="px-2.5 py-1 rounded-lg border border-red-200 dark:border-red-500/30 text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-500/15 text-xs font-semibold transition-colors disabled:opacity-50 cursor-pointer"
                              >
                                Remove
                              </button>
                            </div>
                          )}
                        </div>
                      ))
                    ) : (
                      <div className="p-4 text-xs text-slate-500 dark:text-slate-400 text-center">
                        No members found
                      </div>
                    )}
                  </div>
                )}
              </div>
            </div>
          );
        })
        )}
      </div>

      {hasNextPage && (
        <div className="flex justify-center mt-6">
          <button
            onClick={() => fetchNextPage()}
            disabled={isFetchingNextPage}
            className="px-5 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#111625] text-slate-700 dark:text-slate-200 text-xs font-semibold hover:bg-slate-50 dark:hover:bg-white/5 transition-colors disabled:opacity-50 cursor-pointer"
          >
            {isFetchingNextPage ? 'Loading more...' : 'Load More Teams'}
          </button>
        </div>
      )}
      
      {/* Confirmation Modals */}
      <Modal
        isOpen={cancelModal.isOpen}
        onClose={() => setCancelModal({ isOpen: false, teamId: null })}
        title="Cancel Team"
      >
        <div className="p-6 bg-white dark:bg-[#111625] text-slate-900 dark:text-slate-100">
          <p className="text-sm text-slate-600 dark:text-slate-300 mb-6 leading-relaxed">
            Are you sure you want to cancel this team? The team will become inactive. If it is registered, released capacity may allow waitlisted teams to be promoted.
          </p>
          <div className="flex flex-col sm:flex-row justify-end gap-3">
            <button
              onClick={() => setCancelModal({ isOpen: false, teamId: null })}
              disabled={isCanceling}
              className="w-full sm:w-auto px-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/5 font-semibold text-xs transition-colors disabled:opacity-50 cursor-pointer"
            >
              Close
            </button>
            <button
              onClick={handleCancelTeam}
              disabled={isCanceling}
              className="w-full sm:w-auto px-4 py-2.5 rounded-xl bg-red-600 text-white font-semibold text-xs hover:bg-red-700 transition-colors disabled:opacity-50 cursor-pointer"
            >
              {isCanceling ? 'Canceling...' : 'Confirm Cancel'}
            </button>
          </div>
        </div>
      </Modal>

      <Modal
        isOpen={removeModal.isOpen}
        onClose={() => setRemoveModal({ isOpen: false, teamId: null, member: null })}
        title="Remove Member"
      >
        <div className="p-6 bg-white dark:bg-[#111625] text-slate-900 dark:text-slate-100">
          <p className="text-sm text-slate-600 dark:text-slate-300 mb-6 leading-relaxed">
            Are you sure you want to remove <strong className="text-slate-900 dark:text-white">{removeModal.member?.full_name}</strong> from this team?
          </p>
          <div className="flex flex-col sm:flex-row justify-end gap-3">
            <button
              onClick={() => setRemoveModal({ isOpen: false, teamId: null, member: null })}
              disabled={isRemoving}
              className="w-full sm:w-auto px-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/5 font-semibold text-xs transition-colors disabled:opacity-50 cursor-pointer"
            >
              Cancel
            </button>
            <button
              onClick={handleRemoveMember}
              disabled={isRemoving}
              className="w-full sm:w-auto px-4 py-2.5 rounded-xl bg-red-600 text-white font-semibold text-xs hover:bg-red-700 transition-colors disabled:opacity-50 cursor-pointer"
            >
              {isRemoving ? 'Removing...' : 'Confirm Remove'}
            </button>
          </div>
        </div>
      </Modal>

      <Modal
        isOpen={transferModal.isOpen}
        onClose={() => setTransferModal({ isOpen: false, teamId: null, member: null })}
        title="Transfer Leadership"
      >
        <div className="p-6 bg-white dark:bg-[#111625] text-slate-900 dark:text-slate-100">
          <p className="text-sm text-slate-600 dark:text-slate-300 mb-6 leading-relaxed">
            Transfer team leadership to <strong className="text-slate-900 dark:text-white">{transferModal.member?.full_name}</strong>?
          </p>
          <div className="flex flex-col sm:flex-row justify-end gap-3">
            <button
              onClick={() => setTransferModal({ isOpen: false, teamId: null, member: null })}
              disabled={isTransferring}
              className="w-full sm:w-auto px-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/5 font-semibold text-xs transition-colors disabled:opacity-50 cursor-pointer"
            >
              Cancel
            </button>
            <button
              onClick={handleTransferLeadership}
              disabled={isTransferring}
              className="w-full sm:w-auto px-4 py-2.5 rounded-xl bg-[#0057FF] text-white font-semibold text-xs hover:bg-[#0042c7] transition-colors disabled:opacity-50 cursor-pointer"
            >
              {isTransferring ? 'Transferring...' : 'Confirm Transfer'}
            </button>
          </div>
        </div>
      </Modal>
      
    </div>
  );
}
