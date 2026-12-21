import { expect, test, vi } from 'vitest';
import { safeSecureStore } from '../src/lib/secure-storage';

vi.mock('react-native', () => ({ Platform: { OS: 'web' } }));
vi.mock('expo-secure-store', () => ({}));

test('Expo Web does not persist native credentials in browser storage', async () => {
  const write = vi.fn();
  vi.stubGlobal('window', { sessionStorage: { setItem: write }, localStorage: { setItem: write } });
  try {
    for (const key of ['access_token', 'refresh_token']) {
      await safeSecureStore.setItemAsync(key, 'test');
      expect(await safeSecureStore.getItemAsync(key)).toBe('test');
      await safeSecureStore.deleteItemAsync(key);
      expect(await safeSecureStore.getItemAsync(key)).toBeNull();
    }
    expect(write).not.toHaveBeenCalled();
  } finally {
    vi.unstubAllGlobals();
  }
});
