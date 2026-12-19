import Constants from 'expo-constants';
import { Platform } from 'react-native';
import { useAuthStore, type RefreshResult } from '../store/auth';
import { useAppVersionStore } from '../store/app-version-store';
import { API_BASE_URL } from './config';
import { teardownSession } from '../services/session';
import { serverClock } from '../lib/server-clock';

export { API_BASE_URL };

export const APP_VERSION = Constants.expoConfig?.version || '1.0.0';

let isRefreshing = false;
let refreshPromise: Promise<RefreshResult> | null = null;

const DEFAULT_TIMEOUT_MS = 30000;

const isTransientCancelError = (err: unknown): boolean => {
  if (!err || typeof err !== 'object') return false;
  const name = 'name' in err ? String((err as { name?: unknown }).name) : '';
  const message = 'message' in err ? String((err as { message?: unknown }).message) : '';
  return (
    name === 'AbortError' ||
    /fetch request has been canceled|aborted|network request failed/i.test(message)
  );
};

const isIdempotentRetryable = (url: string, method?: string): boolean => {
  const normalizedMethod = (method || 'GET').toUpperCase();
  if (normalizedMethod === 'GET') return true;
  return url.includes('/auth/mobile/login-id-token') || url.includes('/users/me');
};

const fetchWithTimeout = async (url: string, init: RequestInit): Promise<Response> => {
  const controller = !init.signal && typeof AbortController !== 'undefined' ? new AbortController() : null;
  const timeoutId = controller ? setTimeout(() => controller.abort(), DEFAULT_TIMEOUT_MS) : null;
  const fetchInit: RequestInit = controller ? { ...init, signal: controller.signal } : init;
  try {
    return await fetch(url, fetchInit);
  } catch (err: unknown) {
    if (
      Platform.OS === 'android' &&
      (url.includes('localhost') || url.includes('127.0.0.1'))
    ) {
      const fallbackUrl = url
        .replace('localhost', '10.0.2.2')
        .replace('127.0.0.1', '10.0.2.2');
      if (typeof __DEV__ !== 'undefined' && __DEV__) {
        console.warn(
          `[API] Direct connection to localhost failed on Android. Retrying with emulator alias: ${fallbackUrl}`
        );
      }
      return await fetch(fallbackUrl, fetchInit);
    }
    throw err;
  } finally {
    if (timeoutId) clearTimeout(timeoutId);
  }
};

const executeFetch = async (url: string, init: RequestInit): Promise<Response> => {
  try {
    return await fetchWithTimeout(url, init);
  } catch (err: unknown) {
    if (!init.signal && isTransientCancelError(err) && isIdempotentRetryable(url, init.method)) {
      await new Promise((resolve) => setTimeout(resolve, 400));
      try {
        return await fetchWithTimeout(url, init);
      } catch (retryErr: unknown) {
        if (isTransientCancelError(retryErr)) {
          throw new Error(
            'Connection timed out or was interrupted. Please check your internet connection and try again.'
          );
        }
        throw retryErr;
      }
    }
    if (!init.signal && isTransientCancelError(err)) {
      throw new Error(
        'Connection timed out or was interrupted. Please check your internet connection and try again.'
      );
    }
    throw err;
  }
};

const isPublicAuthEndpoint = (endpoint: string): boolean => {
  const path = endpoint.split('?')[0];
  return (
    path === '/auth/mobile/login-id-token' ||
    path === '/auth/mobile/exchange' ||
    path === '/auth/refresh'
  );
};

export const apiClient = async (endpoint: string, options: RequestInit = {}) => {
  const skipAuthRefresh = isPublicAuthEndpoint(endpoint);
  const token = skipAuthRefresh ? null : useAuthStore.getState().accessToken;
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    'X-App-Version': APP_VERSION,
    'X-Client-Platform': 'mobile',
    ...(options.headers as Record<string, string> || {}),
  };
  
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const fullUrl = `${API_BASE_URL}${endpoint}`;
  if (typeof __DEV__ !== 'undefined' && __DEV__) {
    const sanitizedUrl = fullUrl.split('?')[0];
    console.log('[API FETCH] URL:', sanitizedUrl, '| Method:', options.method || 'GET');
  }

  const requestStartMs = Date.now();
  const response = await executeFetch(fullUrl, {
    ...options,
    headers,
  });
  const responseReceiveMs = Date.now();
  serverClock.recordHttpDateSample(
    response.headers?.get?.('date'),
    requestStartMs,
    responseReceiveMs
  );
  if (typeof __DEV__ !== 'undefined' && __DEV__) {
    const sanitizedUrl = fullUrl.split('?')[0];
    console.log('[API RESP] Status:', response.status, 'for', sanitizedUrl);
  }

  // Automatic token refresh on 401
  let refreshResult: RefreshResult | null = null;
  if (response.status === 401 && token) {
    // Deduplicate concurrent refresh attempts
    if (!isRefreshing) {
      isRefreshing = true;
      refreshPromise = useAuthStore.getState().refreshAccessToken();
    }

    try {
      refreshResult = await refreshPromise;
    } finally {
      isRefreshing = false;
      refreshPromise = null;
    }

    if (refreshResult?.status === 'SUCCESS') {
      const newToken = refreshResult.token;
      // Retry the original request with the new token
      headers['Authorization'] = `Bearer ${newToken}`;
      const retryStartMs = Date.now();
      const retryResponse = await executeFetch(`${API_BASE_URL}${endpoint}`, {
        ...options,
        headers,
      });
      const retryReceiveMs = Date.now();
      serverClock.recordHttpDateSample(
        retryResponse.headers?.get?.('date'),
        retryStartMs,
        retryReceiveMs
      );

      if (retryResponse.status === 426) {
        const errorBody = await retryResponse.json().catch(() => ({}));
        const minVersion = errorBody.minVersion || null;
        const message =
          errorBody.message ||
          errorBody.detail ||
          'App update required. Please update to the latest version of NST Events to continue.';
        useAppVersionStore.getState().setUpdateRequired({
          required: true,
          minVersion,
        });
        throw {
          status: 426,
          code: 'APP_VERSION_UNSUPPORTED',
          message,
          minVersion,
          body: errorBody,
        };
      }

      if (!retryResponse.ok) {
        const errorBody = await retryResponse.json().catch(() => ({}));
        const message =
          errorBody.detail ||
          errorBody.message ||
          errorBody.error ||
          errorBody.title ||
          'API Request Failed';
        throw { status: retryResponse.status, message, body: errorBody };
      }

      const text = await retryResponse.text();
      return text ? JSON.parse(text) : {};
    }

    // Refresh failed — check if session is dead
    if (refreshResult?.status === 'SESSION_DEAD') {
      await teardownSession({ notifyServer: false });
      throw { status: 401, message: 'Session expired' };
    }
    
    // Otherwise it was RATE_LIMITED or TRANSIENT_ERROR, just throw so react query can retry
    throw { status: response.status, message: 'API Request Failed' };
  }

  if (response.status === 426) {
    const errorBody = await response.json().catch(() => ({}));
    const minVersion = errorBody.minVersion || null;
    const message =
      errorBody.message ||
      errorBody.detail ||
      'App update required. Please update to the latest version of NST Events to continue.';
    useAppVersionStore.getState().setUpdateRequired({
      required: true,
      minVersion,
    });
    throw {
      status: 426,
      code: 'APP_VERSION_UNSUPPORTED',
      message,
      minVersion,
      body: errorBody,
    };
  }

  if (!response.ok) {
    const errorBody = await response.json().catch(() => ({}));
    const message =
      errorBody.detail ||
      errorBody.message ||
      errorBody.error ||
      errorBody.title ||
      'API Request Failed';
    const retryHeader = response.headers?.get?.('retry-after');
    const retryAfter = retryHeader ? parseInt(retryHeader, 10) : errorBody?.retryAfter;
    const errorObj: any = { status: response.status, message, body: errorBody };
    if (retryAfter !== undefined) errorObj.retryAfter = retryAfter;
    throw errorObj;
  }

  // Handle empty responses
  const text = await response.text();
  return text ? JSON.parse(text) : {};
};
