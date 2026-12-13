'use client';
/* eslint-disable @typescript-eslint/no-explicit-any */

import React, { useState, useEffect, useMemo } from 'react';
import { useClubAdmin } from '../../../../../../components/layout/ClubAdminProvider';
import { useCreateEvent, useSubmitEventForApproval } from '../../../../../../hooks/useCreateEvent';
import { useAcademicBatches } from '../../../../../../hooks/useAcademicBatches';
import { useRouter } from 'next/navigation';
import {
  ArrowLeft,
  Clock,
  MapPin,
  Users,
  User,
  Sparkles,
  Zap,
  Wrench,
  Mic,
  Palette,
  Activity,
  Trophy,
  Globe,
  Lock,
  EyeOff,
  CheckCircle2,
  Plus,
  Minus,
  Check,
  Layers,
  Eye,
  Sliders,
  AlertCircle,
} from 'lucide-react';
import Link from 'next/link';
import { useClubs } from '../../../../../../hooks/useClubs';
import { MultiSelect } from '../../../../components/MultiSelect';
import { EVENT_TYPES, EventType } from '@nst/shared';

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
    category: 'CULTURAL',
    url: 'https://images.unsplash.com/photo-1550745165-9bc0b252726f?auto=format&fit=crop&w=1200&q=80',
  },
  {
    label: 'Keynote & Tech Talk',
    category: 'SEMINAR',
    url: 'https://images.unsplash.com/photo-1540575467063-178a50c2df87?auto=format&fit=crop&w=1200&q=80',
  },
  {
    label: 'Campus Meetup & Mixer',
    category: 'MEETUP',
    url: 'https://images.unsplash.com/photo-1514525253161-7a46d19cd819?auto=format&fit=crop&w=1200&q=80',
  },
  {
    label: 'E-Sports & Gaming Arena',
    category: 'SPORTS',
    url: 'https://images.unsplash.com/photo-1511512578047-dfb367046420?auto=format&fit=crop&w=1200&q=80',
  },
];

const EVENT_TYPE_ICONS: Record<EventType, React.ElementType> = {
  HACKATHON: Zap,
  WORKSHOP: Wrench,
  SEMINAR: Mic,
  COMPETITION: Trophy,
  MEETUP: Users,
  CULTURAL: Palette,
  SPORTS: Activity,
  OTHER: Sparkles,
};

const VISIBILITY_OPTIONS = [
  { value: 'PUBLIC', label: 'Public', icon: Globe, desc: 'Visible to everyone on campus' },
  { value: 'PRIVATE', label: 'Private', icon: Lock, desc: 'Direct invite link only' },
  { value: 'UNLISTED', label: 'Unlisted', icon: EyeOff, desc: 'Hidden from feed' },
] as const;

const getTomorrowDateString = (offsetDays = 1) => {
  const d = new Date();
  d.setDate(d.getDate() + offsetDays);
  const year = d.getFullYear();
  const month = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
};

const getUpcomingWeekendString = () => {
  const d = new Date();
  const day = d.getDay();
  const diff = (6 - day + 7) % 7 || 7;
  d.setDate(d.getDate() + diff);
  const year = d.getFullYear();
  const month = String(d.getMonth() + 1).padStart(2, '0');
  const dateNum = String(d.getDate()).padStart(2, '0');
  return `${year}-${month}-${dateNum}`;
};

const formatPreviewDate = (dateStr: string, timeStr: string) => {
  if (!dateStr) return 'Date TBA';
  try {
    const d = new Date(`${dateStr}T${timeStr || '00:00'}`);
    if (isNaN(d.getTime())) return dateStr;
    const weekday = d.toLocaleDateString('en-US', { weekday: 'short' }).toUpperCase();
    const month = d.toLocaleDateString('en-US', { month: 'short' }).toUpperCase();
    const day = d.getDate();
    const timeFormatted = timeStr
      ? d.toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit', hour12: true })
      : '';
    return `${weekday}, ${month} ${day}${timeFormatted ? ` • ${timeFormatted}` : ''}`;
  } catch {
    return dateStr;
  }
};

const calculateDuration = (startDate: string, startTime: string, endDate: string, endTime: string) => {
  if (!startDate || !startTime || !endDate || !endTime) return null;
  try {
    const start = new Date(`${startDate}T${startTime}`);
    const end = new Date(`${endDate}T${endTime}`);
    const diffMs = end.getTime() - start.getTime();
    if (isNaN(diffMs) || diffMs <= 0) return null;

    const totalMinutes = Math.floor(diffMs / (1000 * 60));
    const hours = Math.floor(totalMinutes / 60);
    const minutes = totalMinutes % 60;
    const days = Math.floor(hours / 24);
    const remainingHours = hours % 24;

    if (days > 0) {
      return `${days}d ${remainingHours}h${minutes > 0 ? ` ${minutes}m` : ''}`;
    }
    if (hours > 0) {
      return `${hours}h${minutes > 0 ? ` ${minutes}m` : ''}`;
    }
    return `${minutes} min`;
  } catch {
    return null;
  }
};

const createEventStyles = `

  :root {
    --bg-black: #070B14;
    --bg-paper-white: #F8FAFC;
    --bg-dark-card: #111625;
    --bg-dark-surface: #161D31;
    --electric-blue: #0057FF;
    --electric-blue-dark: #0042c7;
    --acid-green: #10B981;
    --warm-red: #EF4444;
    --font-display: var(--font-display, 'Plus Jakarta Sans', 'Inter', sans-serif);
    --font-body: var(--font-sans, 'Inter', sans-serif);
    --font-mono: var(--font-mono, 'JetBrains Mono', monospace);
  }

  .ce-page {
    width: 100%;
    min-height: 100vh;
    background: var(--bg-black);
    color: #F8FAFC;
    font-family: var(--font-body);
  }

  .ce-inner {
    max-width: 1320px;
    margin: 0 auto;
    padding: 32px 24px 100px 24px;
  }

  .ce-micro {
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: #94A3B8;
  }
  .ce-micro-blue { color: #60A5FA; }
  .ce-micro-green { color: #34D399; }

  /* ── Back Link ── */
  .ce-back {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-family: var(--font-body);
    font-size: 13px;
    font-weight: 600;
    color: #94A3B8;
    text-decoration: none;
    margin-bottom: 18px;
    transition: color 0.15s ease;
  }
  .ce-back:hover { color: #60A5FA; }

  /* ── Studio Grid ── */
  .ce-studio-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.42fr) minmax(360px, 0.98fr);
    gap: 28px;
    align-items: start;
  }
  @media (max-width: 1100px) {
    .ce-studio-grid {
      grid-template-columns: 1fr;
    }
    .ce-studio-preview-col {
      order: -1;
      position: static;
    }
  }

  .ce-studio-preview-col {
    position: sticky;
    top: 24px;
  }

  /* ── Section Card ── */
  .ce-section {
    border: 1px solid rgba(255, 255, 255, 0.08);
    border-radius: 18px;
    background: var(--bg-dark-card);
    padding: 24px;
    margin-bottom: 24px;
    box-shadow: 0 12px 32px -12px rgba(2, 6, 23, 0.55);
  }
  .ce-section-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid rgba(255, 255, 255, 0.08);
    padding-bottom: 14px;
    margin-bottom: 22px;
  }
  .ce-section-title {
    font-family: var(--font-display);
    font-size: 15px;
    font-weight: 700;
    letter-spacing: -0.01em;
    color: #F8FAFC;
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .ce-section-num {
    font-family: var(--font-mono);
    font-size: 12px;
    color: #60A5FA;
    font-weight: 700;
    background: rgba(0, 87, 255, 0.16);
    border: 1px solid rgba(96, 165, 250, 0.25);
    padding: 2px 8px;
    border-radius: 8px;
  }

  /* ── Form Controls ── */
  .ce-label {
    display: block;
    font-family: var(--font-body);
    font-size: 12px;
    font-weight: 600;
    color: #CBD5E1;
    margin-bottom: 8px;
  }
  .ce-input, .ce-textarea, .ce-select {
    width: 100%;
    background: #0B101D;
    border: 1px solid rgba(255, 255, 255, 0.12);
    color: #F8FAFC;
    font-family: var(--font-body);
    font-size: 14px;
    padding: 11px 14px;
    outline: none;
    transition: border-color 0.15s ease, box-shadow 0.15s ease;
    border-radius: 12px !important;
  }
  .ce-input:focus, .ce-textarea:focus, .ce-select:focus {
    border-color: #3B82F6;
    box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.2);
  }
  .ce-input::placeholder, .ce-textarea::placeholder {
    color: #64748B;
  }
  .ce-textarea { resize: vertical; min-height: 110px; }
  .ce-select { appearance: none; }

  .ce-form-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 16px;
  }
  @media (max-width: 600px) {
    .ce-form-row { grid-template-columns: 1fr; }
    .ce-inner { padding: 24px 16px 80px 16px; }
    .ce-section { padding: 18px; }
    .ce-sticky-bottom-bar { padding: 12px 16px; }
    .ce-btn-cancel, .ce-btn-draft, .ce-btn-submit {
      padding: 9px 14px;
      font-size: 12px;
    }
  }

  .ce-field { margin-bottom: 18px; }
  .ce-field:last-child { margin-bottom: 0; }

  /* ── Curated Banner Presets ── */
  .ce-preset-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
    margin-top: 10px;
  }
  @media (max-width: 640px) {
    .ce-preset-grid { grid-template-columns: repeat(2, 1fr); }
  }
  .ce-preset-card {
    border: 1.5px solid rgba(255, 255, 255, 0.12);
    border-radius: 12px;
    background: #0B101D;
    cursor: pointer;
    overflow: hidden;
    position: relative;
    height: 78px;
    transition: transform 0.15s ease, border-color 0.15s ease, box-shadow 0.15s ease;
  }
  .ce-preset-card:hover {
    border-color: #3B82F6;
    transform: translateY(-2px);
  }
  .ce-preset-card.active {
    border-color: #3B82F6;
    box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.25);
  }
  .ce-preset-card img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    filter: brightness(78%);
    transition: filter 0.15s ease;
  }
  .ce-preset-card:hover img, .ce-preset-card.active img {
    filter: brightness(100%);
  }
  .ce-preset-tag {
    position: absolute;
    bottom: 6px;
    left: 6px;
    background: rgba(7, 11, 20, 0.85);
    backdrop-filter: blur(4px);
    padding: 2px 8px;
    border-radius: 6px;
    font-family: var(--font-mono);
    font-size: 9px;
    font-weight: 600;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: #F8FAFC;
  }

  /* ── Segmented Choice Cards ── */
  .ce-choice-grid-3 {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
  }
  .ce-choice-grid-2 {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }
  @media (max-width: 640px) {
    .ce-choice-grid-3, .ce-choice-grid-2 {
      grid-template-columns: 1fr;
    }
  }
  .ce-choice-card {
    border: 1.5px solid rgba(255, 255, 255, 0.12);
    background: #0B101D;
    padding: 14px;
    cursor: pointer;
    transition: all 0.15s ease;
    display: flex;
    flex-direction: column;
    gap: 6px;
    border-radius: 12px !important;
    text-align: left;
  }
  .ce-choice-card:hover {
    border-color: #3B82F6;
    background: rgba(59, 130, 246, 0.08);
  }
  .ce-choice-card.active {
    border-color: #3B82F6;
    background: rgba(59, 130, 246, 0.14);
    box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.2);
  }
  .ce-choice-header {
    display: flex;
    align-items: center;
    gap: 8px;
    font-family: var(--font-body);
    font-size: 13px;
    font-weight: 700;
    color: #F8FAFC;
  }
  .ce-choice-card.active .ce-choice-header {
    color: #60A5FA;
  }
  .ce-choice-desc {
    font-family: var(--font-body);
    font-size: 12px;
    color: #94A3B8;
    line-height: 1.4;
  }

  /* ── Quick Date Chips ── */
  .ce-quick-date-bar {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
    margin-bottom: 14px;
  }
  .ce-date-chip {
    background: #0B101D;
    border: 1px solid rgba(255, 255, 255, 0.14);
    border-radius: 9999px;
    color: #E2E8F0;
    padding: 6px 13px;
    font-family: var(--font-body);
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    transition: border-color 0.15s ease, background 0.15s ease, color 0.15s ease;
  }
  .ce-date-chip:hover {
    border-color: #3B82F6;
    background: rgba(59, 130, 246, 0.12);
    color: #FFFFFF;
  }

  /* ── Stepper ── */
  .ce-stepper {
    display: flex;
    align-items: center;
    border: 1px solid rgba(255, 255, 255, 0.12);
    border-radius: 12px;
    background: #0B101D;
    overflow: hidden;
  }
  .ce-stepper-btn {
    background: none;
    border: none;
    color: #F8FAFC;
    padding: 10px 14px;
    cursor: pointer;
    font-family: var(--font-mono);
    font-weight: 700;
    transition: background 0.15s ease;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .ce-stepper-btn:hover:not(:disabled) {
    background: rgba(255, 255, 255, 0.08);
  }
  .ce-stepper-btn:disabled {
    opacity: 0.3;
    cursor: not-allowed;
  }
  .ce-stepper-val {
    flex: 1;
    text-align: center;
    font-family: var(--font-mono);
    font-size: 14px;
    font-weight: 700;
    color: #F8FAFC;
  }

  /* ── Live Preview Box ── */
  .ce-preview-box {
    border: 1px solid rgba(255, 255, 255, 0.1);
    border-radius: 18px;
    background: var(--bg-dark-card);
    overflow: hidden;
    box-shadow: 0 20px 44px -16px rgba(2, 6, 23, 0.65);
  }
  .ce-preview-header {
    background: #0B101D;
    padding: 14px 20px;
    border-bottom: 1px solid rgba(255, 255, 255, 0.08);
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  .ce-preview-badge-live {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: #34D399;
  }
  .ce-pulse-dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: #34D399;
    animation: pulse 1.5s infinite;
  }
  @keyframes pulse {
    0%, 100% { opacity: 1; transform: scale(1); }
    50% { opacity: 0.4; transform: scale(0.75); }
  }
  .ce-preview-card-body {
    padding: 20px;
    background: #0F172A;
  }

  /* ── Poster Card ── */
  .ce-poster-card {
    background: #111625;
    color: #F8FAFC;
    border: 1px solid rgba(255, 255, 255, 0.1);
    border-radius: 16px;
    padding: 18px;
    box-shadow: 0 12px 28px -12px rgba(2, 6, 23, 0.6);
    display: flex;
    flex-direction: column;
    transition: transform 0.2s ease, box-shadow 0.2s ease;
    position: relative;
    text-decoration: none;
  }
  .ce-poster-card:hover {
    transform: translateY(-2px);
    box-shadow: 0 18px 36px -14px rgba(2, 6, 23, 0.75);
  }

  .ce-poster-card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-bottom: 1px solid rgba(255, 255, 255, 0.08);
    padding-bottom: 10px;
    margin-bottom: 14px;
  }

  .ce-date-badge {
    background: rgba(59, 130, 246, 0.16);
    color: #60A5FA;
    border: 1px solid rgba(96, 165, 250, 0.25);
    border-radius: 8px;
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 700;
    padding: 4px 10px;
    text-transform: uppercase;
  }

  .ce-type-badge {
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    color: #94A3B8;
  }

  .ce-poster-title {
    font-family: var(--font-display);
    font-size: 22px;
    font-weight: 800;
    line-height: 1.15;
    letter-spacing: -0.02em;
    color: #F8FAFC;
    margin-bottom: 10px;
    word-break: break-word;
  }

  .ce-poster-img-frame {
    width: 100%;
    height: 180px;
    background: #0B101D;
    border: 1px solid rgba(255, 255, 255, 0.08);
    border-radius: 12px;
    margin-bottom: 14px;
    position: relative;
    overflow: hidden;
  }
  .ce-poster-img-frame img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 0.3s ease;
  }
  .ce-poster-card:hover .ce-poster-img-frame img {
    transform: scale(1.03);
  }

  .ce-poster-img-placeholder {
    width: 100%;
    height: 180px;
    background: linear-gradient(135deg, #0B1426 0%, #132242 55%, #0A101E 100%);
    border: 1px solid rgba(255, 255, 255, 0.08);
    border-radius: 12px;
    margin-bottom: 14px;
    display: flex;
    align-items: center;
    justify-content: center;
    position: relative;
    overflow: hidden;
  }
  .ce-poster-img-placeholder::after {
    content: '';
    position: absolute;
    inset: 0;
    background-image: radial-gradient(rgba(96, 165, 250, 0.16) 1px, transparent 1px);
    background-size: 20px 20px;
  }
  .ce-poster-img-placeholder-text {
    font-family: var(--font-display);
    font-size: 38px;
    font-weight: 800;
    color: rgba(255, 255, 255, 0.12);
    text-transform: uppercase;
    letter-spacing: -0.02em;
    z-index: 1;
  }

  .ce-poster-desc {
    font-family: var(--font-body);
    font-size: 13.5px;
    color: #94A3B8;
    line-height: 1.55;
    margin-bottom: 16px;
    display: -webkit-box;
    -webkit-line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .ce-poster-footer {
    margin-top: auto;
    padding-top: 12px;
    border-top: 1px solid rgba(255, 255, 255, 0.08);
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-family: var(--font-body);
    font-size: 12px;
    font-weight: 600;
  }

  .ce-location-text {
    color: #CBD5E1;
  }

  .ce-explore-btn {
    background: var(--electric-blue);
    color: #ffffff;
    border: none;
    padding: 8px 16px;
    font-family: var(--font-body);
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    box-shadow: 0 6px 16px -6px rgba(0, 87, 255, 0.55);
    transition: background 0.15s ease, transform 0.15s ease;
    border-radius: 10px !important;
  }
  .ce-explore-btn:hover {
    background: var(--electric-blue-dark);
    transform: translateY(-1px);
  }

  /* ── Readiness Bar ── */
  .ce-readiness-card {
    background: #0B101D;
    border-top: 1px solid rgba(255, 255, 255, 0.08);
    padding: 16px 20px;
  }
  .ce-progress-track {
    width: 100%;
    height: 6px;
    border-radius: 9999px;
    background: rgba(255, 255, 255, 0.1);
    margin-top: 8px;
    position: relative;
    overflow: hidden;
  }
  .ce-progress-fill {
    height: 100%;
    border-radius: 9999px;
    background: #10B981;
    transition: width 0.25s ease;
  }

  /* ── Sticky Bottom Bar ── */
  .ce-sticky-bottom-bar {
    position: sticky;
    bottom: 0;
    left: 0;
    right: 0;
    background: rgba(7, 11, 20, 0.9);
    backdrop-filter: blur(16px);
    border-top: 1px solid rgba(255, 255, 255, 0.1);
    padding: 16px 24px;
    z-index: 40;
    margin-top: 40px;
  }
  .ce-bottom-bar-inner {
    max-width: 1320px;
    margin: 0 auto;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    flex-wrap: wrap;
  }

  /* ── Buttons ── */
  .ce-btn-cancel {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    white-space: nowrap;
    background: transparent;
    color: #CBD5E1;
    font-family: var(--font-body);
    font-size: 13px;
    font-weight: 600;
    padding: 10px 18px;
    border: 1px solid rgba(255, 255, 255, 0.16);
    border-radius: 12px;
    text-decoration: none;
    transition: border-color 0.15s ease, background 0.15s ease, color 0.15s ease;
    cursor: pointer;
  }
  .ce-btn-cancel:hover {
    border-color: rgba(255, 255, 255, 0.35);
    color: #FFFFFF;
    background: rgba(255, 255, 255, 0.06);
  }

  .ce-btn-draft {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    white-space: nowrap;
    background: rgba(59, 130, 246, 0.12);
    color: #60A5FA;
    font-family: var(--font-body);
    font-size: 13px;
    font-weight: 600;
    padding: 10px 18px;
    border: 1px solid rgba(96, 165, 250, 0.35);
    border-radius: 12px;
    cursor: pointer;
    transition: background 0.15s ease, color 0.15s ease, border-color 0.15s ease;
  }
  .ce-btn-draft:hover:not(:disabled) {
    background: rgba(59, 130, 246, 0.22);
    border-color: #60A5FA;
    color: #FFFFFF;
  }
  .ce-btn-draft:disabled { opacity: 0.5; cursor: not-allowed; }

  .ce-btn-submit {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    white-space: nowrap;
    background: var(--electric-blue);
    color: #FFFFFF;
    font-family: var(--font-body);
    font-size: 13px;
    font-weight: 700;
    padding: 11px 22px;
    border: none;
    border-radius: 12px;
    cursor: pointer;
    box-shadow: 0 10px 24px -10px rgba(0, 87, 255, 0.7);
    transition: background 0.15s ease, transform 0.15s ease;
  }
  .ce-btn-submit:hover:not(:disabled) {
    background: var(--electric-blue-dark);
    transform: translateY(-1px);
  }
  .ce-btn-submit:disabled { opacity: 0.5; cursor: not-allowed; transform: none; }

  .ce-error-banner {
    padding: 14px 18px;
    background: rgba(239, 68, 68, 0.12);
    border: 1px solid rgba(239, 68, 68, 0.35);
    border-radius: 14px;
    color: #FCA5A5;
    font-family: var(--font-body);
    font-size: 13px;
    font-weight: 600;
    margin-bottom: 24px;
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .ce-team-rule-box {
    padding: 16px;
    background: rgba(59, 130, 246, 0.08);
    border: 1px dashed rgba(96, 165, 250, 0.35);
    border-radius: 14px;
    margin-bottom: 18px;
  }

  /* ── LIGHT THEME OVERRIDES (Scoped to html.light) ── */
  html.light .ce-page {
    background: #F8FAFC;
    color: #0F172A;
  }
  html.light .ce-micro {
    color: #64748B;
  }
  html.light .ce-micro-blue {
    color: #0057FF;
  }
  html.light .ce-micro-green {
    color: #059669;
  }
  html.light .ce-back {
    color: #64748B;
  }
  html.light .ce-back:hover {
    color: var(--electric-blue);
  }
  html.light .ce-section {
    border: 1px solid rgba(15, 23, 42, 0.08);
    background: #FFFFFF;
    box-shadow: 0 10px 30px -14px rgba(15, 23, 42, 0.08);
  }
  html.light .ce-section-header {
    border-bottom: 1px solid #F1F5F9;
  }
  html.light .ce-section-title {
    color: #0F172A;
  }
  html.light .ce-section-num {
    color: #0057FF;
    background: rgba(0, 87, 255, 0.08);
    border-color: rgba(0, 87, 255, 0.18);
  }
  html.light .ce-label {
    color: #334155;
  }
  html.light .ce-input, html.light .ce-textarea, html.light .ce-select {
    background: #FFFFFF;
    border: 1px solid #E2E8F0;
    color: #0F172A;
  }
  html.light .ce-input:focus, html.light .ce-textarea:focus, html.light .ce-select:focus {
    border-color: var(--electric-blue);
    box-shadow: 0 0 0 3px rgba(0, 87, 255, 0.14);
  }
  html.light .ce-input::placeholder, html.light .ce-textarea::placeholder {
    color: #94A3B8;
  }
  html.light .ce-preset-card {
    border: 1.5px solid #E2E8F0;
    background: #F8FAFC;
  }
  html.light .ce-choice-card {
    border: 1.5px solid #E2E8F0;
    background: #FFFFFF;
  }
  html.light .ce-choice-card:hover {
    border-color: var(--electric-blue);
    background: rgba(0, 87, 255, 0.04);
  }
  html.light .ce-choice-card.active {
    border-color: var(--electric-blue);
    background: rgba(0, 87, 255, 0.06);
    box-shadow: 0 0 0 2px rgba(0, 87, 255, 0.12);
  }
  html.light .ce-choice-header {
    color: #0F172A;
  }
  html.light .ce-choice-card.active .ce-choice-header {
    color: var(--electric-blue);
  }
  html.light .ce-choice-desc {
    color: #64748B;
  }
  html.light .ce-date-chip {
    background: #F8FAFC;
    border: 1px solid #E2E8F0;
    color: #334155;
  }
  html.light .ce-date-chip:hover {
    border-color: var(--electric-blue);
    background: rgba(0, 87, 255, 0.06);
    color: #0057FF;
  }
  html.light .ce-stepper {
    border: 1px solid #E2E8F0;
    background: #FFFFFF;
  }
  html.light .ce-stepper-btn {
    color: #0F172A;
  }
  html.light .ce-stepper-btn:hover:not(:disabled) {
    background: #F1F5F9;
  }
  html.light .ce-stepper-val {
    color: #0F172A;
  }
  html.light .ce-team-rule-box {
    background: rgba(0, 87, 255, 0.04);
    border: 1px dashed rgba(0, 87, 255, 0.3);
  }
  html.light .ce-preview-box {
    border: 1px solid rgba(15, 23, 42, 0.08);
    background: #FFFFFF;
    box-shadow: 0 18px 40px -16px rgba(15, 23, 42, 0.12);
  }
  html.light .ce-preview-header {
    background: #F8FAFC;
    border-bottom: 1px solid #F1F5F9;
  }
  html.light .ce-preview-badge-live {
    color: #059669;
  }
  html.light .ce-pulse-dot {
    background: #059669;
  }
  html.light .ce-preview-card-body {
    background: #F8FAFC;
  }
  html.light .ce-poster-card {
    background: #FFFFFF;
    color: #0F172A;
    border: 1px solid rgba(15, 23, 42, 0.08);
    box-shadow: 0 10px 28px -12px rgba(15, 23, 42, 0.1);
  }
  html.light .ce-poster-card-header {
    border-bottom: 1px solid #F1F5F9;
  }
  html.light .ce-date-badge {
    background: #EFF6FF;
    color: #0057FF;
    border-color: #BFDBFE;
  }
  html.light .ce-type-badge {
    color: #64748B;
  }
  html.light .ce-poster-title {
    color: #0F172A;
  }
  html.light .ce-poster-img-frame {
    background: #F1F5F9;
    border-color: #E2E8F0;
  }
  html.light .ce-poster-desc {
    color: #475569;
  }
  html.light .ce-poster-footer {
    border-top: 1px solid #F1F5F9;
  }
  html.light .ce-location-text {
    color: #475569;
  }
  html.light .ce-readiness-card {
    background: #F8FAFC;
    border-top: 1px solid #E2E8F0;
  }
  html.light .ce-progress-track {
    background: #E2E8F0;
  }
  html.light .ce-progress-fill {
    background: #059669;
  }
  html.light .ce-sticky-bottom-bar {
    background: rgba(255, 255, 255, 0.92);
    border-top: 1px solid #E2E8F0;
  }
  html.light .ce-btn-cancel {
    color: #334155;
    border: 1px solid #CBD5E1;
  }
  html.light .ce-btn-cancel:hover {
    border-color: #94A3B8;
    color: #0F172A;
    background: #F1F5F9;
  }
  html.light .ce-btn-draft {
    background: #EFF6FF;
    border-color: #BFDBFE;
    color: #0057FF;
  }
  html.light .ce-btn-draft:hover:not(:disabled) {
    background: #DBEAFE;
    color: #0042c7;
  }
  html.light .ce-error-banner {
    background: #FEF2F2;
    border-color: #FECACA;
    color: #B91C1C;
  }
`;

export default function CreateEventPage() {
  const { activeClubId, managedClubs, isHydrated } = useClubAdmin();
  const router = useRouter();
  const createEvent = useCreateEvent();
  const submitApproval = useSubmitEventForApproval();

  const [submitAction, setSubmitAction] = useState<'DRAFT' | 'SUBMIT'>('DRAFT');
  const [formError, setFormError] = useState<string | null>(null);
  const [mobileTab, setMobileTab] = useState<'FORM' | 'PREVIEW'>('FORM');

  const { data: clubsData } = useClubs();
  const { data: batchesData } = useAcademicBatches();

  const activeClub = useMemo(() => {
    return managedClubs.find(c => c.id === activeClubId) || clubsData?.data?.find(c => c.id === activeClubId);
  }, [managedClubs, clubsData, activeClubId]);

  const eligibleClubs = clubsData?.data?.map(c => ({ id: c.id, name: c.name })) || [];
  const collaboratingClubsOptions = eligibleClubs.filter(c => c.id !== activeClubId);

  useEffect(() => {
    if (isHydrated && !activeClubId && managedClubs.length === 0) {
      router.push('/student/home');
    }
  }, [isHydrated, activeClubId, managedClubs.length, router]);

  // Form State with Smart Defaults
  const [formData, setFormData] = useState({
    title: '',
    description: '',
    banner_url: BANNER_PRESETS[0].url,
    startDate: getTomorrowDateString(1),
    startTime: '10:00',
    endDate: getTomorrowDateString(1),
    endTime: '13:00',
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
    minimum_team_size: '2',
    maximum_team_size: '4',
    audience: 'ALL_STUDENTS',
    audience_batch_ids: [] as string[],
    collaborating_club_ids: [] as string[],
  });

  const durationText = useMemo(() => {
    return calculateDuration(formData.startDate, formData.startTime, formData.endDate, formData.endTime);
  }, [formData.startDate, formData.startTime, formData.endDate, formData.endTime]);

  const readinessCheck = useMemo(() => {
    const hasValidTitle = formData.title.trim().length >= 3;
    const hasBanner = formData.banner_url.trim().length > 0;
    const hasSchedule = !!(
      formData.startDate &&
      formData.startTime &&
      formData.endDate &&
      formData.endTime &&
      new Date(`${formData.endDate}T${formData.endTime}`) > new Date(`${formData.startDate}T${formData.startTime}`)
    );
    const hasValidTeamSize =
      formData.registration_type !== 'TEAM' ||
      (Number(formData.minimum_team_size) >= 1 &&
        Number(formData.maximum_team_size) >= Number(formData.minimum_team_size));
    const hasValidAudience =
      formData.audience !== 'SPECIFIC_BATCHES' || formData.audience_batch_ids.length > 0;

    const checks = [
      { id: 'title', label: 'Title (at least 3 characters)', valid: hasValidTitle },
      { id: 'banner', label: 'Banner poster image', valid: hasBanner },
      { id: 'schedule', label: 'Valid start & end time', valid: hasSchedule },
      { id: 'team', label: 'Team size rules', valid: hasValidTeamSize },
      { id: 'batches', label: 'Target batches', valid: hasValidAudience },
    ];

    const passed = checks.filter(c => c.valid).length;
    const total = checks.length;
    const percentage = Math.round((passed / total) * 100);

    return {
      checks,
      passed,
      total,
      percentage,
      isReady: hasValidTitle && hasBanner && hasSchedule && hasValidTeamSize && hasValidAudience,
    };
  }, [formData]);

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>) => {
    const { name, value } = e.target;
    setFormData(prev => {
      const next = { ...prev, [name]: value };

      // Smart Date auto-sync: if start date is moved past end date, align end date
      if (name === 'startDate' && next.endDate < value) {
        next.endDate = value;
      }
      return next;
    });
  };

  const handleMultiSelectChange = (name: string, values: string[]) => {
    setFormData(prev => ({ ...prev, [name]: values }));
  };

  const setQuickDate = (mode: 'tomorrow' | 'weekend' | 'next_week') => {
    if (mode === 'tomorrow') {
      const t = getTomorrowDateString(1);
      setFormData(prev => ({
        ...prev,
        startDate: t,
        endDate: t,
        startTime: '10:00',
        endTime: '13:00',
      }));
    } else if (mode === 'weekend') {
      const w = getUpcomingWeekendString();
      setFormData(prev => ({
        ...prev,
        startDate: w,
        endDate: w,
        startTime: '11:00',
        endTime: '18:00',
      }));
    } else if (mode === 'next_week') {
      const n = getTomorrowDateString(7);
      setFormData(prev => ({
        ...prev,
        startDate: n,
        endDate: n,
        startTime: '14:00',
        endTime: '17:00',
      }));
    }
  };

  const adjustTeamSize = (field: 'minimum_team_size' | 'maximum_team_size', delta: number) => {
    const current = parseInt(formData[field], 10) || (field === 'minimum_team_size' ? 2 : 4);
    const updated = Math.max(1, current + delta);
    setFormData(prev => {
      const next = { ...prev, [field]: updated.toString() };
      if (field === 'minimum_team_size' && parseInt(next.maximum_team_size, 10) < updated) {
        next.maximum_team_size = updated.toString();
      }
      if (field === 'maximum_team_size' && parseInt(next.minimum_team_size, 10) > updated) {
        next.minimum_team_size = updated.toString();
      }
      return next;
    });
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setFormError(null);
    if (!activeClubId) {
      setFormError('No active club selected.');
      return;
    }

    if (!formData.title.trim() || formData.title.trim().length < 3) {
      setFormError('Title must be at least 3 characters.');
      return;
    }

    if (!formData.banner_url.trim()) {
      setFormError('Event Banner Image URL is mandatory.');
      return;
    }

    const start_time = new Date(`${formData.startDate}T${formData.startTime}`).toISOString();
    const end_time = new Date(`${formData.endDate}T${formData.endTime}`).toISOString();

    if (new Date(end_time) <= new Date(start_time)) {
      setFormError('End date/time must be strictly after Start date/time.');
      return;
    }

    if (!formData.registrationStartDate || !formData.registrationStartTime) {
      setFormError('Registration opening date and time are required for Club Admins.');
      return;
    }

    if (!formData.registrationEndDate || !formData.registrationEndTime) {
      setFormError('Registration closing date and time are required for Club Admins.');
      return;
    }

    const regStartDate = new Date(`${formData.registrationStartDate}T${formData.registrationStartTime}`);
    const regEndDate = new Date(`${formData.registrationEndDate}T${formData.registrationEndTime}`);

    if (isNaN(regStartDate.getTime()) || isNaN(regEndDate.getTime())) {
      setFormError('Invalid registration window date or time.');
      return;
    }

    if (regEndDate.getTime() <= regStartDate.getTime()) {
      setFormError('Registration closing time must be strictly after registration opening time.');
      return;
    }

    if (regStartDate.getTime() >= new Date(end_time).getTime()) {
      setFormError('Registration opening time must be before event end time.');
      return;
    }

    if (regEndDate.getTime() > new Date(end_time).getTime()) {
      setFormError('Registration closing time must be less than or equal to event end time.');
      return;
    }

    const registration_start_time = regStartDate.toISOString();
    const registration_end_time = regEndDate.toISOString();

    const payload: any = {
      title: formData.title.trim(),
      start_time,
      end_time,
      registration_start_time,
      registration_end_time,
      event_type: formData.event_type,
      visibility: formData.visibility,
      registration_type: formData.registration_type,
      attendance_type: formData.attendance_type,
      audience: formData.audience,
      club_ids: [
        { club_id: activeClubId, is_primary: true },
        ...formData.collaborating_club_ids.map(id => ({ club_id: id, is_primary: false })),
      ],
      metadata: {
        banner_url: formData.banner_url.trim(),
        ...(formData.registration_type === 'TEAM'
          ? {
              minimum_team_size: parseInt(formData.minimum_team_size, 10) || 2,
              maximum_team_size: parseInt(formData.maximum_team_size, 10) || 4,
            }
          : {}),
      },
    };

    if (formData.description.trim()) {
      payload.description = formData.description.trim();
    }
    if (formData.location_name.trim()) {
      payload.location_name = formData.location_name.trim();
    }
    if (formData.max_capacity && parseInt(formData.max_capacity, 10) > 0) {
      payload.max_capacity = parseInt(formData.max_capacity, 10);
    }
    if (formData.registration_type === 'TEAM' && formData.max_participants && parseInt(formData.max_participants, 10) > 0) {
      payload.max_participants = parseInt(formData.max_participants, 10);
    }
    if (formData.audience === 'SPECIFIC_BATCHES' && formData.audience_batch_ids.length > 0) {
      payload.audience_batch_ids = formData.audience_batch_ids;
    }

    try {
      const event = await createEvent.mutateAsync(payload);
      if (submitAction === 'SUBMIT') {
        await submitApproval.mutateAsync(event.id);
      }
      router.push(`/student/events/${event.id}/manage`);
    } catch (error: any) {
      console.error('Failed to create/submit event:', error);
      setFormError(error?.data?.error || error?.message || 'Failed to save event. Please try again.');
    }
  };

  if (!isHydrated) return null;

  return (
    <>
      <style href="student-create-event-styles" precedence="high">
        {createEventStyles}
      </style>
      <div className="ce-page">
        <div className="ce-inner">

          {/* Navigation & Hero Header */}
          <Link href="/student/manage/events" className="ce-back">
            <ArrowLeft size={14} /> Back to club events
          </Link>

          <div className="relative overflow-hidden rounded-3xl border border-white/10 bg-gradient-to-br from-[#080D1A] via-[#0E162B] to-[#132042] px-6 py-7 sm:px-8 sm:py-8 mb-8 shadow-lg">
            <div className="pointer-events-none absolute -right-12 -top-12 h-56 w-56 rounded-full bg-[#0057FF]/20 blur-3xl" />
            <div className="relative flex flex-col md:flex-row md:items-end md:justify-between gap-5">
              <div className="min-w-0">
                <div className="inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/5 px-3 py-1 text-[11px] font-mono font-semibold uppercase tracking-wider text-blue-300 mb-3">
                  Event Creation Studio · {activeClub?.name || 'Club Management'}
                </div>
                <h1
                  className="text-2xl sm:text-4xl font-extrabold tracking-tight text-white break-words"
                  style={{ fontFamily: 'var(--font-display)' }}
                >
                  {formData.title || 'Create New Event'}
                </h1>
              </div>

              {/* Mobile Tab Switcher */}
              <div className="flex md:hidden rounded-xl border border-white/15 bg-white/10 p-1 text-xs font-semibold">
                <button
                  type="button"
                  onClick={() => setMobileTab('FORM')}
                  className={`px-3.5 py-1.5 rounded-lg transition-all ${mobileTab === 'FORM' ? 'bg-[#0057FF] text-white shadow-sm' : 'text-slate-300 hover:text-white'}`}
                >
                  <Sliders size={12} className="inline mr-1.5" /> Builder
                </button>
                <button
                  type="button"
                  onClick={() => setMobileTab('PREVIEW')}
                  className={`px-3.5 py-1.5 rounded-lg transition-all ${mobileTab === 'PREVIEW' ? 'bg-[#0057FF] text-white shadow-sm' : 'text-slate-300 hover:text-white'}`}
                >
                  <Eye size={12} className="inline mr-1.5" /> Preview ({readinessCheck.percentage}%)
                </button>
              </div>
            </div>
          </div>

          {formError && (
            <div className="ce-error-banner">
              <span style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <AlertCircle size={16} />
                {formError}
              </span>
              <button
                type="button"
                onClick={() => setFormError(null)}
                style={{ background: 'none', border: 'none', color: 'inherit', cursor: 'pointer', fontFamily: 'var(--font-mono)', fontWeight: 700 }}
              >
                ✕
              </button>
            </div>
          )}

          <form onSubmit={handleSubmit}>
            <div className="ce-studio-grid">

              {/* ── Left Column: Creation Studio Form ── */}
              <div style={{ display: mobileTab === 'FORM' ? 'block' : 'none' }} className="md:!block">

                {/* 01. BASIC DETAILS & BANNER */}
                <div className="ce-section">
                  <div className="ce-section-header">
                    <span className="ce-section-title">
                      <span className="ce-section-num">01 //</span> EVENT IDENTITY
                    </span>
                    <span className="ce-micro">CORE INFO</span>
                  </div>

                  <div className="ce-field">
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
                      <label htmlFor="ce-title" className="ce-label" style={{ margin: 0 }}>EVENT TITLE *</label>
                      <span className="ce-micro" style={{ fontSize: 10 }}>{formData.title.length}/255</span>
                    </div>
                    <input
                      id="ce-title"
                      required minLength={3} maxLength={255}
                      type="text" name="title" value={formData.title}
                      onChange={handleChange} className="ce-input"
                      placeholder="e.g. Campus Hackathon 2026: Agentic AI Edition"
                    />
                  </div>

                  <div className="ce-field">
                    <label htmlFor="ce-description" className="ce-label">DESCRIPTION &amp; AGENDA</label>
                    <textarea
                      id="ce-description"
                      name="description" value={formData.description}
                      onChange={handleChange} className="ce-textarea"
                      placeholder="Describe what participants will do, learn, win, or experience..."
                    />
                  </div>

                  <div className="ce-field">
                    <label htmlFor="ce-banner-url" className="ce-label">EVENT BANNER IMAGE POSTER *</label>
                    
                    {/* Curated Presets Library */}
                    <div style={{ marginBottom: 12 }}>
                      <div className="ce-micro" style={{ fontSize: 10, marginBottom: 6, color: '#888' }}>
                        ONE-CLICK CURATED POSTERS:
                      </div>
                      <div className="ce-preset-grid">
                        {BANNER_PRESETS.map((preset) => (
                          <div
                            key={preset.label}
                            onClick={() => setFormData(prev => ({ ...prev, banner_url: preset.url }))}
                            className={`ce-preset-card ${formData.banner_url === preset.url ? 'active' : ''}`}
                          >
                            {/* eslint-disable-next-line @next/next/no-img-element */}
                            <img src={preset.url} alt={preset.label} />
                            <span className="ce-preset-tag">{preset.label}</span>
                          </div>
                        ))}
                      </div>
                    </div>

                    {/* Custom Image URL input */}
                    <div>
                      <div className="ce-micro" style={{ fontSize: 10, marginBottom: 6, color: '#888' }}>
                        OR PASTE CUSTOM IMAGE URL:
                      </div>
                      <input
                        id="ce-banner-url"
                        required type="url" name="banner_url" value={formData.banner_url}
                        onChange={handleChange} className="ce-input"
                        placeholder="https://images.unsplash.com/..."
                      />
                    </div>
                  </div>
                </div>

                {/* 02. SCHEDULE & VENUE */}
                <div className="ce-section">
                  <div className="ce-section-header">
                    <span className="ce-section-title">
                      <span className="ce-section-num">02 //</span> SCHEDULE &amp; VENUE
                    </span>
                    <span className="ce-micro">TIMING</span>
                  </div>

                  {/* Quick Date Presets */}
                  <div className="ce-quick-date-bar">
                    <button type="button" onClick={() => setQuickDate('tomorrow')} className="ce-date-chip">
                      ⚡ TOMORROW
                    </button>
                    <button type="button" onClick={() => setQuickDate('weekend')} className="ce-date-chip">
                      📅 THIS WEEKEND
                    </button>
                    <button type="button" onClick={() => setQuickDate('next_week')} className="ce-date-chip">
                      🚀 NEXT WEEK
                    </button>
                  </div>

                  <div className="ce-form-row" style={{ marginBottom: 16 }}>
                    <div>
                      <label htmlFor="ce-start-date" className="ce-label">START DATE *</label>
                      <input id="ce-start-date" required type="date" name="startDate" value={formData.startDate} onChange={handleChange} className="ce-input" />
                    </div>
                    <div>
                      <label htmlFor="ce-start-time" className="ce-label">START TIME *</label>
                      <input id="ce-start-time" required type="time" name="startTime" value={formData.startTime} onChange={handleChange} className="ce-input" />
                    </div>
                  </div>

                  <div className="ce-form-row" style={{ marginBottom: 16 }}>
                    <div>
                      <label htmlFor="ce-end-date" className="ce-label">END DATE *</label>
                      <input id="ce-end-date" required type="date" name="endDate" value={formData.endDate} onChange={handleChange} className="ce-input" />
                    </div>
                    <div>
                      <label htmlFor="ce-end-time" className="ce-label">END TIME *</label>
                      <input id="ce-end-time" required type="time" name="endTime" value={formData.endTime} onChange={handleChange} className="ce-input" />
                    </div>
                  </div>

                  <div className="ce-form-row" style={{ marginBottom: 16 }}>
                    <div>
                      <label htmlFor="ce-reg-start-date" className="ce-label">REGISTRATION START DATE *</label>
                      <input id="ce-reg-start-date" required type="date" name="registrationStartDate" value={formData.registrationStartDate} onChange={handleChange} className="ce-input" />
                    </div>
                    <div>
                      <label htmlFor="ce-reg-start-time" className="ce-label">REGISTRATION START TIME *</label>
                      <input id="ce-reg-start-time" required type="time" name="registrationStartTime" value={formData.registrationStartTime} onChange={handleChange} className="ce-input" />
                    </div>
                  </div>

                  <div className="ce-form-row" style={{ marginBottom: 16 }}>
                    <div>
                      <label htmlFor="ce-reg-end-date" className="ce-label">REGISTRATION END DATE *</label>
                      <input id="ce-reg-end-date" required type="date" name="registrationEndDate" value={formData.registrationEndDate} onChange={handleChange} className="ce-input" />
                    </div>
                    <div>
                      <label htmlFor="ce-reg-end-time" className="ce-label">REGISTRATION END TIME *</label>
                      <input id="ce-reg-end-time" required type="time" name="registrationEndTime" value={formData.registrationEndTime} onChange={handleChange} className="ce-input" />
                    </div>
                  </div>

                  {/* Duration & Timezone Indicator */}
                  {durationText && (
                    <div style={{ padding: '10px 14px', background: 'rgba(0, 87, 255, 0.08)', border: '1px solid var(--electric-blue)', marginBottom: 20, display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                      <span className="ce-micro ce-micro-blue" style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                        <Clock size={13} /> EVENT DURATION: {durationText}
                      </span>
                      <span className="ce-micro" style={{ fontSize: 9 }}>LOCAL TIMEZONE</span>
                    </div>
                  )}

                  <div className="ce-field">
                    <label htmlFor="ce-location-name" className="ce-label">LOCATION / VENUE NAME</label>
                    <div style={{ position: 'relative' }}>
                      <input
                        id="ce-location-name"
                        type="text" name="location_name" value={formData.location_name}
                        onChange={handleChange} className="ce-input"
                        placeholder="e.g. University Main Auditorium / Hall B"
                        style={{ paddingLeft: 38 }}
                      />
                      <MapPin size={16} style={{ position: 'absolute', left: 12, top: '50%', transform: 'translateY(-50%)', color: '#666' }} />
                    </div>
                  </div>
                </div>

                {/* 03. FORMAT, ATTENDANCE & VISIBILITY */}
                <div className="ce-section">
                  <div className="ce-section-header">
                    <span className="ce-section-title">
                      <span className="ce-section-num">03 //</span> FORMAT &amp; ACCESS
                    </span>
                    <span className="ce-micro">EVENT CLASSIFICATION</span>
                  </div>

                  {/* Event Type Grid */}
                  <div className="ce-field">
                    <label className="ce-label">EVENT TYPE</label>
                    <div className="ce-choice-grid-3">
                      {EVENT_TYPES.map(t => {
                        const Icon = EVENT_TYPE_ICONS[t.value] || Sparkles;
                        const isSelected = formData.event_type === t.value;
                        return (
                          <div
                            key={t.value}
                            onClick={() => setFormData(prev => ({ ...prev, event_type: t.value }))}
                            className={`ce-choice-card ${isSelected ? 'active' : ''}`}
                          >
                            <div className="ce-choice-header">
                              <Icon size={14} />
                              {t.label}
                            </div>
                            <span className="ce-choice-desc">{t.desc}</span>
                          </div>
                        );
                      })}
                    </div>
                  </div>

                  {/* Visibility */}
                  <div className="ce-field">
                    <label className="ce-label">VISIBILITY</label>
                    <div className="ce-choice-grid-3">
                      {VISIBILITY_OPTIONS.map(v => {
                        const Icon = v.icon;
                        const isSelected = formData.visibility === v.value;
                        return (
                          <div
                            key={v.value}
                            onClick={() => setFormData(prev => ({ ...prev, visibility: v.value }))}
                            className={`ce-choice-card ${isSelected ? 'active' : ''}`}
                          >
                            <div className="ce-choice-header">
                              <Icon size={14} />
                              {v.label}
                            </div>
                            <span className="ce-choice-desc">{v.desc}</span>
                          </div>
                        );
                      })}
                    </div>
                  </div>

                  {/* Attendance Type */}
                  <div className="ce-field">
                    <label className="ce-label">ATTENDANCE CHECK-IN TYPE</label>
                    <div className="ce-choice-grid-2">
                      <div
                        onClick={() => setFormData(prev => ({ ...prev, attendance_type: 'SINGLE' }))}
                        className={`ce-choice-card ${formData.attendance_type === 'SINGLE' ? 'active' : ''}`}
                      >
                        <div className="ce-choice-header">
                          <CheckCircle2 size={14} /> Single Session
                        </div>
                        <span className="ce-choice-desc">Single QR scan for the event duration</span>
                      </div>
                      <div
                        onClick={() => setFormData(prev => ({ ...prev, attendance_type: 'MULTI_SESSION' }))}
                        className={`ce-choice-card ${formData.attendance_type === 'MULTI_SESSION' ? 'active' : ''}`}
                      >
                        <div className="ce-choice-header">
                          <Layers size={14} /> Multi-Session
                        </div>
                        <span className="ce-choice-desc">Separate check-ins for multiple days or tracks</span>
                      </div>
                    </div>
                  </div>
                </div>

                {/* 04. REGISTRATION & AUDIENCE */}
                <div className="ce-section">
                  <div className="ce-section-header">
                    <span className="ce-section-title">
                      <span className="ce-section-num">04 //</span> REGISTRATION &amp; AUDIENCE
                    </span>
                    <span className="ce-micro">PARTICIPANTS</span>
                  </div>

                  {/* Registration Type Selection */}
                  <div className="ce-field">
                    <label className="ce-label">REGISTRATION FORMAT</label>
                    <div className="ce-choice-grid-2">
                      <div
                        onClick={() => setFormData(prev => ({ ...prev, registration_type: 'INDIVIDUAL' }))}
                        className={`ce-choice-card ${formData.registration_type === 'INDIVIDUAL' ? 'active' : ''}`}
                      >
                        <div className="ce-choice-header">
                          <User size={14} /> Solo / Individual
                        </div>
                        <span className="ce-choice-desc">Students register individually</span>
                      </div>
                      <div
                        onClick={() => setFormData(prev => ({ ...prev, registration_type: 'TEAM' }))}
                        className={`ce-choice-card ${formData.registration_type === 'TEAM' ? 'active' : ''}`}
                      >
                        <div className="ce-choice-header">
                          <Users size={14} /> Team Squad
                        </div>
                        <span className="ce-choice-desc">Students register in squads/teams</span>
                      </div>
                    </div>
                  </div>

                  {/* Team Size Rules (When Team selected) */}
                  {formData.registration_type === 'TEAM' && (
                    <div className="ce-team-rule-box">
                      <div className="ce-micro ce-micro-green" style={{ marginBottom: 12 }}>
                        SQUAD SIZE REQUIREMENTS
                      </div>
                      <div className="ce-form-row">
                        <div>
                          <label className="ce-label">MINIMUM TEAM MEMBERS *</label>
                          <div className="ce-stepper">
                            <button
                              type="button"
                              onClick={() => adjustTeamSize('minimum_team_size', -1)}
                              disabled={parseInt(formData.minimum_team_size, 10) <= 1}
                              className="ce-stepper-btn"
                            >
                              <Minus size={14} />
                            </button>
                            <span className="ce-stepper-val">{formData.minimum_team_size}</span>
                            <button
                              type="button"
                              onClick={() => adjustTeamSize('minimum_team_size', 1)}
                              className="ce-stepper-btn"
                            >
                              <Plus size={14} />
                            </button>
                          </div>
                        </div>
                        <div>
                          <label className="ce-label">MAXIMUM TEAM MEMBERS *</label>
                          <div className="ce-stepper">
                            <button
                              type="button"
                              onClick={() => adjustTeamSize('maximum_team_size', -1)}
                              disabled={parseInt(formData.maximum_team_size, 10) <= parseInt(formData.minimum_team_size, 10)}
                              className="ce-stepper-btn"
                            >
                              <Minus size={14} />
                            </button>
                            <span className="ce-stepper-val">{formData.maximum_team_size}</span>
                            <button
                              type="button"
                              onClick={() => adjustTeamSize('maximum_team_size', 1)}
                              className="ce-stepper-btn"
                            >
                              <Plus size={14} />
                            </button>
                          </div>
                        </div>
                      </div>
                    </div>
                  )}

                  {/* Maximum Capacity */}
                  <div className="ce-field">
                    <label htmlFor="ce-max-capacity" className="ce-label">
                      {formData.registration_type === 'TEAM' ? 'MAXIMUM REGISTERED TEAMS' : 'MAXIMUM PARTICIPANT CAPACITY'}
                    </label>
                    <input
                      id="ce-max-capacity"
                      type="number" min="1" name="max_capacity" value={formData.max_capacity}
                      onChange={handleChange} placeholder="Leave empty for unlimited capacity"
                      className="ce-input"
                    />
                  </div>

                  {formData.registration_type === 'TEAM' && (
                    <div className="ce-field">
                      <label htmlFor="ce-max-participants" className="ce-label">MAXIMUM PARTICIPANTS</label>
                      <input
                        id="ce-max-participants"
                        type="number" min="1" name="max_participants" value={formData.max_participants}
                        onChange={handleChange} placeholder="Leave empty for unlimited participants across all teams"
                        className="ce-input"
                      />
                    </div>
                  )}

                  {/* Audience Targeting */}
                  <div className="ce-field">
                    <label className="ce-label">AUDIENCE ELIGIBILITY</label>
                    <div className="ce-choice-grid-2" style={{ marginBottom: 12 }}>
                      <div
                        onClick={() => setFormData(prev => ({ ...prev, audience: 'ALL_STUDENTS' }))}
                        className={`ce-choice-card ${formData.audience === 'ALL_STUDENTS' ? 'active' : ''}`}
                      >
                        <div className="ce-choice-header">
                          <Globe size={14} /> All Students
                        </div>
                        <span className="ce-choice-desc">Open to any enrolled student</span>
                      </div>
                      <div
                        onClick={() => setFormData(prev => ({ ...prev, audience: 'SPECIFIC_BATCHES' }))}
                        className={`ce-choice-card ${formData.audience === 'SPECIFIC_BATCHES' ? 'active' : ''}`}
                      >
                        <div className="ce-choice-header">
                          <Layers size={14} /> Specific Batches
                        </div>
                        <span className="ce-choice-desc">Restricted to selected academic cohorts</span>
                      </div>
                    </div>

                    {formData.audience === 'SPECIFIC_BATCHES' && (
                      <div style={{ marginTop: 12 }}>
                        <label className="ce-label">SELECT ELIGIBLE ACADEMIC BATCHES *</label>
                        <MultiSelect
                          options={batchesData?.map(b => ({ value: b.id, label: b.display_name })) || []}
                          selectedValues={formData.audience_batch_ids}
                          onChange={(values: string[]) => handleMultiSelectChange('audience_batch_ids', values)}
                          placeholder="Search and select cohorts..."
                        />
                      </div>
                    )}
                  </div>

                  {/* Collaborating Clubs */}
                  <div className="ce-field">
                    <label className="ce-label">COLLABORATING CLUBS (CO-HOSTS)</label>
                    <MultiSelect
                      options={collaboratingClubsOptions.map(c => ({ value: c.id, label: c.name }))}
                      selectedValues={formData.collaborating_club_ids}
                      onChange={(values: string[]) => handleMultiSelectChange('collaborating_club_ids', values)}
                      placeholder="Select collaborating clubs..."
                    />
                  </div>
                </div>

              </div>

              {/* ── Right Column: Live Sticky Student Preview ── */}
              <div
                style={{ display: mobileTab === 'PREVIEW' ? 'block' : 'none' }}
                className="md:!block ce-studio-preview-col"
              >
                <div className="ce-preview-box">
                  <div className="ce-preview-header">
                    <span className="ce-preview-badge-live">
                      <span className="ce-pulse-dot" /> LIVE DIRECTORY CARD PREVIEW
                    </span>
                    <span className="ce-micro">HOW STUDENTS SEE IT</span>
                  </div>

                  <div className="ce-preview-card-body">
                    <div className="ce-poster-card">
                      {/* Card Header */}
                      <div className="ce-poster-card-header">
                        <span className="ce-date-badge">
                          {formatPreviewDate(formData.startDate, '') || 'DATE TBA'}
                        </span>
                        <span className="ce-type-badge">
                          {formData.event_type || 'EVENT'}
                        </span>
                      </div>

                      {/* Title */}
                      <div className="ce-poster-title">
                        {formData.title.trim() || 'UNTITLED EVENT TITLE'}
                      </div>

                      {/* Image or Placeholder */}
                      {formData.banner_url ? (
                        <div className="ce-poster-img-frame">
                          {/* eslint-disable-next-line @next/next/no-img-element */}
                          <img
                            src={formData.banner_url}
                            alt="Poster preview"
                            onError={(e) => {
                              (e.currentTarget as HTMLElement).style.display = 'none';
                            }}
                          />
                        </div>
                      ) : (
                        <div className="ce-poster-img-placeholder">
                          <span className="ce-poster-img-placeholder-text">
                            {formData.event_type?.slice(0, 4) || 'NST'}
                          </span>
                        </div>
                      )}

                      {/* Description */}
                      <p className="ce-poster-desc">
                        {formData.description.trim() || 'Add a description to communicate your event vision, speakers, and schedule to students...'}
                      </p>

                      {/* Footer */}
                      <div className="ce-poster-footer">
                        <span className="ce-location-text">
                          {formData.location_name.trim() || 'Campus Venue (TBA)'}
                        </span>
                        <span className="ce-explore-btn">REGISTER ↗</span>
                      </div>
                    </div>
                  </div>

                  {/* Readiness Progress Bar */}
                  <div className="ce-readiness-card">
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                      <span className="ce-micro" style={{ color: readinessCheck.isReady ? 'var(--acid-green)' : '#a0a4b8' }}>
                        {readinessCheck.isReady ? 'READY FOR LAUNCH' : 'FORM COMPLETION'}
                      </span>
                      <span className="ce-micro ce-micro-green">{readinessCheck.percentage}%</span>
                    </div>
                    <div className="ce-progress-track">
                      <div className="ce-progress-fill" style={{ width: `${readinessCheck.percentage}%` }} />
                    </div>
                    <div style={{ marginTop: 10, display: 'flex', flexDirection: 'column', gap: 4 }}>
                      {readinessCheck.checks.map(c => (
                        <div key={c.id} style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 10, fontFamily: 'var(--font-mono)' }}>
                          <Check size={11} style={{ color: c.valid ? 'var(--acid-green)' : '#444' }} />
                          <span style={{ color: c.valid ? '#888' : '#555' }}>{c.label}</span>
                        </div>
                      ))}
                    </div>
                  </div>

                </div>
              </div>

            </div>

            {/* ── Sticky Bottom Action Bar ── */}
            <div className="ce-sticky-bottom-bar">
              <div className="ce-bottom-bar-inner">
                <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                  <span className="ce-micro" style={{ color: readinessCheck.isReady ? 'var(--acid-green)' : '#a0a4b8' }}>
                    {readinessCheck.isReady ? '● EVENT READY TO SUBMIT' : '○ COMPLETE REQUIRED DETAILS'}
                  </span>
                </div>

                <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                  <Link href="/student/manage/events" className="ce-btn-cancel">
                    CANCEL
                  </Link>
                  <button
                    type="submit"
                    onClick={() => setSubmitAction('DRAFT')}
                    disabled={createEvent.isPending || submitApproval.isPending}
                    className="ce-btn-draft"
                  >
                    {createEvent.isPending && submitAction === 'DRAFT' ? 'SAVING...' : 'SAVE DRAFT'}
                  </button>
                  <button
                    type="submit"
                    onClick={() => setSubmitAction('SUBMIT')}
                    disabled={createEvent.isPending || submitApproval.isPending}
                    className="ce-btn-submit"
                  >
                    {(createEvent.isPending || submitApproval.isPending) && submitAction === 'SUBMIT'
                      ? 'SUBMITTING...'
                      : 'SUBMIT FOR APPROVAL ↗'}
                  </button>
                </div>
              </div>
            </div>

          </form>

        </div>
      </div>
    </>
  );
}
