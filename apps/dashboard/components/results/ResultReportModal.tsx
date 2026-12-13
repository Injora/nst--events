'use client';

import React, { useState } from 'react';
import { Flag, X, CheckCircle2, AlertTriangle } from 'lucide-react';
import { eventResultsApi } from '@/lib/event-results-api';

interface ResultReportModalProps {
  eventId: string;
  eventTitle: string;
}

export function ResultReportModal({ eventId, eventTitle }: ResultReportModalProps) {
  const [isOpen, setIsOpen] = useState(false);
  const [reason, setReason] = useState('');
  const [details, setDetails] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [success, setSuccess] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!reason.trim() || !details.trim()) {
      setError('Please provide both a reason and detailed description.');
      return;
    }

    try {
      setSubmitting(true);
      setError(null);
      await eventResultsApi.submitReport(eventId, {
        reason: reason.trim(),
        details: details.trim(),
      });
      setSuccess(true);
    } catch (err: any) {
      setError(err.message || 'Failed to submit report. Please try again.');
    } finally {
      setSubmitting(false);
    }
  };

  const handleClose = () => {
    setIsOpen(false);
    setReason('');
    setDetails('');
    setError(null);
    setSuccess(false);
  };

  return (
    <>
      <button
        onClick={() => setIsOpen(true)}
        className="flex items-center gap-2 px-3.5 py-2 rounded-xl bg-slate-100 dark:bg-white/5 border border-slate-200 dark:border-white/15 text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white hover:border-slate-300 dark:hover:border-white/30 text-xs font-semibold transition-all cursor-pointer"
      >
        <Flag className="w-3.5 h-3.5" />
        <span>Report inaccuracy or dispute</span>
      </button>

      {isOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/70 backdrop-blur-md">
          <div className="w-full max-w-lg rounded-2xl bg-white dark:bg-[#111625] border border-slate-200 dark:border-white/10 p-6 shadow-2xl flex flex-col gap-4 relative text-slate-900 dark:text-slate-50">
            <div className="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-white/10">
              <div className="flex items-center gap-2 text-[#0057FF] dark:text-blue-400">
                <Flag className="w-4 h-4" />
                <h3 className="text-sm font-bold text-slate-900 dark:text-white">
                  Report result inaccuracy
                </h3>
              </div>
              <button onClick={handleClose} className="rounded-lg p-1 text-slate-400 hover:text-slate-900 dark:hover:text-white cursor-pointer" aria-label="Close">
                <X className="w-4 h-4" />
              </button>
            </div>

            {success ? (
              <div className="py-6 flex flex-col items-center text-center gap-3">
                <CheckCircle2 className="w-10 h-10 text-emerald-500" />
                <h4 className="text-sm font-bold text-slate-900 dark:text-white">
                  Report submitted
                </h4>
                <p className="text-xs text-slate-600 dark:text-slate-400 max-w-sm">
                  Your report regarding results for <span className="text-slate-900 dark:text-white font-semibold">{eventTitle}</span> has been logged. Event organizers and faculty administrators will review the official record.
                </p>
                <button
                  onClick={handleClose}
                  className="mt-3 px-4 py-2 rounded-xl bg-[#0057FF] text-white text-xs font-semibold cursor-pointer"
                >
                  Close
                </button>
              </div>
            ) : (
              <form onSubmit={handleSubmit} className="flex flex-col gap-3.5">
                <p className="text-xs text-slate-600 dark:text-slate-400">
                  Submit an issue regarding misspelling, missing team member recognitions, or placement inaccuracies for this event.
                </p>

                {error && (
                  <div className="p-3 rounded-xl bg-red-50 dark:bg-red-950/40 border border-red-200 dark:border-red-500/40 text-red-700 dark:text-red-300 text-xs flex items-center gap-2">
                    <AlertTriangle className="w-4 h-4 flex-shrink-0" />
                    <span>{error}</span>
                  </div>
                )}

                <div>
                  <label htmlFor="report-reason" className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                    Subject / Category
                  </label>
                  <input
                    id="report-reason"
                    name="reason"
                    type="text"
                    required
                    value={reason}
                    onChange={(e) => setReason(e.target.value)}
                    placeholder="e.g. Unrecognized team member / name spelling"
                    className="w-full rounded-xl bg-slate-50 dark:bg-[#0B101D] border border-slate-200 dark:border-white/15 px-3 py-2 text-xs text-slate-900 dark:text-white outline-none focus:border-[#0057FF]"
                  />
                </div>

                <div>
                  <label htmlFor="report-details" className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                    Detailed Explanation
                  </label>
                  <textarea
                    id="report-details"
                    name="details"
                    required
                    rows={4}
                    value={details}
                    onChange={(e) => setDetails(e.target.value)}
                    placeholder="Provide full details, team name, registration email, and correct information..."
                    className="w-full rounded-xl bg-slate-50 dark:bg-[#0B101D] border border-slate-200 dark:border-white/15 px-3 py-2 text-xs text-slate-900 dark:text-white outline-none focus:border-[#0057FF]"
                  />
                </div>

                <div className="flex items-center justify-end gap-2.5 pt-2">
                  <button
                    type="button"
                    onClick={handleClose}
                    className="px-4 py-2 rounded-xl border border-slate-200 dark:border-white/15 text-xs font-semibold text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-white/10 cursor-pointer"
                  >
                    Cancel
                  </button>

                  <button
                    type="submit"
                    disabled={submitting}
                    className="px-4 py-2 rounded-xl bg-[#0057FF] text-white text-xs font-semibold hover:bg-[#0042c7] transition-colors shadow-sm disabled:opacity-50 cursor-pointer"
                  >
                    {submitting ? 'Submitting...' : 'Submit report'}
                  </button>
                </div>
              </form>
            )}
          </div>
        </div>
      )}
    </>
  );
}
