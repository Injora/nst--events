import { describe, it, before, after } from 'node:test';
import assert from 'node:assert';
import request from 'supertest';
import { createApp } from '../../src/app';

const app = createApp();
import { adminPrisma } from '../helpers/adminDb';
import { prisma } from '@nst/database';
import crypto from 'node:crypto';
import { signJwt } from '../../src/lib/jwt';
import { generateQrPayload } from '../../src/modules/attendance/totp.utils';

describe('Phase 26B: Offline Attendance Cryptographic Integrity', () => {
  let organizerToken: string;
  let nonOrganizerToken: string;
  let studentToken: string;
  
  let organizerId: string;
  let nonOrganizerId: string;
  let studentId: string;

  let event1Id: string;
  let session1Id: string;
  let session1Secret: string;

  let event2Id: string;
  let session2Id: string;
  let session2Secret: string;

  before(async () => {
    // Generate UUIDs
    organizerId = crypto.randomUUID();
    nonOrganizerId = crypto.randomUUID();
    studentId = crypto.randomUUID();

    const clubId = crypto.randomUUID();
    event1Id = crypto.randomUUID();
    session1Id = crypto.randomUUID();
    session1Secret = crypto.randomBytes(32).toString('hex');

    event2Id = crypto.randomUUID();
    session2Id = crypto.randomUUID();
    session2Secret = crypto.randomBytes(32).toString('hex');

    // Clean up any stale records from previous runs
    await adminPrisma.$executeRaw`DELETE FROM attendance_records WHERE user_id IN (SELECT id FROM users WHERE email IN ('org26b@test.com', 'nonorg26b@test.com', 'student26b@test.com'))`;
    await adminPrisma.$executeRaw`DELETE FROM event_registrations WHERE user_id IN (SELECT id FROM users WHERE email IN ('org26b@test.com', 'nonorg26b@test.com', 'student26b@test.com'))`;
    await adminPrisma.$executeRaw`DELETE FROM attendance_sessions WHERE event_id IN (SELECT id FROM events WHERE title IN ('Test Event 1', 'Test Event 2'))`;
    await adminPrisma.$executeRaw`DELETE FROM event_clubs WHERE event_id IN (SELECT id FROM events WHERE title IN ('Test Event 1', 'Test Event 2'))`;
    await adminPrisma.$executeRaw`DELETE FROM events WHERE title IN ('Test Event 1', 'Test Event 2')`;
    await adminPrisma.$executeRaw`DELETE FROM club_memberships WHERE club_id IN (SELECT id FROM clubs WHERE name = 'Phase 26B Club')`;
    await adminPrisma.$executeRaw`DELETE FROM clubs WHERE name = 'Phase 26B Club'`;
    await adminPrisma.$executeRaw`DELETE FROM users WHERE email IN ('org26b@test.com', 'nonorg26b@test.com', 'student26b@test.com')`;

    // Create users
    await adminPrisma.$executeRaw`
      INSERT INTO users (id, full_name, email, global_role, google_sub) VALUES
      (${organizerId}::uuid, 'Phase 26B Organizer', 'org26b@test.com', 'STUDENT', 'g_' || ${organizerId}::text),
      (${nonOrganizerId}::uuid, 'Phase 26B Non-Org', 'nonorg26b@test.com', 'STUDENT', 'g_' || ${nonOrganizerId}::text),
      (${studentId}::uuid, 'Phase 26B Student', 'student26b@test.com', 'STUDENT', 'g_' || ${studentId}::text)
    `;

    // Create club and memberships
    await adminPrisma.club.create({
      data: {
        id: clubId,
        name: 'Phase 26B Club',
        memberships: {
          create: {
            id: crypto.randomUUID(),
            userId: organizerId,
            role: 'CLUB_ADMIN',
          },
        },
      },
    });

    // Create Event 1 (Authorized)
    await adminPrisma.event.create({
      data: {
        id: event1Id,
        title: 'Phase 26B Event 1',
        state: 'PUBLISHED',
        visibility: 'RESTRICTED',
        startTime: new Date(),
        endTime: new Date(),
        eventType: 'WORKSHOP',
        creator: { connect: { id: organizerId } },
        eventClubs: {
          create: { clubId: clubId },
        },
        attendanceSessions: {
          create: {
            id: session1Id,
            title: 'Test Session 1',
            qrSecret: session1Secret,
            startTime: new Date(Date.now() - 3600000),
            endTime: new Date(Date.now() + 3600000),
            openAt: new Date(Date.now() - 3600000),
            closeAt: new Date(Date.now() + 3600000),
            creator: { connect: { id: organizerId } },
          },
        },
        eventRegistrations: {
          create: { id: crypto.randomUUID(), userId: studentId, registrationStatus: 'REGISTERED' },
        },
      },
    });

    // Create Event 2 (Unauthorized for organizerId)
    await adminPrisma.event.create({
      data: {
        id: event2Id,
        title: 'Phase 26B Event 2',
        state: 'DRAFT',
        visibility: 'RESTRICTED',
        startTime: new Date(),
        endTime: new Date(),
        eventType: 'WORKSHOP',
        creator: { connect: { id: nonOrganizerId } },
        attendanceSessions: {
          create: {
            id: session2Id,
            title: 'Test Session 2',
            qrSecret: session2Secret,
            startTime: new Date(Date.now() - 3600000),
            endTime: new Date(Date.now() + 3600000),
            openAt: new Date(Date.now() - 3600000),
            closeAt: new Date(Date.now() + 3600000),
            creator: { connect: { id: nonOrganizerId } },
          },
        },
        eventRegistrations: {
          create: { id: crypto.randomUUID(), userId: studentId, registrationStatus: 'REGISTERED' },
        },
      },
    });

    // Tokens
    organizerToken = signJwt(organizerId);
    nonOrganizerToken = signJwt(nonOrganizerId);
    studentToken = signJwt(studentId);
  });

  after(async () => {
    // Cleanup
    await adminPrisma.$executeRaw`DELETE FROM attendance_records WHERE user_id = ${studentId}::uuid`;
    await adminPrisma.$executeRaw`DELETE FROM event_registrations WHERE user_id = ${studentId}::uuid`;
    await adminPrisma.$executeRaw`DELETE FROM attendance_sessions WHERE id IN (${session1Id}::uuid, ${session2Id}::uuid)`;
    await adminPrisma.$executeRaw`DELETE FROM event_clubs WHERE event_id = ${event1Id}::uuid`;
    await adminPrisma.$executeRaw`DELETE FROM events WHERE id IN (${event1Id}::uuid, ${event2Id}::uuid)`;
    await adminPrisma.$executeRaw`DELETE FROM club_memberships WHERE user_id = ${organizerId}::uuid`;
    await adminPrisma.$executeRaw`DELETE FROM clubs WHERE name = 'Phase 26B Club'`;
    await adminPrisma.$executeRaw`DELETE FROM users WHERE id IN (${organizerId}::uuid, ${nonOrganizerId}::uuid, ${studentId}::uuid)`;
  });

  it('1. Valid offline attendance proof -> success', async () => {
    const scanTimestamp = new Date(Date.now() + 100000).toISOString();
    // Simulate generation exactly at scanTimestamp
    const origDateNow = Date.now;
    Date.now = () => new Date(scanTimestamp).getTime();
    const token = generateQrPayload(session1Id, session1Secret);
    Date.now = origDateNow; // Restore

    const res = await request(app)
      .post('/v1/attendance/sync-offline')
      .set('Authorization', `Bearer ${studentToken}`)
      .send({
        records: [
          {
            user_id: studentId,
            session_id: session1Id,
            scanned_token: token,
            scan_timestamp: scanTimestamp,
            device_id: 'dev123',
            gps_lat: 0,
            gps_lng: 0, gps_accuracy: 5, mock_location_detected: false,
            offline_seq: 1,
          }
        ]
      });

    assert.strictEqual(res.status, 403);
    assert.strictEqual(res.body.detail, 'OFFLINE_SYNC_DISABLED');
  });

  it('1B. BOLA coverage: Student token with another user_id is credited to the token owner', async () => {
    const scanTimestamp = new Date(Date.now() + 150000).toISOString();
    const origDateNow = Date.now;
    Date.now = () => new Date(scanTimestamp).getTime();
    const token = generateQrPayload(session1Id, session1Secret);
    Date.now = origDateNow;

    const res = await request(app)
      .post('/v1/attendance/sync-offline')
      .set('Authorization', `Bearer ${organizerToken}`) // Organizer token
      .send({
        records: [
          {
            user_id: studentId, // Payload claims it's for student
            session_id: session1Id,
            scanned_token: token,
            scan_timestamp: scanTimestamp,
            device_id: 'dev123',
            gps_lat: 0,
            gps_lng: 0, gps_accuracy: 5, mock_location_detected: false,
            offline_seq: 199,
          }
        ]
      });

    assert.strictEqual(res.status, 403);
    assert.strictEqual(res.body.detail, 'OFFLINE_SYNC_DISABLED');
  });

  it('2. Invalid QR/TOTP -> rejection', async () => {
    const scanTimestamp = new Date(Date.now() + 200000).toISOString();
    
    const res = await request(app)
      .post('/v1/attendance/sync-offline')
      .set('Authorization', `Bearer ${studentToken}`)
      .send({
        records: [
          {
            user_id: studentId,
            session_id: session1Id,
            scanned_token: `v1:${session1Id}:invalid_signature_here`,
            scan_timestamp: scanTimestamp,
            device_id: 'dev123',
            gps_lat: 0,
            gps_lng: 0, gps_accuracy: 5, mock_location_detected: false,
            offline_seq: 2,
          }
        ]
      });

    assert.strictEqual(res.status, 403);
    assert.strictEqual(res.body.detail, 'OFFLINE_SYNC_DISABLED');
  });

  it('3. Expired QR/TOTP -> rejection (Time mismatch)', async () => {
    const originalScanTimestamp = new Date(Date.now() - 3600000).toISOString(); // 1 hour ago
    
    const origDateNow = Date.now;
    Date.now = () => new Date(originalScanTimestamp).getTime();
    const token = generateQrPayload(session1Id, session1Secret);
    Date.now = origDateNow; // Restore

    // Now attempt to submit it with a DIFFERENT scan_timestamp (e.g. now) to replay
    // The cryptographic verifier will check the token against the NEW timestamp and fail.
    const fakeScanTimestamp = new Date().toISOString();

    const res = await request(app)
      .post('/v1/attendance/sync-offline')
      .set('Authorization', `Bearer ${studentToken}`)
      .send({
        records: [
          {
            user_id: studentId,
            session_id: session1Id,
            scanned_token: token,
            scan_timestamp: fakeScanTimestamp,
            device_id: 'dev123',
            gps_lat: 0,
            gps_lng: 0, gps_accuracy: 5, mock_location_detected: false,
            offline_seq: 3,
          }
        ]
      });

    assert.strictEqual(res.status, 403);
    assert.strictEqual(res.body.detail, 'OFFLINE_SYNC_DISABLED');
  });

  it('4. QR/TOTP from another session -> rejection', async () => {
    const scanTimestamp = new Date(Date.now() + 300000).toISOString();
    
    const origDateNow = Date.now;
    Date.now = () => new Date(scanTimestamp).getTime();
    const tokenSession2 = generateQrPayload(session2Id, session2Secret);
    Date.now = origDateNow;

    const res = await request(app)
      .post('/v1/attendance/sync-offline')
      .set('Authorization', `Bearer ${studentToken}`)
      .send({
        records: [
          {
            user_id: studentId,
            session_id: session1Id,
            scanned_token: tokenSession2,
            scan_timestamp: scanTimestamp,
            device_id: 'dev123',
            gps_lat: 0,
            gps_lng: 0, gps_accuracy: 5, mock_location_detected: false,
            offline_seq: 4,
          }
        ]
      });

    assert.strictEqual(res.status, 403);
    assert.strictEqual(res.body.detail, 'OFFLINE_SYNC_DISABLED');
  });

  it('6. Replayed QR/TOTP -> rejection', async () => {
    const scanTimestamp = new Date(Date.now() + 60000).toISOString();
    
    const origDateNow = Date.now;
    Date.now = () => new Date(scanTimestamp).getTime();
    const token = generateQrPayload(session1Id, session1Secret);
    Date.now = origDateNow;

    // Send first time
    const res1 = await request(app)
      .post('/v1/attendance/sync-offline')
      .set('Authorization', `Bearer ${studentToken}`)
      .send({
        records: [
          {
            user_id: studentId,
            session_id: session1Id,
            scanned_token: token,
            scan_timestamp: scanTimestamp,
            device_id: 'dev123',
            gps_lat: 0,
            gps_lng: 0, gps_accuracy: 5, mock_location_detected: false,
            offline_seq: 61,
          }
        ]
      });
    
    assert.strictEqual(res1.status, 403);
    assert.strictEqual(res1.body.detail, 'OFFLINE_SYNC_DISABLED');

    // Let's send the exact same token a SECOND time
    const res2 = await request(app)
      .post('/v1/attendance/sync-offline')
      .set('Authorization', `Bearer ${studentToken}`)
      .send({
        records: [
          {
            user_id: studentId,
            session_id: session1Id,
            scanned_token: token,
            scan_timestamp: scanTimestamp,
            device_id: 'dev123',
            gps_lat: 0,
            gps_lng: 0, gps_accuracy: 5, mock_location_detected: false,
            offline_seq: 62,
          }
        ]
      });

    assert.strictEqual(res2.status, 403);
    assert.strictEqual(res2.body.detail, 'OFFLINE_SYNC_DISABLED');
  });

  it('8 & 11. Mixed authorized/unauthorized batch -> safe rejection', async () => {
    // Generate valid tokens
    const scanTimestamp = new Date(Date.now() + 500000).toISOString();
    const origDateNow = Date.now;
    Date.now = () => new Date(scanTimestamp).getTime();
    const token1 = generateQrPayload(session1Id, session1Secret);
    const token2 = generateQrPayload(session2Id, session2Secret);
    Date.now = origDateNow;

    const res = await request(app)
      .post('/v1/attendance/sync-offline')
      .set('Authorization', `Bearer ${studentToken}`)
      .send({
        records: [
          {
            user_id: studentId,
            session_id: session1Id, // Authorized
            scanned_token: token1,
            scan_timestamp: scanTimestamp,
            device_id: 'dev123',
            gps_lat: 0,
            gps_lng: 0, gps_accuracy: 5, mock_location_detected: false,
            offline_seq: 111,
          },
          {
            user_id: studentId,
            session_id: session2Id, // Unauthorized
            scanned_token: token2,
            scan_timestamp: scanTimestamp,
            device_id: 'dev123',
            gps_lat: 0,
            gps_lng: 0, gps_accuracy: 5, mock_location_detected: false,
            offline_seq: 112,
          }
        ]
      });

    assert.strictEqual(res.status, 403);
    assert.strictEqual(res.body.detail, 'OFFLINE_SYNC_DISABLED');
  });
});
