import React, { useState, useMemo, useEffect } from 'react';
import {
  View,
  StyleSheet,
  RefreshControl,
  TouchableOpacity,
  ScrollView,
  Modal,
} from 'react-native';
import { useRouter, useLocalSearchParams } from 'expo-router';
import { useAppTheme } from '../../../src/store/theme-store';
import { ActivityIndicator } from '../../../src/ui/core/ActivityIndicator';
import { useUserProfile } from '../../../src/hooks/use-user-profile';
import { useMyRegistrations, MyRegistrationItem } from '../../../src/hooks/use-registration';
import { useEvents } from '../../../src/hooks/use-events';
import { useAttendanceHistory, AttendanceRecordItem } from '../../../src/hooks/use-attendance-history';
import { usePendingInvitations, useRespondToInvitation, PendingInvitation } from '../../../src/hooks/use-invitations';
import { useMyDisputes, AttendanceDisputeItem } from '../../../src/hooks/use-disputes';
import { useStudentAchievements, StudentAchievementItem } from '../../../src/hooks/use-event-results';
import { useTeams } from '../../../src/hooks/use-teams';
import { useNetworkStatus } from '../../../src/infrastructure/network';
import { MobileShell } from '../../../src/ui/core/MobileShell';
import { AttendanceHistoryRow } from '../../../src/ui/AttendanceHistoryRow';
import { DisputeRow } from '../../../src/ui/DisputeRow';
import { openProjectShowcase } from '../../../src/lib/project-showcase';
import { Title, Body, MonoLabel, Mono, Display } from '../../../src/ui/core/Typography';
import { StatusBadge } from '../../../src/ui/core/StatusBadge';
import { Button } from '../../../src/ui/Button';

type ActivitySection = 'PASSES' | 'INVITES' | 'ATTENDANCE' | 'DISPUTES' | 'HONORS';

const resolveActivitySection = (param?: string | string[]): ActivitySection | null => {
  if (!param) return null;
  const raw = Array.isArray(param) ? param[0] : param;
  const upper = raw.toUpperCase();
  if (upper === 'INVITES' || upper === 'INVITATIONS') return 'INVITES';
  if (upper === 'PASSES') return 'PASSES';
  if (upper === 'ATTENDANCE') return 'ATTENDANCE';
  if (upper === 'DISPUTES') return 'DISPUTES';
  if (upper === 'HONORS') return 'HONORS';
  return null;
};

export default function ActivityScreen() {
  const router = useRouter();
  const params = useLocalSearchParams<{ tab?: string; section?: string }>();
  const theme = useAppTheme();
  const { isOnline } = useNetworkStatus();
  const initialSection = resolveActivitySection(params.tab || params.section) || 'PASSES';
  const [activeSection, setActiveSection] = useState<ActivitySection>(initialSection);
  const [refreshing, setRefreshing] = useState(false);

  useEffect(() => {
    const matched = resolveActivitySection(params.tab || params.section);
    if (matched) {
      setActiveSection(matched);
    }
  }, [params.tab, params.section]);

  // Data Hooks
  const { data: profile } = useUserProfile();
  const {
    data: registrations = [],
    isLoading: isRegsLoading,
    refetch: refetchRegs,
  } = useMyRegistrations();
  const {
    data: eventsData,
    isLoading: isEventsLoading,
    refetch: refetchEvents,
  } = useEvents();
  const {
    data: historyData,
    isLoading: isHistoryLoading,
    refetch: refetchHistory,
  } = useAttendanceHistory();
  const {
    data: invitations = [],
    isLoading: isInvitesLoading,
    refetch: refetchInvites,
    error: invitesError,
    isError: isInvitesError,
  } = usePendingInvitations();
  const isInvitesUnsupported = isInvitesError && ((invitesError as any)?.status === 404 || (invitesError as any)?.isUnsupported);
  const {
    data: disputesData,
    isLoading: isDisputesLoading,
    refetch: refetchDisputes,
  } = useMyDisputes();
  const {
    data: achievementsData,
    isLoading: isAchievementsLoading,
    refetch: refetchAchievements,
  } = useStudentAchievements(profile?.id, !!profile?.id);

  // Selected invitation for modal confirmation
  const [selectedInvite, setSelectedInvite] = useState<{ invite: PendingInvitation; action: 'ACCEPT' | 'DECLINE' } | null>(null);
  const respondToInvitation = useRespondToInvitation();
  const isAccepting = respondToInvitation.isPending && respondToInvitation.variables?.action === 'ACCEPT';
  const isDeclining = respondToInvitation.isPending && respondToInvitation.variables?.action === 'DECLINE';

  const handleRefresh = async () => {
    setRefreshing(true);
    await Promise.all([
      refetchRegs(),
      refetchEvents(),
      refetchHistory(),
      refetchInvites(),
      refetchDisputes(),
      refetchAchievements(),
    ]);
    setRefreshing(false);
  };

  const allEvents = eventsData?.pages.flatMap((page) => page.data) || [];
  const attendanceRecords = historyData?.pages.flatMap((page) => page.data) || [];
  const disputes = disputesData?.pages.flatMap((page) => page.data) || [];
  const achievements = achievementsData?.achievements || [];

  // Active / registered passes joined with event info
  const passesWithEvent = useMemo(() => {
    return registrations
      .filter((r) => r.registrationStatus === 'REGISTERED' || r.registrationStatus === 'WAITLISTED')
      .map((r) => {
        const ev = allEvents.find((e) => e.id === r.eventId);
        return {
          registration: r,
          event: ev,
        };
      });
  }, [registrations, allEvents]);

  const handleConfirmInviteAction = async () => {
    if (!selectedInvite) return;
    try {
      await respondToInvitation.mutateAsync({
        teamId: selectedInvite.invite.team.team_id,
        invitationId: selectedInvite.invite.invitation_id,
        action: selectedInvite.action,
      });
      setSelectedInvite(null);
    } catch {
      // Error toast handled by useRespondToInvitation
    }
  };

  const styles = useMemo(
    () =>
      StyleSheet.create({
        segmentedNavScroll: {
          marginBottom: theme.spacing.md,
        },
        segmentedNav: {
          flexDirection: 'row',
          backgroundColor: theme.colors.surfaceContainerLow,
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          borderRadius: theme.borderRadius.md,
          padding: 4,
          gap: 4,
          minWidth: '100%',
        },
        segmentTab: {
          paddingVertical: 10,
          paddingHorizontal: 10,
          minWidth: 92,
          minHeight: 48,
          borderRadius: theme.borderRadius.sm,
          alignItems: 'center',
          justifyContent: 'center',
          flex: 1,
        },
        segmentTabLast: {
          borderRightWidth: 0,
        },
        segmentTabActive: {
          backgroundColor: theme.colors.primary,
        },
        segmentLabel: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 12,
          color: theme.colors.onSurfaceVariant,
        },
        segmentLabelActive: {
          color: theme.colors.onPrimary,
        },
        sectionContainer: {
          gap: theme.spacing.md,
        },
        passCard: {
          backgroundColor: theme.colors.surfaceContainerLow,
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          borderRadius: theme.borderRadius.lg,
          padding: theme.spacing.base,
          gap: theme.spacing.sm,
        },
        passHeaderRow: {
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'flex-start',
          gap: theme.spacing.sm,
        },
        passTitle: {
          flex: 1,
          fontSize: 16,
          color: theme.colors.onSurface,
        },
        passDetailsRow: {
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'center',
          gap: theme.spacing.sm,
          marginTop: 2,
        },
        passActionsRow: {
          flexDirection: 'row',
          gap: 8,
          marginTop: 8,
          paddingTop: 8,
          borderTopWidth: 1,
          borderTopColor: theme.colors.borderHairline,
        },
        passActionBtn: {
          flex: 1,
          paddingVertical: 10,
          minHeight: 44,
          borderRadius: theme.borderRadius.md,
          justifyContent: 'center',
          alignItems: 'center',
          borderWidth: 1,
          borderColor: theme.colors.primary,
          backgroundColor: theme.colors.primaryContainer,
        },
        passActionText: {
          fontSize: 12,
          fontFamily: theme.typography.interSemiBold,
          color: theme.colors.primaryFixed,
        },
        inviteCard: {
          backgroundColor: theme.colors.surfaceContainerLow,
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          borderRadius: theme.borderRadius.lg,
          padding: theme.spacing.base,
          gap: theme.spacing.sm,
        },
        inviteHeader: {
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'flex-start',
        },
        inviteActions: {
          flexDirection: 'row',
          gap: 8,
          marginTop: 8,
        },
        inviteBtnAccept: {
          flex: 1,
          backgroundColor: theme.colors.primary,
          borderRadius: theme.borderRadius.md,
          paddingVertical: 10,
          minHeight: 44,
          justifyContent: 'center',
          alignItems: 'center',
        },
        inviteBtnDecline: {
          flex: 1,
          backgroundColor: theme.colors.surfaceContainer,
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          borderRadius: theme.borderRadius.md,
          paddingVertical: 10,
          minHeight: 44,
          justifyContent: 'center',
          alignItems: 'center',
        },
        summaryBar: {
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'center',
          paddingBottom: 8,
          borderBottomWidth: 1,
          borderBottomColor: theme.colors.borderHairline,
          marginBottom: theme.spacing.sm,
        },
        emptyBox: {
          backgroundColor: theme.colors.surfaceContainerLow,
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          borderRadius: theme.borderRadius.lg,
          padding: theme.spacing.xl,
          alignItems: 'center',
          gap: 8,
          marginTop: theme.spacing.md,
        },
        emptyTitle: {
          color: theme.colors.primary,
          fontSize: 16,
        },
        emptySub: {
          color: theme.colors.onSurfaceVariant,
          fontSize: 12,
          textAlign: 'center',
        },
        loadingBox: {
          padding: theme.spacing.xl,
          alignItems: 'center',
          gap: 8,
        },
        modalOverlay: {
          flex: 1,
          backgroundColor: 'rgba(9, 9, 11, 0.7)',
          alignItems: 'center',
          justifyContent: 'center',
          padding: 20,
        },
        modalCard: {
          backgroundColor: theme.colors.surface,
          borderWidth: 1,
          borderColor: theme.colors.primary,
          padding: 20,
          width: '100%',
          gap: 12,
        },
      }),
    [theme]
  );

  return (
    <MobileShell
      title="ACTIVITY"
      scrollable={true}
      refreshControl={
        <RefreshControl
          refreshing={refreshing}
          onRefresh={handleRefresh}
          tintColor={theme.colors.primary}
          colors={[theme.colors.primary]}
          progressBackgroundColor={theme.colors.surface}
        />
      }
    >
      {/* Top Segmented Navigation */}
      <ScrollView
        horizontal
        showsHorizontalScrollIndicator={false}
        contentContainerStyle={styles.segmentedNav}
        style={styles.segmentedNavScroll}
        keyboardShouldPersistTaps="handled"
        accessibilityRole="tablist"
      >
        <TouchableOpacity
          style={[styles.segmentTab, activeSection === 'PASSES' && styles.segmentTabActive]}
          onPress={() => setActiveSection('PASSES')}
          activeOpacity={0.8}
          accessibilityRole="tab"
          accessibilityState={{ selected: activeSection === 'PASSES' }}
          accessibilityLabel="Passes and tickets"
        >
          <Mono style={[styles.segmentLabel, activeSection === 'PASSES' && styles.segmentLabelActive]}>
            PASSES
          </Mono>
        </TouchableOpacity>

        <TouchableOpacity
          style={[styles.segmentTab, activeSection === 'ATTENDANCE' && styles.segmentTabActive]}
          onPress={() => setActiveSection('ATTENDANCE')}
          activeOpacity={0.8}
          accessibilityRole="tab"
          accessibilityState={{ selected: activeSection === 'ATTENDANCE' }}
          accessibilityLabel="Attendance ledger"
        >
          <Mono style={[styles.segmentLabel, activeSection === 'ATTENDANCE' && styles.segmentLabelActive]}>
            ATTENDANCE
          </Mono>
        </TouchableOpacity>

        <TouchableOpacity
          style={[styles.segmentTab, activeSection === 'DISPUTES' && styles.segmentTabActive]}
          onPress={() => setActiveSection('DISPUTES')}
          activeOpacity={0.8}
          accessibilityRole="tab"
          accessibilityState={{ selected: activeSection === 'DISPUTES' }}
          accessibilityLabel="Attendance disputes"
        >
          <Mono style={[styles.segmentLabel, activeSection === 'DISPUTES' && styles.segmentLabelActive]}>
            DISPUTES
          </Mono>
        </TouchableOpacity>

        <TouchableOpacity
          style={[styles.segmentTab, styles.segmentTabLast, activeSection === 'HONORS' && styles.segmentTabActive]}
          onPress={() => setActiveSection('HONORS')}
          activeOpacity={0.8}
          accessibilityRole="tab"
          accessibilityState={{ selected: activeSection === 'HONORS' }}
          accessibilityLabel="Competition honors"
        >
          <Mono style={[styles.segmentLabel, activeSection === 'HONORS' && styles.segmentLabelActive]}>
            HONORS
          </Mono>
        </TouchableOpacity>
      </ScrollView>

      {/* SECTION 1: PASSES & REGISTRATIONS */}
      {activeSection === 'PASSES' && (
        <View style={styles.sectionContainer}>
          <View style={styles.summaryBar}>
            <MonoLabel style={{ color: theme.colors.onSurfaceVariant }}>ACTIVE PASSES & TICKETS</MonoLabel>
            <MonoLabel style={{ color: theme.colors.primary }}>
              {passesWithEvent.length} {passesWithEvent.length === 1 ? 'PASS' : 'PASSES'}
            </MonoLabel>
          </View>

          {isRegsLoading ? (
            <View style={styles.loadingBox}>
              <ActivityIndicator size="small" color={theme.colors.primary} />
              <MonoLabel>LOADING REGISTERED PASSES...</MonoLabel>
            </View>
          ) : passesWithEvent.length === 0 ? (
            <View style={styles.emptyBox}>
              <Display style={styles.emptyTitle}>NO ACTIVE PASSES</Display>
              <Body style={styles.emptySub}>
                You have not registered for any events yet. Explore published events to claim your pass!
              </Body>
              <Button
                title="[ EXPLORE EVENTS ]"
                variant="primary"
                onPress={() => router.push('/(app)/(tabs)/explore')}
                style={{ marginTop: 8 }}
              />
            </View>
          ) : (
            passesWithEvent.map(({ registration, event }) => {
              const isWaitlisted = registration.registrationStatus === 'WAITLISTED';
              const dateStr = event ? new Date(event.startTime).toLocaleDateString([], { month: 'short', day: 'numeric' }) : 'CAMPUS';
              const timeStr = event ? new Date(event.startTime).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }) : '';
              const title = event?.title || 'CAMPUS EVENT';
              const location = event?.locationName || 'CAMPUS VENUE';
              const isTeam = !!registration.teamId || event?.registrationType === 'TEAM';

              return (
                <View key={registration.id} style={styles.passCard}>
                  <View style={styles.passHeaderRow}>
                    <Title style={styles.passTitle} numberOfLines={1}>{title}</Title>
                    <StatusBadge
                      status={isWaitlisted ? '[WAITLISTED]' : '[REGISTERED]'}
                      type={isWaitlisted ? 'warning' : 'success'}
                    />
                  </View>

                  <View style={{ width: '100%', marginTop: 4 }}>
                    <Body style={{ color: theme.colors.onSurfaceVariant, fontSize: 12, lineHeight: 16 }} numberOfLines={2}>
                      {location}
                    </Body>
                  </View>

                  <View style={styles.passDetailsRow}>
                    <Mono style={{ fontSize: 12, color: theme.colors.onSurface }}>
                      {dateStr} · {timeStr}
                    </Mono>
                  </View>

                  <View style={styles.passActionsRow}>
                    <TouchableOpacity
                      style={styles.passActionBtn}
                      onPress={() => router.push(`/(app)/events/${registration.eventId}`)}
                      activeOpacity={0.8}
                      accessibilityRole="button"
                      accessibilityLabel="View event details"
                    >
                      <Mono style={styles.passActionText}>[ EVENT DETAILS ]</Mono>
                    </TouchableOpacity>

                    {isTeam && (
                      <TouchableOpacity
                        style={styles.passActionBtn}
                        onPress={() => router.push(`/(app)/events/${registration.eventId}/teams`)}
                        activeOpacity={0.8}
                        accessibilityRole="button"
                        accessibilityLabel="View squad hub"
                      >
                        <Mono style={styles.passActionText}>[ SQUAD HUB ]</Mono>
                      </TouchableOpacity>
                    )}

                    <TouchableOpacity
                      style={[styles.passActionBtn, { backgroundColor: theme.colors.primary }]}
                      onPress={() => router.push(`/(app)/events/${registration.eventId}/scan`)}
                      activeOpacity={0.8}
                      accessibilityRole="button"
                      accessibilityLabel="Scan attendance QR code"
                    >
                      <Mono style={[styles.passActionText, { color: theme.colors.onPrimary }]}>
                        [ SCAN QR ]
                      </Mono>
                    </TouchableOpacity>
                  </View>
                </View>
              );
            })
          )}
        </View>
      )}

      {/* SECTION 2: TEAM INVITATIONS */}
      {activeSection === 'INVITES' && (
        <View style={styles.sectionContainer}>
          <View style={styles.summaryBar}>
            <MonoLabel style={{ color: theme.colors.onSurfaceVariant }}>PENDING SQUAD INVITATIONS</MonoLabel>
            <MonoLabel style={{ color: theme.colors.primary }}>
              {invitations.length} {invitations.length === 1 ? 'INVITE' : 'INVITES'}
            </MonoLabel>
          </View>

          {isInvitesLoading ? (
            <View style={styles.loadingBox}>
              <ActivityIndicator size="small" color={theme.colors.primary} />
              <MonoLabel>LOADING PENDING INVITATIONS...</MonoLabel>
            </View>
          ) : isInvitesUnsupported ? (
            <View style={styles.emptyBox}>
              <Display style={styles.emptyTitle}>FEATURE DEFERRED</Display>
              <Body style={styles.emptySub}>
                Direct squad invitations are currently deferred on this server. You can join squads directly from the Event Teams tab.
              </Body>
            </View>
          ) : isInvitesError ? (
            <View style={styles.emptyBox}>
              <Display style={styles.emptyTitle}>UNABLE TO LOAD INVITATIONS</Display>
              <Body style={styles.emptySub}>
                Could not retrieve squad invitations. Tap refresh to try again.
              </Body>
            </View>
          ) : invitations.length === 0 ? (
            <View style={styles.emptyBox}>
              <Display style={styles.emptyTitle}>NO PENDING INVITATIONS</Display>
              <Body style={styles.emptySub}>
                When a teammate invites you to their squad, the invite will appear here for you to accept.
              </Body>
            </View>
          ) : (
            invitations.map((inv) => (
              <View key={inv.invitation_id} style={styles.inviteCard}>
                <View style={styles.inviteHeader}>
                  <View style={{ flex: 1, gap: 2 }}>
                    <Title style={{ fontSize: 16 }}>{inv.team.team_name}</Title>
                    <Mono style={{ fontSize: 12, color: theme.colors.primary }}>
                      EVENT: {inv.event.event_title}
                    </Mono>
                    <Body style={{ fontSize: 12, color: theme.colors.onSurfaceVariant, marginTop: 2 }}>
                      Invited by: {inv.inviter.full_name}
                    </Body>
                  </View>
                  <StatusBadge status="[PENDING]" type="warning" />
                </View>

                <View style={styles.inviteActions}>
                  <TouchableOpacity
                    style={styles.inviteBtnAccept}
                    onPress={() => setSelectedInvite({ invite: inv, action: 'ACCEPT' })}
                    activeOpacity={0.8}
                    accessibilityRole="button"
                    accessibilityLabel={`Accept squad invitation from ${inv.inviter.full_name}`}
                  >
                    <Mono style={{ color: theme.colors.onPrimary, fontFamily: theme.typography.monoBold, fontSize: 12 }}>
                      [ ACCEPT SQUAD ]
                    </Mono>
                  </TouchableOpacity>

                  <TouchableOpacity
                    style={styles.inviteBtnDecline}
                    onPress={() => setSelectedInvite({ invite: inv, action: 'DECLINE' })}
                    activeOpacity={0.8}
                    accessibilityRole="button"
                    accessibilityLabel={`Decline squad invitation from ${inv.inviter.full_name}`}
                  >
                    <Mono style={{ color: theme.colors.onSurface, fontFamily: theme.typography.monoBold, fontSize: 12 }}>
                      [ DECLINE ]
                    </Mono>
                  </TouchableOpacity>
                </View>
              </View>
            ))
          )}
        </View>
      )}

      {/* SECTION 3: ATTENDANCE HISTORY */}
      {activeSection === 'ATTENDANCE' && (
        <View style={styles.sectionContainer}>
          <TouchableOpacity
            style={{
              flexDirection: 'row',
              justifyContent: 'space-between',
              alignItems: 'center',
              backgroundColor: theme.colors.surfaceContainerLow,
              borderWidth: 1,
              borderColor: theme.colors.borderHairline,
              padding: 12,
              marginBottom: 4,
            }}
            onPress={() => router.push('/(app)/disputes')}
            activeOpacity={0.8}
            accessibilityRole="button"
            accessibilityLabel="View attendance disputes and claims"
          >
            <MonoLabel style={{ color: theme.colors.primary }}>ATTENDANCE DISPUTES & CLAIMS</MonoLabel>
            <MonoLabel style={{ color: theme.colors.primary }}>→</MonoLabel>
          </TouchableOpacity>

          <View style={styles.summaryBar}>
            <MonoLabel style={{ color: theme.colors.onSurfaceVariant }}>VERIFIED ATTENDANCE SESSIONS</MonoLabel>
            <MonoLabel style={{ color: theme.colors.primary }}>
              {attendanceRecords.length < 10 ? `0${attendanceRecords.length}` : attendanceRecords.length} RECORDS
            </MonoLabel>
          </View>

          {isHistoryLoading ? (
            <View style={styles.loadingBox}>
              <ActivityIndicator size="small" color={theme.colors.primary} />
              <MonoLabel>FETCHING ATTENDANCE LOGS...</MonoLabel>
            </View>
          ) : attendanceRecords.length === 0 ? (
            <View style={styles.emptyBox}>
              <Display style={styles.emptyTitle}>NO ATTENDANCE RECORDS</Display>
              <Body style={styles.emptySub}>
                Scan a QR code at an active event to record verified attendance.
              </Body>
            </View>
          ) : (
            attendanceRecords.map((record: AttendanceRecordItem) => (
              <AttendanceHistoryRow
                key={record.id}
                item={record}
                onPress={() => {
                  if (record.session?.eventId) {
                    router.push({
                      pathname: '/(app)/history/[id]',
                      params: { id: record.session.eventId },
                    });
                  }
                }}
              />
            ))
          )}
        </View>
      )}

      {/* SECTION 4: DISPUTES & CLAIMS */}
      {activeSection === 'DISPUTES' && (
        <View style={styles.sectionContainer}>
          <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }}>
            <MonoLabel style={{ color: theme.colors.onSurfaceVariant }}>ATTENDANCE CLAIMS</MonoLabel>
            <TouchableOpacity
              onPress={() => router.push('/(app)/disputes/new')}
              style={{
                backgroundColor: theme.colors.primary,
                paddingHorizontal: 12,
                paddingVertical: 8,
                minHeight: 44,
                justifyContent: 'center',
                alignItems: 'center',
              }}
              activeOpacity={0.8}
              hitSlop={{ top: 12, bottom: 12, left: 12, right: 12 }}
              accessibilityRole="button"
              accessibilityLabel="File attendance dispute claim"
            >
              <Mono style={{ fontSize: 12, fontFamily: theme.typography.monoBold, color: theme.colors.onPrimary }}>
                + FILE CLAIM
              </Mono>
            </TouchableOpacity>
          </View>

          {isDisputesLoading ? (
            <View style={styles.loadingBox}>
              <ActivityIndicator size="small" color={theme.colors.primary} />
              <MonoLabel>LOADING DISPUTES...</MonoLabel>
            </View>
          ) : disputes.length === 0 ? (
            <View style={styles.emptyBox}>
              <Display style={styles.emptyTitle}>NO ACTIVE CLAIMS</Display>
              <Body style={styles.emptySub}>
                Attendance disputes can only be filed for event sessions you were registered for where check-in failed or was marked absent within the last 24 hours.
              </Body>
              <Button
                title="[ FILE DISPUTE CLAIM ]"
                variant="secondary"
                onPress={() => router.push('/(app)/disputes/new')}
                style={{ marginTop: 8 }}
              />
            </View>
          ) : (
            disputes.map((item: AttendanceDisputeItem) => (
              <DisputeRow
                key={item.id}
                item={item}
                onPress={() => router.push(`/(app)/disputes/${item.id}`)}
              />
            ))
          )}
        </View>
      )}

      {/* SECTION 5: HONORS & RESULTS */}
      {activeSection === 'HONORS' && (
        <View style={styles.sectionContainer}>
          <View style={styles.summaryBar}>
            <MonoLabel style={{ color: theme.colors.onSurfaceVariant }}>OFFICIAL HONORS & PODIUM FINISHES</MonoLabel>
            <MonoLabel style={{ color: theme.colors.success, fontSize: 12 }}>[VERIFIED RECORD]</MonoLabel>
          </View>

          {isAchievementsLoading ? (
            <View style={styles.loadingBox}>
              <ActivityIndicator size="small" color={theme.colors.primary} />
              <MonoLabel>LOADING OFFICIAL HONORS...</MonoLabel>
            </View>
          ) : achievements.length === 0 ? (
            <View style={styles.emptyBox}>
              <Display style={styles.emptyTitle}>NO OFFICIAL HONORS</Display>
              <Body style={styles.emptySub}>
                Participate in campus hackathons, competitions, and seminars to earn verified honors and credentials.
              </Body>
              <Button
                title="[ EXPLORE COMPETITIONS ]"
                variant="primary"
                onPress={() => router.push('/(app)/(tabs)/explore')}
                style={{ marginTop: 8 }}
              />
            </View>
          ) : (
            achievements.map((ach: StudentAchievementItem) => {
              const isPodium = ach.placement && ach.placement <= 3;
              const rankText = ach.placement
                ? ach.placement === 1
                  ? '🥇 1ST PLACE'
                  : ach.placement === 2
                  ? '🥈 2ND PLACE'
                  : ach.placement === 3
                  ? '🥉 3RD PLACE'
                  : `RANK #${ach.placement}`
                : 'AWARD';

              return (
                <View
                  key={ach.id}
                  style={{
                    backgroundColor: theme.colors.surfaceContainerLow,
                    borderWidth: 1,
                    borderColor: isPodium ? theme.colors.podiumGold : theme.colors.outlineVariant,
                    padding: 14,
                    gap: 6,
                  }}
                >
                  <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }}>
                    <MonoLabel style={{ color: theme.colors.primary, fontSize: 12 }}>{rankText}</MonoLabel>
                    <Mono style={{ fontSize: 12, color: theme.colors.outline }}>
                      {new Date(ach.published_at).getFullYear()}
                    </Mono>
                  </View>

                  <Title style={{ fontSize: 14, textTransform: 'uppercase' }}>{ach.award_title}</Title>
                  <Body style={{ fontSize: 12, color: theme.colors.onSurfaceVariant }}>
                    {ach.event.title}
                    {ach.is_team_award && ach.team_name ? ` • Team: ${ach.team_name}` : ''}
                  </Body>

                  <View
                    style={{
                      flexDirection: 'row',
                      justifyContent: 'space-between',
                      alignItems: 'center',
                      marginTop: 6,
                      paddingTop: 8,
                      borderTopWidth: 1,
                      borderTopColor: theme.colors.borderHairline,
                    }}
                  >
                    <TouchableOpacity
                      onPress={() => router.push(`/(app)/events/${ach.event.id}/results`)}
                      hitSlop={{ top: 12, bottom: 12, left: 12, right: 12 }}
                      accessibilityRole="button"
                      accessibilityLabel="View event results"
                    >
                      <Mono style={{ fontSize: 12, color: theme.colors.primary, fontFamily: theme.typography.monoBold }}>
                        [ VIEW RESULTS ]
                      </Mono>
                    </TouchableOpacity>

                    {ach.linked_project && (
                      <TouchableOpacity
                        onPress={() =>
                          openProjectShowcase(ach.linked_project?.slug)
                        }
                        hitSlop={{ top: 12, bottom: 12, left: 12, right: 12 }}
                        accessibilityRole="button"
                        accessibilityLabel="Showcase project"
                      >
                        <Mono style={{ fontSize: 12, color: theme.colors.secondary, fontFamily: theme.typography.monoBold }}>
                          [ SHOWCASE PROJECT ↗ ]
                        </Mono>
                      </TouchableOpacity>
                    )}
                  </View>
                </View>
              );
            })
          )}
        </View>
      )}

      {/* Confirmation Modal for Accepting / Declining Team Invites */}
      <Modal
        visible={!!selectedInvite}
        transparent
        animationType="fade"
        onRequestClose={() => setSelectedInvite(null)}
      >
        <View style={styles.modalOverlay}>
          <View style={styles.modalCard}>
            <StatusBadge
              status={selectedInvite?.action === 'ACCEPT' ? '[JOIN SQUAD]' : '[DECLINE SQUAD]'}
              type={selectedInvite?.action === 'ACCEPT' ? 'success' : 'error'}
            />
            <Title style={{ fontSize: 18 }}>
              {selectedInvite?.action === 'ACCEPT' ? 'CONFIRM SQUAD MEMBERSHIP' : 'DECLINE INVITATION'}
            </Title>
            <Body style={{ fontSize: 13, color: theme.colors.onSurfaceVariant }}>
              {selectedInvite?.action === 'ACCEPT'
                ? `Join "${selectedInvite.invite.team.team_name}" for ${selectedInvite.invite.event.event_title}? You will register under this squad.`
                : `Are you sure you want to decline the invitation to join "${selectedInvite?.invite.team.team_name}"?`}
            </Body>

            <View style={{ gap: 8, marginTop: 8 }}>
              <Button
                title={
                  isAccepting || isDeclining
                    ? 'PROCESSING...'
                    : selectedInvite?.action === 'ACCEPT'
                    ? 'CONFIRM JOIN'
                    : 'CONFIRM DECLINE'
                }
                variant={selectedInvite?.action === 'ACCEPT' ? 'primary' : 'danger'}
                onPress={handleConfirmInviteAction}
                disabled={isAccepting || isDeclining}
              />
              <Button
                title="CANCEL"
                variant="secondary"
                onPress={() => setSelectedInvite(null)}
                disabled={isAccepting || isDeclining}
              />
            </View>
          </View>
        </View>
      </Modal>
    </MobileShell>
  );
}
