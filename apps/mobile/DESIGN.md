# NST Events Mobile — Design System

## Stack
- framework: Expo 57 / React Native 0.86 / Expo Router
- styling: React Native StyleSheet + centralized theme tokens (`src/ui/theme.ts`)
- components: Custom primitives (`src/ui/core/*`, `src/ui/*`)
- animation: Built-in `Animated` API + `expo-haptics` (OTA-safe, zero new native modules)
- icons: `@expo/vector-icons` (`MaterialIcons`)

## Tokens
- brand: `#0052FF` (NST Electric Blue) / `#60A5FA` (dark-surface tint)
- bg-base: `#07090E` (dark) / `#FBFBFB` (light)
- bg-card: `#0F1420` (dark) / `#FFFFFF` (light)
- text-primary: `#F8FAFC` (dark) / `#131313` (light)
- text-secondary: `#94A3B8` (dark) / `#475569` (light)
- radius: `16px` cards, `12px` buttons/inputs, `9999px` pills/badges
- borders: `1px` subtle hairline (`#1E293B` dark, `#E2E8F0` light)

## Decisions
- 2026-12-14 — Overhaul: Unified `apps/mobile` with the modern NST black, electric-blue, and white visual identity from `apps/dashboard`. Replaced `0px` brutalist borders and `[BRACKETED]` monospace labels with rounded `16px` cards, pill badges, `PressableScale` spring interactions, skeleton loaders, and a clean 4-tab bar (`Home`, `Explore`, `Activity`, `Profile`).

## Components
- `PressableScale` (`src/ui/core/PressableScale.tsx`)
- `Skeleton` / `EventCardSkeleton` (`src/ui/core/Skeleton.tsx`)
- `EventCard` / `ActiveAttendanceCard` / `MatrixCard` / `LedgerRow` (`src/ui/core/Cards.tsx`)
- `MobileShell` (`src/ui/core/MobileShell.tsx`)
- `StatusBadge` (`src/ui/core/StatusBadge.tsx`)
- `Button` (`src/ui/Button.tsx`)
- `FilterChip` (`src/ui/FilterChip.tsx`)

## Non-Goals
- No new native dependencies (must remain 100% compatible with `runtimeVersion: 1.0.0` EAS OTA updates)
- No changes to `apps/api`, `apps/worker`, or `packages/database`

