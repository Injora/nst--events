import React, { useMemo } from 'react';
import { View, StyleSheet, Text } from 'react-native';
import { useAppTheme } from '../../store/theme-store';

interface StatusBadgeProps {
  status: string;
  type?: 'default' | 'success' | 'warning' | 'error' | 'info';
}

export function StatusBadge({ status, type = 'default' }: StatusBadgeProps) {
  const theme = useAppTheme();

  const styles = useMemo(
    () =>
      StyleSheet.create({
        badge: {
          paddingHorizontal: 10,
          paddingVertical: 4,
          borderRadius: theme.borderRadius.full,
          borderWidth: 1,
          alignSelf: 'flex-start',
        },
        text: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 11,
          letterSpacing: 0.3,
        },

        defaultContainer: {
          backgroundColor: theme.colors.surfaceContainerHigh,
          borderColor: theme.colors.outlineVariant,
        },
        defaultText: {
          color: theme.colors.onSurfaceVariant,
        },

        successContainer: {
          backgroundColor: theme.colors.successContainer,
          borderColor: theme.colors.success,
        },
        successText: {
          color: theme.colors.onSuccessContainer,
        },

        warningContainer: {
          backgroundColor: theme.colors.warningContainer,
          borderColor: theme.colors.warning,
        },
        warningText: {
          color: theme.colors.onWarningContainer,
        },

        errorContainer: {
          backgroundColor: theme.colors.errorContainer,
          borderColor: theme.colors.error,
        },
        errorText: {
          color: theme.colors.onErrorContainer,
        },

        infoContainer: {
          backgroundColor: theme.colors.primaryContainer,
          borderColor: theme.colors.primary,
        },
        infoText: {
          color: theme.colors.onPrimaryContainer,
        },
      }),
    [theme]
  );

  let containerStyle = styles.defaultContainer;
  let textStyle = styles.defaultText;

  switch (type) {
    case 'success':
      containerStyle = styles.successContainer;
      textStyle = styles.successText;
      break;
    case 'warning':
      containerStyle = styles.warningContainer;
      textStyle = styles.warningText;
      break;
    case 'error':
      containerStyle = styles.errorContainer;
      textStyle = styles.errorText;
      break;
    case 'info':
      containerStyle = styles.infoContainer;
      textStyle = styles.infoText;
      break;
  }

  const cleanStatus = status.replace(/^\[|\]$/g, '').trim();

  return (
    <View style={[styles.badge, containerStyle]}>
      <Text style={[styles.text, textStyle]}>{cleanStatus}</Text>
    </View>
  );
}
