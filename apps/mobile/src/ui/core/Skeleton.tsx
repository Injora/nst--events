import React, { useEffect, useRef } from 'react';
import { AccessibilityInfo, Animated, StyleProp, StyleSheet, View, ViewStyle } from 'react-native';
import { useAppTheme } from '../../store/theme-store';

interface SkeletonBoxProps {
  width?: number | `${number}%`;
  height: number;
  borderRadius?: number;
  style?: StyleProp<ViewStyle>;
}

/**
 * Subtle pulsing placeholder block matching the active theme surface.
 * Respects OS reduced-motion preference.
 */
export function SkeletonBox({
  width = '100%',
  height,
  borderRadius,
  style,
}: SkeletonBoxProps) {
  const theme = useAppTheme();
  const opacity = useRef(new Animated.Value(0.6)).current;

  useEffect(() => {
    let mounted = true;
    let loop: Animated.CompositeAnimation | null = null;

    AccessibilityInfo.isReduceMotionEnabled()
      .then((enabled) => {
        if (!mounted || enabled) return;
        loop = Animated.loop(
          Animated.sequence([
            Animated.timing(opacity, {
              toValue: 0.85,
              duration: 750,
              useNativeDriver: true,
            }),
            Animated.timing(opacity, {
              toValue: 0.45,
              duration: 750,
              useNativeDriver: true,
            }),
          ])
        );
        loop.start();
      })
      .catch(() => {});

    return () => {
      mounted = false;
      loop?.stop();
    };
  }, [opacity]);

  return (
    <Animated.View
      style={[
        {
          width,
          height,
          borderRadius: borderRadius ?? theme.borderRadius.sm,
          backgroundColor: theme.colors.surfaceContainerHigh,
          opacity,
        },
        style,
      ]}
    />
  );
}

/**
 * Card-shaped skeleton matching EventCard geometry.
 */
export function EventCardSkeleton() {
  const theme = useAppTheme();
  return (
    <View
      style={[
        styles.card,
        {
          backgroundColor: theme.colors.surfaceContainerLow,
          borderColor: theme.colors.outlineVariant,
          borderRadius: theme.borderRadius.lg,
        },
      ]}
    >
      <SkeletonBox height={132} borderRadius={theme.borderRadius.md} />
      <View style={styles.body}>
        <SkeletonBox width="35%" height={18} borderRadius={theme.borderRadius.full} />
        <SkeletonBox width="85%" height={20} borderRadius={theme.borderRadius.xs} />
        <SkeletonBox width="60%" height={14} borderRadius={theme.borderRadius.xs} />
        <View style={styles.footer}>
          <SkeletonBox width="40%" height={14} borderRadius={theme.borderRadius.xs} />
          <SkeletonBox width="24%" height={20} borderRadius={theme.borderRadius.full} />
        </View>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  card: {
    borderWidth: 1,
    padding: 12,
    marginBottom: 12,
    gap: 12,
  },
  body: {
    gap: 8,
    paddingHorizontal: 4,
    paddingBottom: 4,
  },
  footer: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginTop: 4,
  },
});
