'use client';
/* eslint-disable @typescript-eslint/no-explicit-any */

import React, { use } from 'react';
import { useEventDetail } from '../../../../../../hooks/useEventDetail';
import { useEventLifecycle } from '../../../../../../hooks/useEventLifecycle';
import { useCurrentUser } from '../../../../../../hooks/useCurrentUser';
import { resolveEventLockState } from '../../../../../../lib/event-utils';
import { Modal } from '../../../../../../components/ui/Modal';
import { ConfirmDialog } from '../../../../../../components/ui/ConfirmDialog';
import { Users, ShieldAlert, FileText, CheckCircle, Clock, AlertCircle, Lock, Edit2, Send, Unlock } from 'lucide-react';
import Link from 'next/link';

export default function EventManageOverviewPage({ params }: { params: Promise<{ id: string }> }) {
  const { id: eventId } = use(params);
  const { data: event, isLoading } = useEventDetail(eventId);
  const { submitMutation, lockMutation, unlockMutation } = useEventLifecycle();
  const { data: currentUser } = useCurrentUser();

  const [isLockModalOpen, setIsLockModalOpen] = React.useState(false);
  const [isUnlockModalOpen, setIsUnlockModalOpen] = React.useState(false);
  const [isSubmitConfirmOpen, setIsSubmitConfirmOpen] = React.useState(false);

  const isClubAdmin = React.useMemo(() => {
    if (!event || !currentUser) return false;
    const primaryClubId = event.eventClubs?.find((ec: any) => ec.isPrimary)?.clubId;
    if (!primaryClubId) return false;
    const membership = currentUser.club_memberships.find((m: any) => m.club_id === primaryClubId);
    return membership?.role === 'CLUB_ADMIN';
  }, [event, currentUser]);

  if (isLoading || !event) return null;

  const lockState = resolveEventLockState(event);
  const showLockEvent = event.state === 'PUBLISHED' && isClubAdmin && lockState === 'UNLOCKED';
  const showUnlockEvent = event.state === 'PUBLISHED' && isClubAdmin && lockState === 'MANUALLY_LOCKED';

  const handleSubmitForApproval = () => {
    setIsSubmitConfirmOpen(true);
  };

  return (
    <div className="space-y-6 font-sans">
      
      {/* State Call to Actions */}
      {event.state === 'DRAFT' && (
        <div className="p-6 rounded-2xl border border-amber-200 dark:border-amber-500/30 bg-amber-50 dark:bg-amber-500/10 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 shadow-sm">
          <div>
            <h3 className="text-sm font-bold text-amber-800 dark:text-amber-300 mb-1 flex items-center gap-2">
              <FileText className="w-4 h-4" /> Event Status: Draft
            </h3>
            <p className="text-xs text-slate-600 dark:text-slate-300">Review all parameters and logistics before submitting for institutional approval.</p>
          </div>
          <div className="flex gap-3 w-full sm:w-auto">
            <Link 
              href={`/student/events/${eventId}/manage/edit`}
              className="flex-1 sm:flex-none px-4 py-2.5 rounded-xl border border-amber-300 dark:border-amber-500/40 text-amber-800 dark:text-amber-200 font-semibold text-xs hover:bg-amber-100 dark:hover:bg-amber-500/20 transition-colors whitespace-nowrap text-center flex items-center justify-center gap-2 no-underline"
            >
              <Edit2 className="w-3.5 h-3.5" /> Edit Draft
            </Link>
            <button 
              onClick={handleSubmitForApproval}
              disabled={submitMutation.isPending}
              className="flex-1 sm:flex-none px-5 py-2.5 rounded-xl bg-[#0057FF] text-white font-semibold text-xs hover:bg-[#0042c7] transition-colors disabled:opacity-50 whitespace-nowrap flex items-center justify-center gap-2 shadow-sm cursor-pointer"
            >
              <Send className="w-3.5 h-3.5" />
              {submitMutation.isPending ? 'Submitting...' : 'Submit for approval'}
            </button>
          </div>
        </div>
      )}

      {event.state === 'PENDING_APPROVAL' && (
        <div className="p-6 rounded-2xl border border-blue-200 dark:border-blue-500/30 bg-blue-50 dark:bg-blue-500/10 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 shadow-sm">
          <div>
            <h3 className="text-sm font-bold text-[#0057FF] dark:text-blue-300 mb-1 flex items-center gap-2">
              <Clock className="w-4 h-4" /> Awaiting Approval
            </h3>
            <p className="text-xs text-slate-600 dark:text-slate-300">This event proposal is queued for faculty review. Modifications are frozen during review.</p>
          </div>
        </div>
      )}

      {event.state === 'PUBLISHED' && (
        <div className="p-6 rounded-2xl border border-emerald-200 dark:border-emerald-500/30 bg-emerald-50 dark:bg-emerald-500/10 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 shadow-sm">
          <div>
            <h3 className="text-sm font-bold text-emerald-800 dark:text-emerald-300 mb-1 flex items-center gap-2">
              <CheckCircle className="w-4 h-4" /> Published & Live
            </h3>
            <p className="text-xs text-slate-600 dark:text-slate-300">Event is visible on the student directory. Registrations and passes are active.</p>
          </div>
          {isClubAdmin && lockState === 'UNLOCKED' && (
            <div className="flex gap-3 w-full sm:w-auto">
              <Link 
                href={`/student/events/${eventId}/manage/edit`}
                className="flex-1 sm:flex-none px-4 py-2.5 rounded-xl border border-emerald-300 dark:border-emerald-500/40 bg-white dark:bg-[#111625] text-emerald-700 dark:text-emerald-300 font-semibold text-xs hover:bg-emerald-100 dark:hover:bg-emerald-500/20 transition-colors whitespace-nowrap text-center flex items-center justify-center gap-2 no-underline"
              >
                <Edit2 className="w-3.5 h-3.5" /> Edit Event & Forms
              </Link>
            </div>
          )}
        </div>
      )}

      {event.state === 'REJECTED' && (
        <div className="p-6 rounded-2xl border border-red-200 dark:border-red-500/30 bg-red-50 dark:bg-red-500/10 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 shadow-sm">
          <div>
            <h3 className="text-sm font-bold text-red-700 dark:text-red-400 mb-1 flex items-center gap-2">
              <AlertCircle className="w-4 h-4" /> Rejected Proposal
            </h3>
            <p className="text-xs text-slate-600 dark:text-slate-300">
              Event proposal was declined during faculty review.
              {(event.metadata as any)?.rejection_reason && (
                <span className="block mt-2 font-semibold text-red-600 dark:text-red-400">Reason: {(event.metadata as any).rejection_reason}</span>
              )}
            </p>
          </div>
        </div>
      )}

      {event.state === 'ARCHIVED' && (
        <div className="p-6 rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 shadow-sm">
          <div>
            <h3 className="text-sm font-bold text-slate-700 dark:text-slate-300 mb-1 flex items-center gap-2">
              <Lock className="w-4 h-4" /> Archived Event
            </h3>
            <p className="text-xs text-slate-600 dark:text-slate-400">Event records are archived and stored in read-only mode.</p>
          </div>
        </div>
      )}

      {/* EVENT LIFECYCLE (LOCK / UNLOCK) */}
      {(showLockEvent || showUnlockEvent || lockState === 'PERMANENTLY_LOCKED') && (
        <div className="p-6 rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 shadow-sm">
          <div>
            <h3 className="text-sm font-bold text-slate-900 dark:text-white mb-1 flex items-center gap-2">
              {lockState === 'UNLOCKED' ? <Unlock className="w-4 h-4 text-[#0057FF] dark:text-blue-400" /> : <Lock className="w-4 h-4 text-red-500" />}
              Registration Lock
            </h3>
            <p className="text-xs text-slate-600 dark:text-slate-400">
              {lockState === 'UNLOCKED' ? 'Event is live. Student registrations and squad mutations are permitted.' :
               lockState === 'MANUALLY_LOCKED' ? 'Event is manually locked. Registrations and cancellations are paused.' :
               'Event is permanently frozen (concluded over 24h ago).'}
            </p>
          </div>
          <div className="flex gap-3 w-full sm:w-auto">
            {showLockEvent && (
              <button 
                onClick={() => setIsLockModalOpen(true)}
                disabled={lockMutation.isPending}
                className="flex-1 sm:flex-none px-4 py-2.5 rounded-xl bg-red-600 text-white font-semibold text-xs hover:bg-red-700 transition-colors disabled:opacity-50 whitespace-nowrap flex items-center justify-center gap-2 shadow-sm cursor-pointer"
              >
                <Lock className="w-3.5 h-3.5" />
                {lockMutation.isPending ? 'Locking...' : 'Lock Event'}
              </button>
            )}
            {showUnlockEvent && (
              <button 
                onClick={() => setIsUnlockModalOpen(true)}
                disabled={unlockMutation.isPending}
                className="flex-1 sm:flex-none px-4 py-2.5 rounded-xl bg-[#0057FF] text-white font-semibold text-xs hover:bg-[#0042c7] transition-colors disabled:opacity-50 whitespace-nowrap flex items-center justify-center gap-2 shadow-sm cursor-pointer"
              >
                <Unlock className="w-3.5 h-3.5" />
                {unlockMutation.isPending ? 'Unlocking...' : 'Unlock Event'}
              </button>
            )}
            {lockState !== 'UNLOCKED' && !showUnlockEvent && (
              <div className="px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 bg-slate-100 dark:bg-white/5 text-slate-600 dark:text-slate-400 font-semibold text-xs whitespace-nowrap flex items-center justify-center">
                Locked — Read-only
              </div>
            )}
          </div>
        </div>
      )}

      {/* Quick Stats Grid */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        
        <div className="p-6 rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] flex flex-col justify-between shadow-sm">
          <div className="flex items-center gap-2 text-slate-500 dark:text-slate-400 mb-3">
            <Users className="w-4 h-4 text-[#0057FF]" />
            <span className="text-xs font-semibold">Registered Students</span>
          </div>
          <div className="text-3xl font-extrabold text-slate-900 dark:text-white">
            {event.registrationCount}
            {event.maxCapacity && <span className="text-sm font-mono text-slate-500 dark:text-slate-400 ml-2">/ {event.maxCapacity}</span>}
          </div>
        </div>

        {event.registrationType === 'TEAM' && (
          <div className="p-6 rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] flex flex-col justify-between shadow-sm">
            <div className="flex items-center gap-2 text-slate-500 dark:text-slate-400 mb-3">
              <ShieldAlert className="w-4 h-4 text-[#0057FF]" />
              <span className="text-xs font-semibold">Team Mode</span>
            </div>
            <div className="text-3xl font-extrabold text-slate-900 dark:text-white">
              Active
            </div>
          </div>
        )}

      </div>

      {/* Lock Modal */}
      <Modal 
        isOpen={isLockModalOpen} 
        onClose={() => !lockMutation.isPending && setIsLockModalOpen(false)} 
        title="FREEZE EVENT"
      >
        <div className="p-6 pt-2 font-sans space-y-6">
          <p className="text-xs font-mono text-[#475467] dark:text-[#a0a4b8] leading-relaxed">
            Are you sure you want to freeze this event? Locking prevents any further registrations, waitlisting, or squad operations.
          </p>
          {lockMutation.isError && (
            <div className="p-3 bg-[#FF3B30]/15 border-2 border-[#FF3B30] text-[#D32F2F] dark:text-[#FF3B30] text-xs font-mono font-bold">
              {(lockMutation.error as any)?.data?.error || lockMutation.error?.message || 'Failed to lock event'}
            </div>
          )}
          <div className="flex items-center justify-end gap-3 pt-4 border-t-2 border-black/10 dark:border-white/10">
            <button 
              onClick={() => setIsLockModalOpen(false)}
              disabled={lockMutation.isPending}
              className="px-5 py-2.5 text-xs font-mono font-bold tracking-widest text-[#475467] dark:text-[#a0a4b8] hover:text-black dark:hover:text-white border-2 border-black/20 dark:border-white/20 uppercase transition-all"
            >
              Cancel
            </button>
            <button 
              onClick={() => {
                lockMutation.mutate(eventId, {
                  onSuccess: () => setIsLockModalOpen(false)
                });
              }}
              disabled={lockMutation.isPending}
              className="px-5 py-2.5 text-xs font-mono font-bold tracking-widest bg-[#FF3B30] hover:bg-[#d63026] text-white uppercase border-2 border-[#FF3B30] shadow-[2px_2px_0px_#000] transition-all disabled:opacity-50"
            >
              {lockMutation.isPending ? 'Locking...' : 'Confirm Freeze ↗'}
            </button>
          </div>
        </div>
      </Modal>

      {/* Unlock Modal */}
      <Modal 
        isOpen={isUnlockModalOpen} 
        onClose={() => !unlockMutation.isPending && setIsUnlockModalOpen(false)} 
        title="UNFREEZE EVENT"
      >
        <div className="p-6 pt-2 font-sans space-y-6">
          <p className="text-xs font-mono text-[#475467] dark:text-[#a0a4b8] leading-relaxed">
            Are you sure you want to unfreeze this event? This will re-enable student pass registration and squad roster changes.
          </p>
          {unlockMutation.isError && (
            <div className="p-3 bg-[#FF3B30]/15 border-2 border-[#FF3B30] text-[#D32F2F] dark:text-[#FF3B30] text-xs font-mono font-bold">
              {(unlockMutation.error as any)?.data?.error || unlockMutation.error?.message || 'Failed to unlock event'}
            </div>
          )}
          <div className="flex items-center justify-end gap-3 pt-4 border-t-2 border-black/10 dark:border-white/10">
            <button 
              onClick={() => setIsUnlockModalOpen(false)}
              disabled={unlockMutation.isPending}
              className="px-5 py-2.5 text-xs font-mono font-bold tracking-widest text-[#475467] dark:text-[#a0a4b8] hover:text-black dark:hover:text-white border-2 border-black/20 dark:border-white/20 uppercase transition-all"
            >
              Cancel
            </button>
            <button 
              onClick={() => {
                unlockMutation.mutate(eventId, {
                  onSuccess: () => setIsUnlockModalOpen(false)
                });
              }}
              disabled={unlockMutation.isPending}
              className="px-5 py-2.5 text-xs font-mono font-bold tracking-widest bg-[#0057FF] hover:bg-[#0042c7] text-white uppercase border-2 border-[#0057FF] shadow-[2px_2px_0px_#000] transition-all disabled:opacity-50"
            >
              {unlockMutation.isPending ? 'Unlocking...' : 'Confirm Unfreeze ↗'}
            </button>
          </div>
        </div>
      </Modal>

      <ConfirmDialog
        isOpen={isSubmitConfirmOpen}
        onClose={() => setIsSubmitConfirmOpen(false)}
        onConfirm={() => {
          submitMutation.mutate(eventId, {
            onSettled: () => setIsSubmitConfirmOpen(false),
          });
        }}
        title="Submit Event for Approval"
        message="Are you sure you want to submit this event for approval? You will no longer be able to edit it."
        confirmText="SUBMIT FOR APPROVAL"
        isDestructive={false}
        isLoading={submitMutation.isPending}
      />
    </div>
  );
}
