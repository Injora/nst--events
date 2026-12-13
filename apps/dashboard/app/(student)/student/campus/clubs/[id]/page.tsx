'use client';

import React from 'react';
import { useParams, useRouter } from 'next/navigation';
import Link from 'next/link';
import dayjs from 'dayjs';
import { useClubDetail, ClubMember } from '../../../../../../hooks/useClubDetail';
import { useEvents } from '../../../../../../hooks/useEvents';
import { useCurrentUser } from '../../../../../../hooks/useCurrentUser';

const clubDetailStyles = `

  :root {
    --bg-black: #070B14;
    --bg-paper-white: #F8FAFC;
    --bg-dark-card: #111625;
    --electric-blue: #0057FF;
    --electric-blue-dark: #0042c7;
    --acid-green: #10B981;
    --warm-red: #EF4444;
    --font-display: var(--font-display, 'Plus Jakarta Sans', 'Inter', sans-serif);
    --font-body: var(--font-sans, 'Inter', sans-serif);
    --font-mono: var(--font-mono, 'JetBrains Mono', monospace);
  }

  .cd-page {
    width: 100%;
    min-height: 100vh;
    background-color: #070B14;
    color: #F8FAFC;
    font-family: var(--font-body);
    position: relative;
    overflow-x: hidden;
  }

  .cd-inner {
    max-width: 1320px;
    margin: 0 auto;
    padding: 32px 24px 100px 24px;
  }

  .cd-micro {
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: #94A3B8;
  }
  .cd-micro-blue { color: #60A5FA; }
  .cd-micro-green { color: #34D399; }

  /* ── Hero Banner ── */
  .cd-banner-container {
    width: 100%;
    height: 300px;
    background: #0B101D;
    border-bottom: 1px solid rgba(255, 255, 255, 0.1);
    position: relative;
    overflow: hidden;
  }

  .cd-banner-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .cd-banner-placeholder {
    width: 100%;
    height: 100%;
    background: linear-gradient(135deg, #080D1A 0%, #0E162B 55%, #132042 100%);
    display: flex;
    align-items: center;
    justify-content: center;
    position: relative;
  }

  .cd-banner-watermark {
    font-family: var(--font-display);
    font-size: clamp(48px, 10vw, 120px);
    font-weight: 800;
    color: rgba(255, 255, 255, 0.07);
    letter-spacing: -0.03em;
    text-transform: uppercase;
    user-select: none;
  }

  .cd-back-btn {
    position: absolute;
    top: 24px;
    left: 24px;
    background: rgba(7, 11, 20, 0.8);
    backdrop-filter: blur(12px);
    color: #fff;
    border: 1px solid rgba(255, 255, 255, 0.2);
    padding: 8px 16px;
    font-family: var(--font-body);
    font-size: 13px;
    font-weight: 600;
    text-decoration: none;
    display: inline-flex;
    align-items: center;
    gap: 8px;
    z-index: 10;
    transition: background 0.15s ease;
    border-radius: 12px !important;
  }
  .cd-back-btn:hover {
    background: rgba(0, 87, 255, 0.85);
  }

  /* ── Dossier Headline & Stats ── */
  .cd-headline-row {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    flex-wrap: wrap;
    gap: 28px;
    border-bottom: 1px solid rgba(255, 255, 255, 0.1);
    padding-bottom: 28px;
    margin-bottom: 36px;
  }

  .cd-club-title {
    font-family: var(--font-display);
    font-size: clamp(28px, 4.5vw, 52px);
    font-weight: 800;
    line-height: 1.08;
    letter-spacing: -0.03em;
    color: #fff;
    margin-top: 8px;
    max-width: 900px;
  }

  .cd-stats-offset {
    display: flex;
    gap: 16px;
    flex-shrink: 0;
  }

  .cd-stat-card {
    background: #111625;
    border: 1px solid rgba(255, 255, 255, 0.1);
    padding: 16px 22px;
    box-shadow: 0 10px 28px -12px rgba(2, 6, 23, 0.6);
    min-width: 140px;
    border-radius: 16px !important;
  }

  .cd-stat-num {
    font-family: var(--font-display);
    font-size: 32px;
    font-weight: 800;
    line-height: 1;
    color: #fff;
  }

  /* ── Admin Alert Strip ── */
  .cd-admin-banner {
    border: 1px solid rgba(59, 130, 246, 0.35);
    background: rgba(59, 130, 246, 0.1);
    padding: 18px 22px;
    margin-bottom: 36px;
    border-radius: 16px !important;
  }

  /* ── Content Columns ── */
  .cd-columns-grid {
    display: grid;
    grid-template-columns: 360px 1fr;
    gap: 32px;
  }

  .cd-section-box {
    border: 1px solid rgba(255, 255, 255, 0.08);
    background: #111625;
    padding: 24px;
    box-shadow: 0 12px 32px -14px rgba(2, 6, 23, 0.6);
    border-radius: 20px !important;
  }

  .cd-section-title {
    font-family: var(--font-display);
    font-size: 18px;
    font-weight: 700;
    border-bottom: 1px solid rgba(255, 255, 255, 0.08);
    padding-bottom: 12px;
    margin-bottom: 18px;
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .cd-member-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 0;
    border-bottom: 1px solid rgba(255, 255, 255, 0.06);
  }

  .cd-event-card {
    display: block;
    background: #0B101D;
    border: 1px solid rgba(255, 255, 255, 0.08);
    padding: 18px;
    margin-bottom: 14px;
    text-decoration: none;
    color: inherit;
    transition: all 0.15s ease;
    border-radius: 16px !important;
  }
  .cd-event-card:hover {
    border-color: #3B82F6;
    background: rgba(59, 130, 246, 0.08);
    transform: translateY(-2px);
  }

  @media (max-width: 992px) {
    .cd-columns-grid { grid-template-columns: 1fr; }
    .cd-inner { padding: 24px 16px 80px 16px; }
  }

  /* ==========================================================================
     LIGHT THEME OVERRIDES (Scoped to html.light)
     ========================================================================== */
  html.light .cd-page {
    background-color: #F8FAFC;
    color: #0F172A;
  }

  html.light .cd-micro {
    color: #64748B;
  }
  html.light .cd-micro-blue {
    color: #0057FF;
  }
  html.light .cd-micro-green {
    color: #059669;
  }

  html.light .cd-banner-container {
    border-bottom: 1px solid #E2E8F0;
  }

  html.light .cd-back-btn {
    background: rgba(255, 255, 255, 0.92);
    color: #0F172A;
    border: 1px solid #CBD5E1;
  }
  html.light .cd-back-btn:hover {
    background: #FFFFFF;
  }

  html.light .cd-headline-row {
    border-bottom: 1px solid #E2E8F0;
  }

  html.light .cd-club-title {
    color: #0F172A;
  }

  html.light .cd-stat-card {
    background: #FFFFFF;
    border: 1px solid rgba(15, 23, 42, 0.08);
    box-shadow: 0 8px 24px -12px rgba(15, 23, 42, 0.08);
  }

  html.light .cd-stat-num {
    color: #0F172A;
  }

  html.light .cd-section-box {
    background: #FFFFFF;
    border: 1px solid rgba(15, 23, 42, 0.08);
    box-shadow: 0 10px 28px -12px rgba(15, 23, 42, 0.08);
    color: #0F172A;
  }

  html.light .cd-section-title {
    color: #0F172A;
    border-bottom: 1px solid #F1F5F9;
  }

  html.light .cd-member-item {
    border-bottom-color: #F1F5F9;
  }

  html.light .cd-event-card {
    background: #F8FAFC;
    border: 1px solid #E2E8F0;
    color: #0F172A;
  }

  html.light .cd-event-card:hover {
    background: #EFF6FF;
    border-color: #3B82F6;
  }
`;

const ROLE_WEIGHT_MAP: Record<string, number> = {
  CLUB_ADMIN: 1,
  CORE_MEMBER: 2,
  FACULTY_MENTOR: 3,
  MEMBER: 4,
};

export default function ClubDetailPage() {
  const params = useParams();
  const router = useRouter();
  const clubId = params.id as string;

  const { data: club, isLoading: isClubLoading, isError: isClubError } = useClubDetail(clubId);
  
  const { data: eventsData, isLoading: isEventsLoading } = useEvents({
    filter_club_id: clubId,
    limit: 50,
  });

  const { data: currentUser } = useCurrentUser();
  const isClubAdmin = currentUser?.club_memberships?.some(
    (m) => m.club_id === clubId && m.role === 'CLUB_ADMIN'
  );

  const formatNumber = (num: number) => {
    return new Intl.NumberFormat('en-US', {
      notation: "compact",
      compactDisplay: "short"
    }).format(num);
  };

  const getRoleLabel = (role: string) => {
    switch (role) {
      case 'CLUB_ADMIN': return 'Admin';
      case 'CORE_MEMBER': return 'Core';
      case 'FACULTY_MENTOR': return 'Mentor';
      case 'MEMBER': return 'Member';
      default: return role;
    }
  };

  const clubMembers = club?.members;
  const rosterMembers = React.useMemo(() => {
    if (!clubMembers) return [];
    const userMap = new Map<string, ClubMember>();
    for (const m of clubMembers) {
      const key = m.user_id || m.full_name?.trim().toLowerCase();
      const existing = userMap.get(key);
      if (!existing) {
        userMap.set(key, m);
      } else {
        const weightExisting = ROLE_WEIGHT_MAP[existing.role] ?? 99;
        const weightCurrent = ROLE_WEIGHT_MAP[m.role] ?? 99;
        if (weightCurrent < weightExisting) {
          userMap.set(key, m);
        }
      }
    }
    const nameMap = new Map<string, ClubMember>();
    for (const m of userMap.values()) {
      const nameKey = (m.full_name || '').trim().toLowerCase() || m.user_id;
      const existing = nameMap.get(nameKey);
      if (!existing) {
        nameMap.set(nameKey, m);
      } else {
        const weightExisting = ROLE_WEIGHT_MAP[existing.role] ?? 99;
        const weightCurrent = ROLE_WEIGHT_MAP[m.role] ?? 99;
        if (weightCurrent < weightExisting) {
          nameMap.set(nameKey, m);
        }
      }
    }
    return Array.from(nameMap.values()).sort((a, b) => {
      const weightA = ROLE_WEIGHT_MAP[a.role] ?? 99;
      const weightB = ROLE_WEIGHT_MAP[b.role] ?? 99;
      if (weightA !== weightB) return weightA - weightB;
      return (a.full_name || '').localeCompare(b.full_name || '');
    });
  }, [clubMembers]);

  if (isClubLoading) {
    return (
      <>
        <style href="student-club-detail-styles" precedence="high">
          {clubDetailStyles}
        </style>
        <div className="cd-page">
          <div className="cd-banner-container" style={{ animation: 'cPulse 1.5s infinite' }} />
          <div className="cd-inner">
            <div style={{ height: '60px', background: 'rgba(255,255,255,0.1)', width: '60%', marginBottom: '24px' }} />
            <div style={{ height: '24px', background: 'rgba(255,255,255,0.06)', width: '90%', marginBottom: '12px' }} />
            <div style={{ height: '24px', background: 'rgba(255,255,255,0.06)', width: '70%' }} />
          </div>
        </div>
      </>
    );
  }

  if (isClubError || !club) {
    return (
      <>
        <style href="student-club-detail-styles" precedence="high">
          {clubDetailStyles}
        </style>
        <div className="cd-page">
          <div className="cd-inner" style={{ paddingTop: '100px', textAlign: 'center', maxWidth: '640px', margin: '0 auto' }}>
            <div className="cd-micro" style={{ color: 'var(--warm-red)', marginBottom: '16px' }}>
              ERROR // RECORD NOT FOUND
            </div>
            <h1 style={{ fontFamily: 'var(--font-display)', fontSize: '48px', fontWeight: 900, textTransform: 'uppercase', marginBottom: '16px' }}>
              CLUB DOSSIER UNAVAILABLE
            </h1>
            <p style={{ fontFamily: 'var(--font-body)', fontSize: '16px', color: '#a0a4b8', marginBottom: '32px', lineHeight: 1.6 }}>
              This collective may have migrated or is not currently open to public viewing.
            </p>
            <button 
              onClick={() => router.push('/student/campus/clubs')} 
              style={{
                background: 'var(--electric-blue)',
                color: '#fff',
                fontFamily: 'var(--font-mono)',
                fontSize: '12px',
                fontWeight: 700,
                letterSpacing: '2px',
                textTransform: 'uppercase',
                padding: '14px 28px',
                border: '2px solid #fff',
                cursor: 'pointer',
                boxShadow: '4px 4px 0px #fff'
              }}
            >
              ← RETURN TO CLUBS DIRECTORY
            </button>
          </div>
        </div>
      </>
    );
  }

  const events = eventsData?.data || [];

  return (
    <>
      <style href="student-club-detail-styles" precedence="high">
        {clubDetailStyles}
      </style>
      <div className="collage-noise-overlay" />

      <div className="cd-page">
        {/* Banner Frame */}
        <div className="cd-banner-container">
          {club.banner_url ? (
            <img 
              src={club.banner_url} 
              alt={`${club.name} banner`} 
              className="cd-banner-img"
              onError={(e) => { e.currentTarget.style.display = 'none'; }}
            />
          ) : (
            <div className="cd-banner-placeholder">
              <span className="cd-banner-watermark">{club.name}</span>
            </div>
          )}

          <Link href="/student/campus/clubs" className="cd-back-btn">
            &larr; BACK TO CLUBS
          </Link>
        </div>

        <div className="cd-inner">
          {/* Header & Meta Row */}
          <section className="cd-headline-row">
            <div style={{ flex: '1 1 600px', minWidth: 0 }}>
              <div className="cd-micro cd-micro-blue">
                OFFICIAL CHAPTER DOSSIER // NST-SDC
              </div>
              <h1 className="cd-club-title">{club.name}</h1>
              <p style={{ fontFamily: 'var(--font-body)', fontSize: '16px', color: '#a0a4b8', marginTop: '16px', maxWidth: '720px', lineHeight: 1.6 }}>
                {club.description || 'No public manifesto or description provided for this campus collective.'}
              </p>
            </div>

            <div className="cd-stats-offset">
              <div className="cd-stat-card">
                <div className="cd-stat-num">{formatNumber(club.members?.length || 0)}</div>
                <div className="cd-micro" style={{ marginTop: '4px' }}>MEMBERS</div>
              </div>
              <div className="cd-stat-card">
                <div className="cd-stat-num" style={{ color: 'var(--electric-blue)' }}>{formatNumber(club.event_count || 0)}</div>
                <div className="cd-micro cd-micro-blue" style={{ marginTop: '4px' }}>EVENTS HOSTED</div>
              </div>
            </div>
          </section>

          {/* Admin Notice */}
          {isClubAdmin && (
            <div className="cd-admin-banner">
              <div className="cd-micro cd-micro-blue" style={{ marginBottom: '6px' }}>
                SECURITY CLEARANCE: CLUB ADMIN PRIVILEGES ACTIVE
              </div>
              <p style={{ fontFamily: 'var(--font-body)', fontSize: '14px', color: '#fff', margin: 0 }}>
                Administrative access enabled. Event authoring, session attendance management, and member dispatch controls are authorized.
              </p>
            </div>
          )}

          {/* 2 Column Layout: Roster & Upcoming Events */}
          <div className="cd-columns-grid">
            {/* Left: Roster Dossier */}
            <div className="cd-section-box">
              <div className="cd-section-title">
                <span>ROSTER</span>
                <span className="cd-micro">{rosterMembers.length} PROFILES</span>
              </div>

              {rosterMembers.length > 0 ? (
                <div>
                  {rosterMembers.map((member: ClubMember) => (
                    <div key={`${member.user_id}-${member.role}`} className="cd-member-item">
                      <span style={{ fontFamily: 'var(--font-body)', fontSize: '14px', fontWeight: 600, color: '#fff' }}>
                        {member.full_name}
                      </span>
                      <span 
                        className="cd-micro"
                        style={{ 
                          color: ['CLUB_ADMIN', 'CORE_MEMBER', 'FACULTY_MENTOR'].includes(member.role)
                            ? 'var(--electric-blue)'
                            : '#888'
                        }}
                      >
                        {getRoleLabel(member.role)}
                      </span>
                    </div>
                  ))}
                </div>
              ) : (
                <p style={{ fontFamily: 'var(--font-mono)', fontSize: '13px', color: '#a0a4b8' }}>
                  No public roster entries recorded.
                </p>
              )}
            </div>

            {/* Right: Upcoming Sessions / Events */}
            <div className="cd-section-box">
              <div className="cd-section-title">
                <span>SCHEDULED SESSIONS</span>
                <span className="cd-micro cd-micro-green">{events.length} ACTIVE</span>
              </div>

              {isEventsLoading ? (
                <div style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
                  <div style={{ height: '80px', background: 'rgba(255,255,255,0.05)', border: '1px solid rgba(255,255,255,0.1)' }} />
                  <div style={{ height: '80px', background: 'rgba(255,255,255,0.05)', border: '1px solid rgba(255,255,255,0.1)' }} />
                </div>
              ) : events.length === 0 ? (
                <div style={{ padding: '32px 0', textAlign: 'center' }}>
                  <div className="cd-micro" style={{ marginBottom: '8px' }}>ARCHIVE EMPTY</div>
                  <p style={{ fontFamily: 'var(--font-body)', fontSize: '15px', color: '#a0a4b8' }}>
                    No sessions or workshops currently scheduled by this club.
                  </p>
                </div>
              ) : (
                <div>
                  {events.map(event => {
                    const date = dayjs(event.startTime);
                    const dateLabel = date.format('ddd, MMM D');
                    const locationLabel = event.locationName || 'Campus';

                    return (
                      <Link 
                        key={event.id}
                        href={`/student/events/${event.id}`}
                        className="cd-event-card"
                      >
                        <h4 style={{ fontFamily: 'var(--font-display)', fontSize: '20px', fontWeight: 900, textTransform: 'uppercase', marginBottom: '8px' }}>
                          {event.title}
                        </h4>
                        <div className="cd-micro cd-micro-blue" style={{ display: 'flex', gap: '12px', flexWrap: 'wrap' }}>
                          <span>{dateLabel}</span>
                          <span>&bull;</span>
                          <span>{date.format('h:mm A')}</span>
                          <span>&bull;</span>
                          <span style={{ color: '#fff' }}>{locationLabel}</span>
                        </div>
                      </Link>
                    );
                  })}
                </div>
              )}
            </div>
          </div>

        </div>
      </div>
    </>
  );
}
