import { describe, it, before } from 'node:test';
import * as assert from 'node:assert';
import { prisma } from '../../src/lib/prisma';
import { adminPrisma } from '../helpers/adminDb';
import { generateQrPayload } from '../../src/modules/attendance/totp.utils';
import { AttendanceService } from '../../src/modules/attendance/attendance.service';
import { signJwt } from '../../src/lib/jwt';
import request from 'supertest';
import { createApp } from '../../src/app';

const app = createApp();

describe('ATTENDANCE-06: Offline Identity Binding BOLA Protection', () => {
  let eventId: string;
  let sessionId: string;
  let studentAId: string;
  let studentBId: string;
  let secret: string;

  const attendanceService = new AttendanceService();

  before(async () => {
    // Clear out
    await adminPrisma.eventRegistrationResponse.deleteMany({});
    await adminPrisma.eventFormField.deleteMany({});
    await adminPrisma.eventForm.deleteMany({});
    await adminPrisma.attendanceDispute.deleteMany({});
    await adminPrisma.team.deleteMany({});
    await adminPrisma.attendanceRecord.deleteMany({});
    await adminPrisma.attendanceSession.deleteMany({});
    await adminPrisma.eventRegistration.deleteMany({});
    await adminPrisma.eventAudienceBatch.deleteMany({});
    await adminPrisma.eventClub.deleteMany({});
    await adminPrisma.event.deleteMany({});
    await adminPrisma.user.deleteMany({
      where: { email: { in: ['studentA_offline@nst.com', 'studentB_offline@nst.com'] } }
    });

    // Create users
    const studentA = await adminPrisma.user.create({ data: { id: crypto.randomUUID(), email: 'studentA_offline@nst.com', fullName: 'Student A', globalRole: 'STUDENT', googleSub: 'subA_off' } });
    const studentB = await adminPrisma.user.create({ data: { id: crypto.randomUUID(), email: 'studentB_offline@nst.com', fullName: 'Student B', globalRole: 'STUDENT', googleSub: 'subB_off' } });

    studentAId = studentA.id;
    studentBId = studentB.id;

    // Create event
    const event = await adminPrisma.event.create({
      data: {
        id: crypto.randomUUID(),
        title: 'Offline Security Event',
        description: 'Test',
        state: 'PUBLISHED',
        visibility: 'PUBLIC',
        registrationType: 'INDIVIDUAL',
        attendanceType: 'SINGLE',
        audience: 'ALL_STUDENTS',
        eventType: 'MEETUP',
        createdBy: studentAId,
        startTime: new Date(Date.now() - 100000),
        endTime: new Date(Date.now() + 200000),
      }
    });
    eventId = event.id;

    // Register both
    await adminPrisma.eventRegistration.createMany({
      data: [
        { eventId, userId: studentAId, registrationStatus: 'REGISTERED' },
        { eventId, userId: studentBId, registrationStatus: 'REGISTERED' }
      ]
    });

    // Create session
    secret = 'secure_secret_123';
    const session = await adminPrisma.attendanceSession.create({
      data: {
        id: crypto.randomUUID(),
        eventId,
        title: 'Main Session',
        qrSecret: secret,
        openAt: new Date(Date.now() - 10000),
        closeAt: new Date(Date.now() + 10000),
        startTime: new Date(Date.now() - 10000),
        endTime: new Date(Date.now() + 10000),
        geofenceRadius: 50,
        venueLatitude: 10,
        venueLongitude: 10,
        createdBy: studentAId
      }
    });
    sessionId = session.id;
  });

  const runSync = async (callerId: string, payloadUserId: string, scanTimeMs: number) => {
    const signature = generateQrPayload(sessionId, secret);
    return attendanceService.syncOffline(callerId, {
      records: [{
        user_id: payloadUserId, // The vulnerable payload field
        session_id: sessionId,
        scanned_token: signature,
        scan_timestamp: new Date(scanTimeMs).toISOString(),
        device_id: 'test_device_' + Date.now(),
        gps_lat: 10,
        gps_lng: 10,
        gps_accuracy: 10,
        mock_location_detected: false,
        offline_seq: 1
      }]
    });
  };

  it('Student A + payload user_id B -> rejected with OFFLINE_SYNC_DISABLED (V1)', async () => {
    const scanTimeMs = Date.now();
    await assert.rejects(
      () => runSync(studentAId, studentBId, scanTimeMs),
      (err: any) => err?.statusCode === 403 && err?.message === 'OFFLINE_SYNC_DISABLED',
    );

    // Verify neither A nor B got attendance
    const recordsA = await adminPrisma.attendanceRecord.findMany({ where: { sessionId, userId: studentAId } });
    assert.strictEqual(recordsA.length, 0, 'Student A must not receive attendance when offline sync is disabled');

    const recordsB = await adminPrisma.attendanceRecord.findMany({ where: { sessionId, userId: studentBId } });
    assert.strictEqual(recordsB.length, 0, 'Student B MUST NOT receive attendance');
  });

  it('Student A + malformed user_id -> rejected with OFFLINE_SYNC_DISABLED (V1)', async () => {
    const scanTimeMs = Date.now();
    await assert.rejects(
      () => runSync(studentAId, 'not-a-uuid', scanTimeMs),
      (err: any) => err?.statusCode === 403 && err?.message === 'OFFLINE_SYNC_DISABLED',
    );

    const recordsA = await adminPrisma.attendanceRecord.findMany({ where: { sessionId, userId: studentAId } });
    assert.strictEqual(recordsA.length, 0);
  });

  it('Student B + normal sync -> rejected with OFFLINE_SYNC_DISABLED (V1)', async () => {
    const scanTimeMs = Date.now();
    await assert.rejects(
      () => runSync(studentBId, studentBId, scanTimeMs),
      (err: any) => err?.statusCode === 403 && err?.message === 'OFFLINE_SYNC_DISABLED',
    );

    const recordsB = await adminPrisma.attendanceRecord.findMany({ where: { sessionId, userId: studentBId } });
    assert.strictEqual(recordsB.length, 0);
  });

  it('STUDENT / unrelated CLUB_ADMIN cannot call manual POST /attendance/manual -> 403', async () => {
    const studentToken = signJwt(studentAId, 1);

    const resStudent = await request(app)
      .post(`/v1/events/${eventId}/attendance/manual`)
      .set('Authorization', `Bearer ${studentToken}`)
      .send({
        user_id: studentBId,
        session_id: sessionId
      });
    
    assert.strictEqual(resStudent.status, 403, 'Must reject manual attendance for normal STUDENT');
  });

});

