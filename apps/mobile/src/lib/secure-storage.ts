import { Platform } from 'react-native';
import * as SecureStore from 'expo-secure-store';

const memoryStorage = new Map<string, string>();

// Expo Web keeps session state in memory only. Native clients retain SecureStore.
export const safeSecureStore = {
  async getItemAsync(key: string): Promise<string | null> {
    if (Platform.OS !== 'web') return SecureStore.getItemAsync(key);
    return memoryStorage.get(key) ?? null;
  },
  async setItemAsync(key: string, value: string): Promise<void> {
    if (Platform.OS !== 'web') return SecureStore.setItemAsync(key, value);
    memoryStorage.set(key, value);
  },
  async deleteItemAsync(key: string): Promise<void> {
    if (Platform.OS !== 'web') return SecureStore.deleteItemAsync(key);
    memoryStorage.delete(key);
  },
};
