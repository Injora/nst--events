-- Phase H: SSE & Real-Time Features (authorization + Last-Event-ID catch-up)

-- name: CheckEventReadForSSE :one
SELECT id, registration_count
FROM events
WHERE id = sqlc.arg('event_id')::uuid
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetNotificationCursorForSSE :one
SELECT id, created_at
FROM notifications
WHERE id = sqlc.arg('notification_id')::uuid
  AND user_id = sqlc.arg('user_id')::uuid
LIMIT 1;

-- name: ListMissedNotificationsForSSE :many
SELECT id, user_id, title, body, type::text AS type, metadata, read_at, created_at
FROM notifications
WHERE user_id = sqlc.arg('user_id')::uuid
  AND (
    created_at > sqlc.arg('after_created_at')::timestamptz
    OR (
      created_at = sqlc.arg('after_created_at')::timestamptz
      AND id > sqlc.arg('after_id')::uuid
    )
  )
ORDER BY created_at ASC, id ASC
LIMIT 50;

