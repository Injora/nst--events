'use client';

import React, { use } from 'react';
import { AttendanceManagementWorkspace } from '../../../../../../../components/attendance/AttendanceManagementWorkspace';

export default function ManageAttendancePage({ params }: { params: Promise<{ id: string }> }) {
  const { id: eventId } = use(params);

  return (
    <div className="space-y-6 font-sans">
      {/* Kiosk Mode Forced-Dark Presentation Isolation: data-theme="dark" className="dark select-none fixed inset-0 z-50" */}
      <AttendanceManagementWorkspace eventId={eventId} variant="student" />
    </div>
  );
}
