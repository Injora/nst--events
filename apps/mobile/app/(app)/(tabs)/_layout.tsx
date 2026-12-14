import React, { useMemo } from 'react';
import { View, Text, StyleSheet, TouchableOpacity } from 'react-native';
import { Tabs } from 'expo-router';
import { MaterialIcons } from '@expo/vector-icons';
import { useAppTheme } from '../../../src/store/theme-store';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { haptics } from '../../../src/lib/haptics';

export default function TabsLayout() {
  const theme = useAppTheme();
  const insets = useSafeAreaInsets();

  const styles = useMemo(
    () =>
      StyleSheet.create({
        customTabBar: {
          flexDirection: 'row',
          backgroundColor: theme.colors.surfaceContainerLowest,
          borderTopWidth: 1,
          borderTopColor: theme.colors.outlineVariant,
          paddingTop: 8,
          paddingHorizontal: 10,
        },
        customTabItem: {
          flex: 1,
          alignItems: 'center',
          justifyContent: 'center',
          paddingVertical: 8,
          marginHorizontal: 3,
          borderRadius: theme.borderRadius.md,
          minHeight: 52,
        },
        customTabItemActive: {
          backgroundColor: theme.colors.primaryContainer,
        },
        customTabLabel: {
          fontFamily: theme.typography.interMedium,
          fontSize: 11,
          marginTop: 3,
          color: theme.colors.onSurfaceVariant,
        },
        customTabLabelActive: {
          fontFamily: theme.typography.interSemiBold,
          color: theme.colors.primaryFixed,
        },
      }),
    [theme]
  );

  return (
    <Tabs
      tabBar={({ state, navigation }: any) => {
        const allowedRoutes = ['index', 'explore', 'activity', 'profile'];
        const visibleRoutes = state.routes.filter((r: any) => allowedRoutes.includes(r.name));

        return (
          <View style={[styles.customTabBar, { paddingBottom: Math.max(insets.bottom, 10) }]}>
            {visibleRoutes.map((route: any) => {
              const isFocused =
                state.index === state.routes.findIndex((r: any) => r.key === route.key);

              const onPress = () => {
                const event = navigation.emit({
                  type: 'tabPress',
                  target: route.key,
                  canPreventDefault: true,
                });

                if (!isFocused && !event.defaultPrevented) {
                  void haptics.selection();
                  navigation.navigate(route.name as any);
                }
              };

              let iconName: keyof typeof MaterialIcons.glyphMap = 'help';
              let label = route.name;
              if (route.name === 'index') {
                iconName = 'home';
                label = 'Home';
              } else if (route.name === 'explore') {
                iconName = 'explore';
                label = 'Explore';
              } else if (route.name === 'activity') {
                iconName = 'confirmation-number';
                label = 'Activity';
              } else if (route.name === 'profile') {
                iconName = 'person';
                label = 'Profile';
              }

              return (
                <TouchableOpacity
                  key={route.key}
                  onPress={onPress}
                  activeOpacity={0.8}
                  accessibilityRole="tab"
                  accessibilityState={{ selected: isFocused }}
                  style={[
                    styles.customTabItem,
                    isFocused && styles.customTabItemActive,
                  ]}
                >
                  <MaterialIcons
                    name={iconName}
                    size={21}
                    color={isFocused ? theme.colors.primaryFixed : theme.colors.onSurfaceVariant}
                  />
                  <Text
                    style={[
                      styles.customTabLabel,
                      isFocused && styles.customTabLabelActive,
                    ]}
                    numberOfLines={1}
                  >
                    {label}
                  </Text>
                </TouchableOpacity>
              );
            })}
          </View>
        );
      }}
      screenOptions={{ headerShown: false }}
    >
      <Tabs.Screen name="index" />
      <Tabs.Screen name="explore" />
      <Tabs.Screen name="activity" />
      <Tabs.Screen name="profile" />
      <Tabs.Screen name="history" options={{ href: null }} />
    </Tabs>
  );
}
