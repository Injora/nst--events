'use client';

import React, { useState, useEffect } from 'react';
import Link from 'next/link';
import { QRCodeSVG } from 'qrcode.react';
import {
  Smartphone,
  QrCode,
  ExternalLink,
  Download,
  CheckCircle2,
  AlertTriangle,
  ArrowRight,
  Sparkles,
} from 'lucide-react';

interface EventRegistrationHandoffProps {
  eventId: string;
  eventSlug: string;
  eventTitle: string;
  registrationStatus: 'UPCOMING' | 'NOT_STARTED' | 'OPEN' | 'CLOSING_SOON' | 'CLOSED';
  registrationMode?: 'REQUIRED' | 'NOT_REQUIRED';
  registrationType?: string;
  isRestricted?: boolean;
}

export function EventRegistrationHandoff({
  eventId,
  eventSlug,
  eventTitle,
  registrationStatus,
  registrationMode,
  registrationType,
  isRestricted = false,
}: EventRegistrationHandoffProps) {
  const [isMobile, setIsMobile] = useState<boolean>(false);
  const [platform, setPlatform] = useState<'ios' | 'android' | 'desktop'>('desktop');
  const [showQrModal, setShowQrModal] = useState<boolean>(false);
  const [isAttemptingOpen, setIsAttemptingOpen] = useState<boolean>(false);

  useEffect(() => {
    const ua = navigator.userAgent.toLowerCase();
    const isIos = /iphone|ipad|ipod/.test(ua);
    const isAndroid = /android/.test(ua);

    if (isIos) {
      setIsMobile(true);
      setPlatform('ios');
    } else if (isAndroid) {
      setIsMobile(true);
      setPlatform('android');
    } else {
      setIsMobile(false);
      setPlatform('desktop');
    }
  }, []);

  const deepLink = `nstevents://register?slug=${encodeURIComponent(eventSlug)}&eventId=${encodeURIComponent(eventId)}`;
  const storeLink =
    platform === 'ios'
      ? 'https://apps.apple.com/app/nst-events/id000000000'
      : `https://play.google.com/store/apps/details?id=org.nstsdc.events&referrer=slug%3D${encodeURIComponent(eventSlug)}%26eventId%3D${encodeURIComponent(eventId)}`;

  const [hasPromptedInstall, setHasPromptedInstall] = useState<boolean>(false);

  const handleMobileAppLaunch = () => {
    setIsAttemptingOpen(true);
    const start = Date.now();

    // 1. Attempt deep link trigger
    window.location.href = deepLink;

    // 2. Set fallback timeout for store redirect if app not installed
    setTimeout(() => {
      setIsAttemptingOpen(false);
      if (!document.hidden && Date.now() - start < 3000) {
        setHasPromptedInstall(true);
        window.location.href = storeLink;
      }
    }, 2000);
  };

  if (registrationMode === 'NOT_REQUIRED') {
    return (
      <div className="rounded-xl border border-black/10 dark:border-zinc-800 bg-zinc-50 dark:bg-zinc-950/70 p-6 text-center">
        <span className="inline-block px-3 py-1 rounded text-xs font-mono font-bold tracking-wider uppercase bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/30 mb-3">
          NO REGISTRATION REQUIRED
        </span>
        <h4 className="text-base font-bold text-zinc-900 dark:text-zinc-300">Open Event &mdash; Walk-ins Welcome</h4>
        <p className="text-xs text-zinc-600 dark:text-zinc-500 mt-1">This is an open informational event. You do not need to register in advance.</p>
      </div>
    );
  }

  if (registrationStatus === 'CLOSED') {
    return (
      <div className="rounded-xl border border-black/10 dark:border-zinc-800 bg-zinc-50 dark:bg-zinc-950/70 p-6 text-center">
        <span className="inline-block px-3 py-1 rounded text-xs font-mono font-bold tracking-wider uppercase bg-zinc-200 dark:bg-zinc-900 text-zinc-700 dark:text-zinc-500 border border-zinc-300 dark:border-zinc-800 mb-3">
          REGISTRATION CLOSED
        </span>
        <h4 className="text-base font-bold text-zinc-900 dark:text-zinc-300">Registration is no longer accepting submissions</h4>
        <p className="text-xs text-zinc-600 dark:text-zinc-500 mt-1">This event has reached its registration deadline.</p>
      </div>
    );
  }

  if (registrationStatus === 'NOT_STARTED' || registrationStatus === 'UPCOMING') {
    return (
      <div className="rounded-xl border border-black/10 dark:border-zinc-800 bg-zinc-50 dark:bg-zinc-950/70 p-6 text-center">
        <span className="inline-block px-3 py-1 rounded text-xs font-mono font-bold tracking-wider uppercase bg-[#0057FF]/10 text-[#0057FF] border border-[#0057FF]/30 mb-3">
          REGISTRATION NOT STARTED
        </span>
        <h4 className="text-base font-bold text-zinc-900 dark:text-zinc-300">Registration Opens Soon</h4>
        <p className="text-xs text-zinc-600 dark:text-zinc-500 mt-1">Check back once the registration window officially commences.</p>
      </div>
    );
  }

  const isClosingSoon = registrationStatus === 'CLOSING_SOON';

  return (
    <div className="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] p-6 sm:p-8 relative overflow-hidden shadow-lg">
      {/* Subtle background glow */}
      <div
        className={`absolute -top-24 -right-24 w-48 h-48 rounded-full blur-3xl pointer-events-none ${
          isClosingSoon ? 'bg-amber-500/10' : 'bg-[#0057FF]/10'
        }`}
      />

      <div className="relative z-10 flex flex-col md:flex-row items-stretch md:items-center justify-between gap-6">
        <div>
          {isClosingSoon ? (
            <div className="flex items-center space-x-2 text-xs font-mono text-amber-600 dark:text-amber-400 font-semibold tracking-wider uppercase mb-2">
              <AlertTriangle className="w-4 h-4" />
              <span>REGISTRATION CLOSING SOON</span>
            </div>
          ) : (
            <div className="flex items-center space-x-2 text-xs font-mono text-[#0057FF] dark:text-blue-400 font-semibold tracking-wider uppercase mb-2">
              <Sparkles className="w-4 h-4" />
              <span>OFFICIAL REGISTRATION</span>
            </div>
          )}
          <h3 className="text-2xl font-extrabold tracking-tight text-slate-900 dark:text-white">
            SECURE YOUR PASS
          </h3>
          <p className="text-xs sm:text-sm text-slate-600 dark:text-slate-400 mt-1 max-w-lg">
            Institutional account (@adypu.edu.in or @newtonschool.co) required. Complete registration and claim attendance passes in the NST Events App or web portal.
          </p>
        </div>

        {/* Action Buttons */}
        <div className="flex flex-col sm:flex-row items-stretch gap-3">
          {isMobile ? (
            <div className="flex flex-col gap-2">
              <button
                onClick={handleMobileAppLaunch}
                disabled={isAttemptingOpen}
                className="px-6 py-3 bg-[#0057FF] hover:bg-[#0042c7] text-white font-semibold text-xs rounded-xl transition-colors shadow-sm flex items-center justify-center space-x-2 cursor-pointer"
              >
                <Smartphone className="w-4 h-4" />
                <span>{isAttemptingOpen ? 'Opening app...' : 'Register in app'}</span>
              </button>
              {hasPromptedInstall && (
                <div className="p-3 bg-slate-50 dark:bg-[#0B101D] border border-slate-200 dark:border-white/10 rounded-xl text-xs text-slate-600 dark:text-slate-400 text-left max-w-xs">
                  <span className="font-semibold text-[#0057FF] dark:text-blue-400">Step 2:</span> Once installation finishes from the store, return here and tap <span className="text-slate-900 dark:text-white font-semibold">Register in app</span> to restore your selected event pass.
                </div>
              )}
            </div>
          ) : (
            <>
              <button
                onClick={() => setShowQrModal(true)}
                className="px-6 py-3 bg-[#0057FF] hover:bg-[#0042c7] text-white font-semibold text-xs rounded-xl transition-colors shadow-sm flex items-center justify-center space-x-2 cursor-pointer"
              >
                <QrCode className="w-4 h-4" />
                <span>SCAN TO REGISTER</span>
              </button>
              <Link
                href={`/student/events/${eventId}`}
                className="px-5 py-3 bg-slate-100 hover:bg-slate-200 dark:bg-white/5 dark:hover:bg-white/10 border border-slate-200 dark:border-white/15 text-slate-900 dark:text-white font-semibold text-xs rounded-xl transition-colors flex items-center justify-center space-x-2 no-underline"
              >
                <span>CONTINUE ON WEB</span>
                <ArrowRight className="w-3.5 h-3.5" />
              </Link>
            </>
          )}
        </div>
      </div>

      {/* Desktop QR Modal */}
      {showQrModal && (
        <div className="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-md flex items-center justify-center p-4">
          <div className="bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 max-w-md w-full rounded-2xl p-6 sm:p-8 relative shadow-2xl">
            <div className="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-white/10">
              <div className="flex items-center space-x-2">
                <QrCode className="w-5 h-5 text-[#0057FF] dark:text-blue-400" />
                <span className="text-xs font-bold uppercase tracking-wider text-slate-800 dark:text-slate-200">
                  Scan with phone camera
                </span>
              </div>
              <button
                onClick={() => setShowQrModal(false)}
                className="text-slate-500 hover:text-slate-900 dark:hover:text-white text-xs font-semibold cursor-pointer"
              >
                Close
              </button>
            </div>

            <div className="my-6 flex flex-col items-center">
              <div className="p-4 bg-white rounded-xl shadow-inner border border-slate-200 dark:border-transparent">
                <QRCodeSVG value={deepLink} size={200} level="H" includeMargin />
              </div>
              <p className="mt-4 text-center text-xs text-slate-600 dark:text-slate-400">
                Opens <strong>{eventTitle}</strong> directly in the NST Events App for one-tap registration.
              </p>
            </div>

            <div className="flex flex-col gap-2 pt-2 border-t border-slate-100 dark:border-white/10 text-center">
              <Link
                href={`/student/events/${eventId}`}
                className="w-full py-2.5 text-xs font-semibold text-slate-700 dark:text-slate-200 hover:text-slate-950 dark:hover:text-white bg-slate-100 dark:bg-white/5 border border-slate-200 dark:border-white/10 rounded-xl transition-colors no-underline"
              >
                Or continue using web browser →
              </Link>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
