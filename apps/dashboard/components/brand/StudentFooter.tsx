'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { NstLogoMark } from './NstLogo';
import { DevClubCreditsModal } from './DevClubCreditsModal';
import {
  DEV_CLUB_GITHUB_URL,
  DASHBOARD_APP_VERSION,
} from '../../lib/brand-config';
import { ExternalLink } from 'lucide-react';

export function StudentFooter() {
  const [creditsOpen, setCreditsOpen] = useState(false);

  return (
    <>
      <footer className="w-full bg-[#090E1C] text-[#E2E8F0] border-t border-white/10 mt-auto pb-[env(safe-area-inset-bottom,0px)]">
        <div className="max-w-[1360px] mx-auto px-4 sm:px-6 lg:px-8 py-10 flex flex-col md:flex-row items-start md:items-center justify-between gap-8">
          {/* Brand Column */}
          <div className="flex flex-col gap-2.5">
            <div className="flex items-center gap-3">
              <div className="w-9 h-9 rounded-xl bg-gradient-to-br from-[#2563EB] to-[#0047FF] flex items-center justify-center shadow-[0_4px_14px_rgba(0,87,255,0.35)] shrink-0 text-white">
                <NstLogoMark size={18} color="#FFFFFF" />
              </div>
              <div>
                <div className="font-display font-extrabold text-[15px] tracking-tight leading-none">
                  <span className="text-white">NST </span>
                  <span className="text-[#7AA2FF]">EVENTS</span>
                </div>
                <div className="font-mono text-[9px] font-semibold tracking-[0.14em] uppercase text-[#94A3B8] mt-1">
                  NST STUDENT DEVELOPER CLUB
                </div>
              </div>
            </div>
            <p className="text-xs text-[#94A3B8] leading-relaxed max-w-sm">
              One place for campus events, registrations and community.
              <br />
              Newton School of Technology &middot; ADYPU Pune
            </p>
          </div>

          {/* Navigation & Community Links */}
          <div className="flex flex-wrap items-center gap-x-6 gap-y-3 text-xs font-medium">
            <Link
              href="/student/home"
              className="text-[#CBD5E1] hover:text-white transition-colors"
            >
              Home
            </Link>
            <Link
              href="/student/campus/discover"
              className="text-[#CBD5E1] hover:text-white transition-colors"
            >
              Events
            </Link>
            <Link
              href="/projects"
              className="text-[#CBD5E1] hover:text-white transition-colors"
            >
              Projects
            </Link>
            <Link
              href="/students"
              className="text-[#CBD5E1] hover:text-white transition-colors"
            >
              Directory
            </Link>
            <a
              href={DEV_CLUB_GITHUB_URL}
              target="_blank"
              rel="noopener noreferrer"
              className="text-[#CBD5E1] hover:text-white transition-colors inline-flex items-center gap-1"
            >
              GitHub <ExternalLink className="w-3 h-3" />
            </a>
            <button
              type="button"
              onClick={() => setCreditsOpen(true)}
              className="text-[#93B4FF] hover:text-white transition-colors cursor-pointer bg-transparent border-none p-0 text-xs font-medium"
            >
              Credits &middot; v{DASHBOARD_APP_VERSION}
            </button>
          </div>
        </div>
      </footer>

      <DevClubCreditsModal
        isOpen={creditsOpen}
        onClose={() => setCreditsOpen(false)}
      />
    </>
  );
}
