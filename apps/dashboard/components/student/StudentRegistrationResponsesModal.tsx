import React from 'react';
import { useQuery } from '@tanstack/react-query';
import { apiClient } from '../../lib/api';
import { Modal } from '../ui/Modal';

interface StudentRegistrationResponsesModalProps {
  eventId: string;
  registrationId: string | null;
  onClose: () => void;
}

export function StudentRegistrationResponsesModal({ eventId, registrationId, onClose }: StudentRegistrationResponsesModalProps) {
  const { data, isLoading } = useQuery({
    queryKey: ['registration-responses', eventId, registrationId],
    queryFn: async () => {
      if (!registrationId) return null;
      const res = await apiClient<{ data: any[] }>(`/v1/events/${eventId}/registrations/${registrationId}/responses`);
      return res.data;
    },
    enabled: !!registrationId,
  });

  return (
    <Modal
      isOpen={!!registrationId}
      onClose={onClose}
      title="REGISTRATION RESPONSES"
    >
      <div className="p-6">
        {isLoading ? (
          <div className="text-slate-500 dark:text-slate-400 text-sm text-center py-8">
            Loading responses...
          </div>
        ) : !data || data.length === 0 ? (
          <div className="text-slate-500 dark:text-slate-400 text-sm text-center py-8 rounded-2xl border border-dashed border-slate-200 dark:border-white/15 bg-slate-50 dark:bg-[#0B101D]">
            No custom responses found for this registration.
          </div>
        ) : (
          <div className="space-y-3">
            {data.map((response) => (
              <div key={response.id} className="rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-[#0B101D] p-4">
                <div className="text-xs font-semibold text-slate-500 dark:text-slate-400 mb-1">
                  {response.fieldDefinition?.label || 'Unknown Field'}
                </div>
                <div className="text-sm text-slate-900 dark:text-white">
                  {response.fieldDefinition?.fieldType === 'URL' ? (
                    <a href={response.value} target="_blank" rel="noopener noreferrer" className="text-[#0057FF] dark:text-blue-400 hover:underline break-all">
                      {response.value}
                    </a>
                  ) : (
                    <span className="break-words">{response.value || '-'}</span>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
        
        <div className="mt-6 flex justify-end">
          <button
            onClick={onClose}
            className="px-5 py-2 rounded-xl border border-slate-200 dark:border-white/15 text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-white/10 font-semibold text-xs transition-colors cursor-pointer"
          >
            Close
          </button>
        </div>
      </div>
    </Modal>
  );
}
