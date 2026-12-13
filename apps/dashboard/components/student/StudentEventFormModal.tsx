import React, { useState, useEffect, useMemo } from 'react';
import { Send, CheckCircle2, AlertCircle, Clock, ShieldAlert } from 'lucide-react';
import { useEventForm, useSubmitEventForm } from '../../hooks/useEventForms';
import { useProfileValues } from '../../hooks/useProfileValues';
import { Modal } from '../ui/Modal';
import { DynamicFieldInput } from '../forms/DynamicFieldInput';
import {
  validateFormResponses,
  toResponsePayload,
} from '../../lib/form-utils';

interface StudentEventFormModalProps {
  eventId: string;
  formId: string | null;
  formTitle: string;
  purpose: string;
  onClose: () => void;
  onSubmitted?: () => void;
}

export function StudentEventFormModal({
  eventId,
  formId,
  formTitle,
  purpose,
  onClose,
  onSubmitted,
}: StudentEventFormModalProps) {
  const { data: formDetails, isLoading } = useEventForm(eventId, formId);
  const { data: profileValues } = useProfileValues();
  const { mutateAsync: submitResponses, isPending: isSubmitting } = useSubmitEventForm(eventId);

  const [responses, setResponses] = useState<Record<string, string>>({});
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [isSuccess, setIsSuccess] = useState(false);
  const [prefilledFields, setPrefilledFields] = useState<Set<string>>(new Set());

  // Reset state when formId changes
  useEffect(() => {
    setResponses({});
    setFieldErrors({});
    setErrorMsg(null);
    setIsSuccess(false);
    setPrefilledFields(new Set());
  }, [formId]);

  // Prefill reusable fields from the student's saved profile values
  useEffect(() => {
    if (!formDetails?.fields || !profileValues) return;
    setResponses((prev) => {
      const next = { ...prev };
      const prefilled = new Set<string>();
      for (const field of formDetails.fields) {
        if (next[field.fieldDefinitionId] !== undefined) continue;
        const match = profileValues.find(
          (p) => p.fieldDefinitionId === field.fieldDefinitionId
        );
        if (match && match.value) {
          next[field.fieldDefinitionId] = match.value;
          prefilled.add(field.fieldDefinitionId);
        }
      }
      setPrefilledFields(prefilled);
      return next;
    });
  }, [formDetails, profileValues]);

  const handleFieldChange = (fieldDefId: string, value: string) => {
    setResponses((prev) => ({
      ...prev,
      [fieldDefId]: value,
    }));
    // Clear field-level error when user edits
    if (fieldErrors[fieldDefId]) {
      setFieldErrors((prev) => {
        const next = { ...prev };
        delete next[fieldDefId];
        return next;
      });
    }
  };

  const isClosed = useMemo(() => {
    if (!formDetails?.closeAt) return false;
    return new Date(formDetails.closeAt) <= new Date();
  }, [formDetails?.closeAt]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!formId || !formDetails) return;
    setErrorMsg(null);

    if (isClosed) {
      setErrorMsg('This form has closed for submissions.');
      return;
    }

    // Comprehensive client-side validation
    const validation = validateFormResponses(formDetails.fields, responses);
    if (!validation.isValid) {
      setFieldErrors(validation.errors);
      setErrorMsg(validation.firstError || 'Please fix the errors indicated below.');
      return;
    }

    setFieldErrors({});
    const formattedResponses = toResponsePayload(responses);

    try {
      await submitResponses({
        formId,
        responses: formattedResponses,
      });
      setIsSuccess(true);
      if (onSubmitted) onSubmitted();
      setTimeout(() => {
        onClose();
      }, 1500);
    } catch (err: any) {
      setErrorMsg(err.message || 'Failed to submit form. Please check your answers and try again.');
    }
  };

  return (
    <Modal
      isOpen={!!formId}
      onClose={onClose}
      title={`${purpose} // ${formTitle}`}
      maxWidth="max-w-2xl"
    >
      <div className="p-6">
        {isSuccess ? (
          <div className="py-12 text-center">
            <CheckCircle2 className="w-16 h-16 text-[#0057FF] dark:text-[#00E5FF] mx-auto mb-4 animate-bounce" />
            <h3 className="font-mono text-lg font-bold text-zinc-900 dark:text-white uppercase tracking-wider">
              TRANSMISSION SUCCESSFUL
            </h3>
            <p className="font-mono text-xs text-zinc-500 dark:text-[#a0a4b8] mt-2">
              Your responses have been recorded in the event ledger.
            </p>
          </div>
        ) : isLoading ? (
          <div className="py-16 text-center font-mono text-xs text-zinc-500 dark:text-[#a0a4b8] uppercase tracking-widest">
            LOADING EVENT FORM SPECIFICATIONS...
          </div>
        ) : !formDetails || formDetails.fields.length === 0 ? (
          <div className="py-12 text-center">
            <p className="font-mono text-xs text-zinc-500 dark:text-[#a0a4b8] uppercase">
              No input fields configured for this form.
            </p>
            <button
              type="button"
              onClick={onClose}
              className="mt-6 px-6 py-2 rounded-xl border border-slate-200 dark:border-white/15 text-slate-800 dark:text-white text-xs font-semibold cursor-pointer"
            >
              Close
            </button>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="space-y-6">
            {isClosed ? (
              <div className="p-3 rounded-xl bg-red-500/10 border border-red-500/30 text-red-600 dark:text-red-400 text-xs flex items-center gap-2">
                <ShieldAlert className="w-4 h-4 shrink-0" />
                <span>Form closed: The submission deadline has passed ({new Date(formDetails.closeAt!).toLocaleString()}).</span>
              </div>
            ) : formDetails.closeAt ? (
              <div className="p-3 rounded-xl bg-amber-500/10 border border-amber-500/30 text-xs text-amber-700 dark:text-amber-300 flex items-center gap-2">
                <Clock className="w-3.5 h-3.5 shrink-0" />
                Deadline: {new Date(formDetails.closeAt).toLocaleString()}
              </div>
            ) : null}

            {errorMsg && (
              <div className="p-3 rounded-xl bg-red-500/10 border border-red-500/30 text-red-600 dark:text-red-400 text-xs flex items-center gap-2">
                <AlertCircle className="w-4 h-4 shrink-0" />
                {errorMsg}
              </div>
            )}

            <div className="space-y-4 max-h-[55vh] overflow-y-auto pr-2">
              {formDetails.fields.map((field) => (
                <DynamicFieldInput
                  key={field.id}
                  field={field}
                  value={responses[field.fieldDefinitionId] || ''}
                  onChange={(val) => handleFieldChange(field.fieldDefinitionId, val)}
                  disabled={isSubmitting || isClosed}
                  error={fieldErrors[field.fieldDefinitionId]}
                  isPrefilled={prefilledFields.has(field.fieldDefinitionId)}
                />
              ))}
            </div>

            <div className="pt-4 border-t border-slate-100 dark:border-white/10 flex justify-end gap-3">
              <button
                type="button"
                onClick={onClose}
                disabled={isSubmitting}
                className="px-5 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-white/10 text-xs font-semibold transition-colors cursor-pointer"
              >
                {isClosed ? 'Close' : 'Cancel'}
              </button>
              {!isClosed && (
                <button
                  type="submit"
                  disabled={isSubmitting}
                  className="px-6 py-2.5 rounded-xl bg-[#0057FF] text-white hover:bg-[#0042c7] text-xs font-semibold flex items-center gap-2 shadow-sm disabled:opacity-50 transition-colors cursor-pointer"
                >
                  <Send className="w-3.5 h-3.5" />
                  {isSubmitting ? 'Submitting...' : 'Submit responses'}
                </button>
              )}
            </div>
          </form>
        )}
      </div>
    </Modal>
  );
}
