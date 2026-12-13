'use client';
/* eslint-disable @typescript-eslint/no-explicit-any, react-hooks/set-state-in-effect */

import React, { useState, useEffect, use } from 'react';
import { useRouter } from 'next/navigation';
import { ArrowLeft, Save, Send, AlertCircle, CheckCircle2 } from 'lucide-react';
import Link from 'next/link';
import { useEventDetail } from '../../../../../../../hooks/useEventDetail';
import { useUpdateEvent } from '../../../../../../../hooks/useUpdateEvent';
import { useEventLifecycle } from '../../../../../../../hooks/useEventLifecycle';
import { useClubAdmin } from '../../../../../../../components/layout/ClubAdminProvider';
import { useAcademicBatches } from '../../../../../../../hooks/useAcademicBatches';
import { useClubs } from '../../../../../../../hooks/useClubs';
import { StudentFormStudio } from '../../../../../../../components/student/StudentFormStudio';
import { MultiSelect } from '../../../../../components/MultiSelect';
import { Modal } from '../../../../../../../components/ui/Modal';
import { EVENT_TYPES } from '@nst/shared';

const BANNER_PRESETS = [
  {
    label: 'Cyber Hackathon',
    category: 'HACKATHON',
    url: 'https://images.unsplash.com/photo-1526374965328-7f61d4dc18c5?auto=format&fit=crop&w=1200&q=80',
  },
  {
    label: 'Code & Dev Workshop',
    category: 'WORKSHOP',
    url: 'https://images.unsplash.com/photo-1517694712202-14dd9538aa97?auto=format&fit=crop&w=1200&q=80',
  },
  {
    label: 'Design & Neon Jam',
    category: 'OTHER',
    url: 'https://images.unsplash.com/photo-1550745165-9bc0b252726f?auto=format&fit=crop&w=1200&q=80',
  },
  {
    label: 'Keynote & Tech Talk',
    category: 'SEMINAR',
    url: 'https://images.unsplash.com/photo-1540575467063-178a50c2df87?auto=format&fit=crop&w=1200&q=80',
  },
  {
    label: 'Campus Cultural Fest',
    category: 'CULTURAL',
    url: 'https://images.unsplash.com/photo-1514525253161-7a46d19cd819?auto=format&fit=crop&w=1200&q=80',
  },
  {
    label: 'E-Sports & Gaming Arena',
    category: 'COMPETITION',
    url: 'https://images.unsplash.com/photo-1511512578047-dfb367046420?auto=format&fit=crop&w=1200&q=80',
  },
];

const formatLocalDate = (d: Date) => {
  const year = d.getFullYear();
  const month = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
};

const formatLocalTime = (d: Date) => {
  const hours = String(d.getHours()).padStart(2, '0');
  const minutes = String(d.getMinutes()).padStart(2, '0');
  return `${hours}:${minutes}`;
};

const toIsoDateTime = (dateStr: string, timeStr: string): string | null => {
  if (!dateStr) return null;
  const time = timeStr ? (timeStr.length === 5 ? `${timeStr}:00` : timeStr) : '00:00:00';
  const d = new Date(`${dateStr}T${time}`);
  if (isNaN(d.getTime())) return null;
  return d.toISOString();
};

const extractErrorMessage = (err: any): string => {
  if (!err) return 'Failed to save draft changes';
  if (typeof err === 'string') return err;
  if (err.data?.error) return err.data.error;
  if (err.data?.message) return err.data.message;
  if (err.data?.detail) return err.data.detail;
  if (Array.isArray(err.data?.issues) && err.data.issues.length > 0) {
    return err.data.issues.map((i: any) => i.message || `${i.path?.join('.')}: invalid`).join(', ');
  }
  if (err.message) return err.message;
  return 'Failed to save draft changes. Please verify all fields.';
};

export default function ManageEventEditPage({ params }: { params: Promise<{ id: string }> }) {
  const { id: eventId } = use(params);
  const router = useRouter();
  const { isHydrated } = useClubAdmin();
  const { data: event, isLoading: isLoadingEvent } = useEventDetail(eventId);
  const updateEvent = useUpdateEvent(eventId);
  const { submitMutation } = useEventLifecycle();

  const { data: batchesData } = useAcademicBatches();
  const { data: clubsData } = useClubs();

  const eligibleClubs = clubsData?.data?.map(c => ({ id: c.id, name: c.name })) || [];

  const [formData, setFormData] = useState({
    title: '',
    description: '',
    banner_url: '',
    startDate: '',
    startTime: '',
    endDate: '',
    endTime: '',
    registrationStartDate: '',
    registrationStartTime: '',
    registrationEndDate: '',
    registrationEndTime: '',
    location_name: '',
    event_type: 'WORKSHOP',
    visibility: 'PUBLIC',
    registration_type: 'INDIVIDUAL',
    attendance_type: 'SINGLE',
    max_capacity: '',
    max_participants: '',
    minimum_team_size: '',
    maximum_team_size: '',
    audience: 'ALL_STUDENTS',
    audience_batch_ids: [] as string[],
    collaborating_club_ids: [] as string[]
  });

  const [saveError, setSaveError] = useState<string | null>(null);
  const [saveSuccess, setSaveSuccess] = useState<boolean>(false);
  const [isSubmitModalOpen, setIsSubmitModalOpen] = useState(false);
  const [submitError, setSubmitError] = useState<string | null>(null);

  useEffect(() => {
    if (event) {
      const metadata = event.metadata as any || {};
      const collabs = (event.eventClubs || [])
        .filter(ec => !ec.isPrimary)
        .map(ec => ec.clubId);

      // Parse start and end times in local timezone
      const start = new Date(event.startTime);
      let end = new Date(event.endTime);
      if (isNaN(end.getTime()) || end.getTime() <= start.getTime()) {
        // Fallback: If corrupt or end <= start, default end to start + 2 hours
        end = new Date(start.getTime() + 2 * 60 * 60 * 1000);
      }

      const startDate = formatLocalDate(start);
      const startTime = formatLocalTime(start);
      const endDate = formatLocalDate(end);
      const endTime = formatLocalTime(end);

      let registrationStartDate = '';
      let registrationStartTime = '';
      if (event.registrationStartTime) {
        const regStart = new Date(event.registrationStartTime);
        registrationStartDate = formatLocalDate(regStart);
        registrationStartTime = formatLocalTime(regStart);
      }

      let registrationEndDate = '';
      let registrationEndTime = '';
      if (event.registrationEndTime) {
        const regEnd = new Date(event.registrationEndTime);
        registrationEndDate = formatLocalDate(regEnd);
        registrationEndTime = formatLocalTime(regEnd);
      }

      setFormData({
        title: event.title || '',
        description: event.description || '',
        banner_url: metadata.banner_url || '',
        startDate,
        startTime,
        endDate,
        endTime,
        registrationStartDate,
        registrationStartTime,
        registrationEndDate,
        registrationEndTime,
        location_name: event.locationName || '',
        event_type: event.eventType || 'WORKSHOP',
        visibility: event.visibility || 'PUBLIC',
        registration_type: event.registrationType || 'INDIVIDUAL',
        attendance_type: (event.attendanceType as any) || metadata.attendance_type || 'SINGLE',
        max_capacity: event.maxCapacity ? String(event.maxCapacity) : '',
        max_participants: (event as any).maxParticipants ? String((event as any).maxParticipants) : '',
        minimum_team_size: metadata.minimum_team_size ? String(metadata.minimum_team_size) : '',
        maximum_team_size: metadata.maximum_team_size ? String(metadata.maximum_team_size) : '',
        audience: (event.audience as any) || metadata.audience || 'ALL_STUDENTS',
        audience_batch_ids: event.audienceBatchIds || metadata.audience_batch_ids || [],
        collaborating_club_ids: collabs
      });
    }
  }, [event]);

  // If not draft or published, or locked, kick out to view/manage
  useEffect(() => {
    if (isHydrated && event && event.state !== 'DRAFT' && event.state !== 'PUBLISHED') {
      router.push(`/student/events/${eventId}/manage`);
    }
  }, [isHydrated, event, eventId, router]);

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>) => {
    const { name, value } = e.target;
    setFormData(prev => ({ ...prev, [name]: value }));
    if (saveError) setSaveError(null);
  };

  const handleMultiSelectChange = (name: string, values: string[]) => {
    setFormData(prev => ({ ...prev, [name]: values }));
    if (saveError) setSaveError(null);
  };

  const handleSaveDraft = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaveError(null);
    setSaveSuccess(false);

    if (!formData.title || formData.title.trim().length < 3) {
      setSaveError('Event title must be at least 3 characters long.');
      return;
    }

    const startDateTime = toIsoDateTime(formData.startDate, formData.startTime);
    if (!startDateTime) {
      setSaveError('Please provide a valid event start date and time.');
      return;
    }

    const endDateTime = toIsoDateTime(formData.endDate, formData.endTime);
    if (!endDateTime) {
      setSaveError('Please provide a valid event end date and time.');
      return;
    }

    if (new Date(startDateTime).getTime() >= new Date(endDateTime).getTime()) {
      setSaveError('Event start time must be before end time.');
      return;
    }

    if (!formData.registrationStartDate || !formData.registrationStartTime) {
      setSaveError('Registration start date and time are required for Club Admins.');
      return;
    }

    if (!formData.registrationEndDate || !formData.registrationEndTime) {
      setSaveError('Registration end date and time are required for Club Admins.');
      return;
    }

    const regStartIso = toIsoDateTime(formData.registrationStartDate, formData.registrationStartTime);
    if (!regStartIso) {
      setSaveError('Invalid registration start date or time.');
      return;
    }
    const registration_start_time = regStartIso;

    const regEndIso = toIsoDateTime(formData.registrationEndDate, formData.registrationEndTime);
    if (!regEndIso) {
      setSaveError('Invalid registration end date or time.');
      return;
    }
    const registration_end_time = regEndIso;

    if (registration_start_time && registration_end_time) {
      if (new Date(registration_start_time).getTime() >= new Date(registration_end_time).getTime()) {
        setSaveError('Registration start time must be before registration end time.');
        return;
      }
    }

    if (registration_start_time && new Date(registration_start_time).getTime() >= new Date(endDateTime).getTime()) {
      setSaveError('Registration start time must be before event end time.');
      return;
    }

    if (registration_end_time && new Date(registration_end_time).getTime() > new Date(endDateTime).getTime()) {
      setSaveError('Registration end time must be less than or equal to event end time.');
      return;
    }

    if (formData.audience === 'SPECIFIC_BATCHES' && (!formData.audience_batch_ids || formData.audience_batch_ids.length === 0)) {
      setSaveError('Please select at least one batch for Specific Batches audience.');
      return;
    }

    if (formData.registration_type === 'TEAM') {
      const min = parseInt(formData.minimum_team_size, 10);
      const max = parseInt(formData.maximum_team_size, 10);
      if (isNaN(min) || min < 1) {
        setSaveError('Minimum team size must be an integer greater than or equal to 1.');
        return;
      }
      if (isNaN(max) || max < min) {
        setSaveError('Maximum team size must be greater than or equal to minimum team size.');
        return;
      }
    }

    const maxCapacity = formData.max_capacity ? parseInt(formData.max_capacity, 10) : null;
    if (formData.max_capacity && (isNaN(maxCapacity!) || maxCapacity! < 1)) {
      setSaveError('Maximum capacity must be a positive integer.');
      return;
    }

    const maxParticipants = formData.registration_type === 'TEAM'
      ? (formData.max_participants ? parseInt(formData.max_participants, 10) : null)
      : null;
    if (formData.registration_type === 'TEAM' && formData.max_participants && (isNaN(maxParticipants!) || maxParticipants! < 1)) {
      setSaveError('Maximum participants must be a positive integer.');
      return;
    }

    const metadata: Record<string, any> = {
      ...((event?.metadata as any) || {}),
    };

    if (formData.banner_url?.trim()) {
      metadata.banner_url = formData.banner_url.trim();
    } else {
      delete metadata.banner_url;
    }

    if (formData.registration_type === 'TEAM') {
      metadata.minimum_team_size = parseInt(formData.minimum_team_size, 10);
      metadata.maximum_team_size = parseInt(formData.maximum_team_size, 10);
    } else {
      delete metadata.minimum_team_size;
      delete metadata.maximum_team_size;
    }

    const payload: any = {
      title: formData.title.trim(),
      description: formData.description?.trim() || undefined,
      start_time: startDateTime,
      end_time: endDateTime,
      registration_start_time,
      registration_end_time,
      location_name: formData.location_name?.trim() || undefined,
      event_type: formData.event_type,
      visibility: formData.visibility,
      registration_type: formData.registration_type,
      attendance_type: formData.attendance_type,
      audience: formData.audience,
      audience_batch_ids: formData.audience === 'SPECIFIC_BATCHES' ? formData.audience_batch_ids : [],
      max_capacity: maxCapacity,
      max_participants: maxParticipants,
      metadata,
    };

    updateEvent.mutate(payload, {
      onSuccess: () => {
        setSaveSuccess(true);
        router.push(`/student/events/${eventId}/manage`);
      },
      onError: (err: any) => {
        const msg = extractErrorMessage(err);
        setSaveError(msg);
      }
    });
  };

  const handleConfirmSubmit = () => {
    setSubmitError(null);
    submitMutation.mutate(eventId, {
      onSuccess: () => {
        setIsSubmitModalOpen(false);
        router.push(`/student/events/${eventId}/manage`);
      },
      onError: (err: any) => {
        setSubmitError(err?.data?.error || err?.message || 'Failed to submit event for approval');
      }
    });
  };

  if (isLoadingEvent || !event) {
    return (
      <div className="w-full h-36 flex items-center justify-center rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625]">
        <div className="flex items-center gap-2.5">
          <div className="w-4 h-4 border-2 border-[#0057FF] border-t-transparent rounded-full animate-spin" />
          <span className="text-xs font-mono uppercase tracking-wider text-slate-500 dark:text-slate-400">
            Loading event specification...
          </span>
        </div>
      </div>
    );
  }

  const inputClass =
    'w-full bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/15 rounded-xl px-3.5 py-2.5 text-sm text-slate-900 dark:text-slate-100 focus:border-[#0057FF] focus:outline-none transition-colors';
  const labelClass =
    'block text-[11px] font-mono font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1.5';

  return (
    <div className="space-y-6 font-sans">
      
      {/* Top action bar */}
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 border-b border-slate-200 dark:border-white/10 pb-4">
        <div>
          <Link 
            href={`/student/events/${eventId}/manage`}
            className="inline-flex items-center gap-2 text-xs font-semibold text-[#0057FF] dark:text-blue-400 hover:underline transition-colors mb-1 no-underline"
          >
            <ArrowLeft className="w-4 h-4" /> Discard Edits
          </Link>
          <h1 className="text-2xl font-bold text-slate-900 dark:text-white tracking-tight">
            Edit Event Parameters
          </h1>
        </div>
        {event.state === 'DRAFT' && (
          <button 
            onClick={() => setIsSubmitModalOpen(true)}
            disabled={submitMutation.isPending || updateEvent.isPending}
            className="px-5 py-2.5 rounded-xl bg-emerald-600 text-white font-semibold text-xs hover:bg-emerald-700 transition-colors flex items-center gap-2 shadow-sm whitespace-nowrap disabled:opacity-50 cursor-pointer"
          >
            <Send className="w-4 h-4" />
            {submitMutation.isPending ? 'Submitting...' : 'Submit for Approval'}
          </button>
        )}
      </div>

      <form onSubmit={handleSaveDraft} className="space-y-8 p-6 md:p-8 rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#111625] shadow-sm">
        
        {saveError && (
          <div className="p-4 rounded-xl bg-red-50 dark:bg-red-500/10 border border-red-200 dark:border-red-500/30 text-red-700 dark:text-red-300 flex items-start gap-3">
            <AlertCircle className="w-5 h-5 flex-shrink-0 mt-0.5" />
            <div>
              <h4 className="text-xs font-bold uppercase tracking-wider">Cannot Save Changes</h4>
              <p className="text-xs mt-1 text-red-600 dark:text-red-300/90">{saveError}</p>
            </div>
          </div>
        )}

        {saveSuccess && (
          <div className="p-4 rounded-xl bg-emerald-50 dark:bg-emerald-500/10 border border-emerald-200 dark:border-emerald-500/30 text-emerald-700 dark:text-emerald-300 flex items-center gap-3">
            <CheckCircle2 className="w-5 h-5 flex-shrink-0" />
            <span className="text-xs font-semibold">
              {event.state === 'DRAFT' ? 'Draft changes saved successfully! Redirecting...' : 'Changes saved successfully! Redirecting...'}
            </span>
          </div>
        )}

        {/* Basic Info */}
        <section className="space-y-4">
          <div className="flex items-center gap-2 border-b border-slate-100 dark:border-white/10 pb-2.5 mb-4">
            <span className="w-2 h-2 rounded-full bg-[#0057FF] inline-block" />
            <h2 className="text-xs font-mono font-semibold tracking-wider text-slate-900 dark:text-white uppercase">Core Specification</h2>
          </div>
          
          <div>
            <label className={labelClass}>Event Title *</label>
            <input 
              required
              minLength={3}
              maxLength={255}
              type="text"
              name="title"
              value={formData.title}
              onChange={handleChange}
              className={inputClass}
            />
          </div>

          <div>
            <label className={labelClass}>Description</label>
            <textarea 
              name="description"
              value={formData.description}
              onChange={handleChange}
              rows={4}
              className={`${inputClass} resize-y`}
            />
          </div>

          <div>
            <label className={labelClass}>Event Banner Poster (Optional)</label>
            
            {/* Curated Presets Library */}
            <div className="mb-3">
              <span className="text-[11px] font-mono text-slate-500 dark:text-slate-400 uppercase tracking-wider block mb-2">
                Quick Curated Posters:
              </span>
              <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-2.5">
                {BANNER_PRESETS.map((preset) => {
                  const isSelected = formData.banner_url === preset.url;
                  return (
                    <button
                      type="button"
                      key={preset.label}
                      onClick={() => {
                        setFormData((prev) => ({ ...prev, banner_url: preset.url }));
                        if (saveError) setSaveError(null);
                      }}
                      className={`relative aspect-video rounded-xl overflow-hidden border-2 text-left transition-all group cursor-pointer ${
                        isSelected ? 'border-[#0057FF] ring-2 ring-[#0057FF]/30' : 'border-slate-200 dark:border-white/10 hover:border-slate-400 dark:hover:border-white/30'
                      }`}
                    >
                      {/* eslint-disable-next-line @next/next/no-img-element */}
                      <img
                        src={preset.url}
                        alt={preset.label}
                        className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-200"
                      />
                      <div className="absolute inset-0 bg-gradient-to-t from-black/80 via-transparent to-transparent flex items-end p-1.5">
                        <span className="text-[10px] font-semibold text-white truncate block w-full">
                          {preset.label}
                        </span>
                      </div>
                      {isSelected && (
                        <div className="absolute top-1.5 right-1.5 w-2.5 h-2.5 bg-[#0057FF] rounded-full border border-white shadow" />
                      )}
                    </button>
                  );
                })}
              </div>
            </div>

            {/* Custom Banner URL */}
            <div>
              <span className="text-[11px] font-mono text-slate-500 dark:text-slate-400 uppercase tracking-wider block mb-1.5">
                Or Custom Image URL:
              </span>
              <div className="flex gap-2">
                <input 
                  type="text"
                  name="banner_url"
                  value={formData.banner_url}
                  onChange={handleChange}
                  className={inputClass}
                  placeholder="https://images.unsplash.com/... or https://cdn.example.com/banner.jpg"
                />
                {formData.banner_url && (
                  <button
                    type="button"
                    onClick={() => setFormData((prev) => ({ ...prev, banner_url: '' }))}
                    className="px-3.5 py-2 rounded-xl border border-slate-200 dark:border-white/15 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/5 text-xs font-semibold cursor-pointer"
                  >
                    Clear
                  </button>
                )}
              </div>
            </div>

            {formData.banner_url && (
              <div className="mt-3 border border-slate-200 dark:border-white/10 overflow-hidden max-h-48 bg-slate-900 shadow-sm rounded-xl relative">
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img 
                  src={formData.banner_url} 
                  alt="Banner preview" 
                  className="w-full h-48 object-cover" 
                  onError={(e) => { (e.currentTarget as HTMLElement).style.display = 'none'; }}
                />
              </div>
            )}
          </div>
        </section>

        {/* Date & Time */}
        <section className="space-y-4">
          <div className="flex items-center gap-2 border-b border-slate-100 dark:border-white/10 pb-2.5 mb-4">
            <span className="w-2 h-2 rounded-full bg-[#0057FF] inline-block" />
            <h2 className="text-xs font-mono font-semibold tracking-wider text-slate-900 dark:text-white uppercase">Schedule & Duration</h2>
          </div>
          
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className={labelClass}>Start Date *</label>
              <input 
                required
                type="date"
                name="startDate"
                value={formData.startDate}
                onChange={handleChange}
                className={inputClass}
              />
            </div>
            <div>
              <label className={labelClass}>Start Time *</label>
              <input 
                required
                type="time"
                name="startTime"
                value={formData.startTime}
                onChange={handleChange}
                className={inputClass}
              />
            </div>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className={labelClass}>End Date *</label>
              <input 
                required
                type="date"
                name="endDate"
                value={formData.endDate}
                onChange={handleChange}
                className={inputClass}
              />
            </div>
            <div>
              <label className={labelClass}>End Time *</label>
              <input 
                required
                type="time"
                name="endTime"
                value={formData.endTime}
                onChange={handleChange}
                className={inputClass}
              />
            </div>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className={labelClass}>Registration Start Date *</label>
              <input 
                required
                type="date"
                name="registrationStartDate"
                value={formData.registrationStartDate}
                onChange={handleChange}
                className={inputClass}
              />
            </div>
            <div>
              <label className={labelClass}>Registration Start Time *</label>
              <input 
                required
                type="time"
                name="registrationStartTime"
                value={formData.registrationStartTime}
                onChange={handleChange}
                className={inputClass}
              />
            </div>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className={labelClass}>Registration End Date *</label>
              <input 
                required
                type="date"
                name="registrationEndDate"
                value={formData.registrationEndDate}
                onChange={handleChange}
                className={inputClass}
              />
            </div>
            <div>
              <label className={labelClass}>Registration End Time *</label>
              <input 
                required
                type="time"
                name="registrationEndTime"
                value={formData.registrationEndTime}
                onChange={handleChange}
                className={inputClass}
              />
            </div>
          </div>
        </section>

        {/* Location & Format */}
        <section className="space-y-4">
          <div className="flex items-center gap-2 border-b border-slate-100 dark:border-white/10 pb-2.5 mb-4">
            <span className="w-2 h-2 rounded-full bg-[#0057FF] inline-block" />
            <h2 className="text-xs font-mono font-semibold tracking-wider text-slate-900 dark:text-white uppercase">Format & Venue</h2>
          </div>
          
          <div>
            <label className={labelClass}>Campus Venue / Location Name</label>
            <input 
              type="text"
              name="location_name"
              value={formData.location_name}
              onChange={handleChange}
              className={inputClass}
            />
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className={labelClass}>Event Type</label>
              <select 
                name="event_type"
                value={formData.event_type}
                onChange={handleChange}
                className={inputClass}
              >
                {EVENT_TYPES.map(t => (
                  <option key={t.value} value={t.value}>{t.label}</option>
                ))}
              </select>
            </div>
            
            <div>
              <label className={labelClass}>Visibility</label>
              <select 
                name="visibility"
                value={formData.visibility}
                onChange={handleChange}
                className={inputClass}
              >
                <option value="PUBLIC">Public</option>
                <option value="PRIVATE">Private</option>
              </select>
            </div>

            <div>
              <label className={labelClass}>Attendance Ledger</label>
              <select 
                name="attendance_type"
                value={formData.attendance_type}
                onChange={handleChange}
                className={inputClass}
              >
                <option value="SINGLE">Single Session</option>
                <option value="MULTI_SESSION">Multi Session</option>
              </select>
            </div>
          </div>
          
          <div className="mt-6 pt-6 border-t border-slate-100 dark:border-white/10">
            <h3 className="text-xs font-mono font-semibold tracking-wider text-slate-900 dark:text-white uppercase mb-4">Audience & Access Scope</h3>
            
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label className={labelClass}>Audience</label>
                <select 
                  name="audience"
                  value={formData.audience}
                  onChange={handleChange}
                  className={inputClass}
                >
                  <option value="ALL_STUDENTS">All Students</option>
                  <option value="SPECIFIC_BATCHES">Specific Batches</option>
                </select>
              </div>

              {formData.audience === 'SPECIFIC_BATCHES' && (
                <div>
                  <label className={labelClass}>Eligible Batches</label>
                  <MultiSelect
                    options={batchesData?.map(b => ({ value: b.id, label: b.display_name })) || []}
                    selectedValues={formData.audience_batch_ids}
                    onChange={(values: string[]) => handleMultiSelectChange('audience_batch_ids', values)}
                    placeholder="Select batches..."
                  />
                </div>
              )}
            </div>

            <div className="mt-4">
              <label className={labelClass}>Collaborating Clubs</label>
              <MultiSelect
                disabled
                options={eligibleClubs.map(c => ({ value: c.id, label: c.name }))}
                selectedValues={formData.collaborating_club_ids}
                onChange={(values: string[]) => handleMultiSelectChange('collaborating_club_ids', values)}
                placeholder="Select clubs..."
              />
              <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
                Collaborating clubs are locked after initial creation.
              </p>
            </div>
          </div>

          <div className="mt-6 pt-6 border-t border-slate-100 dark:border-white/10">
            <h3 className="text-xs font-mono font-semibold tracking-wider text-slate-900 dark:text-white uppercase mb-4">Registration & Quota</h3>
            
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label className={labelClass}>Registration Type</label>
                <select 
                  name="registration_type"
                  value={formData.registration_type}
                  onChange={handleChange}
                  className={inputClass}
                >
                  <option value="INDIVIDUAL">Individual</option>
                  <option value="TEAM">Team</option>
                </select>
              </div>

              <div>
                <label className={labelClass}>
                  {formData.registration_type === 'TEAM' ? "Maximum Teams" : "Maximum Participants"}
                </label>
                <input 
                  type="number"
                  min="1"
                  name="max_capacity"
                  value={formData.max_capacity}
                  onChange={handleChange}
                  placeholder="Leave empty for unlimited"
                  className={inputClass}
                />
              </div>

              {formData.registration_type === 'TEAM' && (
                <div>
                  <label className={labelClass}>
                    Maximum Participants
                  </label>
                  <input 
                    type="number"
                    min="1"
                    name="max_participants"
                    value={formData.max_participants}
                    onChange={handleChange}
                    placeholder="Leave empty for unlimited"
                    className={inputClass}
                  />
                </div>
              )}

              {formData.registration_type === 'TEAM' && (
                <>
                  <div>
                    <label className={labelClass}>Minimum Team Size *</label>
                    <input 
                      required
                      type="number"
                      min="1"
                      name="minimum_team_size"
                      value={formData.minimum_team_size}
                      onChange={handleChange}
                      placeholder="e.g. 2"
                      className={inputClass}
                    />
                  </div>
                  <div>
                    <label className={labelClass}>Maximum Team Size *</label>
                    <input 
                      required
                      type="number"
                      min="1"
                      name="maximum_team_size"
                      value={formData.maximum_team_size}
                      onChange={handleChange}
                      placeholder="e.g. 4"
                      className={inputClass}
                    />
                  </div>
                </>
              )}
            </div>
          </div>
        </section>

        {saveError && (
          <div className="p-3.5 rounded-xl bg-red-50 dark:bg-red-500/10 border border-red-200 dark:border-red-500/30 text-red-700 dark:text-red-300 text-xs flex items-center gap-2">
            <AlertCircle className="w-4 h-4 flex-shrink-0" />
            <span>{saveError}</span>
          </div>
        )}

        <div className="pt-6 border-t border-slate-100 dark:border-white/10 flex justify-end gap-3">
          <Link 
            href={`/student/events/${eventId}/manage`}
            className="px-5 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/5 font-semibold text-xs transition-colors no-underline"
          >
            Cancel
          </Link>
          <button 
            type="submit"
            disabled={updateEvent.isPending || submitMutation.isPending}
            className="px-6 py-2.5 rounded-xl bg-[#0057FF] text-white hover:bg-[#0042c7] font-semibold text-xs flex items-center gap-2 shadow-sm disabled:opacity-50 transition-colors cursor-pointer"
          >
            <Save className="w-4 h-4" />
            {updateEvent.isPending
              ? 'Saving...'
              : event.state === 'DRAFT'
              ? 'Save Draft Changes'
              : 'Save Changes'}
          </button>
        </div>

      </form>

      {/* FORM STUDIO (REGISTRATION & IN-EVENT FORMS) */}
      <div className="mt-8">
        <StudentFormStudio eventId={eventId} />
      </div>

      <Modal 
        isOpen={isSubmitModalOpen} 
        onClose={() => !submitMutation.isPending && setIsSubmitModalOpen(false)} 
        title="Submit for Approval"
      >
        <div className="p-6 bg-white dark:bg-[#111625] text-slate-900 dark:text-slate-100">
          <p className="text-sm text-slate-600 dark:text-slate-300 mb-6 leading-relaxed">
            Are you sure you want to submit <strong className="text-slate-900 dark:text-white">{event.title}</strong> for approval? Once submitted, the draft specification will be locked from further edits while pending review.
          </p>

          {submitError && (
            <div className="mb-4 p-3 rounded-xl bg-red-50 dark:bg-red-500/10 border border-red-200 dark:border-red-500/30 text-red-700 dark:text-red-300 text-xs">
              {submitError}
            </div>
          )}

          <div className="flex justify-end gap-3">
            <button
              type="button"
              onClick={() => setIsSubmitModalOpen(false)}
              disabled={submitMutation.isPending}
              className="px-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/5 text-xs font-semibold transition-colors cursor-pointer"
            >
              Cancel
            </button>
            <button
              type="button"
              onClick={handleConfirmSubmit}
              disabled={submitMutation.isPending}
              className="px-5 py-2.5 rounded-xl bg-emerald-600 text-white hover:bg-emerald-700 text-xs font-semibold shadow-sm disabled:opacity-50 transition-colors flex items-center gap-2 cursor-pointer"
            >
              {submitMutation.isPending ? 'Submitting...' : 'Confirm Submission'}
            </button>
          </div>
        </div>
      </Modal>
    </div>
  );
}
