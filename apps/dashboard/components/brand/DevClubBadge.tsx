'use client';

import React from 'react';
import { cn } from '../../lib/utils';
import { DEV_CLUB_NAME } from '../../lib/brand-config';

interface DevClubBadgeProps {
  variant?: 'terminal' | 'signature' | 'compact' | 'pill';
  size?: 'sm' | 'md' | 'lg';
  className?: string;
  onClick?: () => void;
  showPrefix?: boolean;
}

export function DevClubBadge({
  variant = 'terminal',
  size = 'md',
  className = '',
  onClick,
  showPrefix = true,
}: DevClubBadgeProps) {
  const sizeClasses = {
    sm: 'text-[10px] py-0.5 px-2 tracking-wider',
    md: 'text-xs py-1 px-2.5 tracking-widest',
    lg: 'text-sm py-1.5 px-3 tracking-widest',
  };

  const Component = onClick ? 'button' : 'div';

  if (variant === 'signature') {
    return (
      <Component
        type={onClick ? 'button' : undefined}
        onClick={onClick}
        className={cn(
          'inline-flex items-center gap-1.5 font-mono text-slate-500 dark:text-slate-400 transition-colors',
          onClick && 'hover:text-[#0057FF] dark:hover:text-blue-400 cursor-pointer',
          size === 'sm' ? 'text-[11px]' : size === 'lg' ? 'text-sm' : 'text-xs',
          className
        )}
      >
        <span>{showPrefix ? 'Crafted by' : ''}</span>
        <span className="font-semibold text-slate-900 dark:text-white hover:underline">{DEV_CLUB_NAME}</span>
      </Component>
    );
  }

  if (variant === 'compact') {
    return (
      <Component
        type={onClick ? 'button' : undefined}
        onClick={onClick}
        className={cn(
          'inline-flex items-center justify-center font-mono font-bold uppercase rounded-lg border border-slate-200 dark:border-white/15 bg-white dark:bg-[#111625] text-slate-900 dark:text-white hover:border-[#0057FF] hover:text-[#0057FF] transition-all',
          sizeClasses[size],
          onClick && 'cursor-pointer',
          className
        )}
      >
        [ NST/DEV ]
      </Component>
    );
  }

  if (variant === 'pill') {
    return (
      <Component
        type={onClick ? 'button' : undefined}
        onClick={onClick}
        className={cn(
          'inline-flex items-center gap-2 font-mono uppercase rounded-full border border-[#242530] bg-[#111113] text-[#9a9db0] hover:border-[#0047FF] hover:text-white transition-all',
          sizeClasses[size],
          onClick && 'cursor-pointer shadow-[0_0_10px_rgba(0,71,255,0.1)]',
          className
        )}
      >
        <span className="w-1.5 h-1.5 rounded-full bg-[#0047FF] animate-pulse" />
        <span>{DEV_CLUB_NAME}</span>
      </Component>
    );
  }

  // Default 'terminal'
  return (
    <Component
      type={onClick ? 'button' : undefined}
      onClick={onClick}
      className={cn(
        'inline-flex items-center gap-1.5 font-mono uppercase font-bold text-[#9a9db0] hover:text-white rounded-lg border border-[#242530] bg-[#0c0d12] hover:border-[#0047FF] transition-all',
        sizeClasses[size],
        onClick && 'cursor-pointer hover:shadow-[0_0_12px_rgba(0,71,255,0.2)]',
        className
      )}
    >
      <span className="text-[#0047FF]">[</span>
      <span>{DEV_CLUB_NAME}</span>
      <span className="text-[#0047FF]">]</span>
    </Component>
  );
}
