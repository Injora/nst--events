-- Phase G: Go Background Worker Queries (DEC-03, DEC-12)

-- name: ClaimNotificationJobs :many
SELECT id, status::text AS status, payload::text AS payload, priority,
       attempt_count, max_attempts, available_at, locked_at,
       idempotency_key, last_error, COALESCE(ticket_ids::text, '') AS ticket_ids
FROM notification_jobs
WHERE (status IN ('PENDING', 'RETRY_PENDING') AND available_at <= now())
   OR (status = 'PROCESSING' AND locked_at <= now() - interval '5 minutes')
   OR (status = 'WAITING_FOR_RECEIPTS' AND available_at <= now() AND (locked_at IS NULL OR locked_at <= now() - interval '5 minutes'))
ORDER BY available_at ASC, created_at ASC
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkNotificationJobsProcessing :exec
UPDATE notification_jobs
SET attempt_count = CASE WHEN status = 'PROCESSING' THEN attempt_count + 1 ELSE attempt_count END,
    status = 'PROCESSING',
    locked_at = now(),
    updated_at = now()
WHERE id = ANY(sqlc.arg('ids')::text[]::uuid[]);

-- name: MarkReceiptJobsLocked :exec
UPDATE notification_jobs
SET locked_at = now(),
    updated_at = now()
WHERE id = ANY(sqlc.arg('ids')::text[]::uuid[]);

-- name: WorkerUserExists :one
SELECT EXISTS (
  SELECT 1 FROM users WHERE id = $1
) AS exists;

-- name: ListUserPushTokens :many
SELECT expo_token
FROM push_tokens
WHERE user_id = $1;

-- name: DeletePushTokenByValue :exec
DELETE FROM push_tokens
WHERE expo_token = $1;

-- name: CompleteNotificationJob :exec
UPDATE notification_jobs
SET status = 'COMPLETED',
    ticket_ids = NULL,
    locked_at = NULL,
    updated_at = now()
WHERE id = $1;

-- name: SetNotificationJobWaitingForReceipts :exec
UPDATE notification_jobs
SET status = 'WAITING_FOR_RECEIPTS',
    attempt_count = $2,
    ticket_ids = $3::text::jsonb,
    available_at = now() + ($4::bigint * interval '1 millisecond'),
    locked_at = NULL,
    updated_at = now()
WHERE id = $1;

-- name: SetNotificationJobRetryPending :exec
UPDATE notification_jobs
SET status = 'RETRY_PENDING',
    attempt_count = $2,
    available_at = now() + ($3::bigint * interval '1 millisecond'),
    last_error = $4,
    ticket_ids = NULL,
    locked_at = NULL,
    updated_at = now()
WHERE id = $1;

-- name: FailNotificationJobPermanent :exec
UPDATE notification_jobs
SET status = 'FAILED',
    last_error = $2,
    ticket_ids = NULL,
    locked_at = NULL,
    updated_at = now()
WHERE id = $1;

-- name: ArchiveNotificationJob :exec
UPDATE notification_jobs
SET status = 'ARCHIVED',
    last_error = $2,
    ticket_ids = NULL,
    locked_at = NULL,
    updated_at = now()
WHERE id = $1;

-- name: DeadLetterNotificationJob :exec
UPDATE notification_jobs
SET status = 'DEAD_LETTER',
    last_error = $2,
    ticket_ids = NULL,
    locked_at = NULL,
    updated_at = now()
WHERE id = $1;

-- name: MarkNotificationDelivered :exec
UPDATE notifications
SET delivered_at = now(),
    delivery_failed_at = NULL,
    delivery_error = NULL
WHERE id = $1
  AND delivered_at IS NULL;

-- name: IsNotificationDelivered :one
SELECT (delivered_at IS NOT NULL) AS delivered
FROM notifications
WHERE id = $1
LIMIT 1;

-- name: MarkNotificationDeliveryFailed :exec
UPDATE notifications
SET delivery_failed_at = now(),
    delivery_error = $2
WHERE id = $1
  AND delivered_at IS NULL;

-- name: GetNotificationQueueDepth :many
SELECT status::text AS status, COUNT(*)::bigint AS count
FROM notification_jobs
GROUP BY status;

-- name: ClaimReleasedEventForms :many
UPDATE event_forms
SET notified_at = now()
WHERE published_at IS NOT NULL
  AND release_at IS NOT NULL
  AND release_at <= now()
  AND notified_at IS NULL
RETURNING id, event_id, title;

-- name: ListRegisteredUsersForEvent :many
SELECT user_id
FROM event_registrations
WHERE event_id = $1
  AND registration_status = 'REGISTERED'
  AND deleted_at IS NULL;

-- name: PurgeExpiredRateLimitOverrides :execrows
DELETE FROM rate_limit_overrides
WHERE expires_at < now();

-- name: PurgeExpiredAuthEventsBatch :execrows
DELETE FROM auth_events
WHERE id IN (
  SELECT ae.id FROM auth_events ae
  WHERE ae.created_at < $1
  LIMIT $2
);

-- name: PurgeExpiredNotificationJobsBatch :execrows
DELETE FROM notification_jobs
WHERE id IN (
  SELECT nj.id FROM notification_jobs nj
  WHERE nj.status IN ('COMPLETED', 'ARCHIVED')
    AND nj.updated_at < $1
  LIMIT $2
);
