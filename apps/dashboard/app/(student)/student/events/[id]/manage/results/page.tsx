'use client';

import React, { useState, useEffect, useCallback, use } from 'react';
import Link from 'next/link';
import clsx from 'clsx';
import {
  Trophy,
  Plus,
  Trash2,
  Save,
  Send,
  AlertTriangle,
  CheckCircle2,
  Users,
  User,
  Globe,
  ExternalLink,
  RotateCcw,
  Search,
  X,
  FileEdit
} from 'lucide-react';
import {
  eventResultsApi,
  OrganizerWorkspaceResponse,
  EligibleParticipant,
  EligibleTeam,
  EligibleTeamMember,
  AwardType,
  RecipientType,
  TieRankingType
} from '@/lib/event-results-api';

interface EditingMember {
  id?: string;
  user_id: string;
  registration_id: string;
  name: string;
  avatar_url?: string | null;
  roll_number?: string | null;
  team_role?: string | null;
  is_authorized_exception?: boolean;
  confirmed?: boolean;
}

interface EditingRecipient {
  id?: string;
  recipient_type: RecipientType;
  user_id?: string | null;
  registration_id?: string | null;
  team_id?: string | null;
  external_name?: string | null;
  external_details?: string | null;
  student?: {
    id: string;
    name: string;
    avatar_url?: string | null;
    roll_number?: string | null;
    program?: string | null;
    batch?: string | null;
  };
  team?: {
    id: string;
    name: string;
  };
  members?: EditingMember[];
}

interface EditingProjectLink {
  project_id?: string | null;
  external_project_url?: string | null;
  project_title_snapshot?: string | null;
}

interface EditingAward {
  id?: string;
  title: string;
  award_type: AwardType;
  placement?: number | null;
  description?: string;
  display_order: number;
  is_tied: boolean;
  tie_ranking_type: TieRankingType;
  recipients: EditingRecipient[];
  project_links: EditingProjectLink[];
}

interface RawMember {
  id?: string;
  userId: string;
  registrationId: string;
  displayNameSnapshot: string;
  avatarUrlSnapshot?: string | null;
  rollNumberSnapshot?: string | null;
  teamRoleSnapshot?: string | null;
  isAuthorizedException?: boolean;
}

interface RawRecipient {
  id?: string;
  recipientType: RecipientType;
  userId?: string | null;
  user?: {
    id: string;
    fullName?: string | null;
    avatarUrl?: string | null;
    email?: string | null;
    academicProfile?: {
      batch?: {
        graduationYear?: number | null;
        program?: {
          code?: string | null;
        } | null;
      } | null;
    } | null;
  } | null;
  registrationId?: string | null;
  teamId?: string | null;
  team?: {
    id: string;
    name: string;
  } | null;
  externalName?: string | null;
  externalDetails?: string | null;
  members?: RawMember[];
}

interface RawProjectLink {
  projectId?: string | null;
  externalProjectUrl?: string | null;
  projectTitleSnapshot?: string | null;
}

interface RawAward {
  id?: string;
  title?: string;
  awardType?: AwardType;
  placement?: number | null;
  description?: string;
  displayOrder?: number;
  isTied?: boolean;
  tieRankingType?: TieRankingType;
  recipients?: RawRecipient[];
  projectLinks?: RawProjectLink[];
}

interface RawRevision {
  id: string;
  revisionNumber: number;
  version: number;
  awards?: RawAward[];
}

function mapRevisionToAwards(workingRevision: RawRevision | null | undefined): EditingAward[] {
  if (!workingRevision) {
    return [
      {
        title: '1st Place Winner',
        award_type: 'RANKED_PLACEMENT',
        placement: 1,
        description: 'Winner of the competition',
        display_order: 1,
        is_tied: false,
        tie_ranking_type: 'COMPETITION',
        recipients: [],
        project_links: []
      },
      {
        title: '2nd Place Runner-Up',
        award_type: 'RANKED_PLACEMENT',
        placement: 2,
        description: 'Second place',
        display_order: 2,
        is_tied: false,
        tie_ranking_type: 'COMPETITION',
        recipients: [],
        project_links: []
      },
      {
        title: '3rd Place',
        award_type: 'RANKED_PLACEMENT',
        placement: 3,
        description: 'Third place',
        display_order: 3,
        is_tied: false,
        tie_ranking_type: 'COMPETITION',
        recipients: [],
        project_links: []
      }
    ];
  }

  return (workingRevision.awards || []).map((award: RawAward, idx: number) => ({
    id: award.id,
    title: award.title || '',
    award_type: award.awardType || 'RANKED_PLACEMENT',
    placement: award.placement ?? (idx + 1),
    description: award.description || '',
    display_order: award.displayOrder ?? idx,
    is_tied: Boolean(award.isTied),
    tie_ranking_type: award.tieRankingType || 'COMPETITION',
    recipients: (award.recipients || []).map((rec: RawRecipient) => ({
      id: rec.id,
      recipient_type: rec.recipientType,
      user_id: rec.userId || rec.user?.id,
      registration_id: rec.registrationId,
      team_id: rec.teamId || rec.team?.id,
      external_name: rec.externalName || '',
      external_details: rec.externalDetails || '',
      student: rec.user ? {
        id: rec.user.id,
        name: rec.user.fullName || 'Student',
        avatar_url: rec.user.avatarUrl,
        roll_number: rec.user.email ? rec.user.email.split('@')[0] : null,
        program: rec.user.academicProfile?.batch?.program?.code,
        batch: rec.user.academicProfile?.batch?.graduationYear ? String(rec.user.academicProfile.batch.graduationYear) : null
      } : undefined,
      team: rec.team ? {
        id: rec.team.id,
        name: rec.team.name
      } : undefined,
      members: (rec.members || []).map((m: RawMember) => ({
        id: m.id,
        user_id: m.userId,
        registration_id: m.registrationId,
        name: m.displayNameSnapshot,
        avatar_url: m.avatarUrlSnapshot,
        roll_number: m.rollNumberSnapshot,
        team_role: m.teamRoleSnapshot || 'MEMBER',
        is_authorized_exception: m.isAuthorizedException,
        confirmed: true
      }))
    })),
    project_links: (award.projectLinks || []).map((pl: RawProjectLink) => ({
      project_id: pl.projectId,
      external_project_url: pl.externalProjectUrl,
      project_title_snapshot: pl.projectTitleSnapshot
    }))
  }));
}

export default function EventResultsManagePage({ params }: { params: Promise<{ id: string }> }) {
  const { id: eventId } = use(params);

  const [loading, setLoading] = useState(true);
  const [workspace, setWorkspace] = useState<OrganizerWorkspaceResponse | null>(null);
  const [awards, setAwards] = useState<EditingAward[]>([]);
  const [version, setVersion] = useState(1);
  const [revisionId, setRevisionId] = useState<string | null>(null);
  const [revisionNumber, setRevisionNumber] = useState(1);
  const [isPublished, setIsPublished] = useState(false);
  const [isWithdrawn, setIsWithdrawn] = useState(false);

  // Modals & Action States
  const [saving, setSaving] = useState(false);
  const [publishing, setPublishing] = useState(false);
  const [publishModalOpen, setPublishModalOpen] = useState(false);
  const [notifyWinners, setNotifyWinners] = useState(true);
  const [announceParticipants, setAnnounceParticipants] = useState(false);
  const [correctionModalOpen, setCorrectionModalOpen] = useState(false);
  const [correctionReason, setCorrectionReason] = useState('');
  const [withdrawModalOpen, setWithdrawModalOpen] = useState(false);
  const [withdrawReason, setWithdrawReason] = useState('');
  const [restoreModalOpen, setRestoreModalOpen] = useState(false);
  const [restoreReason, setRestoreReason] = useState('');
  const [statusMessage, setStatusMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  // Participant & Team search caches
  const [participantSearch, setParticipantSearch] = useState('');
  const [participantResults, setParticipantResults] = useState<EligibleParticipant[]>([]);
  const [teamSearch, setTeamSearch] = useState('');
  const [teamResults, setTeamResults] = useState<EligibleTeam[]>([]);
  const [activePickerAwardIndex, setActivePickerAwardIndex] = useState<number | null>(null);
  const [pickerType, setPickerType] = useState<RecipientType | null>(null);

  const applyWorkspaceData = useCallback((data: OrganizerWorkspaceResponse) => {
    setWorkspace(data);
    setIsPublished(data.result_set.status === 'PUBLISHED');
    setIsWithdrawn(data.result_set.status === 'WITHDRAWN');

    const workingRevision = (data.draft || data.active_published) as RawRevision | null | undefined;
    if (workingRevision) {
      setRevisionId(workingRevision.id);
      setRevisionNumber(workingRevision.revisionNumber);
      setVersion(workingRevision.version);
    }
    setAwards(mapRevisionToAwards(workingRevision));
  }, []);

  const loadWorkspace = useCallback(async () => {
    try {
      setLoading(true);
      const data = await eventResultsApi.getOrganizerWorkspace(eventId);
      applyWorkspaceData(data);
    } catch (err: unknown) {
      setStatusMessage({ type: 'error', text: err instanceof Error ? err.message : 'Failed to load workspace' });
    } finally {
      setLoading(false);
    }
  }, [eventId, applyWorkspaceData]);

  useEffect(() => {
    void eventResultsApi
      .getOrganizerWorkspace(eventId)
      .then((data) => {
        applyWorkspaceData(data);
      })
      .catch((err: unknown) => {
        setStatusMessage({ type: 'error', text: err instanceof Error ? err.message : 'Failed to load workspace' });
      })
      .finally(() => {
        setLoading(false);
      });
  }, [eventId, applyWorkspaceData]);

  // Searches
  useEffect(() => {
    if (pickerType === 'INDIVIDUAL' && activePickerAwardIndex !== null) {
      const timer = setTimeout(async () => {
        try {
          const res = await eventResultsApi.getEligibleParticipants(eventId, participantSearch);
          setParticipantResults(res.participants);
        } catch {}
      }, 250);
      return () => clearTimeout(timer);
    }
  }, [participantSearch, pickerType, activePickerAwardIndex, eventId]);

  useEffect(() => {
    if (pickerType === 'TEAM' && activePickerAwardIndex !== null) {
      const timer = setTimeout(async () => {
        try {
          const res = await eventResultsApi.getEligibleTeams(eventId, teamSearch);
          setTeamResults(res.teams);
        } catch {}
      }, 250);
      return () => clearTimeout(timer);
    }
  }, [teamSearch, pickerType, activePickerAwardIndex, eventId]);

  // Actions
  const handleAddAward = () => {
    const nextOrder = awards.length + 1;
    setAwards([
      ...awards,
      {
        title: `Award #${nextOrder}`,
        award_type: 'SPECIAL_AWARD',
        placement: null,
        description: '',
        display_order: nextOrder,
        is_tied: false,
        tie_ranking_type: 'COMPETITION',
        recipients: [],
        project_links: []
      }
    ]);
  };

  const handleRemoveAward = (index: number) => {
    setAwards(awards.filter((_, i) => i !== index));
  };

  const handleUpdateAward = (index: number, updates: Partial<EditingAward>) => {
    setAwards(awards.map((a, i) => i === index ? { ...a, ...updates } : a));
  };

  const handleAddIndividualRecipient = (awardIndex: number, student: EligibleParticipant) => {
    const currentAward = awards[awardIndex];
    if (currentAward.recipients.some((r: EditingRecipient) => r.user_id === student.user_id)) {
      setStatusMessage({ type: 'error', text: 'Student already added to this award' });
      return;
    }

    const newRecipient: EditingRecipient = {
      recipient_type: 'INDIVIDUAL',
      user_id: student.user_id,
      registration_id: student.registration_id,
      student: {
        id: student.user_id,
        name: student.full_name,
        avatar_url: student.avatar_url,
        roll_number: student.roll_number,
        program: student.program,
        batch: student.batch
      }
    };

    handleUpdateAward(awardIndex, {
      recipients: [...currentAward.recipients, newRecipient]
    });
    setActivePickerAwardIndex(null);
    setPickerType(null);
    setParticipantSearch('');
  };

  const handleAddTeamRecipient = (awardIndex: number, team: EligibleTeam) => {
    const currentAward = awards[awardIndex];
    if (currentAward.recipients.some((r: EditingRecipient) => r.team_id === team.team_id)) {
      setStatusMessage({ type: 'error', text: 'Team already added to this award' });
      return;
    }

    const newRecipient: EditingRecipient = {
      recipient_type: 'TEAM',
      team_id: team.team_id,
      team: {
        id: team.team_id,
        name: team.name
      },
      members: team.members.map((m: EligibleTeamMember) => ({
        user_id: m.user_id,
        registration_id: m.registration_id,
        name: m.full_name,
        avatar_url: m.avatar_url,
        roll_number: m.roll_number,
        team_role: 'MEMBER',
        confirmed: true
      }))
    };

    handleUpdateAward(awardIndex, {
      recipients: [...currentAward.recipients, newRecipient]
    });
    setActivePickerAwardIndex(null);
    setPickerType(null);
    setTeamSearch('');
  };

  const handleAddExternalRecipient = (awardIndex: number) => {
    const currentAward = awards[awardIndex];
    const newRecipient: EditingRecipient = {
      recipient_type: 'EXTERNAL',
      external_name: 'External Winner',
      external_details: 'Guest or Visiting Participant'
    };

    handleUpdateAward(awardIndex, {
      recipients: [...currentAward.recipients, newRecipient]
    });
  };

  const handleRemoveRecipient = (awardIndex: number, recipientIndex: number) => {
    const currentAward = awards[awardIndex];
    handleUpdateAward(awardIndex, {
      recipients: currentAward.recipients.filter((_: EditingRecipient, i: number) => i !== recipientIndex)
    });
  };

  const handleToggleMemberConfirmed = (awardIndex: number, recipientIndex: number, memberIndex: number) => {
    const currentAward = awards[awardIndex];
    const recipients = [...currentAward.recipients];
    const targetRecipient = { ...recipients[recipientIndex] };
    const members = [...(targetRecipient.members || [])];
    members[memberIndex] = {
      ...members[memberIndex],
      confirmed: !members[memberIndex].confirmed
    };
    targetRecipient.members = members;
    recipients[recipientIndex] = targetRecipient;
    handleUpdateAward(awardIndex, { recipients });
  };

  const handleSaveDraft = async () => {
    try {
      setSaving(true);
      setStatusMessage(null);

      // Sanitize payload for backend validation
      const payloadAwards = awards.map((award, i) => ({
        title: award.title,
        award_type: award.award_type,
        placement: award.award_type === 'RANKED_PLACEMENT' ? Number(award.placement) || (i + 1) : null,
        description: award.description || null,
        display_order: i + 1,
        is_tied: Boolean(award.is_tied),
        tie_ranking_type: award.is_tied ? award.tie_ranking_type : null,
        recipients: award.recipients.map((rec: EditingRecipient) => ({
          recipient_type: rec.recipient_type,
          user_id: rec.recipient_type === 'INDIVIDUAL' ? rec.user_id : null,
          registration_id: rec.recipient_type === 'INDIVIDUAL' ? rec.registration_id : null,
          team_id: rec.recipient_type === 'TEAM' ? rec.team_id : null,
          external_name: rec.recipient_type === 'EXTERNAL' ? rec.external_name : null,
          external_details: rec.recipient_type === 'EXTERNAL' ? rec.external_details : null,
          members: rec.recipient_type === 'TEAM'
            ? (rec.members || []).filter((m: EditingMember) => m.confirmed).map((m: EditingMember) => ({
                user_id: m.user_id,
                registration_id: m.registration_id,
                display_name_snapshot: m.name,
                avatar_url_snapshot: m.avatar_url,
                roll_number_snapshot: m.roll_number,
                team_role_snapshot: m.team_role,
                is_authorized_exception: Boolean(m.is_authorized_exception)
              }))
            : undefined
        })),
        project_links: award.project_links || []
      }));

      const res = await eventResultsApi.saveDraft(eventId, {
        version,
        awards: payloadAwards
      });

      setVersion(res.version);
      setStatusMessage({ type: 'success', text: `Draft saved successfully (v${res.version})` });
      await loadWorkspace();
    } catch (err: unknown) {
      setStatusMessage({ type: 'error', text: err instanceof Error ? err.message : 'Failed to save draft' });
    } finally {
      setSaving(false);
    }
  };

  const handlePublish = async () => {
    try {
      setPublishing(true);
      setStatusMessage(null);

      if (!revisionId) {
        throw new Error('No draft revision found. Please save a draft first.');
      }

      await eventResultsApi.publish(eventId, {
        revision_id: revisionId,
        version,
        notify_winners: notifyWinners,
        announce_participants: announceParticipants
      });

      setPublishModalOpen(false);
      setStatusMessage({ type: 'success', text: 'Official results published successfully!' });
      await loadWorkspace();
    } catch (err: unknown) {
      setStatusMessage({ type: 'error', text: err instanceof Error ? err.message : 'Failed to publish results' });
    } finally {
      setPublishing(false);
    }
  };

  const handleCreateCorrection = async () => {
    try {
      if (!correctionReason.trim()) {
        setStatusMessage({ type: 'error', text: 'Correction reason is required' });
        return;
      }
      setLoading(true);
      await eventResultsApi.createCorrection(eventId, {
        correction_reason: correctionReason.trim()
      });
      setCorrectionModalOpen(false);
      setCorrectionReason('');
      setStatusMessage({ type: 'success', text: 'Correction draft created. Edit the winners and republish.' });
      await loadWorkspace();
    } catch (err: unknown) {
      setStatusMessage({ type: 'error', text: err instanceof Error ? err.message : 'Failed to create correction draft' });
      setLoading(false);
    }
  };

  const handleWithdraw = async () => {
    try {
      if (!withdrawReason.trim()) {
        setStatusMessage({ type: 'error', text: 'Withdrawal reason is required' });
        return;
      }
      setLoading(true);
      await eventResultsApi.withdraw(eventId, {
        reason: withdrawReason.trim()
      });
      setWithdrawModalOpen(false);
      setWithdrawReason('');
      setStatusMessage({ type: 'success', text: 'Results withdrawn and hidden from public display.' });
      await loadWorkspace();
    } catch (err: unknown) {
      setStatusMessage({ type: 'error', text: err instanceof Error ? err.message : 'Failed to withdraw results' });
      setLoading(false);
    }
  };

  const handleRestore = async () => {
    try {
      if (!restoreReason.trim()) {
        setStatusMessage({ type: 'error', text: 'Restoration reason is required' });
        return;
      }
      setLoading(true);
      await eventResultsApi.restore(eventId, {
        reason: restoreReason.trim()
      });
      setRestoreModalOpen(false);
      setRestoreReason('');
      setStatusMessage({ type: 'success', text: 'Results restored to public display.' });
      await loadWorkspace();
    } catch (err: unknown) {
      setStatusMessage({ type: 'error', text: err instanceof Error ? err.message : 'Failed to restore results' });
      setLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="flex flex-col items-center justify-center py-24 rounded-2xl bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10">
        <div className="h-8 w-8 border-2 border-[#0057FF] border-t-transparent rounded-full animate-spin" />
        <p className="mt-4 text-xs font-mono text-slate-500 dark:text-slate-400 uppercase tracking-wider">
          Loading event results & awards...
        </p>
      </div>
    );
  }

  const isLockedForEdits = isPublished && !workspace?.draft;

  return (
    <div className="flex flex-col gap-6 font-sans">
      {/* 1. Header & Lifecycle Status Banner */}
      <div className="p-6 rounded-2xl bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 shadow-sm relative">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-100 dark:border-white/10">
          <div>
            <div className="flex items-center gap-2 mb-1.5">
              <Trophy className="w-4 h-4 text-amber-500 dark:text-amber-400" />
              <span className="font-mono text-[11px] font-semibold uppercase tracking-wider text-[#0057FF] dark:text-blue-400">
                Official Event Results & Recognition
              </span>
            </div>
            <h2 className="text-xl sm:text-2xl font-bold tracking-tight text-slate-900 dark:text-white">
              Awards, Podium & Winner Snapshots
            </h2>
          </div>

          <div className="flex items-center gap-2.5 flex-wrap">
            {workspace?.event.slug && isPublished && (
              <Link
                href={`/event/${workspace.event.slug}/results`}
                target="_blank"
                className="flex items-center gap-2 px-3.5 py-2 rounded-xl bg-[#0057FF] text-white text-xs font-semibold hover:bg-[#0042c7] transition-colors shadow-sm no-underline"
              >
                <span>Live Results</span>
                <ExternalLink className="w-3.5 h-3.5" />
              </Link>
            )}

            {isLockedForEdits ? (
              <button
                onClick={() => setCorrectionModalOpen(true)}
                className="flex items-center gap-2 px-3.5 py-2 rounded-xl bg-amber-500 text-white text-xs font-semibold hover:bg-amber-600 transition-colors shadow-sm cursor-pointer"
              >
                <FileEdit className="w-3.5 h-3.5" />
                <span>Issue Correction Draft</span>
              </button>
            ) : (
              <>
                <button
                  onClick={handleSaveDraft}
                  disabled={saving}
                  className="flex items-center gap-2 px-3.5 py-2 rounded-xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/15 text-slate-700 dark:text-slate-200 text-xs font-semibold hover:bg-slate-100 dark:hover:bg-white/10 transition-colors disabled:opacity-50 cursor-pointer"
                >
                  <Save className="w-3.5 h-3.5 text-[#0057FF] dark:text-blue-400" />
                  <span>{saving ? 'Saving...' : 'Save Draft'}</span>
                </button>

                <button
                  onClick={() => setPublishModalOpen(true)}
                  disabled={publishing || awards.length === 0}
                  className="flex items-center gap-2 px-4 py-2 rounded-xl bg-emerald-600 text-white text-xs font-semibold hover:bg-emerald-700 transition-colors shadow-sm disabled:opacity-50 cursor-pointer"
                >
                  <Send className="w-3.5 h-3.5" />
                  <span>Publish Official Results</span>
                </button>
              </>
            )}

            {isPublished && !isWithdrawn && (
              <button
                onClick={() => setWithdrawModalOpen(true)}
                className="flex items-center gap-2 px-3.5 py-2 rounded-xl bg-red-50 dark:bg-red-500/10 border border-red-200 dark:border-red-500/30 text-red-600 dark:text-red-400 text-xs font-semibold hover:bg-red-100 dark:hover:bg-red-500/20 transition-colors cursor-pointer"
              >
                <AlertTriangle className="w-3.5 h-3.5" />
                <span>Withdraw</span>
              </button>
            )}

            {isWithdrawn && (
              <button
                onClick={() => setRestoreModalOpen(true)}
                className="flex items-center gap-2 px-3.5 py-2 rounded-xl bg-emerald-50 dark:bg-emerald-500/10 border border-emerald-200 dark:border-emerald-500/30 text-emerald-700 dark:text-emerald-400 text-xs font-semibold hover:bg-emerald-100 dark:hover:bg-emerald-500/20 transition-colors cursor-pointer"
              >
                <RotateCcw className="w-3.5 h-3.5" />
                <span>Restore Results</span>
              </button>
            )}
          </div>
        </div>

        {/* State Banner */}
        <div className="mt-4 flex flex-col sm:flex-row sm:items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-3">
            <span className={clsx(
              "px-2.5 py-1 rounded-full text-[11px] font-semibold uppercase tracking-wide border",
              isWithdrawn
                ? "bg-red-50 dark:bg-red-500/15 text-red-700 dark:text-red-300 border-red-200 dark:border-red-500/30"
                : isPublished
                  ? "bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30"
                  : "bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-500/30"
            )}>
              {isWithdrawn ? 'Withdrawn' : isPublished ? (workspace?.draft ? 'Published (Draft Correction)' : `Published (Rev #${revisionNumber})`) : `Draft (Rev #${revisionNumber})`}
            </span>

            <span className="text-xs text-slate-600 dark:text-slate-300">
              {isWithdrawn ? 'Results withdrawn from public discovery' :
               isPublished ? (workspace?.draft ? 'A draft correction is in progress. Current published results remain live.' : 'Active official results visible to all authorized attendees.') :
               'Draft results are visible only to event managers.'}
            </span>
          </div>

          <div className="text-xs font-mono text-slate-500 dark:text-slate-400">
            Version {version} · {awards.length} Award{awards.length === 1 ? '' : 's'}
          </div>
        </div>

        {statusMessage && (
          <div className={clsx(
            "mt-4 p-3.5 rounded-xl border text-xs flex items-center gap-2.5",
            statusMessage.type === 'success'
              ? "bg-emerald-50 dark:bg-emerald-500/10 border-emerald-200 dark:border-emerald-500/30 text-emerald-800 dark:text-emerald-300"
              : "bg-red-50 dark:bg-red-500/10 border-red-200 dark:border-red-500/30 text-red-800 dark:text-red-300"
          )}>
            {statusMessage.type === 'success' ? <CheckCircle2 className="w-4 h-4 flex-shrink-0" /> : <AlertTriangle className="w-4 h-4 flex-shrink-0" />}
            <span>{statusMessage.text}</span>
          </div>
        )}
      </div>

      {/* 2. Awards Configuration List */}
      <div className="flex flex-col gap-5">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div>
            <h3 className="text-base font-bold text-slate-900 dark:text-white">
              Configured Awards & Winner Placements
            </h3>
            <p className="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
              Ranked podium placements (1st, 2nd, 3rd), special category awards, and verified recipient rosters.
            </p>
          </div>

          {!isLockedForEdits && (
            <button
              onClick={handleAddAward}
              className="flex items-center gap-2 px-4 py-2 rounded-xl bg-[#0057FF] text-white text-xs font-semibold hover:bg-[#0042c7] transition-colors shadow-sm self-start sm:self-auto cursor-pointer"
            >
              <Plus className="w-3.5 h-3.5" />
              <span>Add Award</span>
            </button>
          )}
        </div>

        {awards.length === 0 ? (
          <div className="p-12 text-center rounded-2xl border border-dashed border-slate-300 dark:border-white/15 bg-white dark:bg-[#111625]">
            <Trophy className="w-10 h-10 text-slate-300 dark:text-slate-600 mx-auto mb-3" />
            <p className="text-sm text-slate-500 dark:text-slate-400 max-w-md mx-auto">
              No awards configured yet. Click &quot;Add Award&quot; above to create 1st place, runner-up, or special awards.
            </p>
          </div>
        ) : (
          awards.map((award, aIndex) => {
            const isRanked = award.award_type === 'RANKED_PLACEMENT';

            return (
              <div
                key={aIndex}
                className={clsx(
                  "p-5 rounded-2xl bg-white dark:bg-[#111625] border shadow-sm flex flex-col gap-4 relative",
                  isRanked && award.placement === 1 ? "border-[#0057FF]/50 dark:border-blue-400/40" :
                  isRanked && award.placement === 2 ? "border-slate-300 dark:border-slate-500/40" :
                  isRanked && award.placement === 3 ? "border-amber-400/60 dark:border-amber-500/40" :
                  "border-slate-200 dark:border-white/10"
                )}
              >
                {/* Award Header Line */}
                <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                  <div className="flex items-center gap-3">
                    <span className={clsx(
                      "w-8 h-8 rounded-xl flex items-center justify-center font-bold text-sm border",
                      isRanked && award.placement === 1 ? "bg-amber-50 dark:bg-amber-500/15 text-amber-600 dark:text-amber-300 border-amber-200 dark:border-amber-500/30" :
                      isRanked && award.placement === 2 ? "bg-slate-100 dark:bg-white/10 text-slate-700 dark:text-slate-200 border-slate-200 dark:border-white/15" :
                      isRanked && award.placement === 3 ? "bg-orange-50 dark:bg-orange-500/15 text-orange-700 dark:text-orange-300 border-orange-200 dark:border-orange-500/30" :
                      "bg-slate-50 dark:bg-white/5 text-slate-700 dark:text-slate-200 border-slate-200 dark:border-white/10"
                    )}>
                      {isRanked ? (award.placement || aIndex + 1) : '★'}
                    </span>

                    <input
                      type="text"
                      disabled={isLockedForEdits}
                      value={award.title}
                      onChange={(e) => handleUpdateAward(aIndex, { title: e.target.value })}
                      placeholder="Award Title (e.g. 1st Place Grand Winner)"
                      className="bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/15 rounded-xl px-3.5 py-2 text-sm font-semibold text-slate-900 dark:text-white focus:border-[#0057FF] outline-none w-72 max-w-full"
                    />
                  </div>

                  <div className="flex items-center gap-3 flex-wrap">
                    {/* Award Type Selector */}
                    <select
                      disabled={isLockedForEdits}
                      value={award.award_type}
                      onChange={(e) => handleUpdateAward(aIndex, { award_type: e.target.value as AwardType })}
                      className="bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/15 rounded-xl px-3 py-2 text-xs font-semibold text-slate-700 dark:text-slate-200 focus:border-[#0057FF] outline-none"
                    >
                      <option value="RANKED_PLACEMENT">Ranked Placement</option>
                      <option value="SPECIAL_AWARD">Special Award</option>
                      <option value="HONORABLE_MENTION">Honorable Mention</option>
                      <option value="CUSTOM">Custom Award</option>
                    </select>

                    {isRanked && (
                      <div className="flex items-center gap-1.5">
                        <span className="text-xs text-slate-500 dark:text-slate-400">Rank:</span>
                        <input
                          type="number"
                          min={1}
                          disabled={isLockedForEdits}
                          value={award.placement ?? ''}
                          onChange={(e) => handleUpdateAward(aIndex, { placement: parseInt(e.target.value, 10) || null })}
                          className="w-16 bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/15 rounded-xl px-2.5 py-1.5 text-xs font-semibold text-center text-slate-900 dark:text-white outline-none focus:border-[#0057FF]"
                        />
                      </div>
                    )}

                    {!isLockedForEdits && (
                      <button
                        onClick={() => handleRemoveAward(aIndex)}
                        className="p-2 rounded-lg text-red-500 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-500/15 transition-colors cursor-pointer"
                        title="Delete Award"
                      >
                        <Trash2 className="w-4 h-4" />
                      </button>
                    )}
                  </div>
                </div>

                {/* Description & Ties Config */}
                <div className="grid grid-cols-1 md:grid-cols-3 gap-3 pt-2 border-t border-slate-100 dark:border-white/10">
                  <div className="md:col-span-2">
                    <input
                      type="text"
                      disabled={isLockedForEdits}
                      value={award.description}
                      onChange={(e) => handleUpdateAward(aIndex, { description: e.target.value })}
                      placeholder="Optional award description or criteria..."
                      className="w-full bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 rounded-xl px-3.5 py-2 text-xs text-slate-700 dark:text-slate-200 focus:border-[#0057FF] outline-none"
                    />
                  </div>

                  {isRanked && (
                    <div className="flex items-center gap-3 bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 rounded-xl px-3.5 py-2">
                      <label className="flex items-center gap-2 cursor-pointer text-xs text-slate-600 dark:text-slate-300">
                        <input
                          type="checkbox"
                          disabled={isLockedForEdits}
                          checked={award.is_tied}
                          onChange={(e) => handleUpdateAward(aIndex, { is_tied: e.target.checked })}
                          className="accent-[#0057FF]"
                        />
                        <span>Is Tied Placement</span>
                      </label>

                      {award.is_tied && (
                        <select
                          disabled={isLockedForEdits}
                          value={award.tie_ranking_type}
                          onChange={(e) => handleUpdateAward(aIndex, { tie_ranking_type: e.target.value as TieRankingType })}
                          className="bg-transparent border-none text-xs text-[#0057FF] dark:text-blue-400 font-semibold outline-none ml-auto"
                        >
                          <option value="COMPETITION">Competition (1, 1, 3)</option>
                          <option value="DENSE">Dense (1, 1, 2)</option>
                        </select>
                      )}
                    </div>
                  )}
                </div>

                {/* Recipients Section */}
                <div className="mt-1 bg-slate-50/70 dark:bg-white/[0.02] border border-slate-200/80 dark:border-white/10 rounded-xl p-4">
                  <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 mb-3">
                    <span className="text-xs font-semibold text-slate-600 dark:text-slate-300 flex items-center gap-2">
                      <Users className="w-4 h-4 text-[#0057FF] dark:text-blue-400" />
                      Recipients ({award.recipients.length})
                    </span>

                    {!isLockedForEdits && (
                      <div className="flex items-center gap-2 flex-wrap">
                        <button
                          onClick={() => {
                            setActivePickerAwardIndex(aIndex);
                            setPickerType('INDIVIDUAL');
                            setParticipantSearch('');
                          }}
                          className="px-2.5 py-1.5 rounded-lg bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/15 text-xs font-semibold hover:border-[#0057FF] hover:text-[#0057FF] dark:hover:text-blue-400 transition-colors flex items-center gap-1.5 text-slate-700 dark:text-slate-200 cursor-pointer"
                        >
                          <User className="w-3.5 h-3.5" />
                          <span>+ Student</span>
                        </button>

                        <button
                          onClick={() => {
                            setActivePickerAwardIndex(aIndex);
                            setPickerType('TEAM');
                            setTeamSearch('');
                          }}
                          className="px-2.5 py-1.5 rounded-lg bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/15 text-xs font-semibold hover:border-[#0057FF] hover:text-[#0057FF] dark:hover:text-blue-400 transition-colors flex items-center gap-1.5 text-slate-700 dark:text-slate-200 cursor-pointer"
                        >
                          <Users className="w-3.5 h-3.5" />
                          <span>+ Team</span>
                        </button>

                        <button
                          onClick={() => handleAddExternalRecipient(aIndex)}
                          className="px-2.5 py-1.5 rounded-lg bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/15 text-xs font-semibold hover:border-amber-500 hover:text-amber-600 dark:hover:text-amber-400 transition-colors flex items-center gap-1.5 text-slate-700 dark:text-slate-200 cursor-pointer"
                        >
                          <Globe className="w-3.5 h-3.5" />
                          <span>+ External Winner</span>
                        </button>
                      </div>
                    )}
                  </div>

                  {/* Active Picker Drawer */}
                  {activePickerAwardIndex === aIndex && (
                    <div className="mb-4 p-4 rounded-xl bg-white dark:bg-[#0B101D] border border-[#0057FF]/40 shadow-sm">
                      <div className="flex items-center justify-between mb-3 pb-2 border-b border-slate-100 dark:border-white/10">
                        <span className="text-xs font-semibold text-[#0057FF] dark:text-blue-400">
                          Select {pickerType === 'INDIVIDUAL' ? 'Individually Registered Student' : 'Registered Team'}
                        </span>
                        <button
                          onClick={() => {
                            setActivePickerAwardIndex(null);
                            setPickerType(null);
                          }}
                          className="text-slate-400 hover:text-slate-700 dark:hover:text-white cursor-pointer"
                        >
                          <X className="w-4 h-4" />
                        </button>
                      </div>

                      {pickerType === 'INDIVIDUAL' && (
                        <div>
                          <div className="flex items-center gap-2 bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/15 rounded-xl px-3 py-2 mb-2.5">
                            <Search className="w-3.5 h-3.5 text-slate-400" />
                            <input
                              type="text"
                              autoFocus
                              value={participantSearch}
                              onChange={(e) => setParticipantSearch(e.target.value)}
                              placeholder="Search registered student by name or roll number..."
                              className="bg-transparent border-none text-xs text-slate-900 dark:text-white outline-none w-full"
                            />
                          </div>

                          <div className="max-h-48 overflow-y-auto flex flex-col gap-1.5">
                            {participantResults.length === 0 ? (
                              <p className="text-xs text-slate-500 dark:text-slate-400 py-3 text-center">
                                No registered students found matching search.
                              </p>
                            ) : (
                              participantResults.map((p) => (
                                <div
                                  key={p.registration_id}
                                  onClick={() => handleAddIndividualRecipient(aIndex, p)}
                                  className="flex items-center justify-between p-2.5 rounded-xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 hover:border-[#0057FF] cursor-pointer transition-colors"
                                >
                                  <div className="flex items-center gap-2.5">
                                    <div className="w-7 h-7 rounded-full bg-[#0057FF]/10 text-[#0057FF] dark:text-blue-300 flex items-center justify-center font-semibold text-xs">
                                      {p.full_name[0]}
                                    </div>
                                    <div>
                                      <p className="text-xs font-semibold text-slate-900 dark:text-white">{p.full_name}</p>
                                      <p className="text-[11px] text-slate-500 dark:text-slate-400">
                                        {p.roll_number || 'N/A'} · {p.program || 'Student'} {p.batch ? `'${p.batch.slice(-2)}` : ''}
                                      </p>
                                    </div>
                                  </div>
                                  <span className="text-xs text-[#0057FF] dark:text-blue-400 font-semibold">Select</span>
                                </div>
                              ))
                            )}
                          </div>
                        </div>
                      )}

                      {pickerType === 'TEAM' && (
                        <div>
                          <div className="flex items-center gap-2 bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/15 rounded-xl px-3 py-2 mb-2.5">
                            <Search className="w-3.5 h-3.5 text-slate-400" />
                            <input
                              type="text"
                              autoFocus
                              value={teamSearch}
                              onChange={(e) => setTeamSearch(e.target.value)}
                              placeholder="Search registered team by name..."
                              className="bg-transparent border-none text-xs text-slate-900 dark:text-white outline-none w-full"
                            />
                          </div>

                          <div className="max-h-48 overflow-y-auto flex flex-col gap-1.5">
                            {teamResults.length === 0 ? (
                              <p className="text-xs text-slate-500 dark:text-slate-400 py-3 text-center">
                                No registered teams found matching search.
                              </p>
                            ) : (
                              teamResults.map((t) => (
                                <div
                                  key={t.team_id}
                                  onClick={() => handleAddTeamRecipient(aIndex, t)}
                                  className="flex items-center justify-between p-2.5 rounded-xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 hover:border-[#0057FF] cursor-pointer transition-colors"
                                >
                                  <div>
                                    <p className="text-xs font-semibold text-slate-900 dark:text-white">{t.name}</p>
                                    <p className="text-[11px] text-slate-500 dark:text-slate-400">
                                      {t.members.length} member{t.members.length === 1 ? '' : 's'} registered
                                    </p>
                                  </div>
                                  <span className="text-xs text-[#0057FF] dark:text-blue-400 font-semibold">Select Team</span>
                                </div>
                              ))
                            )}
                          </div>
                        </div>
                      )}
                    </div>
                  )}

                  {/* Recipient Cards */}
                  {award.recipients.length === 0 ? (
                    <p className="text-xs text-slate-400 dark:text-slate-500 italic py-1">
                      No recipients assigned yet. Add a student, team, or external winner above.
                    </p>
                  ) : (
                    <div className="flex flex-col gap-2.5">
                      {award.recipients.map((rec: EditingRecipient, rIndex: number) => {
                        if (rec.recipient_type === 'INDIVIDUAL') {
                          return (
                            <div
                              key={rIndex}
                              className="flex items-center justify-between p-3 rounded-xl bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10"
                            >
                              <div className="flex items-center gap-3">
                                <span className="px-2 py-0.5 rounded-full bg-blue-50 dark:bg-blue-500/15 text-[#0057FF] dark:text-blue-300 border border-blue-200 dark:border-blue-500/30 text-[10px] font-semibold uppercase">
                                  Student
                                </span>
                                <div>
                                  <p className="text-xs font-semibold text-slate-900 dark:text-white">{rec.student?.name || 'Verified Student'}</p>
                                  <p className="text-[11px] text-slate-500 dark:text-slate-400">
                                    {rec.student?.roll_number} · {rec.student?.program || 'NST'} {rec.student?.batch ? `'${rec.student.batch.slice(-2)}` : ''}
                                  </p>
                                </div>
                              </div>

                              {!isLockedForEdits && (
                                <button
                                  onClick={() => handleRemoveRecipient(aIndex, rIndex)}
                                  className="text-slate-400 hover:text-red-500 p-1 cursor-pointer"
                                >
                                  <X className="w-3.5 h-3.5" />
                                </button>
                              )}
                            </div>
                          );
                        }

                        if (rec.recipient_type === 'TEAM') {
                          return (
                            <div
                              key={rIndex}
                              className="p-3.5 rounded-xl bg-white dark:bg-[#111625] border border-blue-200 dark:border-blue-500/30 flex flex-col gap-2.5"
                            >
                              <div className="flex items-center justify-between">
                                <div className="flex items-center gap-2">
                                  <span className="px-2 py-0.5 rounded-full bg-blue-50 dark:bg-blue-500/15 text-[#0057FF] dark:text-blue-300 border border-blue-200 dark:border-blue-500/30 text-[10px] font-semibold uppercase">
                                    Team
                                  </span>
                                  <span className="text-xs font-semibold text-slate-900 dark:text-white">{rec.team?.name}</span>
                                </div>

                                {!isLockedForEdits && (
                                  <button
                                    onClick={() => handleRemoveRecipient(aIndex, rIndex)}
                                    className="text-slate-400 hover:text-red-500 p-1 cursor-pointer"
                                  >
                                    <X className="w-3.5 h-3.5" />
                                  </button>
                                )}
                              </div>

                              {/* Explicit Member Snapshot Confirmation */}
                              <div className="pl-3 border-l-2 border-slate-200 dark:border-white/10 flex flex-col gap-1.5">
                                <span className="text-[11px] text-slate-500 dark:text-slate-400">
                                  Recognized Member Snapshots (Check to confirm for awards & student achievements):
                                </span>
                                <div className="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
                                  {(rec.members || []).map((m: EditingMember, mIndex: number) => (
                                    <label
                                      key={mIndex}
                                      className={clsx(
                                        "flex items-center gap-2 p-2 rounded-lg border text-xs cursor-pointer transition-colors",
                                        m.confirmed ? "bg-slate-50 dark:bg-white/5 border-slate-200 dark:border-white/15 text-slate-900 dark:text-white" : "bg-slate-100 dark:bg-black/30 border-slate-200/50 dark:border-white/5 text-slate-400 dark:text-white/30 line-through"
                                      )}
                                    >
                                      <input
                                        type="checkbox"
                                        disabled={isLockedForEdits}
                                        checked={m.confirmed}
                                        onChange={() => handleToggleMemberConfirmed(aIndex, rIndex, mIndex)}
                                        className="accent-[#0057FF]"
                                      />
                                      <span className="truncate">{m.name}</span>
                                      <span className="text-[10px] font-mono text-slate-500 dark:text-slate-400 ml-auto">
                                        {m.team_role || 'MEMBER'}
                                      </span>
                                    </label>
                                  ))}
                                </div>
                              </div>
                            </div>
                          );
                        }

                        if (rec.recipient_type === 'EXTERNAL') {
                          return (
                            <div
                              key={rIndex}
                              className="flex flex-col sm:flex-row sm:items-center justify-between p-3 rounded-xl bg-white dark:bg-[#111625] border border-amber-200 dark:border-amber-500/30 gap-2"
                            >
                              <div className="flex flex-wrap items-center gap-2">
                                <span className="px-2 py-0.5 rounded-full bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-500/30 text-[10px] font-semibold uppercase">
                                  External
                                </span>
                                <input
                                  type="text"
                                  disabled={isLockedForEdits}
                                  value={rec.external_name || ''}
                                  onChange={(e) => {
                                    const currentAward = awards[aIndex];
                                    const recipients = [...currentAward.recipients];
                                    recipients[rIndex] = { ...recipients[rIndex], external_name: e.target.value };
                                    handleUpdateAward(aIndex, { recipients });
                                  }}
                                  placeholder="External Winner Name"
                                  className="bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 rounded-lg px-2.5 py-1 text-xs text-slate-900 dark:text-white font-semibold outline-none"
                                />
                                <input
                                  type="text"
                                  disabled={isLockedForEdits}
                                  value={rec.external_details || ''}
                                  onChange={(e) => {
                                    const currentAward = awards[aIndex];
                                    const recipients = [...currentAward.recipients];
                                    recipients[rIndex] = { ...recipients[rIndex], external_details: e.target.value };
                                    handleUpdateAward(aIndex, { recipients });
                                  }}
                                  placeholder="Organization / Role"
                                  className="bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 rounded-lg px-2.5 py-1 text-xs text-slate-600 dark:text-slate-300 outline-none"
                                />
                              </div>

                              {!isLockedForEdits && (
                                <button
                                  onClick={() => handleRemoveRecipient(aIndex, rIndex)}
                                  className="text-slate-400 hover:text-red-500 p-1 cursor-pointer"
                                >
                                  <X className="w-3.5 h-3.5" />
                                </button>
                              )}
                            </div>
                          );
                        }

                        return null;
                      })}
                    </div>
                  )}
                </div>
              </div>
            );
          })
        )}
      </div>

      {/* 3. Publish Confirmation Modal */}
      {publishModalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/75 backdrop-blur-sm">
          <div className="w-full max-w-lg rounded-2xl bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/15 p-6 shadow-2xl flex flex-col gap-4">
            <div className="flex items-center gap-2.5 text-[#0057FF] dark:text-blue-400">
              <Trophy className="w-5 h-5" />
              <h3 className="text-base font-bold text-slate-900 dark:text-white">
                Publish Official Event Results
              </h3>
            </div>

            <p className="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
              Publishing will make these results visible to all authorized participants and students. Official student achievements will be permanently issued to all recognized winners.
            </p>

            <div className="p-3.5 rounded-xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 flex flex-col gap-2.5">
              <label className="flex items-center gap-2.5 cursor-pointer text-xs text-slate-800 dark:text-slate-200">
                <input
                  type="checkbox"
                  checked={notifyWinners}
                  onChange={(e) => setNotifyWinners(e.target.checked)}
                  className="accent-[#0057FF]"
                />
                <span>Send in-app trophy notification to recognized winners</span>
              </label>

              <label className="flex items-center gap-2.5 cursor-pointer text-xs text-slate-600 dark:text-slate-300">
                <input
                  type="checkbox"
                  checked={announceParticipants}
                  onChange={(e) => setAnnounceParticipants(e.target.checked)}
                  className="accent-[#0057FF]"
                />
                <span>Broadcast result announcement to all event attendees</span>
              </label>
            </div>

            <div className="flex items-center justify-end gap-3 pt-3 border-t border-slate-100 dark:border-white/10">
              <button
                onClick={() => setPublishModalOpen(false)}
                className="px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/5 text-xs font-semibold cursor-pointer"
              >
                Cancel
              </button>

              <button
                onClick={handlePublish}
                disabled={publishing}
                className="px-5 py-2 rounded-xl bg-emerald-600 text-white text-xs font-semibold hover:bg-emerald-700 transition-colors shadow-sm disabled:opacity-50 cursor-pointer"
              >
                {publishing ? 'Publishing...' : 'Confirm & Publish Results'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* 4. Issue Correction Draft Modal */}
      {correctionModalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/75 backdrop-blur-sm">
          <div className="w-full max-w-lg rounded-2xl bg-white dark:bg-[#111625] border border-amber-300 dark:border-amber-500/40 p-6 shadow-2xl flex flex-col gap-4">
            <div className="flex items-center gap-2.5 text-amber-600 dark:text-amber-400">
              <FileEdit className="w-5 h-5" />
              <h3 className="text-base font-bold text-slate-900 dark:text-white">
                Issue Result Correction Draft
              </h3>
            </div>

            <p className="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
              Published revisions are immutable. To correct an award, winner placement, or team member roster, specify a reason. A new draft revision will be initialized copying all existing awards.
            </p>

            <div>
              <label className="block text-[11px] font-semibold uppercase text-slate-600 dark:text-slate-300 mb-1.5">
                Correction Reason (Publicly audited):
              </label>
              <textarea
                rows={3}
                value={correctionReason}
                onChange={(e) => setCorrectionReason(e.target.value)}
                placeholder="e.g., Corrected 2nd place team member roster after dispute review..."
                className="w-full bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/15 rounded-xl p-3 text-xs text-slate-900 dark:text-white focus:border-amber-500 outline-none"
              />
            </div>

            <div className="flex items-center justify-end gap-3 pt-3 border-t border-slate-100 dark:border-white/10">
              <button
                onClick={() => setCorrectionModalOpen(false)}
                className="px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/5 text-xs font-semibold cursor-pointer"
              >
                Cancel
              </button>

              <button
                onClick={handleCreateCorrection}
                className="px-5 py-2 rounded-xl bg-amber-500 text-white text-xs font-semibold hover:bg-amber-600 transition-colors shadow-sm cursor-pointer"
              >
                Create Correction Draft
              </button>
            </div>
          </div>
        </div>
      )}

      {/* 5. Withdraw Results Modal */}
      {withdrawModalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/75 backdrop-blur-sm">
          <div className="w-full max-w-lg rounded-2xl bg-white dark:bg-[#111625] border border-red-300 dark:border-red-500/40 p-6 shadow-2xl flex flex-col gap-4">
            <div className="flex items-center gap-2.5 text-red-600 dark:text-red-400">
              <AlertTriangle className="w-5 h-5" />
              <h3 className="text-base font-bold text-slate-900 dark:text-white">
                Withdraw Official Results
              </h3>
            </div>

            <p className="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
              Withdrawing results will hide them from public view and deactivate all associated student achievements pending investigation or correction.
            </p>

            <div>
              <label className="block text-[11px] font-semibold uppercase text-slate-600 dark:text-slate-300 mb-1.5">
                Withdrawal Reason:
              </label>
              <textarea
                rows={3}
                value={withdrawReason}
                onChange={(e) => setWithdrawReason(e.target.value)}
                placeholder="e.g., Pending dispute resolution on project submission originality..."
                className="w-full bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/15 rounded-xl p-3 text-xs text-slate-900 dark:text-white focus:border-red-500 outline-none"
              />
            </div>

            <div className="flex items-center justify-end gap-3 pt-3 border-t border-slate-100 dark:border-white/10">
              <button
                onClick={() => setWithdrawModalOpen(false)}
                className="px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/5 text-xs font-semibold cursor-pointer"
              >
                Cancel
              </button>

              <button
                onClick={handleWithdraw}
                className="px-5 py-2 rounded-xl bg-red-600 text-white text-xs font-semibold hover:bg-red-700 transition-colors shadow-sm cursor-pointer"
              >
                Withdraw Results
              </button>
            </div>
          </div>
        </div>
      )}

      {/* 6. Restore Results Modal */}
      {restoreModalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/75 backdrop-blur-sm">
          <div className="w-full max-w-lg rounded-2xl bg-white dark:bg-[#111625] border border-emerald-300 dark:border-emerald-500/40 p-6 shadow-2xl flex flex-col gap-4">
            <div className="flex items-center gap-2.5 text-emerald-600 dark:text-emerald-400">
              <RotateCcw className="w-5 h-5" />
              <h3 className="text-base font-bold text-slate-900 dark:text-white">
                Restore Withdrawn Results
              </h3>
            </div>

            <p className="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
              Restoring results will reactivate the previous published revision and reinstate verified student achievements.
            </p>

            <div>
              <label className="block text-[11px] font-semibold uppercase text-slate-600 dark:text-slate-300 mb-1.5">
                Restoration Reason:
              </label>
              <textarea
                rows={3}
                value={restoreReason}
                onChange={(e) => setRestoreReason(e.target.value)}
                placeholder="e.g., Review completed; all scores verified original..."
                className="w-full bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/15 rounded-xl p-3 text-xs text-slate-900 dark:text-white focus:border-emerald-500 outline-none"
              />
            </div>

            <div className="flex items-center justify-end gap-3 pt-3 border-t border-slate-100 dark:border-white/10">
              <button
                onClick={() => setRestoreModalOpen(false)}
                className="px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/5 text-xs font-semibold cursor-pointer"
              >
                Cancel
              </button>

              <button
                onClick={handleRestore}
                className="px-5 py-2 rounded-xl bg-emerald-600 text-white text-xs font-semibold hover:bg-emerald-700 transition-colors shadow-sm cursor-pointer"
              >
                Restore Results
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
