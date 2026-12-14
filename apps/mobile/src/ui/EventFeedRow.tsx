import React, { useEffect } from 'react';
import { useRouter } from 'expo-router';
import { useAppTheme } from '../store/theme-store';
import { useEventSessions, EventResponse } from '../hooks/use-events';
import { MyRegistrationItem } from '../hooks/use-registration';
import { useAttendanceHistory } from '../hooks/use-attendance-history';
import { EventCard, ActiveAttendanceCard } from './core/Cards';
import {
  findActiveAttendanceSession,
  isSessionAttendancePresent,
  isEventCurrentlyLive,
} from '../lib/home-events';

export function formatCategoryLabel(cat: string) {
  if (cat === 'ALL') return 'All';
  return cat
    .toLowerCase()
    .replace(/_/g, ' ')
    .replace(/\b\w/g, (c) => c.toUpperCase());
}

export interface EventFeedRowProps {
  event: EventResponse;
  userRegistrations: MyRegistrationItem[];
  userClubMemberships: Array<{ club_id: string; role: string }>;
  mode?: 'all' | 'ongoing' | 'upcoming';
  onLiveStatus?: (eventId: string, isLive: boolean) => void;
}

/**
 * Shared event card row for Home and Explore tabs.
 * Handles active attendance session detection and registration status badges.
 */
export function EventFeedRow({
  event,
  userRegistrations,
  userClubMemberships,
  mode = 'all',
  onLiveStatus,
}: EventFeedRowProps) {
  const router = useRouter();
  const theme = useAppTheme();

  const userReg = userRegistrations.find((r) => r.eventId === event.id);
  const regStatus = userReg?.registrationStatus || 'NOT_REGISTERED';
  const isRegistered = regStatus === 'REGISTERED';
  const isWaitlisted = regStatus === 'WAITLISTED';

  const shouldFetchDetails = mode === 'ongoing' || mode === 'all';
  const { data: sessions, isLoading: sessionsLoading } = useEventSessions(event.id, {
    enabled: shouldFetchDetails,
  });
  const { data: attendanceHistory, isLoading: historyLoading } = useAttendanceHistory(event.id, {
    enabled: shouldFetchDetails && isRegistered,
  });

  const primaryClubId = event.eventClubs?.find((ec) => ec.isPrimary)?.clubId;
  const isPrimaryClubAdmin = userClubMemberships.some(
    (cm) => (cm.role === 'CLUB_ADMIN' || cm.role === 'CORE_MEMBER') && cm.club_id === primaryClubId
  );

  const now = new Date();
  const activeSession = findActiveAttendanceSession(
    sessions,
    (event as any)?.attendanceSessions,
    now
  );

  const hasAttendanceForActiveSession = isSessionAttendancePresent(
    activeSession?.id,
    attendanceHistory?.pages,
    event.id
  );

  const isSessionActive = !!activeSession;
  const isLocked =
    (event.lock_state ?? (event.isLocked ? 'MANUALLY_LOCKED' : 'UNLOCKED')) !== 'UNLOCKED';
  const canScan =
    isSessionActive && isRegistered && !isPrimaryClubAdmin && !hasAttendanceForActiveSession && !isLocked;

  const dateStr = new Date(event.startTime).toLocaleDateString([], {
    month: 'short',
    day: 'numeric',
  });
  const timeStr = new Date(event.startTime).toLocaleTimeString([], {
    hour: '2-digit',
    minute: '2-digit',
  });

  const isLive = isSessionActive || isEventCurrentlyLive(event, now);
  const bannerUrl = event.metadata?.banner_url as string | undefined;

  useEffect(() => {
    if (onLiveStatus && shouldFetchDetails && !sessionsLoading && !historyLoading) {
      onLiveStatus(event.id, isLive);
    }
  }, [event.id, isLive, onLiveStatus, sessionsLoading, historyLoading, shouldFetchDetails]);

  if (mode === 'ongoing') {
    if (canScan || (isSessionActive && isRegistered && hasAttendanceForActiveSession)) {
      return (
        <ActiveAttendanceCard
          title={event.title}
          location={event.locationName || 'Campus Venue'}
          date={dateStr}
          time={timeStr}
          status={hasAttendanceForActiveSession ? 'ATTENDANCE_MARKED' : 'SCAN_QR'}
          bannerUrl={bannerUrl}
          onPressAction={() => router.push(`/(app)/events/${event.id}/scan`)}
          onPressCard={() => router.push(`/(app)/events/${event.id}`)}
        />
      );
    }

    let statusText = 'Live';
    let statusColor = theme.colors.error;

    if (isPrimaryClubAdmin) {
      statusText = 'Live · Organizer';
      statusColor = theme.colors.secondary;
    } else if (isRegistered) {
      statusText = 'Live · Registered';
      statusColor = theme.colors.primaryFixed;
    } else if (isWaitlisted) {
      statusText = 'Live · Waitlisted';
      statusColor = theme.colors.warning;
    }

    return (
      <EventCard
        title={event.title}
        location={event.locationName || 'Campus Venue'}
        date={dateStr}
        time={timeStr}
        category={event.eventType}
        statusText={statusText}
        statusColor={statusColor}
        bannerUrl={bannerUrl}
        onPress={() => router.push(`/(app)/events/${event.id}`)}
      />
    );
  }

  let statusText = 'Open';
  let statusColor = theme.colors.primaryFixed;

  if (isPrimaryClubAdmin) {
    statusText = 'Organizer';
    statusColor = theme.colors.secondary;
  } else if (isRegistered) {
    statusText = 'Registered';
    statusColor = theme.colors.success;
  } else if (isWaitlisted) {
    statusText = 'Waitlisted';
    statusColor = theme.colors.warning;
  }

  return (
    <EventCard
      title={event.title}
      location={event.locationName || 'Campus Venue'}
      date={dateStr}
      time={timeStr}
      category={event.eventType}
      statusText={statusText}
      statusColor={statusColor}
      bannerUrl={bannerUrl}
      onPress={() => router.push(`/(app)/events/${event.id}`)}
    />
  );
}

