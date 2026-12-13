import React from 'react';
import { CheckSquare, Square, AlertCircle, Sparkles } from 'lucide-react';
export interface DynamicFormFieldInputItem {
  fieldDefinitionId: string;
  isRequired: boolean;
  order?: number;
  fieldDefinition: {
    id?: string;
    label: string;
    key?: string;
    fieldType: string;
    isReusable?: boolean;
    options?: string[] | null;
  };
}

interface DynamicFieldInputProps {
  field: DynamicFormFieldInputItem;
  value: string;
  onChange: (value: string) => void;
  disabled?: boolean;
  error?: string | null;
  isPrefilled?: boolean;
}

export function DynamicFieldInput({
  field,
  value,
  onChange,
  disabled,
  error,
  isPrefilled,
}: DynamicFieldInputProps) {
  const def = field.fieldDefinition;
  const options = def.options || [];

  const handleMultiSelectToggle = (option: string) => {
    let current: string[] = [];
    try {
      const parsed = value ? JSON.parse(value) : [];
      if (Array.isArray(parsed)) current = parsed;
    } catch {
      current = [];
    }
    const next = current.includes(option)
      ? current.filter((item) => item !== option)
      : [...current, option];
    onChange(JSON.stringify(next));
  };

  const fieldInputId = `dynamic-field-${field.fieldDefinitionId}`;

  const borderClass = error
    ? 'border-red-500 focus:border-red-500'
    : 'border-slate-200 dark:border-white/15 focus:border-[#0057FF] dark:focus:border-blue-400';

  const inputClasses = `w-full rounded-xl bg-white dark:bg-[#0B101D] border ${borderClass} px-3.5 py-2.5 text-slate-900 dark:text-white text-sm focus:outline-none focus-visible:ring-2 focus-visible:ring-[#0057FF] disabled:opacity-50 transition-colors`;

  return (
    <div
      className={`p-4 rounded-2xl bg-slate-50 dark:bg-[#0B101D]/80 border ${
        error ? 'border-red-300 dark:border-red-500/60' : 'border-slate-200 dark:border-white/10'
      } space-y-2.5 transition-all`}
    >
      <div className="flex items-baseline justify-between gap-2 flex-wrap">
        <label htmlFor={fieldInputId} className="text-xs font-semibold text-slate-900 dark:text-white flex items-center gap-1.5">
          <span>{def.label}</span>
          {field.isRequired && <span className="text-red-500">*</span>}
          {isPrefilled && (
            <span className="font-mono text-[10px] text-[#0057FF] dark:text-blue-300 bg-blue-50 dark:bg-blue-500/15 border border-blue-200 dark:border-blue-500/30 px-2 py-0.5 rounded-full inline-flex items-center gap-1">
              <Sparkles className="w-2.5 h-2.5" />
              Profile
            </span>
          )}
        </label>
        <span className="font-mono text-[10px] text-slate-500 dark:text-slate-400 tracking-wider uppercase">
          {def.fieldType}
        </span>
      </div>

      {(def.fieldType === 'TEXT' ||
        def.fieldType === 'URL' ||
        def.fieldType === 'EMAIL' ||
        def.fieldType === 'NUMBER' ||
        def.fieldType === 'PHONE') && (
        <input
          id={fieldInputId}
          name={def.key || field.fieldDefinitionId}
          type={
            def.fieldType === 'NUMBER'
              ? 'number'
              : def.fieldType === 'EMAIL'
                ? 'email'
                : def.fieldType === 'PHONE'
                  ? 'tel'
                  : def.fieldType === 'URL'
                    ? 'url'
                    : 'text'
          }
          disabled={disabled}
          required={field.isRequired}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          placeholder={
            def.fieldType === 'URL'
              ? 'https://...'
              : def.fieldType === 'EMAIL'
                ? 'name@example.com'
                : def.fieldType === 'PHONE'
                  ? '+1 (555) 000-0000'
                  : def.fieldType === 'NUMBER'
                    ? '0'
                    : 'Type your response...'
          }
          className={inputClasses}
        />
      )}

      {def.fieldType === 'SELECT' && (
        <select
          id={fieldInputId}
          name={def.key || field.fieldDefinitionId}
          disabled={disabled}
          required={field.isRequired}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          className={inputClasses}
        >
          <option value="">Select an option...</option>
          {options.map((opt, i) => (
            <option key={i} value={opt}>
              {opt}
            </option>
          ))}
        </select>
      )}

      {def.fieldType === 'RADIO' && (
        <div className="space-y-2 pt-1">
          {options.map((opt, i) => {
            const isSelected = value === opt;
            return (
              <label
                key={i}
                onClick={() => !disabled && onChange(opt)}
                className={`flex items-center gap-2.5 p-2.5 border cursor-pointer font-mono text-xs transition-all ${
                  isSelected
                    ? 'bg-[#0057FF]/10 dark:bg-[#00E5FF]/10 border-[#0057FF] dark:border-[#00E5FF] text-zinc-950 dark:text-white'
                    : 'bg-white dark:bg-[#090a0f] border-black/10 dark:border-white/10 text-zinc-600 dark:text-[#a0a4b8] hover:border-black/30 dark:hover:border-white/30'
                } ${disabled ? 'opacity-50 cursor-not-allowed' : ''}`}
              >
                <div
                  className={`w-3.5 h-3.5 rounded-full border flex items-center justify-center ${
                    isSelected ? 'border-[#0057FF] dark:border-[#00E5FF]' : 'border-zinc-400 dark:border-white/30'
                  }`}
                >
                  {isSelected && <div className="w-2 h-2 rounded-full bg-[#0057FF] dark:bg-[#00E5FF]" />}
                </div>
                <span>{opt}</span>
              </label>
            );
          })}
        </div>
      )}

      {def.fieldType === 'MULTI_SELECT' && (
        <div className="space-y-2 pt-1">
          {options.map((opt, i) => {
            let selectedList: string[] = [];
            try {
              const parsed = value ? JSON.parse(value) : [];
              if (Array.isArray(parsed)) selectedList = parsed;
            } catch {
              selectedList = [];
            }
            const isChecked = selectedList.includes(opt);
            return (
              <label
                key={i}
                onClick={() => !disabled && handleMultiSelectToggle(opt)}
                className={`flex items-center gap-2.5 p-2.5 border cursor-pointer font-mono text-xs transition-all ${
                  isChecked
                    ? 'bg-[#0057FF]/10 dark:bg-[#00E5FF]/10 border-[#0057FF] dark:border-[#00E5FF] text-zinc-950 dark:text-white'
                    : 'bg-white dark:bg-[#090a0f] border-black/10 dark:border-white/10 text-zinc-600 dark:text-[#a0a4b8] hover:border-black/30 dark:hover:border-white/30'
                } ${disabled ? 'opacity-50 cursor-not-allowed' : ''}`}
              >
                {isChecked ? (
                  <CheckSquare className="w-4 h-4 text-[#0057FF] dark:text-[#00E5FF] shrink-0" />
                ) : (
                  <Square className="w-4 h-4 text-zinc-400 dark:text-white/30 shrink-0" />
                )}
                <span>{opt}</span>
              </label>
            );
          })}
        </div>
      )}

      {error && (
        <div className="text-[11px] text-[#FF3B30] font-mono flex items-center gap-1.5 pt-1">
          <AlertCircle className="w-3.5 h-3.5 shrink-0" />
          <span>{error}</span>
        </div>
      )}
    </div>
  );
}
