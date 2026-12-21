'use client';
/* eslint-disable @typescript-eslint/no-explicit-any, react-hooks/set-state-in-effect */

import React, { useState, useEffect, useMemo } from 'react';
import { useClubAdmin } from '../../../../../components/layout/ClubAdminProvider';
import {
  useClubDetail,
  useAddClubMember,
  useUpdateClubMemberRole,
  useRemoveClubMember,
  ClubRole,
  ClubMember,
} from '../../../../../hooks/useClubDetail';
import { useUpdateClub } from '../../../../../hooks/useUpdateClub';
import { useCurrentUser } from '../../../../../hooks/useCurrentUser';
import { useAdminUsers } from '../../../../../hooks/useUserManagement';
import { useEvents } from '../../../../../hooks/useEvents';
import { useRegistrationsList } from '../../../../../hooks/useRegistrations';
import { useDebounce } from '../../../../../hooks/useDebounce';
import { apiClient } from '../../../../../lib/api';
import { canViewStudentDirectory } from '../../../../../lib/auth-helpers';
import {
  Users,
  Calendar,
  Settings,
  Image as ImageIcon,
  Plus,
  ShieldAlert,
  Search,
  Check,
  User as UserIcon,
} from 'lucide-react';
import { useRouter } from 'next/navigation';
import { Modal } from '../../../../../components/ui/Modal';

interface StudentCandidate {
  id: string;
  fullName: string;
  email: string;
}

function AddMemberModal({
  clubId,
  isOpen,
  onClose,
}: {
  clubId: string;
  isOpen: boolean;
  onClose: () => void;
}) {
  const [searchTerm, setSearchTerm] = useState('');
  const [debouncedSearch] = useDebounce(searchTerm, 250);
  const [selectedStudent, setSelectedStudent] = useState<StudentCandidate | null>(null);
  const [role, setRole] = useState<ClubRole>('MEMBER');
  const [error, setError] = useState('');
  const [isResolvingProfile, setIsResolvingProfile] = useState(false);

  const { data: currentUser } = useCurrentUser();
  const isPrivileged = canViewStudentDirectory(currentUser);

  const { data: adminUsersData, isLoading: isAdminUsersLoading } = useAdminUsers(
    debouncedSearch.trim(),
    undefined,
    isPrivileged && debouncedSearch.trim().length >= 2
  );

  const { data: clubEvents } = useEvents({ filter_club_id: clubId, limit: 5 });
  const firstEventId = clubEvents?.data?.[0]?.id || '';
  const { data: regData1 } = useRegistrationsList(firstEventId);
  const secondEventId = clubEvents?.data?.[1]?.id || '';
  const { data: regData2 } = useRegistrationsList(secondEventId);

  const addMemberMutation = useAddClubMember(clubId);

  const assignableRoles: { label: string; value: ClubRole }[] = [
    { label: 'Member', value: 'MEMBER' },
    { label: 'Core Member', value: 'CORE_MEMBER' },
    { label: 'Club Admin', value: 'CLUB_ADMIN' },
  ];

  const candidates = useMemo(() => {
    const map = new Map<string, StudentCandidate>();

    if (isPrivileged && debouncedSearch.trim().length >= 2 && adminUsersData?.pages) {
      for (const page of adminUsersData.pages) {
        for (const u of page.data) {
          map.set(u.id, {
            id: u.id,
            fullName: u.fullName || 'Student',
            email: u.email,
          });
        }
      }
    }

    if (regData1?.pages) {
      for (const page of regData1.pages) {
        for (const r of page.data) {
          if (r.user && !map.has(r.user.id)) {
            map.set(r.user.id, {
              id: r.user.id,
              fullName: r.user.fullName || 'Student',
              email: r.user.email,
            });
          }
        }
      }
    }

    if (regData2?.pages) {
      for (const page of regData2.pages) {
        for (const r of page.data) {
          if (r.user && !map.has(r.user.id)) {
            map.set(r.user.id, {
              id: r.user.id,
              fullName: r.user.fullName || 'Student',
              email: r.user.email,
            });
          }
        }
      }
    }

    return Array.from(map.values());
  }, [isPrivileged, debouncedSearch, adminUsersData, regData1, regData2]);

  const filteredCandidates = useMemo(() => {
    const term = searchTerm.trim().toLowerCase();
    if (!term) return candidates.slice(0, 8);
    return candidates
      .filter(
        (c) =>
          c.fullName.toLowerCase().includes(term) ||
          c.email.toLowerCase().includes(term) ||
          c.id.toLowerCase().includes(term)
      )
      .slice(0, 10);
  }, [searchTerm, candidates]);

  const isUUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(
    searchTerm.trim()
  );

  const handleResolveDirectUUID = async (uuid: string) => {
    setIsResolvingProfile(true);
    try {
      const profile = await apiClient<any>(`/users/${uuid}/profile`);
      if (profile && profile.id) {
        setSelectedStudent({
          id: profile.id,
          fullName: profile.full_name || 'Student',
          email: profile.email || uuid,
        });
        setSearchTerm('');
      } else {
        setSelectedStudent({ id: uuid, fullName: 'Student', email: uuid });
      }
    } catch {
      setSelectedStudent({ id: uuid, fullName: 'Student', email: uuid });
    } finally {
      setIsResolvingProfile(false);
    }
  };

  const handleSelectCandidate = (candidate: StudentCandidate) => {
    setSelectedStudent(candidate);
    setSearchTerm('');
    setError('');
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedStudent) {
      setError('Please search for and select a student candidate first.');
      return;
    }
    setError('');
    try {
      await addMemberMutation.mutateAsync({ user_id: selectedStudent.id, role });
      setSelectedStudent(null);
      setSearchTerm('');
      setRole('MEMBER');
      onClose();
    } catch (err: any) {
      setError(err?.data?.error || err.message || 'Failed to add member');
    }
  };

  const handleResetModal = () => {
    setSelectedStudent(null);
    setSearchTerm('');
    setError('');
    onClose();
  };

  return (
    <Modal isOpen={isOpen} onClose={handleResetModal} title="Add Club Member">
      <div className="p-6 pt-2 bg-white dark:bg-[#111625] text-[#0F172A] dark:text-[#F8FAFC]">
        <div className="flex items-start gap-2.5 p-3.5 rounded-xl bg-slate-50 dark:bg-white/[0.04] border border-slate-200 dark:border-white/10 mb-5">
          <ShieldAlert className="w-4 h-4 text-[#0057FF] dark:text-[#7AA2FF] shrink-0 mt-0.5" />
          <p className="text-xs text-[#475467] dark:text-[#94A3B8] leading-relaxed">
            Search for a student by their full name or college email address to enroll them as a member of this club.
          </p>
        </div>

        {error && (
          <div className="p-3 rounded-xl bg-red-50 dark:bg-red-950/30 border border-red-200 dark:border-red-500/30 text-xs text-red-700 dark:text-red-300 mb-4">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4">
          {selectedStudent ? (
            <div>
              <label className="block font-mono text-[11px] font-semibold uppercase tracking-wider text-[#475467] dark:text-[#94A3B8] mb-1.5">
                Selected student
              </label>
              <div className="p-3.5 rounded-xl border border-[#0057FF]/30 bg-blue-50/50 dark:bg-blue-500/10 flex items-center justify-between gap-3">
                <div className="flex items-center gap-3 min-w-0">
                  <div className="w-10 h-10 rounded-xl bg-[#0057FF] text-white font-display font-bold text-sm flex items-center justify-center shrink-0">
                    {selectedStudent.fullName.charAt(0) || 'S'}
                  </div>
                  <div className="min-w-0">
                    <div className="flex items-center gap-1.5">
                      <span className="font-display font-bold text-sm text-[#0F172A] dark:text-white truncate">
                        {selectedStudent.fullName}
                      </span>
                      <Check className="w-3.5 h-3.5 text-emerald-500 shrink-0" />
                    </div>
                    <div className="font-mono text-[11px] text-[#64748B] dark:text-[#94A3B8] truncate">
                      {selectedStudent.email}
                    </div>
                  </div>
                </div>
                <button
                  type="button"
                  onClick={() => setSelectedStudent(null)}
                  className="text-xs font-semibold text-[#0057FF] dark:text-[#7AA2FF] hover:underline cursor-pointer shrink-0"
                >
                  Change
                </button>
              </div>
            </div>
          ) : (
            <div className="relative">
              <label
                htmlFor="add-member-search"
                className="block font-mono text-[11px] font-semibold uppercase tracking-wider text-[#475467] dark:text-[#94A3B8] mb-1.5"
              >
                Search by name or email
              </label>
              <div className="relative">
                <Search className="w-4 h-4 text-[#64748B] dark:text-[#94A3B8] absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                <input
                  id="add-member-search"
                  name="memberSearch"
                  type="text"
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                  placeholder="Type student name, email, or user ID..."
                  className="w-full pl-10 pr-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 bg-slate-50 dark:bg-white/[0.04] text-sm text-[#0F172A] dark:text-white placeholder:text-[#94A3B8] focus:outline-none focus:ring-2 focus:ring-[#0057FF]/40"
                  autoFocus
                />
              </div>

              {(searchTerm.trim().length > 0 || candidates.length > 0) && (
                <div className="mt-2 max-h-52 overflow-y-auto rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0D1220] divide-y divide-slate-100 dark:divide-white/10 shadow-lg">
                  {isUUID &&
                    !candidates.some(
                      (c) => c.id.toLowerCase() === searchTerm.trim().toLowerCase()
                    ) && (
                      <div
                        onClick={() => handleResolveDirectUUID(searchTerm.trim())}
                        className="p-3 flex items-center gap-3 hover:bg-blue-50/60 dark:hover:bg-white/5 cursor-pointer"
                      >
                        <div className="w-8 h-8 rounded-lg bg-emerald-500/15 text-emerald-500 flex items-center justify-center shrink-0">
                          <UserIcon className="w-4 h-4" />
                        </div>
                        <div className="flex-1 min-w-0">
                          <div className="font-mono text-[11px] font-bold text-emerald-600 dark:text-emerald-400">
                            ADD VIA DIRECT USER ID
                          </div>
                          <div className="font-mono text-[10px] text-[#64748B] truncate">
                            {searchTerm.trim()}
                          </div>
                        </div>
                        <span className="font-mono text-[10px] font-bold text-[#0057FF] dark:text-[#7AA2FF]">
                          SELECT
                        </span>
                      </div>
                    )}

                  {filteredCandidates.map((c) => (
                    <div
                      key={c.id}
                      onClick={() => handleSelectCandidate(c)}
                      className="p-3 flex items-center gap-3 hover:bg-slate-50 dark:hover:bg-white/5 cursor-pointer"
                    >
                      <div className="w-8 h-8 rounded-lg bg-[#0057FF]/10 text-[#0057FF] dark:text-[#7AA2FF] font-bold text-xs flex items-center justify-center shrink-0">
                        {c.fullName.charAt(0) || 'S'}
                      </div>
                      <div className="flex-1 min-w-0">
                        <div className="text-xs font-semibold text-[#0F172A] dark:text-white truncate">
                          {c.fullName}
                        </div>
                        <div className="font-mono text-[11px] text-[#64748B] dark:text-[#94A3B8] truncate">
                          {c.email}
                        </div>
                      </div>
                      <span className="font-mono text-[10px] font-bold text-[#0057FF] dark:text-[#7AA2FF]">
                        SELECT
                      </span>
                    </div>
                  ))}

                  {filteredCandidates.length === 0 && !isUUID && (
                    <div className="p-4 text-center font-mono text-[11px] text-[#64748B] dark:text-[#94A3B8]">
                      {isAdminUsersLoading
                        ? 'Searching directory...'
                        : 'No matching students found. Try pasting a user UUID.'}
                    </div>
                  )}
                </div>
              )}
            </div>
          )}

          <div>
            <label
              htmlFor="add-member-role"
              className="block font-mono text-[11px] font-semibold uppercase tracking-wider text-[#475467] dark:text-[#94A3B8] mb-1.5"
            >
              Club role
            </label>
            <select
              id="add-member-role"
              name="role"
              value={role}
              onChange={(e) => setRole(e.target.value as ClubRole)}
              className="w-full rounded-xl border border-slate-200 dark:border-white/15 bg-slate-50 dark:bg-[#0D1220] text-sm font-medium text-[#0F172A] dark:text-white px-3.5 py-2.5 outline-none focus:border-[#0057FF]"
            >
              {assignableRoles.map((r) => (
                <option key={r.value} value={r.value}>
                  {r.label}
                </option>
              ))}
            </select>
          </div>

          <div className="flex justify-end gap-2.5 pt-2">
            <button
              type="button"
              onClick={handleResetModal}
              className="px-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-xs font-semibold text-[#475467] dark:text-[#CBD5E1] hover:bg-slate-50 dark:hover:bg-white/5 cursor-pointer"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={!selectedStudent || addMemberMutation.isPending || isResolvingProfile}
              className="px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors disabled:opacity-50 cursor-pointer"
            >
              {addMemberMutation.isPending
                ? 'Adding...'
                : isResolvingProfile
                  ? 'Resolving...'
                  : 'Add member'}
            </button>
          </div>
        </form>
      </div>
    </Modal>
  );
}

function ChangeRoleModal({
  clubId,
  member,
  isOpen,
  onClose,
}: {
  clubId: string;
  member: ClubMember | null;
  isOpen: boolean;
  onClose: () => void;
}) {
  const [role, setRole] = useState<ClubRole>('MEMBER');
  const [error, setError] = useState('');

  const updateRoleMutation = useUpdateClubMemberRole(clubId, member?.user_id || 'unselected');

  useEffect(() => {
    if (member) setRole(member.role as ClubRole);
  }, [member]);

  const assignableRoles: { label: string; value: ClubRole }[] = [
    { label: 'Member', value: 'MEMBER' },
    { label: 'Core Member', value: 'CORE_MEMBER' },
    { label: 'Club Admin', value: 'CLUB_ADMIN' },
  ];

  if (!member) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (role === member.role) return onClose();
    try {
      await updateRoleMutation.mutateAsync({ role });
      onClose();
    } catch (err: any) {
      setError(err?.data?.error || err.message || 'Failed to update role');
    }
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Change Member Role">
      <div className="p-6 pt-2 bg-white dark:bg-[#111625] text-[#0F172A] dark:text-[#F8FAFC]">
        <p className="text-sm text-[#475467] dark:text-[#94A3B8] mb-4">
          Update role for <strong className="text-[#0F172A] dark:text-white">{member.full_name}</strong>.
        </p>

        {error && (
          <div className="p-3 rounded-xl bg-red-50 dark:bg-red-950/30 border border-red-200 dark:border-red-500/30 text-xs text-red-700 dark:text-red-300 mb-4">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label
              htmlFor="change-role-select"
              className="block font-mono text-[11px] font-semibold uppercase tracking-wider text-[#475467] dark:text-[#94A3B8] mb-1.5"
            >
              New club role
            </label>
            <select
              id="change-role-select"
              name="role"
              value={role}
              onChange={(e) => setRole(e.target.value as ClubRole)}
              className="w-full rounded-xl border border-slate-200 dark:border-white/15 bg-slate-50 dark:bg-[#0D1220] text-sm font-medium text-[#0F172A] dark:text-white px-3.5 py-2.5 outline-none focus:border-[#0057FF]"
            >
              {assignableRoles.map((r) => (
                <option key={r.value} value={r.value}>
                  {r.label}
                </option>
              ))}
            </select>
          </div>

          <div className="flex justify-end gap-2.5 pt-2">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-xs font-semibold text-[#475467] dark:text-[#CBD5E1] hover:bg-slate-50 dark:hover:bg-white/5 cursor-pointer"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={updateRoleMutation.isPending}
              className="px-5 py-2.5 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors disabled:opacity-50 cursor-pointer"
            >
              {updateRoleMutation.isPending ? 'Saving...' : 'Save role'}
            </button>
          </div>
        </form>
      </div>
    </Modal>
  );
}

export default function ClubManagePage() {
  const { activeClubId, managedClubs, isHydrated } = useClubAdmin();
  const router = useRouter();

  useEffect(() => {
    if (isHydrated && !activeClubId && managedClubs.length === 0) {
      router.push('/student/home');
    }
  }, [isHydrated, activeClubId, managedClubs.length, router]);

  const { data: club, isLoading } = useClubDetail(activeClubId || '');
  const updateClub = useUpdateClub();
  const { data: currentUser } = useCurrentUser();
  const removeMemberMutation = useRemoveClubMember(activeClubId || '');

  const [isEditing, setIsEditing] = useState(false);
  const [description, setDescription] = useState('');
  const [bannerUrl, setBannerUrl] = useState('');

  const [isAddMemberModalOpen, setIsAddMemberModalOpen] = useState(false);
  const [selectedMemberRole, setSelectedMemberRole] = useState<ClubMember | null>(null);
  const [selectedMemberRemove, setSelectedMemberRemove] = useState<ClubMember | null>(null);
  const [removeError, setRemoveError] = useState('');

  const isCurrentUserClubAdmin = useMemo(() => {
    if (!club || !currentUser) return false;
    if (currentUser.global_role === 'PLATFORM_ADMIN' || currentUser.global_role === 'FACULTY_ADMIN') {
      return true;
    }
    const membership = club.members.find((m) => m.user_id === currentUser.id);
    return membership?.role === 'CLUB_ADMIN';
  }, [club, currentUser]);

  const handleRemoveConfirm = async () => {
    if (!selectedMemberRemove || !activeClubId) return;
    setRemoveError('');
    try {
      await removeMemberMutation.mutateAsync(selectedMemberRemove.user_id);
      setSelectedMemberRemove(null);
    } catch (err: any) {
      setRemoveError(err?.data?.error || err.message || 'Failed to remove member');
    }
  };

  useEffect(() => {
    if (club) {
      setDescription(club.description || '');
      setBannerUrl(club.banner_url || '');
    }
  }, [club]);

  if (!isHydrated || isLoading) {
    return (
      <div className="min-h-[70vh] bg-[#F8FAFC] dark:bg-[#070B14] flex items-center justify-center p-8">
        <div className="text-center space-y-3">
          <div className="w-9 h-9 rounded-full border-2 border-[#0057FF] border-t-transparent animate-spin mx-auto" />
          <p className="font-mono text-xs font-semibold uppercase tracking-widest text-[#64748B] dark:text-[#94A3B8]">
            Loading club...
          </p>
        </div>
      </div>
    );
  }

  if (!club) return null;

  const handleSave = () => {
    if (!activeClubId) return;
    updateClub.mutate(
      {
        id: activeClubId,
        payload: { description, banner_url: bannerUrl },
      },
      {
        onSuccess: () => setIsEditing(false),
      }
    );
  };

  return (
    <>
      <main className="min-h-screen bg-[#F8FAFC] dark:bg-[#070B14] text-[#0F172A] dark:text-[#F8FAFC] overflow-x-clip">
        {/* Hero Header */}
        <section className="relative overflow-hidden bg-gradient-to-br from-[#080D1A] via-[#0E162B] to-[#132042] text-white border-b border-white/10">
          <div
            aria-hidden="true"
            className="pointer-events-none absolute -top-24 -left-24 w-[420px] h-[420px] rounded-full bg-[#2563EB]/20 blur-[110px]"
          />
          <div className="relative z-10 max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-10 sm:py-12">
            <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white/[0.06] border border-white/10 font-mono text-[10px] sm:text-[11px] font-semibold tracking-[0.14em] uppercase text-[#CBD5E1] mb-3">
              <Settings className="w-3.5 h-3.5 text-[#7AA2FF]" />
              CLUB HUB // MANAGEMENT
            </div>
            <h1 className="font-display font-extrabold text-3xl sm:text-5xl tracking-tight text-white">
              {club.name}
            </h1>
          </div>
        </section>

        {/* Main Content Grid */}
        <section className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
            {/* Left Column: Profile & Roster */}
            <div className="lg:col-span-8 space-y-6">
              {/* Club Profile Card */}
              <div className="rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] p-6 shadow-[0_4px_20px_rgba(15,23,42,0.04)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.3)]">
                <div className="flex items-center justify-between gap-3 pb-4 mb-5 border-b border-slate-100 dark:border-white/10">
                  <div className="flex items-center gap-2 font-display font-bold text-base text-[#0F172A] dark:text-white">
                    <Settings className="w-4 h-4 text-[#0057FF] dark:text-[#7AA2FF]" />
                    <span>Club Profile</span>
                  </div>
                  {!isEditing && (
                    <button
                      type="button"
                      onClick={() => setIsEditing(true)}
                      className="px-3.5 py-1.5 rounded-xl border border-slate-200 dark:border-white/15 text-xs font-semibold text-[#0057FF] dark:text-[#93B4FF] hover:bg-blue-50/60 dark:hover:bg-white/5 transition-colors cursor-pointer"
                    >
                      Edit profile
                    </button>
                  )}
                </div>

                {isEditing ? (
                  <div className="space-y-4">
                    <div>
                      <label
                        htmlFor="club-banner-url"
                        className="block font-mono text-[11px] font-semibold uppercase tracking-wider text-[#475467] dark:text-[#94A3B8] mb-1.5"
                      >
                        Banner Image URL
                      </label>
                      <div className="relative">
                        <ImageIcon className="w-4 h-4 text-[#64748B] dark:text-[#94A3B8] absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                        <input
                          id="club-banner-url"
                          name="bannerUrl"
                          type="url"
                          value={bannerUrl}
                          onChange={(e) => setBannerUrl(e.target.value)}
                          className="w-full pl-10 pr-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 bg-slate-50 dark:bg-white/[0.04] text-sm text-[#0F172A] dark:text-white focus:outline-none focus:ring-2 focus:ring-[#0057FF]/40"
                          placeholder="https://example.com/banner.jpg"
                        />
                      </div>
                    </div>

                    <div>
                      <label
                        htmlFor="club-description"
                        className="block font-mono text-[11px] font-semibold uppercase tracking-wider text-[#475467] dark:text-[#94A3B8] mb-1.5"
                      >
                        Description
                      </label>
                      <textarea
                        id="club-description"
                        name="description"
                        rows={4}
                        value={description}
                        onChange={(e) => setDescription(e.target.value)}
                        className="w-full px-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 bg-slate-50 dark:bg-white/[0.04] text-sm text-[#0F172A] dark:text-white focus:outline-none focus:ring-2 focus:ring-[#0057FF]/40 resize-y"
                        placeholder="Tell everyone what this club is about..."
                      />
                    </div>

                    <div className="flex justify-end gap-2.5 pt-3 border-t border-slate-100 dark:border-white/10">
                      <button
                        type="button"
                        onClick={() => {
                          setIsEditing(false);
                          setDescription(club.description || '');
                          setBannerUrl(club.banner_url || '');
                        }}
                        className="px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 text-xs font-semibold text-[#475467] dark:text-[#CBD5E1] hover:bg-slate-50 dark:hover:bg-white/5 cursor-pointer"
                      >
                        Cancel
                      </button>
                      <button
                        type="button"
                        onClick={handleSave}
                        disabled={updateClub.isPending}
                        className="px-5 py-2 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors disabled:opacity-50 cursor-pointer"
                      >
                        {updateClub.isPending ? 'Saving...' : 'Save changes'}
                      </button>
                    </div>
                  </div>
                ) : (
                  <div className="space-y-4">
                    <div className="rounded-xl overflow-hidden border border-slate-200 dark:border-white/10 bg-slate-100 dark:bg-white/[0.03] h-52 flex items-center justify-center">
                      {club.banner_url ? (
                        /* eslint-disable-next-line @next/next/no-img-element */
                        <img
                          src={club.banner_url}
                          alt="Club Banner"
                          className="w-full h-full object-cover"
                        />
                      ) : (
                        <div className="text-center text-[#64748B] dark:text-[#94A3B8]">
                          <ImageIcon className="w-8 h-8 mx-auto mb-2 opacity-40" />
                          <span className="font-mono text-xs">No banner image set</span>
                        </div>
                      )}
                    </div>

                    <div>
                      <div className="font-mono text-[11px] font-semibold uppercase tracking-wider text-[#64748B] dark:text-[#94A3B8] mb-1">
                        Description
                      </div>
                      {club.description ? (
                        <p className="text-sm text-[#334155] dark:text-[#CBD5E1] leading-relaxed whitespace-pre-wrap break-words">
                          {club.description}
                        </p>
                      ) : (
                        <p className="text-sm italic text-[#64748B] dark:text-[#94A3B8]">
                          No description set.
                        </p>
                      )}
                    </div>
                  </div>
                )}
              </div>

              {/* Roster Card */}
              {isCurrentUserClubAdmin && (
                <div className="rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] p-6 shadow-[0_4px_20px_rgba(15,23,42,0.04)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.3)]">
                  <div className="flex items-center justify-between gap-3 pb-4 mb-5 border-b border-slate-100 dark:border-white/10">
                    <div className="flex items-center gap-2 font-display font-bold text-base text-[#0F172A] dark:text-white">
                      <Users className="w-4 h-4 text-[#0057FF] dark:text-[#7AA2FF]" />
                      <span>Club Roster</span>
                    </div>
                    <button
                      type="button"
                      onClick={() => setIsAddMemberModalOpen(true)}
                      className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-[#0057FF] hover:bg-[#0046D1] text-white text-xs font-semibold transition-colors cursor-pointer"
                    >
                      <Plus className="w-3.5 h-3.5" /> Add member
                    </button>
                  </div>

                  {club.members.length === 0 ? (
                    <div className="py-10 text-center border border-dashed border-slate-200 dark:border-white/15 rounded-xl">
                      <p className="font-mono text-xs text-[#64748B] dark:text-[#94A3B8]">
                        No members found
                      </p>
                    </div>
                  ) : (
                    <div className="overflow-x-auto">
                      <table className="w-full text-left border-collapse">
                        <thead>
                          <tr className="border-b border-slate-200 dark:border-white/10 font-mono text-[11px] uppercase tracking-wider text-[#64748B] dark:text-[#94A3B8]">
                            <th className="pb-3 font-semibold">Member</th>
                            <th className="pb-3 font-semibold">Role</th>
                            <th className="pb-3 font-semibold text-right">Actions</th>
                          </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100 dark:divide-white/10 text-sm">
                          {club.members.map((member) => {
                            const isSelf = member.user_id === currentUser?.id;
                            const canManage =
                              !isSelf &&
                              member.role !== 'CLUB_ADMIN' &&
                              member.role !== 'FACULTY_MENTOR';

                            return (
                              <tr key={member.user_id}>
                                <td className="py-3.5 pr-4">
                                  <div className="flex items-center gap-3">
                                    <div className="w-9 h-9 rounded-xl bg-[#0057FF]/10 text-[#0057FF] dark:text-[#7AA2FF] font-bold text-xs flex items-center justify-center overflow-hidden shrink-0">
                                      {member.avatar_url ? (
                                        /* eslint-disable-next-line @next/next/no-img-element */
                                        <img
                                          src={member.avatar_url}
                                          alt={member.full_name}
                                          className="w-full h-full object-cover"
                                        />
                                      ) : (
                                        member.full_name.substring(0, 2).toUpperCase()
                                      )}
                                    </div>
                                    <div className="font-semibold text-[#0F172A] dark:text-white">
                                      {member.full_name}
                                      {isSelf && (
                                        <span className="ml-1.5 text-xs font-normal text-[#64748B] dark:text-[#94A3B8]">
                                          (You)
                                        </span>
                                      )}
                                    </div>
                                  </div>
                                </td>
                                <td className="py-3.5 pr-4">
                                  <span className="px-2.5 py-0.5 rounded-full font-mono text-[10px] font-semibold uppercase bg-slate-100 dark:bg-white/10 text-[#334155] dark:text-[#CBD5E1] border border-slate-200 dark:border-white/15">
                                    {member.role.replace('_', ' ')}
                                  </span>
                                </td>
                                <td className="py-3.5 text-right">
                                  {canManage ? (
                                    <div className="inline-flex items-center gap-3">
                                      <button
                                        type="button"
                                        onClick={() => setSelectedMemberRole(member)}
                                        className="text-xs font-semibold text-[#0057FF] dark:text-[#93B4FF] hover:underline cursor-pointer"
                                      >
                                        Edit role
                                      </button>
                                      <button
                                        type="button"
                                        onClick={() => setSelectedMemberRemove(member)}
                                        className="text-xs font-semibold text-red-600 dark:text-red-400 hover:underline cursor-pointer"
                                      >
                                        Remove
                                      </button>
                                    </div>
                                  ) : (
                                    <span className="font-mono text-xs text-[#94A3B8]">—</span>
                                  )}
                                </td>
                              </tr>
                            );
                          })}
                        </tbody>
                      </table>
                    </div>
                  )}
                </div>
              )}
            </div>

            {/* Right Column: Overview */}
            <div className="lg:col-span-4 space-y-4">
              <div className="rounded-2xl border border-slate-200/90 dark:border-white/10 bg-white dark:bg-[#111625] p-6 shadow-[0_4px_20px_rgba(15,23,42,0.04)] dark:shadow-[0_4px_24px_rgba(0,0,0,0.3)]">
                <h2 className="font-display font-bold text-base text-[#0F172A] dark:text-white pb-3 mb-4 border-b border-slate-100 dark:border-white/10">
                  Overview
                </h2>
                <div className="space-y-3">
                  <div className="p-4 rounded-xl bg-slate-50 dark:bg-white/[0.03] border border-slate-200/80 dark:border-white/10 flex items-center justify-between">
                    <span className="inline-flex items-center gap-2 text-xs font-semibold text-[#475467] dark:text-[#94A3B8]">
                      <Users className="w-4 h-4 text-[#0057FF] dark:text-[#7AA2FF]" />
                      Members
                    </span>
                    <span className="font-display font-extrabold text-xl text-[#0F172A] dark:text-white">
                      {club.members.length}
                    </span>
                  </div>
                  <div className="p-4 rounded-xl bg-slate-50 dark:bg-white/[0.03] border border-slate-200/80 dark:border-white/10 flex items-center justify-between">
                    <span className="inline-flex items-center gap-2 text-xs font-semibold text-[#475467] dark:text-[#94A3B8]">
                      <Calendar className="w-4 h-4 text-[#0057FF] dark:text-[#7AA2FF]" />
                      Events
                    </span>
                    <span className="font-display font-extrabold text-xl text-[#0F172A] dark:text-white">
                      {club.event_count}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>
      </main>

      <AddMemberModal
        clubId={activeClubId || ''}
        isOpen={isAddMemberModalOpen}
        onClose={() => setIsAddMemberModalOpen(false)}
      />

      <ChangeRoleModal
        clubId={activeClubId || ''}
        member={selectedMemberRole}
        isOpen={!!selectedMemberRole}
        onClose={() => setSelectedMemberRole(null)}
      />

      <Modal
        isOpen={!!selectedMemberRemove}
        onClose={() => !removeMemberMutation.isPending && setSelectedMemberRemove(null)}
        title="Remove Member"
      >
        <div className="p-6 pt-2 bg-white dark:bg-[#111625] text-[#0F172A] dark:text-[#F8FAFC]">
          <p className="text-sm text-[#475467] dark:text-[#94A3B8] mb-5 leading-relaxed">
            Are you sure you want to remove{' '}
            <strong className="text-[#0F172A] dark:text-white">
              {selectedMemberRemove?.full_name}
            </strong>{' '}
            from {club.name}?
          </p>

          {removeError && (
            <div className="p-3 rounded-xl bg-red-50 dark:bg-red-950/30 border border-red-200 dark:border-red-500/30 text-xs text-red-700 dark:text-red-300 mb-4">
              {removeError}
            </div>
          )}

          <div className="flex justify-end gap-2.5">
            <button
              type="button"
              onClick={() => setSelectedMemberRemove(null)}
              disabled={removeMemberMutation.isPending}
              className="px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 text-xs font-semibold text-[#475467] dark:text-[#CBD5E1] cursor-pointer"
            >
              Cancel
            </button>
            <button
              type="button"
              onClick={handleRemoveConfirm}
              disabled={removeMemberMutation.isPending}
              className="px-5 py-2 rounded-xl bg-red-600 hover:bg-red-700 text-white text-xs font-semibold cursor-pointer disabled:opacity-50"
            >
              {removeMemberMutation.isPending ? 'Removing...' : 'Remove member'}
            </button>
          </div>
        </div>
      </Modal>
    </>
  );
}
