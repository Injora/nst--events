'use client';

import React, { useEffect, useRef } from 'react';
import { X } from 'lucide-react';

interface ModalProps {
  isOpen: boolean;
  onClose: () => void;
  title: string;
  children: React.ReactNode;
  maxWidth?: string;
}

export function Modal({ isOpen, onClose, title, children, maxWidth = 'max-w-lg' }: ModalProps) {
  const overlayRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const handleEscape = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    if (isOpen) {
      document.addEventListener('keydown', handleEscape);
      document.body.style.overflow = 'hidden';
    }
    return () => {
      document.removeEventListener('keydown', handleEscape);
      document.body.style.overflow = 'unset';
    };
  }, [isOpen, onClose]);

  if (!isOpen) return null;

  return (
    <div 
      ref={overlayRef}
      onClick={(e) => {
        if (e.target === overlayRef.current) onClose();
      }}
      className="fixed inset-0 z-50 flex items-end md:items-center justify-center bg-slate-950/70 backdrop-blur-md p-4 md:p-6 transition-opacity animate-in fade-in duration-200"
      role="dialog"
      aria-modal="true"
      aria-labelledby="modal-dialog-title"
    >
      <div 
        className={`bg-white dark:bg-[#111625] w-full ${maxWidth} rounded-2xl border border-slate-200 dark:border-white/10 flex flex-col max-h-[90vh] shadow-2xl animate-in slide-in-from-bottom-4 md:slide-in-from-bottom-0 md:zoom-in-95 duration-200 relative overflow-hidden text-slate-900 dark:text-slate-50`}
      >
        <div className="flex items-center justify-between px-6 py-4 border-b border-slate-100 dark:border-white/10 bg-slate-50/70 dark:bg-[#0B101D] shrink-0">
          <h2 
            id="modal-dialog-title"
            className="text-lg font-bold text-slate-900 dark:text-white tracking-tight" 
          >
            {title}
          </h2>
          <button 
            onClick={onClose}
            className="rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-white/5 hover:bg-red-500 hover:border-red-500 text-slate-500 dark:text-slate-400 hover:text-white p-1.5 transition-colors cursor-pointer"
            aria-label="Close modal"
          >
            <X className="w-4 h-4" />
          </button>
        </div>
        <div className="overflow-y-auto bg-white dark:bg-[#111625] text-slate-900 dark:text-slate-100">
          {children}
        </div>
      </div>
    </div>
  );
}
