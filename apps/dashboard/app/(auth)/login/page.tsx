'use client';

import React, { useEffect, useState, useMemo, Suspense, useRef } from 'react';
import Link from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { ArrowLeft, ArrowRight, ShieldCheck, AlertTriangle } from 'lucide-react';
import { getWebAuthStore } from '../../../lib/auth-store';
import { API_BASE_URL, refreshToken } from '../../../lib/api';
import { NstLogoMark } from '../../../components/brand/NstLogo';
import { DevClubCreditsModal } from '../../../components/brand/DevClubCreditsModal';
import { validateSafeRedirectPath } from '../../../lib/auth-helpers';
import { useCurrentUser } from '../../../hooks/useCurrentUser';
import { QueryClientProvider } from '@tanstack/react-query';
import { getQueryClient } from '../../../lib/query-client';

const SUPPORT_EMAIL = 'support@nstsdc.com';

interface AuthErrorInfo {
  type:
    | 'INSTITUTIONAL_DOMAIN_NOT_ALLOWED'
    | 'STUDENT_ACCESS_NOT_AUTHORIZED'
    | 'ACCESS_DENIED'
    | 'AUTHENTICATION_FAILED'
    | 'GENERIC';
  badge: string;
  title: string;
  message: string;
  detail: string;
  canSwitchAccount: boolean;
  canContactCoordinator: boolean;
}

function resolveAuthError(errorCode: string | null): AuthErrorInfo | null {
  if (!errorCode) return null;
  const normalized = errorCode.trim().toUpperCase();

  if (
    normalized === 'INSTITUTIONAL_DOMAIN_NOT_ALLOWED' ||
    normalized === 'DOMAIN_NOT_ALLOWED' ||
    normalized === 'INVALID_DOMAIN'
  ) {
    return {
      type: 'INSTITUTIONAL_DOMAIN_NOT_ALLOWED',
      badge: 'RESTRICTED DOMAIN',
      title: 'INSTITUTIONAL DOMAIN NOT ALLOWED',
      message: 'NST Events is restricted to institutional accounts.',
      detail:
        'Please sign in with your official @adypu.edu.in (students) or @newtonschool.co (faculty/staff) Google account.',
      canSwitchAccount: true,
      canContactCoordinator: false,
    };
  }

  if (
    normalized === 'STUDENT_ACCESS_NOT_AUTHORIZED' ||
    normalized === 'STUDENT_NOT_AUTHORIZED' ||
    normalized === 'NOT_ENROLLED'
  ) {
    return {
      type: 'STUDENT_ACCESS_NOT_AUTHORIZED',
      badge: 'DIRECTORY STATUS',
      title: 'STUDENT NOT ENROLLED IN DIRECTORY',
      message: 'Account recognized, but not enrolled in the active NST Student Directory.',
      detail:
        'If you are an enrolled student at NST, your institutional account must be provisioned in the directory before you can access the platform. Please contact your academic coordinator to request access.',
      canSwitchAccount: true,
      canContactCoordinator: true,
    };
  }

  if (normalized === 'ACCESS_DENIED') {
    return {
      type: 'ACCESS_DENIED',
      badge: 'SIGN-IN CANCELLED',
      title: 'GOOGLE SIGN-IN CANCELLED',
      message: 'Google authentication was cancelled or permissions were not granted.',
      detail: 'Please approve the requested permissions to sign in to the portal.',
      canSwitchAccount: true,
      canContactCoordinator: false,
    };
  }

  return {
    type: 'AUTHENTICATION_FAILED',
    badge: 'AUTH FAILED',
    title: 'AUTHENTICATION FAILED',
    message: 'Unable to verify your institutional credentials.',
    detail:
      'NST Events requires an active institutional Google account (@adypu.edu.in for students, @newtonschool.co for faculty/staff). If you were automatically signed in with a personal Gmail account, please switch accounts.',
    canSwitchAccount: true,
    canContactCoordinator: true,
  };
}

function GoogleIcon({ className = 'w-4 h-4' }: { className?: string }) {
  return (
    <svg suppressHydrationWarning className={`shrink-0 ${className}`} viewBox="0 0 24 24">
      <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" />
      <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" />
      <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.06H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.94l2.85-2.22.81-.63z" />
      <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.06l3.66 2.84c.87-2.6 3.3-4.52 6.16-4.52z" />
    </svg>
  );
}

function getLoginRedirectDestination(searchParams: URLSearchParams): string | null {
  const candidate =
    searchParams.get('return_to') ||
    searchParams.get('returnTo') ||
    searchParams.get('redirectTo') ||
    searchParams.get('redirect');
  return validateSafeRedirectPath(candidate);
}

function LoginContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const store = getWebAuthStore();
  const { data: currentUser, isLoading: isUserLoading } = useCurrentUser();
  const [isLoading, setIsLoading] = useState(false);
  const [isCreditsOpen, setIsCreditsOpen] = useState(false);
  const lastLoginClickRef = useRef<number>(0);
  const [isDismissed, setIsDismissed] = useState(false);
  const [prevErrorParam, setPrevErrorParam] = useState<string | null>(null);
  const [clientError, setClientError] = useState<string | null>(null);

  const errorParam = searchParams.get('error');
  if (errorParam !== prevErrorParam) {
    setPrevErrorParam(errorParam);
    setIsDismissed(false);
    if (isLoading) setIsLoading(false);
  }

  const authError = useMemo(() => {
    if (!errorParam || isDismissed) return null;
    return resolveAuthError(errorParam);
  }, [errorParam, isDismissed]);

  useEffect(() => {
    const handleResetLoading = () => {
      if (Date.now() - lastLoginClickRef.current < 500) return;
      setIsLoading(false);
    };
    const handleVisibilityChange = () => {
      if (document.visibilityState === 'visible') handleResetLoading();
    };
    const handlePageShow = () => setIsLoading(false);
    window.addEventListener('focus', handleResetLoading);
    window.addEventListener('pageshow', handlePageShow);
    document.addEventListener('visibilitychange', handleVisibilityChange);
    return () => {
      window.removeEventListener('focus', handleResetLoading);
      window.removeEventListener('pageshow', handlePageShow);
      document.removeEventListener('visibilitychange', handleVisibilityChange);
    };
  }, []);

  // Attempt transparent session hydration on mount if user already has an active session cookie
  useEffect(() => {
    if (!store.accessToken && typeof document !== 'undefined' && document.cookie.includes('user_role=')) {
      refreshToken()
        .then((res) => {
          if (res.status === 'SUCCESS' && res.token) {
            store.setAccessToken(res.token);
          }
        })
        .catch(() => {
          // Silent catch: user remains on login page
        });
    }
  }, [store]);

  useEffect(() => {
    if (store.accessToken) {
      if (isUserLoading) return;

      let returnTo = getLoginRedirectDestination(searchParams);
      if ((!returnTo || returnTo === '/dashboard') && typeof window !== 'undefined') {
        const stored = window.sessionStorage.getItem('return_to');
        const safeStored = validateSafeRedirectPath(stored);
        if (safeStored) returnTo = safeStored;
      }

      const userRole = currentUser?.global_role || (typeof document !== 'undefined'
        ? document.cookie.split('; ').find(row => row.startsWith('user_role='))?.split('=')[1]
        : undefined);

      const isStudent = userRole === 'STUDENT';
      const isAdmin = userRole && ['PLATFORM_ADMIN', 'FACULTY_ADMIN', 'FACULTY_MENTOR'].includes(userRole);

      if (returnTo) {
        const isAdminRoute =
          returnTo === '/dashboard' ||
          returnTo.startsWith('/dashboard/') ||
          returnTo === '/admin' ||
          returnTo.startsWith('/admin/') ||
          returnTo === '/events' ||
          returnTo.startsWith('/events/') ||
          returnTo === '/clubs' ||
          returnTo.startsWith('/clubs/');

        if (isStudent && isAdminRoute) {
          if (typeof window !== 'undefined') window.sessionStorage.removeItem('return_to');
          router.push('/student/home');
          return;
        }
        if (typeof window !== 'undefined') window.sessionStorage.removeItem('return_to');
        router.push(returnTo);
      } else {
        router.push(isAdmin ? '/dashboard' : '/student/home');
      }
    }
  }, [store.accessToken, isUserLoading, currentUser, router, searchParams]);

  const handleLogin = () => {
    try {
      setClientError(null);
      lastLoginClickRef.current = Date.now();
      setIsLoading(true);

      let returnTo = getLoginRedirectDestination(searchParams);
      if ((!returnTo || returnTo === '/dashboard') && typeof window !== 'undefined') {
        const stored = window.sessionStorage.getItem('return_to');
        const safeStored = validateSafeRedirectPath(stored);
        if (safeStored) returnTo = safeStored;
      }
      if (returnTo && typeof window !== 'undefined') {
        window.sessionStorage.setItem('return_to', returnTo);
      }

      if (store.accessToken && returnTo) {
        setIsLoading(false);
        router.push(returnTo);
        return;
      }

      const authBase = API_BASE_URL || '';
      window.location.assign(`${authBase}/auth/google`);

      // Safety fallback: restore button state if navigation stalled
      setTimeout(() => {
        setIsLoading(false);
      }, 8000);
    } catch {
      setIsLoading(false);
      setClientError('Unable to initiate Google sign-in. Please try again.');
    }
  };

  const handleDismissError = () => {
    setClientError(null);
    setIsDismissed(true);
    const params = new URLSearchParams(searchParams.toString());
    params.delete('error');
    const newQuery = params.toString();
    const targetUrl = newQuery ? `/login?${newQuery}` : '/login';
    if (typeof window !== 'undefined') window.history.replaceState(null, '', targetUrl);
    router.replace(targetUrl);
  };

  const handleContactCoordinator = () => {
    const subject = encodeURIComponent('Student Directory Inquiry - NST Events');
    const body = encodeURIComponent('Student Name:\nProgram:\nBatch Year:\nStudent ID:\nInstitutional Email:\n\nProblem: Institutional account not authorized or not enrolled in NST Events directory.');
    window.location.href = `mailto:${SUPPORT_EMAIL}?subject=${subject}&body=${body}`;
  };

  return (
    <>
      <div className="relative z-10 w-full max-w-xl">
        {/* Main Editorial Auth Card */}
        <div className="border border-[#d1d3df] dark:border-[#434656] bg-[#ffffff] dark:bg-[#1b1b1b]">
          {/* Card Header Bar */}
          <div className="px-5 sm:px-6 py-2.5 border-b border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#1f1f1f] flex items-center justify-between gap-3">
            <span className="font-mono text-[11px] font-bold uppercase tracking-widest text-[#131313] dark:text-[#e2e2e2]">
              [PORTAL ACCESS]
            </span>
            <span className="font-mono text-[10px] font-bold uppercase tracking-widest px-2 py-0.5 border border-[#0046d1] dark:border-[#b7c4ff] text-[#0046d1] dark:text-[#b7c4ff]">
              INSTITUTIONAL SSO
            </span>
          </div>

          {/* Card Body */}
          <div className="p-5 sm:p-6">
            <div className="font-mono text-[10px] sm:text-[11px] font-bold tracking-widest uppercase text-[#0046d1] dark:text-[#b7c4ff] mb-2">
              NEWTON SCHOOL OF TECHNOLOGY &bull; ADYPU PUNE
            </div>

            <h1 className="font-display text-2xl sm:text-3xl font-extrabold uppercase tracking-tight leading-[1.0] text-[#131313] dark:text-[#e2e2e2] mb-2.5">
              Access{' '}
              <span className="text-[#0046d1] dark:text-[#b7c4ff]">
                Student Portal.
              </span>
            </h1>

            <p className="text-sm text-[#434656] dark:text-[#c3c5d9] leading-snug mb-4">
              Sign in with your verified institutional Google account to register for campus events, manage teams, and mark QR attendance.
            </p>

            {/* Authorized Domains Notice */}
            <div className="px-3.5 py-2.5 border border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#141414] mb-4 flex items-center gap-2.5">
              <ShieldCheck className="w-4 h-4 text-[#0046d1] dark:text-[#b7c4ff] shrink-0" />
              <div className="font-mono text-[11px] text-[#434656] dark:text-[#c3c5d9] leading-snug">
                <span className="font-bold text-[#131313] dark:text-[#e2e2e2]">
                  AUTHORIZED:
                </span>{' '}
                @adypu.edu.in (students) &bull; @newtonschool.co (faculty)
              </div>
            </div>

            {/* Auth Error Banner */}
            {(authError || clientError) && (
              <div
                role="alert"
                className="p-3.5 border border-[#dc2626] dark:border-[#ff7875] bg-[#fef2f2] dark:bg-[#2a1215] mb-4"
              >
                <div className="flex items-center justify-between gap-2 pb-2 mb-2 border-b border-[#dc2626]/20 dark:border-[#ff7875]/25">
                  <div className="flex items-center gap-1.5 font-mono text-[10px] font-bold tracking-wider uppercase text-[#b91c1c] dark:text-[#ff9c9a]">
                    <AlertTriangle className="w-3.5 h-3.5 shrink-0" />
                    {clientError ? 'SIGN-IN ERROR' : authError?.badge}
                  </div>
                  <button
                    type="button"
                    onClick={handleDismissError}
                    aria-label="Dismiss error"
                    className="font-mono text-[10px] font-bold uppercase tracking-wider text-[#b91c1c] dark:text-[#ff9c9a] border border-[#dc2626]/40 dark:border-[#ff7875]/40 px-2 py-0.5 hover:bg-[#dc2626] hover:text-white dark:hover:bg-[#ff7875] dark:hover:text-[#131313] transition-colors cursor-pointer"
                  >
                    DISMISS
                  </button>
                </div>

                <div className="font-display font-bold text-xs sm:text-sm uppercase tracking-tight text-[#7f1d1d] dark:text-[#ffd6d5] mb-1">
                  {clientError ? 'SIGN-IN FAILED' : authError?.title}
                </div>
                <p className="text-xs text-[#991b1b] dark:text-[#ffb4ab] leading-snug mb-2.5">
                  {clientError || `${authError?.message} ${authError?.detail || ''}`}
                </p>

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                  {authError?.canSwitchAccount && (
                    <button
                      type="button"
                      onClick={handleLogin}
                      disabled={isLoading}
                      className={`py-2 px-3 bg-[#dc2626] text-white dark:bg-[#ff7875] dark:text-[#131313] font-mono text-[11px] font-bold tracking-wider uppercase flex items-center justify-center gap-2 hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-50 ${!authError?.canContactCoordinator ? 'sm:col-span-2' : ''}`}
                    >
                      <span className="w-4 h-4 bg-white flex items-center justify-center shrink-0 p-0.5">
                        <GoogleIcon className="w-3 h-3" />
                      </span>
                      SWITCH ACCOUNT
                    </button>
                  )}
                  {authError?.canContactCoordinator && (
                    <button
                      type="button"
                      onClick={handleContactCoordinator}
                      className="py-2 px-3 bg-transparent text-[#b91c1c] dark:text-[#ffb4ab] border border-[#dc2626]/50 dark:border-[#ff7875]/50 hover:bg-[#dc2626]/10 dark:hover:bg-[#ff7875]/10 font-mono text-[11px] font-bold tracking-wider uppercase transition-colors cursor-pointer"
                    >
                      CONTACT COORDINATOR
                    </button>
                  )}
                </div>
              </div>
            )}

            {/* Primary CTA */}
            <button
              id="btn-google-login"
              suppressHydrationWarning
              type="button"
              onClick={handleLogin}
              disabled={isLoading}
              aria-label="Sign in with Google"
              className="w-full inline-flex items-center justify-center gap-3 px-6 py-3.5 font-mono text-xs sm:text-sm font-bold uppercase tracking-wider bg-[#0046d1] text-white dark:bg-[#b7c4ff] dark:text-[#002682] border border-[#0046d1] dark:border-[#b7c4ff] hover:opacity-90 active:translate-y-px transition-all cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed group"
            >
              {isLoading ? (
                <>
                  <span className="w-4 h-4 border-2 border-current border-t-transparent rounded-full animate-spin" />
                  <span>AUTHENTICATING...</span>
                </>
              ) : (
                <>
                  <span className="w-5 h-5 bg-white flex items-center justify-center shrink-0 p-0.5">
                    <GoogleIcon className="w-3.5 h-3.5" />
                  </span>
                  <span>CONTINUE WITH GOOGLE</span>
                  <ArrowRight className="w-4 h-4 transition-transform group-hover:translate-x-0.5" />
                </>
              )}
            </button>
          </div>

          {/* Card Footer */}
          <div className="px-5 sm:px-6 py-2.5 border-t border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#0e0e0e] flex flex-wrap items-center justify-between gap-2 font-mono text-[11px] text-[#434656] dark:text-[#8d90a2]">
            <span>GOOGLE OAUTH 2.0</span>
            <Link
              href="/privacy-policy"
              className="text-[#434656] dark:text-[#c3c5d9] hover:text-[#0046d1] dark:hover:text-[#b7c4ff] transition-colors uppercase"
            >
              PRIVACY POLICY
            </Link>
          </div>
        </div>

        {/* Bottom Sub-Footer with Dev Club Credits */}
        <div className="mt-4 flex flex-col items-center gap-1 font-mono text-[10px] text-[#434656] dark:text-[#8d90a2] tracking-wider uppercase text-center">
          <button
            type="button"
            onClick={() => setIsCreditsOpen(true)}
            className="text-[#434656] dark:text-[#c3c5d9] hover:text-[#0046d1] dark:hover:text-[#b7c4ff] transition-colors border-b border-dashed border-[#d1d3df] dark:border-[#434656] pb-0.5 cursor-pointer uppercase font-mono"
          >
            CRAFTED BY NST STUDENT DEVELOPER CLUB
          </button>
          <span className="text-[10px] text-[#74777f] dark:text-[#8d90a2]">
            NST Student Developer Club &copy; 2026
          </span>
        </div>
      </div>

      <DevClubCreditsModal isOpen={isCreditsOpen} onClose={() => setIsCreditsOpen(false)} />
    </>
  );
}

export default function LoginPage() {
  const queryClient = getQueryClient();

  return (
    <QueryClientProvider client={queryClient}>
      <div
        suppressHydrationWarning
        className="min-h-screen flex flex-col bg-[#fbfbfb] text-[#131313] dark:bg-[#131313] dark:text-[#e2e2e2] font-sans selection:bg-[#0046d1] selection:text-white dark:selection:bg-[#b7c4ff] dark:selection:text-[#002682] relative overflow-x-hidden"
      >
        {/* Subtle Technical Grid Backdrop */}
        <div
          aria-hidden="true"
          className="fixed inset-0 pointer-events-none z-0 opacity-[0.35] dark:opacity-[0.18]"
          style={{
            backgroundImage:
              'linear-gradient(to right, rgba(67, 70, 86, 0.08) 1px, transparent 1px), linear-gradient(to bottom, rgba(67, 70, 86, 0.08) 1px, transparent 1px)',
            backgroundSize: '48px 48px',
          }}
        />

        {/* Top Navigation Bar */}
        <header className="sticky top-0 z-30 border-b border-[#d1d3df] dark:border-[#434656] bg-[#ffffff]/90 dark:bg-[#0e0e0e]/90 backdrop-blur-xl">
          <div className="max-w-[1320px] mx-auto px-4 sm:px-6 h-14 flex items-center justify-between gap-4">
            <Link
              href="/"
              className="flex items-center gap-3 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#0046d1] dark:focus-visible:ring-[#b7c4ff]"
            >
              <div className="w-8 h-8 bg-[#0046d1] dark:bg-[#b7c4ff] text-white dark:text-[#002682] flex items-center justify-center border border-[#0046d1] dark:border-[#b7c4ff]">
                <NstLogoMark size={18} color="currentColor" />
              </div>
              <div className="flex items-baseline gap-1.5">
                <span className="font-display font-extrabold text-base tracking-tight uppercase text-[#131313] dark:text-[#e2e2e2]">
                  NST EVENTS
                </span>
                <span className="font-mono text-[11px] font-bold tracking-widest text-[#0046d1] dark:text-[#b7c4ff] hidden sm:inline">
                  {'//'} SDC
                </span>
              </div>
            </Link>

            <Link
              href="/"
              className="inline-flex items-center gap-1.5 px-3.5 py-2 font-mono text-xs font-bold uppercase tracking-wider border border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#1b1b1b] text-[#131313] dark:text-[#e2e2e2] hover:border-[#0046d1] dark:hover:border-[#b7c4ff] transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#0046d1]"
            >
              <ArrowLeft className="w-3.5 h-3.5" />
              Back to Home
            </Link>
          </div>
        </header>

        {/* Centered Auth Container */}
        <main className="relative z-10 flex-1 flex items-center justify-center px-4 sm:px-6 py-4 sm:py-6">
          <Suspense
            fallback={
              <div className="w-full max-w-lg border border-[#d1d3df] dark:border-[#434656] bg-[#ffffff] dark:bg-[#1b1b1b] p-8 flex flex-col items-center justify-center min-h-[340px]">
                <div className="w-7 h-7 border-2 border-[#0046d1] dark:border-[#b7c4ff] border-t-transparent rounded-full animate-spin mb-4" />
                <span className="font-mono text-xs uppercase tracking-widest text-[#434656] dark:text-[#c3c5d9]">
                  LOADING PORTAL...
                </span>
              </div>
            }
          >
            <LoginContent />
          </Suspense>
        </main>
      </div>
    </QueryClientProvider>
  );
}
