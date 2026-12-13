'use client';

import React, { useEffect } from 'react';
import { X, ExternalLink, Users, Code } from 'lucide-react';
import {
  DEV_CLUB_NAME,
  DEV_CLUB_MISSION,
  DEV_CLUB_GITHUB_URL,
  DEV_CLUB_CONTRIBUTORS_URL,
  DEV_CLUB_PROJECT_LEAD_URL,
  DASHBOARD_APP_VERSION,
} from '../../lib/brand-config';
import { NstLogoMark } from './NstLogo';

function GithubIcon({ className = 'w-4 h-4' }: { className?: string }) {
  return (
    <svg className={className} viewBox="0 0 24 24" fill="currentColor">
      <path d="M12 0C5.37 0 0 5.37 0 12c0 5.31 3.435 9.795 8.205 11.385.6.105.825-.255.825-.57 0-.285-.015-1.23-.015-2.235-3.015.555-3.795-.735-4.035-1.41-.135-.345-.72-1.41-1.23-1.695-.42-.225-1.02-.78-.015-.795.945-.015 1.62.87 1.845 1.23 1.08 1.815 2.805 1.305 3.495.99.105-.78.42-1.305.765-1.605-2.67-.3-5.46-1.335-5.46-5.925 0-1.305.465-2.385 1.23-3.225-.12-.3-.54-1.53.12-3.18 0 0 1.005-.315 3.3 1.23.96-.27 1.98-.405 3-.405s2.04.135 3 .405c2.295-1.56 3.3-1.23 3.3-1.23.66 1.65.24 2.88.12 3.18.765.84 1.23 1.905 1.23 3.225 0 4.605-2.805 5.625-5.475 5.925.435.375.81 1.095.81 2.22 0 1.605-.015 2.895-.015 3.3 0 .315.225.69.825.57A12.02 12.02 0 0024 12c0-6.63-5.37-12-12-12z" />
    </svg>
  );
}

interface DevClubCreditsModalProps {
  isOpen: boolean;
  onClose: () => void;
}

export function DevClubCreditsModal({ isOpen, onClose }: DevClubCreditsModalProps) {
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    if (isOpen) {
      document.addEventListener('keydown', handleKeyDown);
      document.body.style.overflow = 'hidden';
    }
    return () => {
      document.removeEventListener('keydown', handleKeyDown);
      document.body.style.overflow = 'unset';
    };
  }, [isOpen, onClose]);

  if (!isOpen) return null;

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="dev-club-credits-title"
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 backdrop-blur-sm p-4 sm:p-6"
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div className="w-full max-w-lg border border-[#d1d3df] dark:border-[#434656] bg-[#ffffff] dark:bg-[#1b1b1b] text-[#131313] dark:text-[#e2e2e2]">
        {/* Header */}
        <div className="px-5 py-3 border-b border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#1f1f1f] flex items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            <span className="w-2 h-2 bg-[#0046d1] dark:bg-[#b7c4ff] shrink-0" />
            <span className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#131313] dark:text-[#e2e2e2]">
              ABOUT {'//'} {DEV_CLUB_NAME}
            </span>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close dialog"
            className="w-7 h-7 border border-[#d1d3df] dark:border-[#434656] bg-[#ffffff] dark:bg-[#1b1b1b] text-[#434656] dark:text-[#c3c5d9] hover:border-[#0046d1] dark:hover:border-[#b7c4ff] hover:text-[#0046d1] dark:hover:text-[#b7c4ff] flex items-center justify-center transition-colors cursor-pointer shrink-0"
          >
            <X className="w-3.5 h-3.5" />
          </button>
        </div>

        {/* Body */}
        <div className="p-5 sm:p-6">
          {/* Brand row */}
          <div className="flex items-center gap-4 mb-5">
            <div className="w-12 h-12 bg-[#0046d1] dark:bg-[#b7c4ff] text-white dark:text-[#002682] border border-[#0046d1] dark:border-[#b7c4ff] flex items-center justify-center shrink-0">
              <NstLogoMark size={26} color="currentColor" />
            </div>
            <div>
              <h2
                id="dev-club-credits-title"
                className="font-display font-extrabold text-lg sm:text-xl uppercase tracking-tight leading-tight text-[#131313] dark:text-[#e2e2e2] mb-0.5"
              >
                {DEV_CLUB_NAME}
              </h2>
              <div className="font-mono text-[11px] font-bold tracking-widest uppercase text-[#0046d1] dark:text-[#b7c4ff]">
                Newton School of Technology
              </div>
            </div>
          </div>

          {/* Mission */}
          <div className="border border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#141414] p-3.5 mb-4">
            <div className="font-mono text-[10px] font-bold tracking-widest uppercase text-[#434656] dark:text-[#8d90a2] mb-1">
              MISSION
            </div>
            <p className="text-xs sm:text-sm text-[#131313] dark:text-[#c3c5d9] leading-relaxed">
              {DEV_CLUB_MISSION}
            </p>
          </div>

          {/* Build metadata */}
          <div className="border border-[#d1d3df] dark:border-[#434656] divide-y divide-[#d1d3df] dark:divide-[#434656] mb-4 font-mono text-xs">
            <div className="flex justify-between items-center px-3.5 py-2">
              <span className="text-[11px] font-bold tracking-wider uppercase text-[#434656] dark:text-[#8d90a2]">
                APPLICATION
              </span>
              <span className="font-bold text-[#131313] dark:text-[#e2e2e2]">
                NST Events Platform
              </span>
            </div>
            <div className="flex justify-between items-center px-3.5 py-2">
              <span className="text-[11px] font-bold tracking-wider uppercase text-[#434656] dark:text-[#8d90a2]">
                DASHBOARD VERSION
              </span>
              <span className="font-bold text-[#131313] dark:text-[#e2e2e2]">
                v{DASHBOARD_APP_VERSION}
              </span>
            </div>
            <div className="flex justify-between items-center px-3.5 py-2">
              <span className="text-[11px] font-bold tracking-wider uppercase text-[#434656] dark:text-[#8d90a2]">
                ORGANIZATION
              </span>
              <span className="font-bold text-[#131313] dark:text-[#e2e2e2]">
                NST-SDC
              </span>
            </div>
          </div>

          {/* Official links */}
          <div className="font-mono text-[10px] font-bold tracking-widest uppercase text-[#434656] dark:text-[#8d90a2] mb-2">
            OFFICIAL LINKS
          </div>

          <div className="space-y-1.5">
            <a
              href={DEV_CLUB_GITHUB_URL}
              target="_blank"
              rel="noopener noreferrer"
              className="flex items-center justify-between px-3.5 py-2.5 border border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#141414] text-[#131313] dark:text-[#e2e2e2] hover:border-[#0046d1] dark:hover:border-[#b7c4ff] transition-colors group"
            >
              <span className="flex items-center gap-2.5">
                <GithubIcon className="w-4 h-4 text-[#434656] dark:text-[#c3c5d9] group-hover:text-[#0046d1] dark:group-hover:text-[#b7c4ff] transition-colors shrink-0" />
                <span className="font-mono text-xs font-bold tracking-wider uppercase">
                  NST-SDC ORG
                </span>
              </span>
              <ExternalLink className="w-3.5 h-3.5 text-[#74777f] dark:text-[#8d90a2] group-hover:text-[#0046d1] dark:group-hover:text-[#b7c4ff] transition-colors" />
            </a>

            <a
              href={DEV_CLUB_CONTRIBUTORS_URL}
              target="_blank"
              rel="noopener noreferrer"
              className="flex items-center justify-between px-3.5 py-2.5 border border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#141414] text-[#131313] dark:text-[#e2e2e2] hover:border-[#0046d1] dark:hover:border-[#b7c4ff] transition-colors group"
            >
              <span className="flex items-center gap-2.5">
                <Users className="w-4 h-4 text-[#434656] dark:text-[#c3c5d9] group-hover:text-[#0046d1] dark:group-hover:text-[#b7c4ff] transition-colors shrink-0" />
                <span className="font-mono text-xs font-bold tracking-wider uppercase">
                  PROJECT CONTRIBUTORS
                </span>
              </span>
              <ExternalLink className="w-3.5 h-3.5 text-[#74777f] dark:text-[#8d90a2] group-hover:text-[#0046d1] dark:group-hover:text-[#b7c4ff] transition-colors" />
            </a>

            <a
              href={DEV_CLUB_PROJECT_LEAD_URL}
              target="_blank"
              rel="noopener noreferrer"
              className="flex items-center justify-between px-3.5 py-2.5 border border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#141414] text-[#131313] dark:text-[#e2e2e2] hover:border-[#0046d1] dark:hover:border-[#b7c4ff] transition-colors group"
            >
              <span className="flex items-center gap-2.5">
                <Code className="w-4 h-4 text-[#434656] dark:text-[#c3c5d9] group-hover:text-[#0046d1] dark:group-hover:text-[#b7c4ff] transition-colors shrink-0" />
                <span className="font-mono text-xs font-bold tracking-wider uppercase">
                  PROJECT LEAD
                </span>
              </span>
              <ExternalLink className="w-3.5 h-3.5 text-[#74777f] dark:text-[#8d90a2] group-hover:text-[#0046d1] dark:group-hover:text-[#b7c4ff] transition-colors" />
            </a>
          </div>
        </div>

        {/* Footer */}
        <div className="px-5 py-3 border-t border-[#d1d3df] dark:border-[#434656] bg-[#f7f7f7] dark:bg-[#0e0e0e] flex justify-end">
          <button
            type="button"
            onClick={onClose}
            className="px-4 py-2 font-mono text-xs font-bold tracking-wider uppercase border border-[#d1d3df] dark:border-[#434656] bg-[#ffffff] dark:bg-[#1b1b1b] text-[#131313] dark:text-[#e2e2e2] hover:border-[#0046d1] dark:hover:border-[#b7c4ff] transition-colors cursor-pointer"
          >
            [ CLOSE ]
          </button>
        </div>
      </div>
    </div>
  );
}
