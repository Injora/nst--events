import React, { useMemo } from 'react';
import { View, StyleSheet, StatusBar, TouchableOpacity, ScrollView, Text } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useRouter } from 'expo-router';
import { MaterialIcons } from '@expo/vector-icons';
import { useAppTheme } from '../../store/theme-store';
import { useNotificationInbox } from '../../hooks/use-notification-inbox';

interface MobileShellProps {
  children: React.ReactNode;
  title: string;
  showBackButton?: boolean;
  onBackPress?: () => void;
  scrollable?: boolean;
  refreshControl?: React.ReactElement<any>;
  showNotificationBell?: boolean;
  rightAction?: React.ReactNode;
  contentContainerStyle?: any;
}

export function MobileShell({
  children,
  title,
  showBackButton = false,
  onBackPress,
  scrollable = true,
  refreshControl,
  showNotificationBell = true,
  rightAction,
  contentContainerStyle: customContentStyle,
}: MobileShellProps) {
  const insets = useSafeAreaInsets();
  const router = useRouter();
  const theme = useAppTheme();
  const { unreadCount } = useNotificationInbox();

  const handleBack = () => {
    if (onBackPress) {
      onBackPress();
    } else if (router.canGoBack()) {
      router.back();
    }
  };

  const isNotificationsScreen = title.toUpperCase() === 'NOTIFICATIONS';

  const formatHeaderTitle = (raw: string) => {
    const trimmed = raw.trim();
    if (!trimmed) return '';
    return trimmed
      .toLowerCase()
      .replace(/\b\w/g, (c) => c.toUpperCase())
      .replace(/\b(Qr|Nst)\b/g, (m) => m.toUpperCase());
  };

  const styles = useMemo(
    () =>
      StyleSheet.create({
        safeArea: {
          flex: 1,
          backgroundColor: theme.colors.surface,
        },
        header: {
          paddingVertical: 10,
          paddingHorizontal: theme.spacing.base,
          flexDirection: 'row',
          alignItems: 'center',
          borderBottomWidth: 1,
          borderBottomColor: theme.colors.borderHairline,
          backgroundColor: theme.colors.surface,
          zIndex: 10,
          minHeight: 56,
        },
        backBtn: {
          minWidth: 48,
          minHeight: 48,
          borderRadius: theme.borderRadius.full,
          backgroundColor: theme.colors.surfaceContainerLow,
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          alignItems: 'center',
          justifyContent: 'center',
          marginRight: theme.spacing.md,
        },
        titleContainer: {
          flex: 1,
          flexDirection: 'row',
          alignItems: 'center',
          gap: 8,
        },
        brandDot: {
          width: 8,
          height: 8,
          borderRadius: 4,
          backgroundColor: theme.colors.primary,
        },
        brandTitle: {
          fontFamily: theme.typography.syneBold,
          fontSize: 18,
          color: theme.colors.onSurface,
          letterSpacing: -0.3,
        },
        notifBtn: {
          minWidth: 44,
          minHeight: 36,
          width: 44,
          height: 44,
          borderRadius: theme.borderRadius.full,
          justifyContent: 'center',
          alignItems: 'center',
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          backgroundColor: theme.colors.surfaceContainerLow,
          position: 'relative',
        },
        notifBtnActive: {
          borderColor: theme.colors.primary,
          backgroundColor: theme.colors.primaryContainer,
        },
        badgePill: {
          position: 'absolute',
          top: -4,
          right: -4,
          minWidth: 18,
          height: 18,
          borderRadius: 9,
          paddingHorizontal: 5,
          backgroundColor: theme.colors.primary,
          alignItems: 'center',
          justifyContent: 'center',
          borderWidth: 2,
          borderColor: theme.colors.surface,
        },
        badgeText: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 10,
          color: theme.colors.onPrimary,
          lineHeight: 12,
        },
        container: {
          flex: 1,
        },
        content: {
          padding: theme.spacing.base,
          gap: theme.spacing.lg,
        },
      }),
    [theme]
  );

  const contentStyle = [
    styles.content,
    { paddingBottom: Math.max(insets.bottom, 12) + 80 },
    customContentStyle,
  ];

  return (
    <View style={[styles.safeArea, { paddingTop: Math.max(insets.top, 8) }]}>
      <StatusBar
        barStyle={theme.mode === 'light' ? 'dark-content' : 'light-content'}
        backgroundColor="transparent"
        translucent
      />

      <View style={styles.header}>
        {showBackButton ? (
          <TouchableOpacity
            onPress={handleBack}
            style={styles.backBtn}
            activeOpacity={0.75}
            hitSlop={{ top: 8, bottom: 8, left: 8, right: 8 }}
            accessibilityRole="button"
            accessibilityLabel="Go back"
          >
            <MaterialIcons name="arrow-back" size={20} color={theme.colors.onSurface} />
          </TouchableOpacity>
        ) : null}

        <View style={styles.titleContainer}>
          {!showBackButton ? <View style={styles.brandDot} /> : null}
          <Text style={styles.brandTitle} numberOfLines={1}>
            {formatHeaderTitle(title)}
          </Text>
        </View>

        {rightAction ? (
          rightAction
        ) : showNotificationBell && !isNotificationsScreen ? (
          <TouchableOpacity
            onPress={() => router.push('/(app)/notifications')}
            style={[styles.notifBtn, unreadCount > 0 && styles.notifBtnActive]}
            activeOpacity={0.75}
            hitSlop={{ top: 8, bottom: 8, left: 8, right: 8 }}
            accessibilityRole="button"
            accessibilityLabel={
              unreadCount > 0
                ? `Notifications inbox, ${unreadCount} unread`
                : 'Notifications inbox'
            }
          >
            <MaterialIcons
              name={unreadCount > 0 ? 'notifications-active' : 'notifications-none'}
              size={20}
              color={unreadCount > 0 ? theme.colors.primaryFixed : theme.colors.onSurfaceVariant}
            />
            {unreadCount > 0 ? (
              <View style={styles.badgePill}>
                <Text style={styles.badgeText}>
                  {unreadCount > 99 ? '99+' : String(unreadCount)}
                </Text>
              </View>
            ) : null}
          </TouchableOpacity>
        ) : null}
      </View>

      {scrollable ? (
        <ScrollView
          style={styles.container}
          contentContainerStyle={contentStyle}
          showsVerticalScrollIndicator={false}
          keyboardShouldPersistTaps="handled"
          refreshControl={refreshControl}
        >
          {children}
        </ScrollView>
      ) : (
        <View style={[styles.container, customContentStyle]}>{children}</View>
      )}
    </View>
  );
}
