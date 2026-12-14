import React, { useMemo } from 'react';
import {
  TouchableOpacity,
  StyleSheet,
  ViewStyle,
  TextStyle,
  StyleProp,
  Insets,
  Text,
} from 'react-native';
import { useAppTheme } from '../store/theme-store';

export interface FilterChipProps {
  label: string;
  onPress: () => void;
  selected?: boolean;
  disabled?: boolean;
  variant?: 'filter' | 'shortcut' | 'segment';
  accessibilityRole?: 'button' | 'tab' | 'checkbox' | 'radio';
  accessibilityLabel?: string;
  testID?: string;
  style?: StyleProp<ViewStyle>;
  textStyle?: StyleProp<TextStyle>;
  hitSlop?: Insets;
}

const DEFAULT_HIT_SLOP: Insets = {
  top: 12,
  bottom: 12,
  left: 8,
  right: 8,
};

export const FilterChip: React.FC<FilterChipProps> = ({
  label,
  onPress,
  selected = false,
  disabled = false,
  variant = 'filter',
  accessibilityRole = 'button',
  accessibilityLabel,
  testID,
  style,
  textStyle,
  hitSlop = DEFAULT_HIT_SLOP,
}) => {
  const theme = useAppTheme();

  const styles = useMemo(
    () =>
      StyleSheet.create({
        filterBase: {
          paddingVertical: 8,
          paddingHorizontal: 14,
          borderWidth: 1,
          borderColor: theme.colors.outlineVariant,
          backgroundColor: theme.colors.surfaceContainerLow,
          borderRadius: theme.borderRadius.full,
          alignItems: 'center',
          justifyContent: 'center',
          minHeight: 36,
        },
        filterActive: {
          borderColor: theme.colors.primary,
          backgroundColor: theme.colors.primary,
        },
        filterText: {
          fontSize: 13,
          color: theme.colors.onSurfaceVariant,
          fontFamily: theme.typography.interSemiBold,
        },
        filterTextActive: {
          color: theme.colors.onPrimary,
        },

        shortcutBase: {
          paddingVertical: 8,
          paddingHorizontal: 14,
          borderWidth: 1,
          borderColor: theme.colors.borderHairline,
          backgroundColor: theme.colors.surfaceContainerLow,
          borderRadius: theme.borderRadius.full,
          alignItems: 'center',
          justifyContent: 'center',
          minHeight: 36,
        },
        shortcutText: {
          fontSize: 13,
          fontFamily: theme.typography.interSemiBold,
          color: theme.colors.primaryFixed,
        },

        segmentBase: {
          paddingVertical: 8,
          paddingHorizontal: 14,
          borderRadius: theme.borderRadius.sm,
          alignItems: 'center',
          justifyContent: 'center',
          minHeight: 36,
        },
        segmentActive: {
          backgroundColor: theme.colors.primary,
        },
        segmentText: {
          fontSize: 13,
          color: theme.colors.onSurfaceVariant,
          fontFamily: theme.typography.interSemiBold,
        },
        segmentTextActive: {
          color: theme.colors.onPrimary,
        },

        disabled: {
          opacity: 0.4,
        },
      }),
    [theme]
  );

  const isFilter = variant === 'filter';
  const isShortcut = variant === 'shortcut';
  const isSegment = variant === 'segment';

  const containerStyle = [
    isFilter && styles.filterBase,
    isFilter && selected && styles.filterActive,
    isShortcut && styles.shortcutBase,
    isSegment && styles.segmentBase,
    isSegment && selected && styles.segmentActive,
    disabled && styles.disabled,
    style,
  ];

  const labelStyle = [
    isFilter && styles.filterText,
    isFilter && selected && styles.filterTextActive,
    isShortcut && styles.shortcutText,
    isSegment && styles.segmentText,
    isSegment && selected && styles.segmentTextActive,
    textStyle,
  ];

  return (
    <TouchableOpacity
      onPress={onPress}
      disabled={disabled}
      activeOpacity={0.75}
      hitSlop={hitSlop}
      accessibilityRole={accessibilityRole}
      accessibilityLabel={accessibilityLabel || label.replace(/[\[\]]/g, '').trim()}
      accessibilityState={{ selected, disabled }}
      testID={testID}
      style={containerStyle}
    >
      <Text style={labelStyle} numberOfLines={1}>
        {label}
      </Text>
    </TouchableOpacity>
  );
};
