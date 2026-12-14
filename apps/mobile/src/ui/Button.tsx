import React, { useMemo } from 'react';
import { StyleSheet, ViewStyle, StyleProp, Text } from 'react-native';
import { useAppTheme } from '../store/theme-store';
import { ActivityIndicator } from './core/ActivityIndicator';
import { PressableScale } from './core/PressableScale';
import { haptics } from '../lib/haptics';

export interface ButtonProps {
  title: string;
  onPress: () => void;
  disabled?: boolean;
  loading?: boolean;
  variant?: 'primary' | 'secondary' | 'danger';
  accessibilityLabel?: string;
  accessibilityRole?: 'button' | 'link';
  style?: StyleProp<ViewStyle>;
  testID?: string;
}

export const Button = ({
  title,
  onPress,
  disabled,
  loading,
  variant = 'primary',
  accessibilityLabel,
  accessibilityRole = 'button',
  style,
  testID,
}: ButtonProps) => {
  const theme = useAppTheme();

  const styles = useMemo(
    () =>
      StyleSheet.create({
        base: {
          minHeight: 50,
          height: 50,
          flexDirection: 'row',
          justifyContent: 'center',
          alignItems: 'center',
          paddingHorizontal: theme.spacing.lg,
          paddingVertical: 12,
          borderWidth: 1,
          borderRadius: theme.borderRadius.md,
          gap: 8,
        },
        label: {
          fontFamily: theme.typography.interSemiBold,
          fontSize: 15,
          letterSpacing: 0.1,
          textAlign: 'center',
        },
        primary: {
          backgroundColor: theme.colors.primary,
          borderColor: theme.colors.primary,
        },
        primaryText: {
          color: theme.colors.onPrimary,
        },
        secondary: {
          backgroundColor: theme.colors.surfaceContainer,
          borderColor: theme.colors.outlineVariant,
        },
        secondaryText: {
          color: theme.colors.onSurface,
        },
        danger: {
          backgroundColor: theme.colors.errorContainer,
          borderColor: theme.colors.error,
        },
        dangerText: {
          color: theme.colors.error,
        },
        disabled: {
          backgroundColor: theme.colors.surfaceContainerHigh,
          borderColor: theme.colors.outlineVariant,
          opacity: 0.55,
        },
        disabledText: {
          color: theme.colors.outline,
        },
      }),
    [theme]
  );

  let containerStyle = styles.primary;
  let textStyle = styles.primaryText;

  if (variant === 'secondary') {
    containerStyle = styles.secondary;
    textStyle = styles.secondaryText;
  } else if (variant === 'danger') {
    containerStyle = styles.danger;
    textStyle = styles.dangerText;
  }

  const handlePress = () => {
    if (disabled || loading) return;
    void haptics.impactMedium();
    onPress();
  };

  return (
    <PressableScale
      onPress={handlePress}
      disabled={disabled || loading}
      accessibilityRole={accessibilityRole}
      accessibilityLabel={accessibilityLabel || title}
      accessibilityState={{ disabled: !!(disabled || loading), busy: !!loading }}
      testID={testID}
      style={[
        styles.base,
        containerStyle,
        (disabled || loading) && styles.disabled,
        style,
      ]}
    >
      {loading ? (
        <ActivityIndicator
          size="small"
          color={variant === 'primary' ? theme.colors.onPrimary : theme.colors.primaryFixed}
        />
      ) : (
        <Text style={[styles.label, textStyle, disabled && styles.disabledText]}>
          {title}
        </Text>
      )}
    </PressableScale>
  );
};
