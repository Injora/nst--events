'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useCurrentUser } from '../../hooks/useCurrentUser';
import { Share2, Check, Settings } from 'lucide-react';

interface StudentDossierOwnerBannerProps {
  slug: string;
}

export function StudentDossierOwnerBanner({ slug }: StudentDossierOwnerBannerProps) {
  const { data: user } = useCurrentUser();
  const [copied, setCopied] = useState(false);

  // Check if current user is logged in
  const isOwner = user?.global_role === 'STUDENT'; // Client can navigate to profile anytime if student

  const handleCopyLink = () => {
    if (typeof window !== 'undefined') {
      navigator.clipboard.writeText(window.location.href);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  return (
    <div className="flex justify-between items-center flex-wrap gap-3 bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 rounded-2xl shadow-sm px-5 py-3.5 mb-7">
      <div className="flex items-center gap-2.5">
        <span className="w-2 h-2 rounded-full bg-emerald-500 inline-block" />
        <span className="font-mono text-xs font-semibold tracking-wide text-slate-800 dark:text-slate-100">
          NST Verified Portfolio · @{slug}
        </span>
      </div>

      <div className="flex items-center gap-2.5">
        <button
          onClick={handleCopyLink}
          className="bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/15 text-slate-700 dark:text-slate-200 rounded-xl text-xs font-semibold px-3.5 py-2 cursor-pointer inline-flex items-center gap-1.5 hover:bg-slate-100 dark:hover:bg-white/10 transition-colors"
        >
          {copied ? <Check size={13} className="text-emerald-500" /> : <Share2 size={13} />}
          <span>{copied ? 'Link copied' : 'Share dossier'}</span>
        </button>

        {isOwner && (
          <Link
            href="/my/profile"
            className="bg-[#0057FF] text-white rounded-xl text-xs font-semibold px-4 py-2 no-underline inline-flex items-center gap-1.5 hover:bg-[#0047d4] transition-colors shadow-sm"
          >
            <Settings size={13} />
            <span>Portfolio settings</span>
          </Link>
        )}
      </div>
    </div>
  );
}
