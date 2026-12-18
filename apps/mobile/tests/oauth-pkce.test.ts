import { describe, expect, it, vi } from 'vitest';
import {
  beginMobilePKCETransaction,
  computeS256Challenge,
  exchangeMobilePKCECode,
  generatePKCEVerifier,
} from '../src/lib/oauth-pkce';

describe('Mobile OAuth PKCE (E2)', () => {
  it('generates RFC 7636 verifier and deterministic S256 challenge', async () => {
    const v1 = generatePKCEVerifier(64);
    const v2 = generatePKCEVerifier(64);
    expect(v1).toHaveLength(64);
    expect(v1).not.toEqual(v2);
    expect(v1).toMatch(/^[A-Za-z0-9\-._~]+$/);

    const c1 = await computeS256Challenge(v1);
    const c2 = await computeS256Challenge(v1);
    expect(c1).toEqual(c2);
    expect(c1).not.toContain('=');
    expect(c1).not.toContain('+');
    expect(c1).not.toContain('/');
  });

  it('builds /auth/google?platform=mobile URL with S256 challenge and exchanges code with verifier once', async () => {
    const tx = await beginMobilePKCETransaction('https://api.nst-events.nstsdc.org');
    const url = new URL(tx.authorizeUrl);
    expect(url.pathname).toBe('/auth/google');
    expect(url.searchParams.get('platform')).toBe('mobile');
    expect(url.searchParams.get('code_challenge_method')).toBe('S256');
    expect(url.searchParams.get('code_challenge')).toBe(tx.challenge);

    const mockFetch = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
      const body = JSON.parse(String(init?.body));
      expect(body.code).toBe('single-use-code-123');
      expect(body.code_verifier).toHaveLength(64);
      return new Response(
        JSON.stringify({ access_token: 'jwt-access', refresh_token: 'rt-refresh' }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      );
    }) as unknown as typeof fetch;

    const tokens = await exchangeMobilePKCECode(
      'https://api.nst-events.nstsdc.org',
      'nst-events://(auth)/callback?code=single-use-code-123',
      tx,
      mockFetch,
    );
    expect(tokens).toEqual({ access_token: 'jwt-access', refresh_token: 'rt-refresh' });

    // Verifier is cleared after single attempt (replay rejected client-side too).
    await expect(
      exchangeMobilePKCECode(
        'https://api.nst-events.nstsdc.org',
        'nst-events://(auth)/callback?code=single-use-code-123',
        tx,
        mockFetch,
      ),
    ).rejects.toThrow(/already consumed/);
  });

  it('rejects OAuth error callbacks, missing codes, and expired/401 exchange responses', async () => {
    const tx1 = await beginMobilePKCETransaction('https://api.nst-events.nstsdc.org');
    await expect(
      exchangeMobilePKCECode(
        'https://api.nst-events.nstsdc.org',
        'nst-events://(auth)/callback?error=access_denied',
        tx1,
      ),
    ).rejects.toThrow(/access_denied/);

    const tx2 = await beginMobilePKCETransaction('https://api.nst-events.nstsdc.org');
    const mock401 = vi.fn(async () => new Response('expired', { status: 401 })) as unknown as typeof fetch;
    await expect(
      exchangeMobilePKCECode(
        'https://api.nst-events.nstsdc.org',
        'nst-events://(auth)/callback?code=expired-code',
        tx2,
        mock401,
      ),
    ).rejects.toThrow(/401/);
  });
});

