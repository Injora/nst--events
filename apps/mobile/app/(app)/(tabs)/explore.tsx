import React, { useState, useMemo, useEffect, useCallback } from 'react';
import {
  View,
  StyleSheet,
  RefreshControl,
  ScrollView,
  TouchableOpacity,
  TextInput,
  Text,
} from 'react-native';
import { useRouter } from 'expo-router';
import { MaterialIcons } from '@expo/vector-icons';
import { useAppTheme } from '../../../src/store/theme-store';
import { useUserProfile } from '../../../src/hooks/use-user-profile';
import { useEvents } from '../../../src/hooks/use-events';
import { useMyRegistrations } from '../../../src/hooks/use-registration';
import { MobileShell } from '../../../src/ui/core/MobileShell';
import { EventFeedRow, formatCategoryLabel } from '../../../src/ui/EventFeedRow';
import { EventCardSkeleton } from '../../../src/ui/core/Skeleton';
import { Display, Body } from '../../../src/ui/core/Typography';
import { Button } from '../../../src/ui/Button';
import { StatusBadge } from '../../../src/ui/core/StatusBadge';
import { StudentCalendarView } from '../../../src/ui/StudentCalendarView';
import { FilterChip } from '../../../src/ui/FilterChip';
import { openProjectShowcase } from '../../../src/lib/project-showcase';
import { classifyAndSortHomeEvents } from '../../../src/lib/home-events';
import { EVENT_TYPES } from '@nst/shared';

const CATEGORIES = ['ALL', ...EVENT_TYPES.map((t) => t.value)] as const;

export default function ExploreScreen() {
  const router = useRouter();
  const theme = useAppTheme();
  const [refreshing, setRefreshing] = useState(false);
  const [liveEventIds, setLiveEventIds] = useState<Set<string>>(new Set());

  const [searchInput, setSearchInput] = useState('');
  const [debouncedQuery, setDebouncedQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState<string>('ALL');
  const [scopeFilter, setScopeFilter] = useState<'ALL' | 'MY_CLUBS'>('ALL');
  const [viewMode, setViewMode] = useState<'LIST' | 'CALENDAR'>('LIST');

  useEffect(() => {
    const handler = setTimeout(() => {
      setDebouncedQuery(searchInput.trim());
    }, 350);
    return () => clearTimeout(handler);
  }, [searchInput]);

  const handleLiveStatus = useCallback((eventId: string, isLive: boolean) => {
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

  const { data: profile, refetch: refetchProfile } = useUserProfile();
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
    await Promise.all([refetchProfile(), refetchEvents(), refetchRegs()]);
    setRefreshing(false);
  };

  const allEvents = eventsData?.pages.flatMap((page) => page.data) || [];
  const userClubMemberships = profile?.club_memberships || [];
  const userClubIds = useMemo(
    () => new Set(userClubMemberships.map((c) => c.club_id)),
    [userClubMemberships]
  );

  const publishedEvents = useMemo(() => {
    let list = allEvents.filter((e) => e.state === 'PUBLISHED');
    if (scopeFilter === 'MY_CLUBS') {
      list = list.filter((e) => {
        const clubs = e.eventClubs || [];
        return clubs.some((ec) => userClubIds.has(ec.clubId));
      });
    }
    return list;
  }, [allEvents, scopeFilter, userClubIds]);

  const { ongoingEvents, upcomingEvents } = useMemo(() => {
    return classifyAndSortHomeEvents(publishedEvents, new Date(), liveEventIds);
  }, [publishedEvents, liveEventIds]);

  const isFilterActive =
    debouncedQuery.length > 0 || selectedCategory !== 'ALL' || scopeFilter === 'MY_CLUBS';

  const styles = useMemo(
    () =>
      StyleSheet.create({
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
        directoryShortcutsBar: {
          flexDirection: 'row',
          flexWrap: 'wrap',
          gap: 8,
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
      }),
    [theme]
  );

  return (
    <MobileShell
      title="Explore"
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
      {/* Search and Category Filters */}
      <View style={styles.filterContainer}>
        <View style={styles.searchRow}>
          <MaterialIcons name="search" size={20} color={theme.colors.onSurfaceVariant} />
          <TextInput
            style={styles.searchInput}
            placeholder="Search events, clubs, venues..."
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

        {/* Scope and View Mode Controls */}
        <View style={styles.controlsBar}>
          <View style={styles.segmentGroup} accessibilityRole="tablist">
            <FilterChip
              label="All Events"
              variant="segment"
              selected={scopeFilter === 'ALL'}
              onPress={() => setScopeFilter('ALL')}
              accessibilityRole="tab"
              accessibilityLabel="Show all events"
              testID="tab-all-events"
            />
            <FilterChip
              label="My Clubs"
              variant="segment"
              selected={scopeFilter === 'MY_CLUBS'}
              onPress={() => setScopeFilter('MY_CLUBS')}
              accessibilityRole="tab"
              accessibilityLabel="Show my clubs events"
              testID="tab-my-clubs"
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

      {/* Campus Ecosystem Shortcuts */}
      <View style={styles.directoryShortcutsBar}>
        <FilterChip
          label="Clubs"
          variant="shortcut"
          onPress={() => router.push('/(app)/clubs')}
          accessibilityRole="button"
          accessibilityLabel="Campus clubs directory"
          testID="shortcut-clubs"
        />
        <FilterChip
          label="Students"
          variant="shortcut"
          onPress={() => router.push('/(app)/students')}
          accessibilityRole="button"
          accessibilityLabel="Student directory"
          testID="shortcut-directory"
        />
        <FilterChip
          label="Projects ↗"
          variant="shortcut"
          onPress={() => openProjectShowcase()}
          accessibilityRole="button"
          accessibilityLabel="Open project showcase"
          testID="shortcut-projects"
        />
      </View>

      {/* Content Feed */}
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
            <MaterialIcons name="search-off" size={24} color={theme.colors.onSurfaceVariant} />
          </View>
          {isFilterActive ? (
            <>
              <Display style={styles.emptyTitle}>No matching events</Display>
              <Body style={styles.emptySub}>
                No campus events matched your current search or filters.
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
              <Display style={styles.emptyTitle}>No events published</Display>
              <Body style={styles.emptySub}>Check back soon for upcoming campus events.</Body>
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
                  key={`explore-ongoing-${event.id}`}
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
              key={`explore-upcoming-${event.id}`}
              event={event}
              userRegistrations={registrations}
              userClubMemberships={userClubMemberships}
              mode="upcoming"
              onLiveStatus={handleLiveStatus}
            />
          ))}
        </View>
      )}
    </MobileShell>
  );
}
