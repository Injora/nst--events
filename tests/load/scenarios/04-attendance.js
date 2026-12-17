import http from 'k6/http';
import { check } from 'k6';
import { Counter, Rate } from 'k6/metrics';
import exec from 'k6/execution';
import { getBaseUrl, loadTestUsers, pickUserForVu, authHeaders, thinkTime } from '../lib/config.js';
import { generateTotpToken } from '../lib/totp.js';

const BASE_URL = getBaseUrl();
const users = loadTestUsers();
const TEST_SESSION_ID = __ENV.TEST_SESSION_ID || '';
const TEST_QR_SECRET = __ENV.TEST_QR_SECRET || '';
const TEST_VENUE_LAT = Number(__ENV.TEST_VENUE_LAT || 18.6298);
const TEST_VENUE_LNG = Number(__ENV.TEST_VENUE_LNG || 73.7997);
const ATT_PROFILE = (__ENV.ATT_PROFILE || 'standard').trim();

const attMarked = new Counter('nst_attendance_marked');
const attIdempotent = new Counter('nst_attendance_idempotent');
const attRateLimited = new Counter('nst_attendance_rate_limited');
const attSecurityBlocked = new Counter('nst_attendance_security_blocked');
const attUnexpectedError = new Rate('nst_attendance_unexpected_error');

export const options =
  ATT_PROFILE === 'burst3000'
    ? {
        scenarios: {
          burst_3000: {
            executor: 'ramping-arrival-rate',
            exec: 'burst3000Step',
            startRate: 50,
            timeUnit: '1s',
            preAllocatedVUs: 100,
            maxVUs: 200,
            stages: [
              { duration: '10s', target: 100 },
              { duration: '25s', target: 100 },
              { duration: '5s', target: 0 },
            ],
          },
          security_negatives: {
            executor: 'per-vu-iterations',
            exec: 'securityNegativeChecks',
            vus: 1,
            iterations: 1,
            startTime: '5s',
          },
        },
        thresholds: {
          nst_attendance_unexpected_error: ['rate<0.01'],
          http_req_duration: ['p(95)<1000', 'p(99)<1500'],
          checks: ['rate>0.99'],
        },
      }
    : {
        stages: [
          { duration: __ENV.RAMP_UP || '20s', target: Number(__ENV.ATT_VUS || 20) },
          { duration: __ENV.HOLD || '40s', target: Number(__ENV.ATT_VUS || 20) },
          { duration: __ENV.RAMP_DOWN || '10s', target: 0 },
        ],
        gracefulRampDown: '10s',
        thresholds: {
          nst_attendance_unexpected_error: ['rate<0.02'],
          http_req_duration: ['p(95)<1000'],
        },
      };

function submitMark(user, totpToken, lat, lng, deviceId) {
  const headers = authHeaders(user.accessToken);
  const body = JSON.stringify({
    session_id: TEST_SESSION_ID,
    totp_token: totpToken,
    latitude: lat,
    longitude: lng,
    device_id: deviceId || `loadtest-device-${user.userId}`,
    device_os: 'android',
    gps_accuracy: 10.5,
    mock_location_detected: false,
    app_version: __ENV.APP_VERSION || '1.0.0',
  });
  return http.post(`${BASE_URL}/v1/attendance/mark`, body, {
    headers,
    tags: { name: 'POST /v1/attendance/mark' },
    responseCallback: http.expectedStatuses(200, 201, 409, 422),
  });
}

export function burst3000Step() {
  if (!TEST_SESSION_ID || !TEST_QR_SECRET) {
    throw new Error('TEST_SESSION_ID and TEST_QR_SECRET are required.');
  }
  const iter = exec.scenario.iterationInTest;
  const user = users[iter % users.length];
  const isFirstAttempt = iter < users.length;
  const totpToken = generateTotpToken(TEST_SESSION_ID, TEST_QR_SECRET);

  const markRes = submitMark(user, totpToken, TEST_VENUE_LAT, TEST_VENUE_LNG);
  if (markRes.status === 429) {
    attRateLimited.add(1);
  }
  const isExpected = isFirstAttempt
    ? [200, 201, 409].includes(markRes.status)
    : [200, 409].includes(markRes.status);

  check(markRes, {
    'burst3000 attendance/mark expected status': () => isExpected,
  });

  if (markRes.status === 201) attMarked.add(1);
  else if (markRes.status === 200 || markRes.status === 409) attIdempotent.add(1);
  attUnexpectedError.add(!isExpected);
}

export function securityNegativeChecks() {
  if (!TEST_SESSION_ID || !TEST_QR_SECRET || users.length < 2) {
    throw new Error('TEST_SESSION_ID, TEST_QR_SECRET, and >=2 users are required.');
  }
  const u0 = users[0];
  const nowMs = Date.now();

  const expiredRes = submitMark(
    u0,
    generateTotpToken(TEST_SESSION_ID, TEST_QR_SECRET, nowMs - 60 * 1000),
    TEST_VENUE_LAT,
    TEST_VENUE_LNG
  );
  const futureRes = submitMark(
    u0,
    generateTotpToken(TEST_SESSION_ID, TEST_QR_SECRET, nowMs + 30 * 1000),
    TEST_VENUE_LAT,
    TEST_VENUE_LNG
  );
  const outsideGeoRes = submitMark(
    u0,
    generateTotpToken(TEST_SESSION_ID, TEST_QR_SECRET, nowMs),
    0.0,
    0.0
  );
  const offlineRes = http.post(
    `${BASE_URL}/v1/attendance/sync-offline`,
    JSON.stringify({ records: [] }),
    {
      headers: authHeaders(u0.accessToken),
      tags: { name: 'POST /v1/attendance/sync-offline' },
      responseCallback: http.expectedStatuses(403),
    }
  );

  const ok =
    check(expiredRes, { 'expired QR rejected (422)': (r) => r.status === 422 }) &&
    check(futureRes, { 'future QR rejected (422)': (r) => r.status === 422 }) &&
    check(outsideGeoRes, { 'outside geofence rejected (422)': (r) => r.status === 422 }) &&
    check(offlineRes, { 'offline sync disabled (403)': (r) => r.status === 403 });
  if (ok) attSecurityBlocked.add(1);
}

export function attendanceStep() {
  if (!TEST_SESSION_ID || !TEST_QR_SECRET) {
    throw new Error(
      'TEST_SESSION_ID and TEST_QR_SECRET are required for attendance scenario (dedicated test session only).'
    );
  }

  const user = pickUserForVu(users, __VU);
  const headers = authHeaders(user.accessToken);
  const totpToken = generateTotpToken(TEST_SESSION_ID, TEST_QR_SECRET);

  const body = JSON.stringify({
    session_id: TEST_SESSION_ID,
    totp_token: totpToken,
    latitude: TEST_VENUE_LAT,
    longitude: TEST_VENUE_LNG,
    device_id: `loadtest-device-${user.userId}`,
    device_os: 'android',
    gps_accuracy: 10.5,
    mock_location_detected: false,
    app_version: __ENV.APP_VERSION || '1.0.0',
  });

  const markRes = http.post(`${BASE_URL}/v1/attendance/mark`, body, {
    headers,
    tags: { name: 'POST /v1/attendance/mark' },
    responseCallback: http.expectedStatuses(200, 201, 409, 422),
  });

  // 201 = newly marked, 200 = idempotent repeat, 409 = already marked on subsequent VU iteration
  const isExpected = [200, 201, 409].includes(markRes.status);
  check(markRes, {
    'attendance/mark 200, 201, or expected 409 already-marked': () => isExpected,
  });

  if (markRes.status === 201) attMarked.add(1);
  else if (markRes.status === 200 || markRes.status === 409) attIdempotent.add(1);
  attUnexpectedError.add(!isExpected);

  const meAttRes = http.get(`${BASE_URL}/v1/users/me/attendance`, {
    headers,
    tags: { name: 'GET /v1/users/me/attendance' },
  });
  check(meAttRes, { 'users/me/attendance 200': (r) => r.status === 200 });

  thinkTime('THINK_TIME_MIN_S', 'THINK_TIME_MAX_S', 3, 7);
}

export default attendanceStep;

