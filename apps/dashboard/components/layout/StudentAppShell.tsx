'use client';

import React, { useSyncExternalStore, useEffect } from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { Home, Compass, Calendar, User, Users, Sun, Moon, ChevronDown } from 'lucide-react';
import { useTheme } from 'next-themes';
import clsx from 'clsx';
import { useCurrentUser } from '../../hooks/useCurrentUser';
import { BackButton } from '../ui/BackButton';
import { StudentNotificationPopover } from '../notifications/StudentNotificationPopover';
import { useClubAdmin } from './ClubAdminProvider';
import { ClubAdminToggle } from './ClubAdminToggle';
import { NstLogoMark } from '../brand/NstLogo';
import { isPlatformAdmin, isFacultyAdmin } from '../../lib/auth-helpers';
import { StudentFooter } from '../brand/StudentFooter';
import { useRealtimeNotifications } from '../../hooks/useRealtimeNotifications';

const studentNavItems = [
  { label: 'Home', href: '/student/home', icon: Home },
  { label: 'Events', href: '/student/campus/discover', icon: Calendar, exactMatch: false },
  { label: 'Clubs', href: '/student/campus/clubs', icon: Compass, exactMatch: false },
  { label: 'My Events', href: '/student/events', icon: Calendar },
  { label: 'Projects', href: '/projects', icon: Compass, exactMatch: false },
  { label: 'Students', href: '/students', icon: Users, exactMatch: false },
  { label: 'Profile', href: '/my/profile', icon: User, exactMatch: false },
];

const publicNavItems = [
  { label: 'Events', href: '/student/campus/discover', icon: Calendar, exactMatch: false },
  { label: 'Projects', href: '/projects', icon: Compass, exactMatch: false },
  { label: 'Students', href: '/students', icon: Users, exactMatch: false },
  { label: 'Sign In', href: '/login', icon: User },
];

const adminNavItems = [
  { label: 'Club Hub', href: '/student/manage/club', icon: Compass },
  { label: 'Events', href: '/student/manage/events', icon: Calendar, exactMatch: false },
];

function getInitials(fullName?: string | null, email?: string | null): string {
  const name = fullName?.trim();
  if (name) {
    const parts = name.split(/\s+/).filter(Boolean);
    if (parts.length >= 2) {
      return `${parts[0][0]}${parts[parts.length - 1][0]}`.toUpperCase();
    }
    return parts[0].slice(0, 2).toUpperCase();
  }
  if (email) {
    return email.slice(0, 2).toUpperCase();
  }
  return 'ST';
}

// Keep the theme placeholder during hydration without a mount effect on client navigation.
const subscribeToHydration = () => () => {};

export function StudentAppShell({ children }: { children: React.ReactNode }) {
  useRealtimeNotifications();
  const pathname = usePathname() || '';
  const { data: user } = useCurrentUser();
  const { isClubAdminMode } = useClubAdmin();
  const { setTheme, resolvedTheme } = useTheme();
  const mounted = useSyncExternalStore(subscribeToHydration, () => true, () => false);

  useEffect(() => {
    if (typeof window !== 'undefined') {
      window.scrollTo({ top: 0, left: 0, behavior: 'instant' });
      const rAF = requestAnimationFrame(() => {
        window.scrollTo({ top: 0, left: 0, behavior: 'instant' });
      });
      return () => cancelAnimationFrame(rAF);
    }
  }, [pathname]);

  const isStudentHome = pathname === '/student/home';
  const navItems = isClubAdminMode ? adminNavItems : (user ? studentNavItems : publicNavItems);

  const isActive = (item: { href: string; exactMatch?: boolean }) => {
    if (item.href === '/student/campus/discover') {
      return pathname === '/student/campus/discover' || pathname.startsWith('/student/campus/discover') || pathname.startsWith('/event/');
    }
    if (item.href === '/student/campus') {
      return pathname === '/student/campus' || pathname.startsWith('/student/campus/');
    }
    if (item.exactMatch === false) {
      return pathname === item.href || pathname.startsWith(`${item.href}/`);
    }
    return pathname === item.href;
  };

  const segments = pathname.split('/').filter(Boolean);
  const isDeepRoute = segments.length > (segments[1] === 'campus' || segments[1] === 'manage' ? 3 : 2);

  const isEditorial = pathname.startsWith('/student') || pathname.startsWith('/my') || pathname.startsWith('/projects') || pathname.startsWith('/students');
  const rawFirstName = user?.full_name?.split(' ')[0] || user?.email?.split('@')[0] || 'STUDENT';
  const displayFirstName = rawFirstName.toUpperCase();
  const initials = getInitials(user?.full_name, user?.email);

  const logoTargetHref = isClubAdminMode ? '/student/manage/club' : (user ? '/student/home' : '/login');

  const navLinkClass = (active: boolean) =>
    clsx(
      'px-3 py-1.5 rounded-lg text-[13px] font-medium transition-all duration-200 whitespace-nowrap',
      active
        ? 'bg-[#0057FF]/10 text-[#0057FF] dark:bg-[#7AA2FF]/15 dark:text-[#93B4FF] font-semibold'
        : 'text-[#475467] dark:text-[#A0A4B8] hover:text-[#0A0D14] dark:hover:text-white hover:bg-slate-100/80 dark:hover:bg-white/5'
    );

  return (
    <div className="min-h-screen flex flex-col font-sans pb-[64px] md:pb-0 bg-[#F8F9FA] text-[#0A0D14] dark:bg-[#050505] dark:text-[#F5F5F2] student-shell-wrapper">
      {/* Global Header (Desktop & Mobile) */}
      <header className={clsx(
        'sticky top-0 z-50 border-b border-slate-200/80 dark:border-white/10 text-[#0A0D14] dark:text-[#F5F5F2] transform-gpu student-app-header',
        isStudentHome ? 'bg-white dark:bg-[#050505]' : 'bg-white/95 dark:bg-[#050505] backdrop-blur-xl'
      )}>
        <div className="flex justify-between items-center w-full px-4 sm:px-6 lg:px-8 h-16 max-w-[1360px] mx-auto gap-4">
          {/* Brand & Mobile Back Button */}
          <div className="flex items-center gap-3 sm:gap-5 shrink-0">
            {isDeepRoute ? <BackButton className="md:hidden" /> : null}
            <Link
              aria-label="NST Events Home"
              href={logoTargetHref}
              className={clsx(
                'flex items-center gap-3 transition-opacity duration-200 hover:opacity-90 group',
                isDeepRoute ? 'hidden md:flex' : 'flex'
              )}
            >
              <div className="w-9 h-9 rounded-xl bg-gradient-to-br from-[#2563EB] to-[#0047FF] flex items-center justify-center shadow-[0_4px_14px_rgba(0,87,255,0.35)] shrink-0 text-white group-hover:scale-105 transition-transform duration-200">
                <NstLogoMark size={18} color="#FFFFFF" className="shrink-0" />
              </div>
              <div className="flex flex-col leading-none select-none">
                <div className="flex items-baseline gap-1 font-display font-extrabold text-[15px] tracking-tight">
                  <span className="text-[#0A0D14] dark:text-white brand-logo-text">NST</span>
                  <span className="text-[#0057FF] dark:text-[#7AA2FF]">EVENTS</span>
                </div>
                <span className="font-mono text-[9px] font-semibold tracking-[0.14em] uppercase text-[#667085] dark:text-[#8D90A2] mt-1 hidden sm:block">
                  STUDENT DEVELOPER CLUB
                </span>
              </div>
            </Link>
          </div>

          {/* Desktop Navigation */}
          <nav
            aria-label="Student Navigation"
            className="hidden md:flex items-center gap-1 lg:gap-1.5"
          >
            {!isClubAdminMode ? (
              user ? (
                <>
                  <Link
                    aria-current={isActive({ href: '/student/home' }) ? 'page' : undefined}
                    href="/student/home"
                    className={navLinkClass(isActive({ href: '/student/home' }))}
                  >
                    Home
                  </Link>

                  <div className="relative group/campus">
                    <Link
                      aria-current={isActive({ href: '/student/campus', exactMatch: false }) ? 'page' : undefined}
                      href="/student/campus"
                      className={clsx(
                        navLinkClass(isActive({ href: '/student/campus', exactMatch: false })),
                        'inline-flex items-center gap-1'
                      )}
                    >
                      <span>Campus events</span>
                      <ChevronDown className="w-3.5 h-3.5 transition-transform duration-200 group-hover/campus:rotate-180 opacity-70" />
                    </Link>

                    {/* Dropdown Menu */}
                    <div className="campus-dropdown-menu absolute top-full left-0 mt-1.5 w-48 rounded-xl bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 shadow-[0_12px_32px_rgba(15,23,42,0.12)] dark:shadow-[0_12px_32px_rgba(0,0,0,0.45)] opacity-0 invisible group-hover/campus:opacity-100 group-hover/campus:visible focus-within:opacity-100 focus-within:visible transition-all duration-150 z-50 p-1.5 before:content-[''] before:absolute before:-top-2 before:left-0 before:right-0 before:h-2">
                      <Link
                        href="/student/campus/discover"
                        className={clsx(
                          'campus-dropdown-item block px-3 py-2 rounded-lg text-[13px] font-medium transition-colors',
                          pathname === '/student/campus/discover' || pathname.startsWith('/student/campus/discover') || pathname.startsWith('/event/')
                            ? 'active bg-[#0057FF]/10 text-[#0057FF] dark:bg-[#7AA2FF]/15 dark:text-[#93B4FF] font-semibold'
                            : 'text-[#475467] dark:text-[#C3C5D9] hover:bg-slate-100 dark:hover:bg-white/5 hover:text-[#0A0D14] dark:hover:text-white'
                        )}
                      >
                        Discover
                      </Link>
                      <Link
                        href="/student/campus/clubs"
                        className={clsx(
                          'campus-dropdown-item block px-3 py-2 rounded-lg text-[13px] font-medium transition-colors',
                          pathname === '/student/campus/clubs' || pathname.startsWith('/student/campus/clubs')
                            ? 'active bg-[#0057FF]/10 text-[#0057FF] dark:bg-[#7AA2FF]/15 dark:text-[#93B4FF] font-semibold'
                            : 'text-[#475467] dark:text-[#C3C5D9] hover:bg-slate-100 dark:hover:bg-white/5 hover:text-[#0A0D14] dark:hover:text-white'
                        )}
                      >
                        Clubs
                      </Link>
                    </div>
                  </div>

                  <Link
                    aria-current={isActive({ href: '/student/events' }) ? 'page' : undefined}
                    href="/student/events"
                    className={navLinkClass(isActive({ href: '/student/events' }))}
                  >
                    My events
                  </Link>

                  <Link
                    aria-current={isActive({ href: '/projects', exactMatch: false }) ? 'page' : undefined}
                    href="/projects"
                    className={navLinkClass(isActive({ href: '/projects', exactMatch: false }))}
                  >
                    Projects
                  </Link>

                  <Link
                    aria-current={isActive({ href: '/students', exactMatch: false }) ? 'page' : undefined}
                    href="/students"
                    className={navLinkClass(isActive({ href: '/students', exactMatch: false }))}
                  >
                    Students
                  </Link>
                </>
              ) : (
                <>
                  <div className="relative group/campus">
                    <Link
                      aria-current={isActive({ href: '/student/campus', exactMatch: false }) ? 'page' : undefined}
                      href="/student/campus"
                      className={clsx(
                        navLinkClass(isActive({ href: '/student/campus', exactMatch: false })),
                        'inline-flex items-center gap-1'
                      )}
                    >
                      <span>Campus events</span>
                      <ChevronDown className="w-3.5 h-3.5 transition-transform duration-200 group-hover/campus:rotate-180 opacity-70" />
                    </Link>

                    <div className="campus-dropdown-menu absolute top-full left-0 mt-1.5 w-48 rounded-xl bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 shadow-[0_12px_32px_rgba(15,23,42,0.12)] dark:shadow-[0_12px_32px_rgba(0,0,0,0.45)] opacity-0 invisible group-hover/campus:opacity-100 group-hover/campus:visible focus-within:opacity-100 focus-within:visible transition-all duration-150 z-50 p-1.5 before:content-[''] before:absolute before:-top-2 before:left-0 before:right-0 before:h-2">
                      <Link
                        href="/student/campus/discover"
                        className={clsx(
                          'campus-dropdown-item block px-3 py-2 rounded-lg text-[13px] font-medium transition-colors',
                          pathname === '/student/campus/discover' || pathname.startsWith('/student/campus/discover') || pathname.startsWith('/event/')
                            ? 'active bg-[#0057FF]/10 text-[#0057FF] dark:bg-[#7AA2FF]/15 dark:text-[#93B4FF] font-semibold'
                            : 'text-[#475467] dark:text-[#C3C5D9] hover:bg-slate-100 dark:hover:bg-white/5 hover:text-[#0A0D14] dark:hover:text-white'
                        )}
                      >
                        Discover
                      </Link>
                      <Link
                        href="/student/campus/clubs"
                        className={clsx(
                          'campus-dropdown-item block px-3 py-2 rounded-lg text-[13px] font-medium transition-colors',
                          pathname === '/student/campus/clubs' || pathname.startsWith('/student/campus/clubs')
                            ? 'active bg-[#0057FF]/10 text-[#0057FF] dark:bg-[#7AA2FF]/15 dark:text-[#93B4FF] font-semibold'
                            : 'text-[#475467] dark:text-[#C3C5D9] hover:bg-slate-100 dark:hover:bg-white/5 hover:text-[#0A0D14] dark:hover:text-white'
                        )}
                      >
                        Clubs
                      </Link>
                    </div>
                  </div>

                  <Link
                    aria-current={isActive({ href: '/projects', exactMatch: false }) ? 'page' : undefined}
                    href="/projects"
                    className={navLinkClass(isActive({ href: '/projects', exactMatch: false }))}
                  >
                    Projects
                  </Link>

                  <Link
                    aria-current={isActive({ href: '/students', exactMatch: false }) ? 'page' : undefined}
                    href="/students"
                    className={navLinkClass(isActive({ href: '/students', exactMatch: false }))}
                  >
                    Students
                  </Link>
                </>
              )
            ) : (
              <>
                <Link
                  aria-current={isActive({ href: '/student/manage/club' }) ? 'page' : undefined}
                  href="/student/manage/club"
                  className={navLinkClass(isActive({ href: '/student/manage/club' }))}
                >
                  Club Hub
                </Link>
                <Link
                  aria-current={isActive({ href: '/student/manage/events', exactMatch: false }) ? 'page' : undefined}
                  href="/student/manage/events"
                  className={navLinkClass(isActive({ href: '/student/manage/events', exactMatch: false }))}
                >
                  Events
                </Link>
              </>
            )}
          </nav>

          {/* Right Actions */}
          <div className="flex items-center gap-2 sm:gap-2.5 shrink-0">
            {(!user || isPlatformAdmin(user) || isFacultyAdmin(user)) && (
              <Link
                href="/admin"
                className="hidden lg:inline-flex items-center px-2.5 py-1.5 rounded-lg font-mono text-[10px] font-bold uppercase tracking-wider text-[#475467] dark:text-[#A0A4B8] hover:text-[#0057FF] dark:hover:text-[#93B4FF] border border-slate-200 dark:border-white/15 hover:border-[#0057FF]/40 transition-colors"
              >
                ADMIN OPS &rarr;
              </Link>
            )}
            <ClubAdminToggle />

            {/* Theme Toggle */}
            {mounted ? (
              <button
                type="button"
                onClick={() => setTheme(resolvedTheme === 'light' ? 'dark' : 'light')}
                aria-label={`Switch to ${resolvedTheme === 'light' ? 'dark' : 'light'} mode`}
                title={`Switch to ${resolvedTheme === 'light' ? 'dark' : 'light'} mode`}
                className="w-9 h-9 rounded-lg flex items-center justify-center border border-slate-200 dark:border-white/15 bg-slate-50/80 dark:bg-white/5 text-[#475467] dark:text-[#E2E8F0] hover:text-[#0A0D14] dark:hover:text-white hover:border-slate-300 dark:hover:border-white/25 transition-colors cursor-pointer student-theme-toggle-btn"
              >
                {resolvedTheme === 'light' ? (
                  <Moon size={16} strokeWidth={2} />
                ) : (
                  <Sun size={16} strokeWidth={2} />
                )}
              </button>
            ) : (
              <div className="w-9 h-9" />
            )}

            {/* Notifications */}
            {user && <StudentNotificationPopover />}

            {/* User Profile Pill or Sign In */}
            {user ? (
              <Link
                aria-label="User Profile"
                href="/my/profile"
                title={displayFirstName}
                className="hidden md:inline-flex items-center justify-center h-9 px-3 rounded-lg bg-[#0057FF]/10 dark:bg-[#7AA2FF]/15 text-[#0057FF] dark:text-[#93B4FF] border border-[#0057FF]/20 dark:border-[#7AA2FF]/25 font-mono text-xs font-bold tracking-wider hover:bg-[#0057FF] hover:text-white dark:hover:bg-[#7AA2FF] dark:hover:text-[#090E1C] transition-colors student-user-badge"
              >
                {initials}
              </Link>
            ) : (
              <Link
                aria-label="Sign In"
                href="/login"
                className="hidden md:inline-flex items-center justify-center h-9 px-4 rounded-lg bg-[#0057FF] text-white font-semibold text-xs tracking-wide hover:bg-[#0046D1] transition-colors shadow-[0_2px_10px_rgba(0,87,255,0.28)]"
              >
                Sign in
              </Link>
            )}
          </div>
        </div>
      </header>

      {/* Main Content Area */}
      <div className={clsx('grow flex flex-col w-full', isEditorial ? '' : 'max-w-[1440px] mx-auto')}>
        {children}
      </div>

      {/* Global Student Footer */}
      <StudentFooter />

      {/* Mobile Bottom Navigation (Hidden on Desktop & Deep Routes) */}
      <nav
        aria-label="Mobile Navigation"
        className={clsx(
          'fixed bottom-0 w-full border-t border-slate-200 dark:border-white/10 z-50 md:hidden student-bottom-nav',
          isStudentHome ? 'bg-white dark:bg-[#0A0D14]' : 'bg-white/95 dark:bg-[#0A0D14]/95 backdrop-blur-xl',
          isDeepRoute && 'hidden'
        )}
      >
        <div className="flex justify-around items-center h-[64px] px-1">
          {navItems.map((item) => {
            const active = isActive(item);
            return (
              <Link
                key={item.label}
                href={item.href}
                className={clsx(
                  'flex flex-col items-center justify-center w-full h-full relative transition-colors nav-link-item',
                  active ? 'text-[#0057FF] dark:text-[#7AA2FF] nav-link-item-active' : 'text-[#667085] dark:text-[#A0A4B8] hover:text-[#0057FF]'
                )}
              >
                <item.icon className="w-5 h-5" strokeWidth={active ? 2.25 : 1.75} />
                <span className="text-[10px] mt-1 font-medium tracking-tight truncate max-w-[56px]">
                  {item.label}
                </span>
                {active && (
                  <div className="absolute top-0 w-8 h-0.5 rounded-full bg-[#0057FF] dark:bg-[#7AA2FF]" />
                )}
              </Link>
            );
          })}
        </div>
      </nav>
    </div>
  );
}
