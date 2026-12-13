import Link from 'next/link';
import { ArrowRight, AlertTriangle } from 'lucide-react';

export default function NotFound() {
  return (
    <div className="flex min-h-screen w-full flex-col items-center justify-center bg-[#F8FAFC] dark:bg-[#070B14] text-slate-900 dark:text-slate-50 p-6 relative overflow-hidden font-sans">
      <div className="relative z-10 max-w-lg w-full rounded-3xl bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 p-8 md:p-10 shadow-xl flex flex-col gap-6 text-left">
        <div className="flex items-center justify-between border-b border-slate-100 dark:border-white/10 pb-4">
          <div className="flex items-center gap-2">
            <span className="w-2.5 h-2.5 rounded-full bg-red-500 inline-block animate-pulse" />
            <span className="font-mono text-xs font-semibold uppercase tracking-wider text-red-600 dark:text-red-400">
              Error 404
            </span>
          </div>
          <span className="font-mono text-[11px] text-slate-500 dark:text-slate-400">
            Page not found
          </span>
        </div>

        <div>
          <h1 className="text-3xl md:text-4xl font-extrabold tracking-tight text-slate-900 dark:text-white leading-tight mb-3">
            Resource not found
          </h1>
          <p className="text-sm text-slate-600 dark:text-slate-400 leading-relaxed">
            The requested campus endpoint, event page, or directory profile does not exist or has moved.
          </p>
        </div>

        <div className="p-4 rounded-2xl bg-amber-50 dark:bg-amber-500/10 border border-amber-200 dark:border-amber-500/25 text-xs text-amber-800 dark:text-amber-200 flex items-center gap-3">
          <AlertTriangle className="w-5 h-5 text-amber-500 shrink-0" />
          <span>Verify the URL or return to the student portal to continue browsing.</span>
        </div>

        <div className="pt-2 flex flex-col sm:flex-row gap-3">
          <Link
            href="/student/home"
            className="flex-1 inline-flex items-center justify-center gap-2 rounded-xl text-xs font-semibold px-6 py-3.5 bg-[#0057FF] text-white hover:bg-[#0042c7] shadow-sm transition-colors no-underline"
          >
            Return to Home <ArrowRight className="w-4 h-4" />
          </Link>
          <Link
            href="/student/events"
            className="inline-flex items-center justify-center gap-2 rounded-xl text-xs font-semibold px-6 py-3.5 bg-slate-100 dark:bg-white/5 text-slate-800 dark:text-slate-200 hover:bg-slate-200 dark:hover:bg-white/10 border border-slate-200 dark:border-white/15 transition-colors no-underline"
          >
            Browse Events
          </Link>
        </div>
      </div>
    </div>
  );
}
