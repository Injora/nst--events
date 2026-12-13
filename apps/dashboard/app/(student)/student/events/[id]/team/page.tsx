'use client';

import { use, useState, useEffect } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { ArrowLeft, LogOut, Info, Users, ShieldAlert, Copy, Check } from 'lucide-react';
import { useEventDetail, useMyRegistration } from '../../../../../../hooks/useEventDetail';
import { useTeamLookup, useLeaveTeam } from '../../../../../../hooks/useTeams';
import { useCurrentUser } from '../../../../../../hooks/useCurrentUser';
import { Modal } from '../../../../../../components/ui/Modal';
import { TransferLeadershipModal } from './components/TransferLeadershipModal';
import { isAdministratorAccount } from '../../../../../../lib/auth-helpers';

export default function TeamHubPage({ params }: { params: Promise<{ id: string }> | { id: string } }) {
  const { id: eventId } = 'then' in params ? use(params as Promise<{ id: string }>) : params;
  const router = useRouter();

  const { data: event, isLoading: isLoadingEvent } = useEventDetail(eventId);
  const { data: registration, isLoading: isLoadingReg } = useMyRegistration(eventId);
  const { data: currentUser } = useCurrentUser();

  const effectiveTeamId = registration?.team_id || (registration as { teamId?: string | null })?.teamId;

  const { data: team, isLoading: isLoadingTeam } = useTeamLookup(effectiveTeamId);
  const { mutate: leaveTeam, isPending: isLeaving } = useLeaveTeam(eventId);

  const [isLeaveModalOpen, setIsLeaveModalOpen] = useState(false);
  const [isTransferModalOpen, setIsTransferModalOpen] = useState(false);
  const [copied, setCopied] = useState(false);

  const handleCopySquadId = async () => {
    if (team?.id) {
      try {
        await navigator.clipboard.writeText(team.id);
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
      } catch {
        // Fallback if clipboard API is restricted
      }
    }
  };

  // Redirect to event detail if not a team event
  useEffect(() => {
    if (event && event.registrationType !== 'TEAM') {
      router.push(`/student/events/${eventId}`);
    }
  }, [event, eventId, router]);

  // Block direct URL access for administrator accounts
  if (isAdministratorAccount(currentUser)) {
    return (
      <div className="w-full flex-grow flex justify-center items-center min-h-[60vh] bg-[#F8F9FA] dark:bg-[#050505] p-6 text-center">
        <div className="max-w-md mx-auto">
          <div className="inline-block border border-[#FF3B30] bg-[#FF3B30]/10 text-[#FF3B30] font-mono font-bold tracking-widest text-xs px-3 py-1.5 mb-4">
            ACCESS RESTRICTED // ADMINISTRATOR ACCOUNT
          </div>
          <p className="text-[#475467] dark:text-[#a0a4b8] text-xs font-mono leading-relaxed mb-6">
            Administrator accounts cannot register for events or access squad registration command. Please use an eligible student account.
          </p>
          <Link
            href={`/student/events/${eventId}`}
            className="inline-flex items-center gap-2 text-xs font-mono font-bold uppercase tracking-wider text-white dark:text-black bg-[#0A0D14] dark:bg-[#F5F5F2] hover:bg-black dark:hover:bg-white px-4 py-2.5 transition-colors shadow-[2px_2px_0px_#000]"
          >
            <ArrowLeft className="w-3.5 h-3.5" /> Return to Event Dossier
          </Link>
        </div>
      </div>
    );
  }

  // If not a team event, render nothing while redirecting
  if (event && event.registrationType !== 'TEAM') {
    return null;
  }

  // Grouped loading
  if (isLoadingEvent || isLoadingReg || isLoadingTeam) {
    return (
      <div className="w-full flex-grow flex justify-center items-center h-64 bg-[#F8F9FA] dark:bg-[#050505]">
        <div className="flex flex-col items-center">
          <div className="h-8 w-8 border-3 border-[#0057FF] border-t-transparent rounded-full animate-spin"></div>
          <p className="mt-4 text-xs font-mono text-[#475467] dark:text-[#a0a4b8] uppercase tracking-widest">Loading Squad Command...</p>
        </div>
      </div>
    );
  }

  if (!event) return null;

  // Locks and Status
  const lockState = event.lock_state ?? (event.isLocked ? 'MANUALLY_LOCKED' : 'UNLOCKED');
  const isPermanentLock = lockState === 'PERMANENTLY_LOCKED';
  const isLocked = lockState !== 'UNLOCKED';

  const isLeader = team?.leader_id === currentUser?.id;
  const minTeamSize = typeof event.metadata?.minimum_team_size === 'number' ? event.metadata.minimum_team_size : 1;
  const teamStatus = team?.status || 'UNKNOWN';
  const isBelowMinimum = team
    ? (teamStatus === 'REGISTERED' && (team?.member_count || 0) < minTeamSize) || team.below_minimum === true
    : false;

  const handleLeaveConfirm = () => {
    if (!team) return;
    leaveTeam(team.id, {
      onSuccess: () => {
        setIsLeaveModalOpen(false);
        router.push(`/student/events/${eventId}`);
      }
    });
  };

  const getStatusBadge = () => {
    switch (teamStatus) {
      case 'REGISTERED':
        return 'bg-emerald-500/20 text-emerald-300 border border-emerald-400/30 font-semibold';
      case 'WAITLISTED':
        return 'border border-amber-400/30 bg-amber-500/20 text-amber-200 font-semibold';
      case 'FORMING':
        return 'bg-blue-500/20 border border-blue-400/30 text-blue-200 font-semibold';
      default:
        return 'bg-white/10 text-slate-300 border border-white/15';
    }
  };

  return (
    <div className="w-full flex-grow bg-[#F8FAFC] dark:bg-[#070B14] text-slate-900 dark:text-slate-50 font-sans min-h-screen">
      
      {/* TRANSFER LEADERSHIP MODAL */}
      {team && (
        <TransferLeadershipModal
          eventId={eventId}
          team={team}
          isOpen={isTransferModalOpen}
          onClose={() => setIsTransferModalOpen(false)}
        />
      )}

      {/* LEAVE TEAM MODAL */}
      <Modal isOpen={isLeaveModalOpen} onClose={() => !isLeaving && setIsLeaveModalOpen(false)} title="Leave Squad">
        <div className="p-6 pt-3 font-sans">
          <p className="text-sm text-slate-600 dark:text-slate-300 mb-6 leading-relaxed">
            {isLeader 
              ? "You are the squad leader. You must transfer leadership before you can leave, or disband the squad if you are the sole member."
              : `Are you sure you want to leave squad "${team?.name}"? Your slot will be vacated immediately.`}
          </p>

          <div className="flex flex-col sm:flex-row gap-3 justify-end">
            <button 
              onClick={() => setIsLeaveModalOpen(false)}
              disabled={isLeaving}
              className="w-full sm:w-auto px-5 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-white/10 font-semibold text-xs transition-colors cursor-pointer"
            >
              Cancel
            </button>
            <button 
              onClick={handleLeaveConfirm}
              disabled={isLeaving || (isLeader && team!.member_count > 1)}
              className="w-full sm:w-auto px-6 py-2.5 rounded-xl bg-red-600 text-white font-semibold text-xs hover:bg-red-700 shadow-sm disabled:opacity-50 transition-colors cursor-pointer"
            >
              {isLeaving ? 'Processing...' : 'Confirm Leave'}
            </button>
          </div>
        </div>
      </Modal>

      <div className="w-full max-w-[1320px] mx-auto px-4 sm:px-6 py-8 md:px-10 md:py-10">
        
        {/* Back Link */}
        <Link 
          href={`/student/events/${eventId}`}
          className="flex items-center gap-2 text-xs font-semibold text-[#0057FF] dark:text-blue-400 hover:underline transition-colors mb-6 inline-flex no-underline"
        >
          <ArrowLeft className="w-4 h-4" /> Return to event
        </Link>

        {isLocked && (
          <div className="w-full text-center px-4 py-3 mb-6 rounded-2xl bg-amber-50 dark:bg-amber-500/15 text-amber-800 dark:text-amber-300 font-semibold text-xs border border-amber-200 dark:border-amber-500/30">
            Squad roster locked — Read-only mode active
          </div>
        )}

        {!team ? (
          <div className="text-center py-20 rounded-2xl border border-dashed border-slate-300 dark:border-white/15 bg-white dark:bg-[#111625] p-8 shadow-sm">
            <Users className="w-12 h-12 text-slate-400 dark:text-slate-500 mx-auto mb-4" />
            <p className="text-sm text-slate-600 dark:text-slate-400 mb-6">You are not enrolled in a squad for this event.</p>
            <Link 
              href={`/student/events/${eventId}`}
              className="inline-flex items-center justify-center px-6 py-3 rounded-xl bg-[#0057FF] text-white font-semibold text-xs hover:bg-[#0042c7] shadow-sm transition-colors no-underline"
            >
              Return to event
            </Link>
          </div>
        ) : (
          /* 2-Column Composition */
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
            
            {/* Left Column (Primary Squad Content) */}
            <div className="lg:col-span-8 space-y-6">
              
              {/* Squad Header Card */}
              <div className="p-6 md:p-8 rounded-3xl bg-gradient-to-br from-[#080D1A] via-[#0E162B] to-[#132042] border border-white/10 shadow-xl relative overflow-hidden text-white">
                <div className="pointer-events-none absolute -right-12 -top-12 h-48 w-48 rounded-full bg-[#0057FF]/20 blur-3xl" />
                
                <div className="relative flex flex-col sm:flex-row sm:items-start justify-between gap-4">
                  <div>
                    <span className="font-mono text-[11px] uppercase tracking-wider text-blue-300 font-semibold block mb-1.5">
                      Squad Headquarters // {team.member_count} members
                    </span>
                    <h1 className="text-3xl sm:text-4xl font-extrabold text-white tracking-tight leading-tight">
                      {team.name}
                    </h1>
                    <div className="text-xs text-slate-300 mt-2">
                      Registered for <span className="text-white font-semibold">{event.title}</span>
                    </div>
                  </div>
                  <div className={`px-3 py-1 rounded-full text-xs font-mono uppercase tracking-wider flex-shrink-0 self-start sm:self-auto ${getStatusBadge()}`}>
                    {teamStatus}
                  </div>
                </div>
              </div>

              {/* Below Minimum Warning */}
              {isBelowMinimum && (
                <div className="p-4 rounded-2xl bg-amber-50 dark:bg-amber-500/15 border border-amber-200 dark:border-amber-500/30 text-amber-800 dark:text-amber-300 flex items-start gap-3 text-xs">
                  <Info className="w-5 h-5 flex-shrink-0 mt-0.5" />
                  <div>
                    <h4 className="font-bold mb-0.5">Below Minimum Required Size</h4>
                    <p className="leading-relaxed opacity-90">Additional members must join to validate your squad entry before check-in begins.</p>
                  </div>
                </div>
              )}

              {/* Members Section */}
              <section className="rounded-2xl bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 p-6 shadow-sm">
                <div className="flex items-center justify-between border-b border-slate-100 dark:border-white/10 pb-3 mb-4">
                  <h2 className="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
                    <Users className="w-4 h-4 text-[#0057FF]" /> Squad Roster ({team.member_count}{event.metadata?.maximum_team_size ? `/${event.metadata.maximum_team_size}` : ''})
                  </h2>
                </div>
                <div className="space-y-2.5">
                  {team.members?.map((member) => (
                    <div key={member.user_id} className="flex items-center justify-between p-4 rounded-xl bg-slate-50 dark:bg-[#0B101D] border border-slate-200 dark:border-white/10 hover:border-[#0057FF]/40 transition-colors">
                      <div className="flex items-center gap-3.5">
                        <div className="w-9 h-9 rounded-xl bg-blue-50 dark:bg-[#0057FF]/20 text-[#0057FF] dark:text-blue-300 flex items-center justify-center font-mono font-bold text-xs">
                          {member.full_name ? member.full_name.charAt(0) : 'U'}
                        </div>
                        <div>
                          <span className="font-semibold text-sm text-slate-900 dark:text-white">
                            {member.full_name || 'Member'}
                          </span>
                        </div>
                      </div>
                      <div className="flex gap-2">
                        {member.user_id === team.leader_id && (
                          <span className="px-2.5 py-0.5 rounded-full bg-amber-100 dark:bg-amber-500/20 text-amber-800 dark:text-amber-300 text-[11px] font-semibold">
                            Squad Leader
                          </span>
                        )}
                        {member.user_id === currentUser?.id && (
                          <span className="px-2.5 py-0.5 rounded-full bg-[#0057FF] text-white text-[11px] font-semibold">
                            You
                          </span>
                        )}
                      </div>
                    </div>
                  ))}
                </div>
              </section>

              {/* Danger Zone Actions */}
              <section className="rounded-2xl bg-white dark:bg-[#111625] border border-red-200 dark:border-red-500/30 p-6 shadow-sm">
                <h2 className="text-sm font-bold text-red-600 dark:text-red-400 border-b border-red-100 dark:border-red-500/20 pb-3 mb-4 flex items-center gap-2">
                  <ShieldAlert className="w-4 h-4" /> Danger Zone
                </h2>
                
                <div className="flex flex-col gap-3">
                  {isLeader && (
                    <button 
                      onClick={() => setIsTransferModalOpen(true)}
                      disabled={isLocked || team.member_count <= 1}
                      className="w-full flex items-center justify-between p-4 rounded-xl bg-slate-50 dark:bg-[#0B101D] border border-slate-200 dark:border-white/10 hover:border-slate-300 dark:hover:border-white/25 transition-colors disabled:opacity-40 text-left cursor-pointer"
                    >
                      <div>
                        <div className="text-xs font-bold text-slate-900 dark:text-white">Transfer Leadership</div>
                        <div className="text-xs text-slate-500 dark:text-slate-400 mt-0.5">Delegate squad leadership to another confirmed member</div>
                      </div>
                      <div className="text-sm text-slate-400">→</div>
                    </button>
                  )}

                  <button 
                    onClick={() => setIsLeaveModalOpen(true)}
                    disabled={isLocked}
                    className="w-full flex items-center justify-between p-4 rounded-xl bg-red-50 dark:bg-red-500/10 border border-red-200 dark:border-red-500/30 hover:bg-red-100 dark:hover:bg-red-500/20 transition-colors text-left disabled:opacity-40 cursor-pointer"
                  >
                    <div>
                      <div className="text-xs font-bold text-red-600 dark:text-red-400">Leave Squad</div>
                      <div className="text-xs text-red-600/80 dark:text-red-300/80 mt-0.5">Leave roster and release your reserved seat</div>
                    </div>
                    <LogOut className="w-4 h-4 text-red-600 dark:text-red-400" />
                  </button>
                </div>
              </section>
            </div>

            {/* Right Column (Squad Specs Rail) */}
            <div className="lg:col-span-4 space-y-6">
              <div className="rounded-2xl bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 p-6 shadow-sm">
                <h3 className="text-xs font-bold tracking-wider text-slate-500 dark:text-slate-400 uppercase border-b border-slate-100 dark:border-white/10 pb-3 mb-5">
                  Squad Specifications
                </h3>
                
                <div className="space-y-4">
                  <div>
                    <div className="text-xs text-slate-500 dark:text-slate-400 mb-1.5">Squad Identifier</div>
                    <div className="flex items-center gap-2">
                      <code className="text-xs font-mono text-slate-900 dark:text-white break-all bg-slate-100 dark:bg-white/5 px-3 py-2 rounded-xl border border-slate-200 dark:border-white/10 select-all flex-1">
                        {team.id}
                      </code>
                      <button
                        onClick={handleCopySquadId}
                        className="p-2 rounded-xl bg-[#0057FF] hover:bg-[#0042c7] text-white transition-colors flex-shrink-0 cursor-pointer shadow-sm"
                        title="Copy Squad Identifier"
                        aria-label="Copy Squad Identifier"
                      >
                        {copied ? <Check className="w-4 h-4" /> : <Copy className="w-4 h-4" />}
                      </button>
                    </div>
                    {copied && (
                      <span className="text-[11px] text-[#0057FF] dark:text-blue-400 font-semibold mt-1.5 block">
                        ✓ Copied squad ID to clipboard
                      </span>
                    )}
                  </div>

                  <div>
                    <div className="text-[10px] text-[#475467] dark:text-[#a0a4b8] uppercase tracking-wider mb-1">Target Event</div>
                    <div className="text-sm font-bold text-[#0A0D14] dark:text-white leading-snug">{event.title}</div>
                  </div>

                  <div>
                    <div className="text-[10px] text-[#475467] dark:text-[#a0a4b8] uppercase tracking-wider mb-1">Total Capacity</div>
                    <div className="text-sm font-bold text-[#0A0D14] dark:text-white">
                      {team.member_count} {event.metadata?.maximum_team_size ? `/ ${event.metadata.maximum_team_size}` : ''} <span className="text-[#475467] dark:text-[#a0a4b8] font-normal text-xs">Members</span>
                    </div>
                  </div>

                  {event.metadata?.minimum_team_size && (
                    <div>
                      <div className="text-[10px] text-[#475467] dark:text-[#a0a4b8] uppercase tracking-wider mb-1">Required Threshold</div>
                      <div className="text-sm font-bold text-[#0057FF] dark:text-[#C8FF00]">{event.metadata.minimum_team_size} members minimum</div>
                    </div>
                  )}

                  {event.metadata?.maximum_team_size && (
                    <div>
                      <div className="text-[10px] text-[#475467] dark:text-[#a0a4b8] uppercase tracking-wider mb-1">Maximum Ceiling</div>
                      <div className="text-sm font-bold text-[#0A0D14] dark:text-white">{event.metadata.maximum_team_size} members maximum</div>
                    </div>
                  )}

                  <div>
                    <div className="text-[10px] text-[#475467] dark:text-[#a0a4b8] uppercase tracking-wider mb-1">Squad Status</div>
                    <div className="text-sm font-bold uppercase text-[#0057FF]">{teamStatus}</div>
                  </div>
                </div>
              </div>
            </div>

          </div>
        )}
      </div>
    </div>
  );
}
