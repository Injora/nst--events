'use client';

import React, { useEffect, useRef } from 'react';
import { AlertTriangle, X } from 'lucide-react';

export interface ConfirmDialogProps {
  isOpen: boolean;
  onClose: () => void;
  onConfirm: () => void;
  title: string;
  message: React.ReactNode;
  confirmText?: string;
  cancelText?: string;
  isDestructive?: boolean;
  isLoading?: boolean;
  maxWidth?: string;
}

export function ConfirmDialog({
  isOpen,
  onClose,
  onConfirm,
  title,
  message,
  confirmText = 'CONFIRM',
  cancelText = 'CANCEL',
  isDestructive = true,
  isLoading = false,
  maxWidth = 'max-w-md',
}: ConfirmDialogProps) {
  const overlayRef = useRef<HTMLDivElement>(null);
  const confirmButtonRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    const handleEscape = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !isLoading) onClose();
    };
    if (isOpen) {
      document.addEventListener('keydown', handleEscape);
      document.body.style.overflow = 'hidden';
      // Auto-focus confirm or cancel button for keyboard navigation accessibility
      setTimeout(() => {
        confirmButtonRef.current?.focus();
      }, 50);
    }
    return () => {
      document.removeEventListener('keydown', handleEscape);
      document.body.style.overflow = 'unset';
    };
  }, [isOpen, isLoading, onClose]);

  if (!isOpen) return null;

  return (
    <div
      ref={overlayRef}
      onClick={(e) => {
        if (e.target === overlayRef.current && !isLoading) onClose();
      }}
      className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/70 backdrop-blur-md p-4 transition-opacity animate-in fade-in duration-200"
      role="alertdialog"
      aria-modal="true"
      aria-labelledby="confirm-dialog-title"
      aria-describedby="confirm-dialog-message"
    >
      <div
        className={`bg-white dark:bg-[#111625] w-full ${maxWidth} rounded-2xl border border-slate-200 dark:border-white/10 flex flex-col shadow-2xl animate-in zoom-in-95 duration-200 relative overflow-hidden text-slate-900 dark:text-slate-50`}
      >
        {/* Header */}
        <div className="flex items-center justify-between px-5 py-4 border-b border-slate-100 dark:border-white/10 bg-slate-50/70 dark:bg-[#0B101D]">
          <div className="flex items-center gap-2.5">
            {isDestructive && (
              <AlertTriangle className="w-5 h-5 text-red-500 shrink-0" aria-hidden="true" />
            )}
            <h2
              id="confirm-dialog-title"
              className="text-base font-bold text-slate-900 dark:text-white tracking-tight"
            >
              {title}
            </h2>
          </div>
          <button
            onClick={onClose}
            disabled={isLoading}
            className="rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-white/5 hover:bg-red-500 hover:border-red-500 text-slate-500 dark:text-slate-400 hover:text-white p-1.5 transition-colors cursor-pointer focus:outline-none focus-visible:ring-2 focus-visible:ring-[#0057FF]"
            aria-label="Close dialog"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Body Message */}
        <div className="p-5 bg-white dark:bg-[#111625]">
          <div
            id="confirm-dialog-message"
            className="text-sm text-slate-600 dark:text-slate-300 leading-relaxed"
          >
            {message}
          </div>
        </div>

        {/* Footer Actions */}
        <div className="px-5 py-4 border-t border-slate-100 dark:border-white/10 bg-slate-50/70 dark:bg-[#0B101D] flex justify-end gap-2.5">
          <button
            type="button"
            onClick={onClose}
            disabled={isLoading}
            className="px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 bg-white hover:bg-slate-100 dark:bg-white/5 dark:hover:bg-white/10 text-slate-700 dark:text-slate-200 text-xs font-semibold transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-[#0057FF] disabled:opacity-50 cursor-pointer"
          >
            {cancelText}
          </button>

          <button
            ref={confirmButtonRef}
            type="button"
            onClick={onConfirm}
            disabled={isLoading}
            className={`px-5 py-2 rounded-xl text-xs font-semibold transition-colors shadow-sm focus:outline-none focus-visible:ring-2 focus-visible:ring-[#0057FF] disabled:opacity-50 cursor-pointer ${
              isDestructive
                ? 'bg-red-600 text-white hover:bg-red-700'
                : 'bg-[#0057FF] text-white hover:bg-[#0042c7]'
            }`}
          >
            {isLoading ? 'Processing...' : confirmText}
          </button>
        </div>
      </div>
    </div>
  );
}
