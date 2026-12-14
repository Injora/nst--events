import React, { useMemo } from 'react';
import { View, StyleSheet, ViewStyle, Image, Text } from 'react-native';
import { MaterialIcons } from '@expo/vector-icons';
import { Title, Body } from './Typography';
import { PressableScale } from './PressableScale';
import { useAppTheme } from '../../store/theme-store';

interface EventCardProps {
  title: string;
  location: string;
  date: string;
  time: string;
  statusText?: string;
  statusColor?: string;
  category?: string;
  onPress: () => void;
  style?: ViewStyle;
  bannerUrl?: string;
}

export function EventCard({
  title,
  location,
  date,
  time,
  statusText,
  statusColor,
  category,
  onPress,
  style,
  bannerUrl,
}: EventCardProps) {
  const theme = useAppTheme();

  const styles = useMemo(
    () =>
      StyleSheet.create({
        card: {
          backgroundColor: theme.colors.surfaceContainerLow,
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          borderRadius: theme.borderRadius.lg,
          overflow: 'hidden',
          marginBottom: theme.spacing.md,
        },
        bannerWrap: {
          position: 'relative',
          width: '100%',
          height: 148,
          backgroundColor: theme.colors.surfaceContainerHigh,
        },
        banner: {
          width: '100%',
          height: '100%',
        },
        bannerOverlay: {
          position: 'absolute',
          top: 0,
          right: 0,
          bottom: 0,
          left: 0,
          backgroundColor: 'rgba(7, 9, 14, 0.22)',
        },
        floatingTopRow: {
          position: 'absolute',
          top: 10,
          left: 10,
          right: 10,
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'center',
        },
        body: {
          padding: theme.spacing.base,
          gap: 10,
        },
        pillRow: {
          flexDirection: 'row',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 8,
        },
        categoryPill: {
          paddingHorizontal: 10,
          paddingVertical: 4,
          borderRadius: theme.borderRadius.full,
          backgroundColor: theme.colors.surfaceContainerHigh,
        },
        categoryText: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 11,
          color: theme.colors.onSurfaceVariant,
          textTransform: 'capitalize',
        },
        statusPill: {
          paddingHorizontal: 10,
          paddingVertical: 4,
          borderRadius: theme.borderRadius.full,
          backgroundColor: theme.colors.primaryContainer,
          borderWidth: 1,
          borderColor: statusColor || theme.colors.primaryFixed,
        },
        statusPillFloating: {
          flexDirection: 'row',
          alignItems: 'center',
          gap: 6,
          paddingHorizontal: 10,
          paddingVertical: 4,
          borderRadius: theme.borderRadius.full,
          backgroundColor: 'rgba(7, 9, 14, 0.82)',
          borderWidth: 1,
          borderColor: 'rgba(255, 255, 255, 0.16)',
        },
        statusFloatingDot: {
          width: 6,
          height: 6,
          borderRadius: 3,
          backgroundColor: statusColor || theme.colors.primaryFixed,
        },
        statusLabel: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 11,
          color: statusColor || theme.colors.primaryFixed,
        },
        statusLabelFloating: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 11,
          color: '#F8FAFC',
        },
        title: {
          fontSize: 17,
          lineHeight: 23,
        },
        metaList: {
          gap: 6,
          marginTop: 2,
        },
        metaRow: {
          flexDirection: 'row',
          alignItems: 'center',
          gap: 6,
        },
        metaText: {
          fontFamily: theme.typography.interRegular,
          fontSize: 13,
          color: theme.colors.onSurfaceVariant,
          flex: 1,
        },
      }),
    [theme, statusColor]
  );

  const cleanStatus = statusText?.replace(/^\[|\]$/g, '').trim();

  return (
    <PressableScale style={[styles.card, style]} onPress={onPress} withHaptic>
      {bannerUrl ? (
        <View style={styles.bannerWrap}>
          <Image source={{ uri: bannerUrl }} style={styles.banner} resizeMode="cover" />
          <View style={styles.bannerOverlay} />
          <View style={styles.floatingTopRow}>
            {category ? (
              <View style={styles.categoryPill}>
                <Text style={styles.categoryText}>{category.toLowerCase()}</Text>
              </View>
            ) : (
              <View />
            )}
            {cleanStatus ? (
              <View style={styles.statusPillFloating}>
                <View style={styles.statusFloatingDot} />
                <Text style={styles.statusLabelFloating}>{cleanStatus}</Text>
              </View>
            ) : null}
          </View>
        </View>
      ) : null}

      <View style={styles.body}>
        {!bannerUrl && (category || cleanStatus) ? (
          <View style={styles.pillRow}>
            {category ? (
              <View style={styles.categoryPill}>
                <Text style={styles.categoryText}>{category.toLowerCase()}</Text>
              </View>
            ) : (
              <View />
            )}
            {cleanStatus ? (
              <View style={styles.statusPill}>
                <Text style={styles.statusLabel}>{cleanStatus}</Text>
              </View>
            ) : null}
          </View>
        ) : null}

        <Title style={styles.title} numberOfLines={2}>
          {title}
        </Title>

        <View style={styles.metaList}>
          <View style={styles.metaRow}>
            <MaterialIcons name="event" size={15} color={theme.colors.primaryFixed} />
            <Text style={styles.metaText} numberOfLines={1}>
              {date} · {time}
            </Text>
          </View>
          <View style={styles.metaRow}>
            <MaterialIcons name="place" size={15} color={theme.colors.onSurfaceVariant} />
            <Body style={styles.metaText} numberOfLines={1}>
              {location}
            </Body>
          </View>
        </View>
      </View>
    </PressableScale>
  );
}

interface ActiveAttendanceCardProps {
  title: string;
  location: string;
  date: string;
  time: string;
  status: 'SCAN_QR' | 'ATTENDANCE_MARKED';
  onPressAction: () => void;
  onPressCard: () => void;
  bannerUrl?: string;
}

export function ActiveAttendanceCard({
  title,
  location,
  date,
  time,
  status,
  onPressAction,
  onPressCard,
  bannerUrl,
}: ActiveAttendanceCardProps) {
  const theme = useAppTheme();

  const styles = useMemo(
    () =>
      StyleSheet.create({
        container: {
          backgroundColor: theme.colors.surfaceContainerLow,
          borderWidth: 1.5,
          borderColor: theme.colors.primary,
          borderRadius: theme.borderRadius.lg,
          overflow: 'hidden',
          marginBottom: theme.spacing.base,
        },
        banner: {
          width: '100%',
          height: 136,
          backgroundColor: theme.colors.surfaceContainerHigh,
        },
        body: {
          padding: theme.spacing.base,
          gap: 10,
        },
        headerRow: {
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'center',
          gap: theme.spacing.sm,
        },
        livePill: {
          flexDirection: 'row',
          alignItems: 'center',
          gap: 6,
          paddingHorizontal: 10,
          paddingVertical: 4,
          borderRadius: theme.borderRadius.full,
          backgroundColor: theme.colors.errorContainer,
        },
        liveDot: {
          width: 7,
          height: 7,
          borderRadius: 4,
          backgroundColor: theme.colors.error,
        },
        liveText: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 11,
          color: theme.colors.error,
        },
        dateTime: {
          fontFamily: theme.typography.interMedium,
          fontSize: 12,
          color: theme.colors.onSurfaceVariant,
        },
        title: {
          fontSize: 18,
          lineHeight: 24,
        },
        metaRow: {
          flexDirection: 'row',
          alignItems: 'center',
          gap: 6,
        },
        location: {
          color: theme.colors.onSurfaceVariant,
          fontSize: 13,
          flex: 1,
        },
        actionBtn: {
          marginTop: 4,
          backgroundColor:
            status === 'ATTENDANCE_MARKED'
              ? theme.colors.successContainer
              : theme.colors.primary,
          borderRadius: theme.borderRadius.md,
          paddingVertical: 13,
          paddingHorizontal: 16,
          flexDirection: 'row',
          alignItems: 'center',
          justifyContent: 'center',
          gap: 8,
          borderWidth: status === 'ATTENDANCE_MARKED' ? 1 : 0,
          borderColor: theme.colors.success,
          minHeight: 48,
        },
        actionText: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 14,
          color:
            status === 'ATTENDANCE_MARKED'
              ? theme.colors.onSuccessContainer
              : theme.colors.onPrimary,
        },
      }),
    [theme, status]
  );

  return (
    <PressableScale style={styles.container} onPress={onPressCard} withHaptic>
      {bannerUrl ? (
        <Image source={{ uri: bannerUrl }} style={styles.banner} resizeMode="cover" />
      ) : null}
      <View style={styles.body}>
        <View style={styles.headerRow}>
          <View style={styles.livePill}>
            <View style={styles.liveDot} />
            <Text style={styles.liveText}>Live Now</Text>
          </View>
          <Text style={styles.dateTime}>
            {date} · {time}
          </Text>
        </View>

        <Title style={styles.title} numberOfLines={2}>
          {title}
        </Title>

        <View style={styles.metaRow}>
          <MaterialIcons name="place" size={15} color={theme.colors.onSurfaceVariant} />
          <Body style={styles.location} numberOfLines={1}>
            {location}
          </Body>
        </View>

        <PressableScale
          style={styles.actionBtn}
          onPress={status === 'SCAN_QR' ? onPressAction : undefined}
          disabled={status === 'ATTENDANCE_MARKED'}
          withHaptic
        >
          <MaterialIcons
            name={status === 'SCAN_QR' ? 'qr-code-scanner' : 'check-circle'}
            size={18}
            color={
              status === 'ATTENDANCE_MARKED'
                ? theme.colors.onSuccessContainer
                : theme.colors.onPrimary
            }
          />
          <Text style={styles.actionText}>
            {status === 'SCAN_QR' ? 'Scan QR to Check In' : 'Attendance Marked'}
          </Text>
        </PressableScale>
      </View>
    </PressableScale>
  );
}

export interface MatrixCardProps {
  children: React.ReactNode;
  style?: ViewStyle;
}

export function MatrixCard({ children, style }: MatrixCardProps) {
  const theme = useAppTheme();
  return (
    <View
      style={[
        {
          backgroundColor: theme.colors.surfaceContainerLow,
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          borderRadius: theme.borderRadius.lg,
        },
        style,
      ]}
    >
      {children}
    </View>
  );
}

export interface LedgerRowProps {
  label: string;
  value: React.ReactNode;
  isLast?: boolean;
  valueColor?: string;
  style?: ViewStyle;
}

export function LedgerRow({ label, value, isLast = false, valueColor, style }: LedgerRowProps) {
  const theme = useAppTheme();
  return (
    <View
      style={[
        {
          paddingVertical: theme.spacing.md,
          paddingHorizontal: theme.spacing.base,
          borderBottomWidth: isLast ? 0 : 1,
          borderBottomColor: theme.colors.outlineVariant,
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'center',
        },
        style,
      ]}
    >
      <Text
        style={{
          fontFamily: theme.typography.interMedium,
          fontSize: 13,
          color: theme.colors.onSurfaceVariant,
        }}
      >
        {label}
      </Text>
      {typeof value === 'string' ? (
        <Text
          style={{
            fontFamily: theme.typography.interSemiBold,
            fontSize: 13,
            color: valueColor || theme.colors.onSurface,
          }}
        >
          {value}
        </Text>
      ) : (
        value
      )}
    </View>
  );
}
