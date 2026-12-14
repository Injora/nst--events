import React, { useEffect, useRef } from 'react';
import {
  AccessibilityInfo,
  Animated,
  Pressable,
  PressableProps,
  StyleProp,
  ViewStyle,
} from 'react-native';
import { haptics } from '../../lib/haptics';

export interface PressableScaleProps extends Omit<PressableProps, 'style'> {
  children: React.ReactNode;
  style?: StyleProp<ViewStyle>;
  scaleTo?: number;
  withHaptic?: boolean;
}

/**
 * Tactile pressable wrapper with spring scale feedback and optional light haptic.
 * Respects OS reduced-motion preference and ships safely over EAS OTA updates.
 */
export function PressableScale({
  children,
  style,
  scaleTo = 0.97,
  withHaptic = false,
  disabled,
  onPress,
  onPressIn,
  onPressOut,
  ...rest
}: PressableScaleProps) {
  const scale = useRef(new Animated.Value(1)).current;
  const reduceMotion = useRef(false);

  useEffect(() => {
    let mounted = true;
    AccessibilityInfo.isReduceMotionEnabled()
      .then((enabled) => {
        if (mounted) reduceMotion.current = enabled;
      })
      .catch(() => {});
    return () => {
      mounted = false;
    };
  }, []);

  const handlePressIn: PressableProps['onPressIn'] = (e) => {
    if (!disabled && !reduceMotion.current) {
      Animated.spring(scale, {
        toValue: scaleTo,
        useNativeDriver: true,
        speed: 45,
        bounciness: 4,
      }).start();
    }
    onPressIn?.(e);
  };

  const handlePressOut: PressableProps['onPressOut'] = (e) => {
    if (!reduceMotion.current) {
      Animated.spring(scale, {
        toValue: 1,
        useNativeDriver: true,
        speed: 35,
        bounciness: 6,
      }).start();
    }
    onPressOut?.(e);
  };

  const handlePress: PressableProps['onPress'] = (e) => {
    if (disabled) return;
    if (withHaptic) {
      void haptics.selection();
    }
    onPress?.(e);
  };

  return (
    <Pressable
      disabled={disabled}
      onPress={handlePress}
      onPressIn={handlePressIn}
      onPressOut={handlePressOut}
      {...rest}
    >
      <Animated.View style={[style, { transform: [{ scale }] }]}>
        {children}
      </Animated.View>
    </Pressable>
  );
}
