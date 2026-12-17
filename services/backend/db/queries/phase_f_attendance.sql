-- Phase F Increment 3: Attendance

-- name: GetSessionForQR :one
SELECT s.id, s.event_id, s.qr_secret,
       e.state::text AS event_state, e.is_locked, e.end_time
FROM attendance_sessions s
JOIN events e ON e.id = s.event_id
WHERE s.id = $1
  AND s.deleted_at IS NULL
  AND e.deleted_at IS NULL
LIMIT 1;

-- name: GetSessionEventID :one
SELECT event_id
FROM attendance_sessions
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: InsertAttendanceAttempt :exec
INSERT INTO attendance_attempts (
  session_id, user_id, is_success, failure_reason,
  latitude, longitude, gps_accuracy, device_id,
  device_os, app_version, is_offline_sync
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, false);

-- name: GetSessionEventLifecycle :one
SELECT s.event_id, e.state::text AS event_state, e.is_locked, e.end_time
FROM attendance_sessions s
JOIN events e ON e.id = s.event_id
WHERE s.id = $1
  AND s.deleted_at IS NULL
LIMIT 1;

-- name: GetAttendanceDisputeContext :one
SELECT ad.user_id, ad.event_id, e.title AS event_title
FROM attendance_disputes ad
JOIN events e ON e.id = ad.event_id
WHERE ad.id = $1
LIMIT 1;

-- name: ListEventSessionsForExport :many
SELECT id, title
FROM attendance_sessions
WHERE event_id = $1
  AND deleted_at IS NULL
ORDER BY start_time ASC, id ASC;

