import React, { useState, useMemo, useEffect } from 'react';
import { View, StyleSheet, RefreshControl, ScrollView, TouchableOpacity, TextInput, Text } from 'react-native';
import { useRouter } from 'expo-router';
import { MaterialIcons } from '@expo/vector-icons';
import { useAppTheme } from '../../../src/store/theme-store';
import { useUserProfile } from '../../../src/hooks/use-user-profile';
import { useEvents } from '../../../src/hooks/use-events';
import { useMyRegistrations } from '../../../src/hooks/use-registration';
import { MobileShell } from '../../../src/ui/core/MobileShell';
import { EventFeedRow, formatCategoryLabel } from '../../../src/ui/EventFeedRow';
import { PressableScale } from '../../../src/ui/core/PressableScale';
import { EventCardSkeleton } from '../../../src/ui/core/Skeleton';
import { Display, Body } from '../../../src/ui/core/Typography';
import { Button } from '../../../src/ui/Button';
import { StatusBadge } from '../../../src/ui/core/StatusBadge';
import { StudentCalendarView } from '../../../src/ui/StudentCalendarView';
import { usePendingInvitations } from '../../../src/hooks/use-invitations';
import { FilterChip } from '../../../src/ui/FilterChip';
import { classifyAndSortHomeEvents } from '../../../src/lib/home-events';
import { EVENT_TYPES } from '@nst/shared';

const CATEGORIES = ['ALL', ...EVENT_TYPES.map((t) => t.value)] as const;

function getGreetingPrefix() {
  const hour = new Date().getHours();
  if (hour < 12) return 'Good morning';
  if (hour < 17) return 'Good afternoon';
  return 'Good evening';
}

export default function HomeAttendanceScreen() {
  const theme = useAppTheme();
  const [refreshing, setRefreshing] = useState(false);
  const [liveEventIds, setLiveEventIds] = useState<Set<string>>(new Set());

  const [searchInput, setSearchInput] = useState('');
  const [debouncedQuery, setDebouncedQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState<string>('ALL');
  const [scopeFilter, setScopeFilter] = useState<'ALL' | 'MY_EVENTS'>('ALL');
  const [viewMode, setViewMode] = useState<'LIST' | 'CALENDAR'>('LIST');

  useEffect(() => {
    const handler = setTimeout(() => {
      setDebouncedQuery(searchInput.trim());
    }, 350);
    return () => clearTimeout(handler);
  }, [searchInput]);

  const handleLiveStatus = React.useCallback((eventId: string, isLive: boolean) => {
    setLiveEventIds((prev) => {
      if (isLive && !prev.has(eventId)) {
        const next = new Set(prev);
        next.add(eventId);
        return next;
      }
      if (!isLive && prev.has(eventId)) {
        const next = new Set(prev);
        next.delete(eventId);
        return next;
      }
      return prev;
    });
  }, []);

  const router = useRouter();
  const { data: profile, refetch: refetchProfile } = useUserProfile();
  const { data: invitations = [], refetch: refetchInvites } = usePendingInvitations();
  const {
    data: eventsData,
    isLoading: eventsLoading,
    isError: isEventsError,
    error: eventsError,
    refetch: refetchEvents,
  } = useEvents({
    q: debouncedQuery,
    category: selectedCategory,
  });
  const { data: registrations = [], refetch: refetchRegs } = useMyRegistrations();

  const handleRefresh = async () => {
    setRefreshing(true);
    await Promise.all([refetchProfile(), refetchEvents(), refetchRegs(), refetchInvites()]);
    setRefreshing(false);
  };

  const allEvents = eventsData?.pages.flatMap((page) => page.data) || [];

  const publishedEvents = useMemo(() => {
    let list = allEvents.filter((e) => e.state === 'PUBLISHED');
    if (scopeFilter === 'MY_EVENTS') {
      const regEventIds = new Set(
        registrations
          .filter(
            (r) =>
              r.registrationStatus === 'REGISTERED' || r.registrationStatus === 'WAITLISTED'
          )
          .map((r) => r.eventId)
      );
      list = list.filter((e) => regEventIds.has(e.id));
    }
    return list;
  }, [allEvents, scopeFilter, registrations]);

  const { ongoingEvents, upcomingEvents } = useMemo(() => {
    return classifyAndSortHomeEvents(publishedEvents, new Date(), liveEventIds);
  }, [publishedEvents, liveEventIds]);

  const userClubMemberships = profile?.club_memberships || [];
  const isFilterActive =
    debouncedQuery.length > 0 || selectedCategory !== 'ALL' || scopeFilter === 'MY_EVENTS';

  const styles = useMemo(
    () =>
      StyleSheet.create({
        heroCard: {
          padding: theme.spacing.base,
          backgroundColor: theme.colors.surfaceContainerLow,
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          borderRadius: theme.borderRadius.lg,
          gap: 10,
        },
        heroTopRow: {
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'center',
        },
        greetingLabel: {
          fontFamily: theme.typography.interMedium,
          fontSize: 13,
          color: theme.colors.primaryFixed,
        },
        rolePill: {
          paddingHorizontal: 10,
          paddingVertical: 4,
          borderRadius: theme.borderRadius.full,
          backgroundColor: theme.colors.primaryContainer,
        },
        roleText: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 11,
          color: theme.colors.primaryFixed,
        },
        studentName: {
          fontFamily: theme.typography.syneBold,
          fontSize: 22,
          lineHeight: 28,
          color: theme.colors.onSurface,
        },
        academicMeta: {
          fontFamily: theme.typography.interRegular,
          fontSize: 13,
          color: theme.colors.onSurfaceVariant,
        },
        quickActionsGrid: {
          flexDirection: 'row',
          gap: 10,
        },
        quickActionCard: {
          flex: 1,
          backgroundColor: theme.colors.surfaceContainerLow,
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          borderRadius: theme.borderRadius.md,
          paddingVertical: 12,
          paddingHorizontal: 10,
          alignItems: 'center',
          justifyContent: 'center',
          gap: 6,
          minHeight: 72,
        },
        quickActionPrimary: {
          backgroundColor: theme.colors.primary,
          borderColor: theme.colors.primary,
        },
        quickActionLabel: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 12,
          color: theme.colors.onSurface,
          textAlign: 'center',
        },
        quickActionPrimaryLabel: {
          color: theme.colors.onPrimary,
        },
        alertBanner: {
          padding: 14,
          backgroundColor: theme.colors.primaryContainer,
          borderWidth: 1,
          borderColor: theme.colors.primary,
          borderRadius: theme.borderRadius.lg,
          flexDirection: 'row',
          alignItems: 'center',
          gap: 12,
        },
        alertIconWrap: {
          width: 38,
          height: 38,
          borderRadius: theme.borderRadius.full,
          backgroundColor: theme.colors.primary,
          alignItems: 'center',
          justifyContent: 'center',
        },
        alertTitle: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 14,
          color: theme.colors.onPrimaryContainer,
        },
        alertSub: {
          fontFamily: theme.typography.interRegular,
          fontSize: 12,
          color: theme.colors.onSurfaceVariant,
          marginTop: 2,
        },
        filterContainer: {
          gap: 10,
        },
        searchRow: {
          flexDirection: 'row',
          alignItems: 'center',
          backgroundColor: theme.colors.surfaceContainerLow,
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          borderRadius: theme.borderRadius.md,
          paddingHorizontal: 12,
          minHeight: 48,
          gap: 8,
        },
        searchInput: {
          flex: 1,
          color: theme.colors.onSurface,
          fontSize: 14,
          fontFamily: theme.typography.interRegular,
          paddingVertical: 8,
        },
        clearSearchBtn: {
          padding: 6,
        },
        categoryScroll: {
          flexDirection: 'row',
          gap: 8,
          paddingVertical: 2,
        },
        controlsBar: {
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'center',
          gap: 8,
        },
        segmentGroup: {
          flexDirection: 'row',
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          backgroundColor: theme.colors.surfaceContainerLow,
          borderRadius: theme.borderRadius.md,
          padding: 3,
          gap: 2,
        },
        sectionHeader: {
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'center',
          marginTop: 4,
          marginBottom: 8,
        },
        sectionTitle: {
          fontFamily: theme.typography.syneBold,
          fontSize: 16,
          color: theme.colors.onSurface,
        },
        sectionCount: {
          fontFamily: theme.typography.interMedium,
          fontSize: 12,
          color: theme.colors.onSurfaceVariant,
        },
        errorContainer: {
          backgroundColor: theme.colors.surfaceContainerLow,
          padding: theme.spacing.xl,
          alignItems: 'center',
          borderWidth: 1,
          borderColor: theme.colors.error,
          borderRadius: theme.borderRadius.lg,
          gap: 12,
        },
        errorTitle: {
          color: theme.colors.onSurface,
          fontSize: 18,
        },
        errorSub: {
          textAlign: 'center',
          color: theme.colors.onSurfaceVariant,
        },
        emptyContainer: {
          backgroundColor: theme.colors.surfaceContainerLow,
          padding: theme.spacing.xl,
          alignItems: 'center',
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          borderRadius: theme.borderRadius.lg,
          gap: 10,
        },
        emptyIconWrap: {
          width: 48,
          height: 48,
          borderRadius: theme.borderRadius.full,
          backgroundColor: theme.colors.surfaceContainerHigh,
          alignItems: 'center',
          justifyContent: 'center',
        },
        emptyTitle: {
          color: theme.colors.onSurface,
          fontSize: 17,
          textAlign: 'center',
        },
        emptySub: {
          textAlign: 'center',
          color: theme.colors.onSurfaceVariant,
          fontSize: 13,
          lineHeight: 19,
        },
        eventsList: {
          gap: 4,
        },
        footerContainer: {
          marginTop: theme.spacing.lg,
          paddingTop: theme.spacing.lg,
          borderTopWidth: 1,
          borderTopColor: theme.colors.borderHairline,
          alignItems: 'center',
          paddingBottom: 24,
          gap: 4,
        },
        footerTitle: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 13,
          color: theme.colors.onSurfaceVariant,
        },
        footerSub: {
          color: theme.colors.outline,
          fontSize: 12,
          textAlign: 'center',
        },
      }),
    [theme]
  );

  const fullName = profile?.full_name || profile?.email || 'Student';
  const firstName = fullName.split(' ')[0];
  const programCode = profile?.academic_profile?.batch?.program?.code;
  const batchYear = profile?.academic_profile?.batch?.graduation_year;

  return (
    <MobileShell
      title="Home"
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
      {/* Personalized Greeting Hero */}
      <View style={styles.heroCard}>
        <View style={styles.heroTopRow}>
          <Text style={styles.greetingLabel}>{getGreetingPrefix()}</Text>
          <View style={styles.rolePill}>
            <Text style={styles.roleText}>Student</Text>
          </View>
        </View>
        <Text style={styles.studentName} numberOfLines={1} adjustsFontSizeToFit>
          {firstName}
        </Text>
        {programCode ? (
          <Text style={styles.academicMeta}>
            {programCode} · Class of {batchYear || '2026'}
          </Text>
        ) : null}
      </View>

      {/* Quick Actions */}
      <View style={styles.quickActionsGrid}>
        <PressableScale
          style={[styles.quickActionCard, styles.quickActionPrimary]}
          onPress={() => {
            const liveEvent = ongoingEvents.find(
              (e) => (e.lock_state ?? (e.isLocked ? 'MANUALLY_LOCKED' : 'UNLOCKED')) === 'UNLOCKED'
            );
            if (liveEvent) {
              router.push(`/(app)/events/${liveEvent.id}/scan`);
            } else if (upcomingEvents[0]) {
              router.push(`/(app)/events/${upcomingEvents[0].id}/scan`);
            } else {
              router.push('/(app)/(tabs)/explore');
            }
          }}
          withHaptic
        >
          <MaterialIcons name="qr-code-scanner" size={22} color={theme.colors.onPrimary} />
          <Text style={[styles.quickActionLabel, styles.quickActionPrimaryLabel]}>
            Scan QR
          </Text>
        </PressableScale>

        <PressableScale
          style={styles.quickActionCard}
          onPress={() => router.push('/(app)/(tabs)/explore')}
          withHaptic
        >
          <MaterialIcons name="explore" size={22} color={theme.colors.primaryFixed} />
          <Text style={styles.quickActionLabel}>Explore</Text>
        </PressableScale>

        <PressableScale
          style={styles.quickActionCard}
          onPress={() => router.push('/(app)/(tabs)/activity')}
          withHaptic
        >
          <MaterialIcons name="confirmation-number" size={22} color={theme.colors.primaryFixed} />
          <Text style={styles.quickActionLabel}>My Passes</Text>
        </PressableScale>
      </View>

      {/* Pending Squad Invitations Alert */}
      {invitations.length > 0 && (
        <PressableScale
          style={styles.alertBanner}
          onPress={() => router.push('/(app)/(tabs)/activity?tab=invites')}
          withHaptic
        >
          <View style={styles.alertIconWrap}>
            <MaterialIcons name="group-add" size={20} color={theme.colors.onPrimary} />
          </View>
          <View style={{ flex: 1 }}>
            <Text style={styles.alertTitle}>
              {invitations.length} Pending Team Invitation{invitations.length > 1 ? 's' : ''}
            </Text>
            <Text style={styles.alertSub}>Tap to review and respond</Text>
          </View>
          <MaterialIcons name="chevron-right" size={22} color={theme.colors.primaryFixed} />
        </PressableScale>
      )}

      {/* Search & Discovery Controls */}
      <View style={styles.filterContainer}>
        <View style={styles.searchRow}>
          <MaterialIcons name="search" size={20} color={theme.colors.onSurfaceVariant} />
          <TextInput
            style={styles.searchInput}
            placeholder="Search campus events..."
            placeholderTextColor={theme.colors.onSurfaceVariant}
            value={searchInput}
            onChangeText={setSearchInput}
            autoCapitalize="none"
            autoCorrect={false}
            returnKeyType="search"
            testID="search-events-input"
          />
          {searchInput.length > 0 && (
            <TouchableOpacity
              onPress={() => setSearchInput('')}
              style={styles.clearSearchBtn}
              hitSlop={{ top: 12, bottom: 12, left: 12, right: 12 }}
              accessibilityRole="button"
              accessibilityLabel="Clear search text"
              testID="btn-clear-search"
            >
              <MaterialIcons name="close" size={18} color={theme.colors.onSurfaceVariant} />
            </TouchableOpacity>
          )}
        </View>

        <ScrollView
          horizontal
          showsHorizontalScrollIndicator={false}
          contentContainerStyle={styles.categoryScroll}
        >
          {CATEGORIES.map((cat) => (
            <FilterChip
              key={cat}
              label={formatCategoryLabel(cat)}
              selected={selectedCategory === cat}
              onPress={() => setSelectedCategory(cat)}
              accessibilityRole="button"
              accessibilityLabel={`Filter by ${cat}`}
              testID={`category-chip-${cat}`}
            />
          ))}
        </ScrollView>

        <View style={styles.controlsBar}>
          <View style={styles.segmentGroup} accessibilityRole="tablist">
            <FilterChip
              label="All"
              variant="segment"
              selected={scopeFilter === 'ALL'}
              onPress={() => setScopeFilter('ALL')}
              accessibilityRole="tab"
              accessibilityLabel="Show all events"
              testID="tab-all-events"
            />
            <FilterChip
              label="My Events"
              variant="segment"
              selected={scopeFilter === 'MY_EVENTS'}
              onPress={() => setScopeFilter('MY_EVENTS')}
              accessibilityRole="tab"
              accessibilityLabel="Show my events"
              testID="tab-my-events"
            />
          </View>

          <View style={styles.segmentGroup} accessibilityRole="tablist">
            <FilterChip
              label="List"
              variant="segment"
              selected={viewMode === 'LIST'}
              onPress={() => setViewMode('LIST')}
              accessibilityRole="tab"
              accessibilityLabel="List view mode"
              testID="view-toggle-list"
            />
            <FilterChip
              label="Calendar"
              variant="segment"
              selected={viewMode === 'CALENDAR'}
              onPress={() => setViewMode('CALENDAR')}
              accessibilityRole="tab"
              accessibilityLabel="Calendar view mode"
              testID="view-toggle-calendar"
            />
          </View>
        </View>
      </View>

      {/* Main Content */}
      {eventsLoading ? (
        <View>
          <EventCardSkeleton />
          <EventCardSkeleton />
        </View>
      ) : isEventsError ? (
        <View style={styles.errorContainer}>
          <StatusBadge status="Connection Error" type="error" />
          <Display style={styles.errorTitle}>Unable to load events</Display>
          <Body style={styles.errorSub}>
            {(eventsError as any)?.message || 'Check your internet connection and try again.'}
          </Body>
          <Button title="Retry" variant="secondary" onPress={() => refetchEvents()} />
        </View>
      ) : viewMode === 'CALENDAR' ? (
        <StudentCalendarView
          events={publishedEvents}
          registrations={registrations}
          userClubMemberships={userClubMemberships}
        />
      ) : ongoingEvents.length === 0 && upcomingEvents.length === 0 ? (
        <View style={styles.emptyContainer}>
          <View style={styles.emptyIconWrap}>
            <MaterialIcons name="event-busy" size={24} color={theme.colors.onSurfaceVariant} />
          </View>
          {scopeFilter === 'MY_EVENTS' ? (
            <>
              <Display style={styles.emptyTitle}>No registered events</Display>
              <Body style={styles.emptySub}>
                You haven’t registered for any upcoming events yet. Browse campus events to grab a pass.
              </Body>
              <Button
                title="Browse Events"
                variant="primary"
                onPress={() => setScopeFilter('ALL')}
                style={{ marginTop: 6 }}
              />
            </>
          ) : isFilterActive ? (
            <>
              <Display style={styles.emptyTitle}>No matching events</Display>
              <Body style={styles.emptySub}>
                No campus events matched your current search or category filters.
              </Body>
              <Button
                title="Reset Filters"
                variant="secondary"
                onPress={() => {
                  setSearchInput('');
                  setSelectedCategory('ALL');
                  setScopeFilter('ALL');
                }}
                style={{ marginTop: 6 }}
              />
            </>
          ) : (
            <>
              <Display style={styles.emptyTitle}>No upcoming sessions</Display>
              <Body style={styles.emptySub}>
                Check back soon for newly published campus events.
              </Body>
            </>
          )}
        </View>
      ) : (
        <View style={styles.eventsList}>
          {ongoingEvents.length > 0 && (
            <>
              <View style={styles.sectionHeader}>
                <Text style={styles.sectionTitle}>Live Now</Text>
                <Text style={styles.sectionCount}>{ongoingEvents.length} active</Text>
              </View>
              {ongoingEvents.map((event) => (
                <EventFeedRow
                  key={`ongoing-${event.id}`}
                  event={event}
                  userRegistrations={registrations}
                  userClubMemberships={userClubMemberships}
                  mode="ongoing"
                  onLiveStatus={handleLiveStatus}
                />
              ))}
            </>
          )}

          <View style={styles.sectionHeader}>
            <Text style={styles.sectionTitle}>Upcoming Events</Text>
            <Text style={styles.sectionCount}>{upcomingEvents.length} available</Text>
          </View>
          {upcomingEvents.map((event) => (
            <EventFeedRow
              key={`upcoming-${event.id}`}
              event={event}
              userRegistrations={registrations}
              userClubMemberships={userClubMemberships}
              mode="upcoming"
              onLiveStatus={handleLiveStatus}
            />
          ))}

          <View style={styles.footerContainer}>
            <Text style={styles.footerTitle}>Looking for past events?</Text>
            <Body style={styles.footerSub}>View archived events and results on the web portal.</Body>
          </View>
        </View>
      )}
    </MobileShell>
  );
}
