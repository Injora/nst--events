-- Phase E Slice 1: Users, Academics, Policies, Field Definitions, Notifications, Dashboard

-- name: GetUserFullProfile :one
SELECT id, email, full_name, avatar_url, global_role::text AS global_role
FROM users
WHERE id = $1
LIMIT 1;

-- name: ListUserClubMembershipsWithClub :many
SELECT cm.club_id, c.name AS club_name, cm.role::text AS role
FROM club_memberships cm
JOIN clubs c ON c.id = cm.club_id
WHERE cm.user_id = $1
  AND cm.deleted_at IS NULL
ORDER BY c.name ASC;

-- name: GetUserAcademicProfileDetailed :one
SELECT
  uap.assignment_source::text AS assignment_source,
  ab.id AS batch_id,
  ab.admission_year,
  ab.graduation_year,
  ap.id AS program_id,
  ap.name AS program_name,
  ap.code AS program_code
FROM user_academic_profiles uap
JOIN academic_batches ab ON ab.id = uap.batch_id
JOIN academic_programs ap ON ap.id = ab.program_id
WHERE uap.user_id = $1
LIMIT 1;

-- name: UpdateUserFullName :one
UPDATE users
SET full_name = COALESCE(NULLIF($2::text, ''), full_name),
    updated_at = now()
WHERE id = $1
RETURNING id, email, full_name;

-- name: GetPublicUserBasic :one
SELECT id, full_name, avatar_url
FROM users
WHERE id = $1
LIMIT 1;

-- name: UpsertPushToken :one
INSERT INTO push_tokens (id, user_id, device_id, expo_token, platform, last_seen_at, updated_at)
VALUES (gen_random_uuid(), $1, $2, $3, $4, now(), now())
ON CONFLICT (device_id) DO UPDATE
SET user_id = EXCLUDED.user_id,
    expo_token = EXCLUDED.expo_token,
    platform = EXCLUDED.platform,
    last_seen_at = now(),
    updated_at = now()
RETURNING device_id, expo_token, platform;

-- name: ListUserProfileValues :many
SELECT
  spv.id,
  spv.user_id,
  spv.field_definition_id,
  spv.value,
  spv.updated_at,
  fd.key AS field_key,
  fd.label AS field_label,
  fd.field_type::text AS field_type,
  fd.options::text AS field_options,
  fd.is_reusable AS field_is_reusable
FROM student_profile_values spv
JOIN field_definitions fd ON fd.id = spv.field_definition_id
WHERE spv.user_id = $1;

-- name: ListAcademicBatchesWithProgram :many
SELECT
  ab.id,
  ab.program_id,
  ab.admission_year,
  ab.graduation_year,
  ab.created_at,
  ap.name AS program_name,
  ap.code AS program_code
FROM academic_batches ab
JOIN academic_programs ap ON ap.id = ab.program_id
ORDER BY ap.name ASC, ab.admission_year ASC;

-- name: ListAcademicProgramsWithCount :many
SELECT
  ap.id,
  ap.name,
  ap.code,
  ap.created_at,
  COUNT(ab.id)::bigint AS batch_count
FROM academic_programs ap
LEFT JOIN academic_batches ab ON ab.program_id = ap.id
GROUP BY ap.id, ap.name, ap.code, ap.created_at
ORDER BY ap.name ASC;

-- name: GetPublishedPolicyBySlug :one
SELECT slug, title, published_content, published_version, published_at
FROM system_policies
WHERE slug = $1
LIMIT 1;

-- name: GetAdminPolicyBySlug :one
SELECT
  sp.slug,
  sp.title,
  sp.published_content,
  sp.draft_content,
  sp.concurrency_revision,
  sp.published_version,
  sp.published_at,
  sp.updated_at,
  u.id AS published_by_id,
  u.full_name AS published_by_name,
  u.email AS published_by_email
FROM system_policies sp
LEFT JOIN users u ON u.id = sp.published_by_id
WHERE sp.slug = $1
LIMIT 1;

-- name: GetLastPolicyAuditActor :one
SELECT u.full_name, u.email
FROM audit_logs al
JOIN users u ON u.id = al.actor_id
WHERE al.entity_type = 'SystemPolicy'
ORDER BY al.id DESC
LIMIT 1;

-- name: SavePolicyDraft :one
UPDATE system_policies
SET draft_content = $2,
    title = COALESCE(NULLIF($3::text, ''), title),
    concurrency_revision = $4,
    updated_at = $5
WHERE slug = $1
RETURNING title, concurrency_revision, published_version, updated_at;

-- name: PublishPolicy :exec
UPDATE system_policies
SET published_content = $2,
    draft_content = $2,
    title = COALESCE(NULLIF($3::text, ''), title),
    concurrency_revision = $4,
    published_version = $5,
    published_at = $6,
    published_by_id = $7,
    updated_at = $6
WHERE slug = $1;

-- name: InsertAuditLog :exec
INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, ip_address)
VALUES ($1, $2, $3, $4, NULLIF($5::text, '')::jsonb, NULLIF($6::text, '')::jsonb, $7);

-- name: ListFieldDefinitions :many
SELECT id, key, label, field_type::text AS field_type, COALESCE(options::text, '')::text AS options, is_reusable, created_by_club_id, created_at
FROM field_definitions
ORDER BY created_at DESC;

-- name: CreateFieldDefinition :one
INSERT INTO field_definitions (id, key, label, field_type, options, is_reusable, created_by_club_id)
VALUES (gen_random_uuid(), $1, $2, $3::"FieldType", NULLIF($4::text, '')::jsonb, $5, $6)
RETURNING id, key, label, field_type::text AS field_type, COALESCE(options::text, '')::text AS options, is_reusable, created_by_club_id, created_at;

-- name: GetAnyOrganizerClubMembership :one
SELECT club_id
FROM club_memberships
WHERE user_id = $1
  AND deleted_at IS NULL
  AND role::text = ANY($2::text[])
LIMIT 1;

-- name: GetUnreadNotificationCount :one
SELECT COUNT(*)::bigint AS unread_count
FROM notifications
WHERE user_id = $1
  AND read_at IS NULL;

-- name: GetNotificationReadAt :one
SELECT read_at
FROM notifications
WHERE id = $1
  AND user_id = $2
LIMIT 1;

-- name: MarkNotificationRead :one
UPDATE notifications
SET read_at = now()
WHERE id = $1
  AND user_id = $2
RETURNING read_at;

-- name: MarkAllNotificationsRead :execrows
UPDATE notifications
SET read_at = now()
WHERE user_id = $1
  AND read_at IS NULL;

-- name: NotifyPgChannel :exec
SELECT pg_notify($1::text, $2::text);

-- name: GetNotificationPreferences :one
SELECT push_enabled, event_reminders, club_announcements, attendance_alerts
FROM notification_preferences
WHERE user_id = $1
LIMIT 1;

-- name: UpsertNotificationPreferences :one
INSERT INTO notification_preferences (id, user_id, push_enabled, event_reminders, club_announcements, attendance_alerts)
VALUES (gen_random_uuid(), $1, $2, $3, $4, $5)
ON CONFLICT (user_id) DO UPDATE
SET push_enabled = EXCLUDED.push_enabled,
    event_reminders = EXCLUDED.event_reminders,
    club_announcements = EXCLUDED.club_announcements,
    attendance_alerts = EXCLUDED.attendance_alerts
RETURNING push_enabled, event_reminders, club_announcements, attendance_alerts;

-- name: ListUpcomingRegisteredEvents :many
SELECT e.id, e.title, e.start_time
FROM event_registrations er
JOIN events e ON e.id = er.event_id
WHERE er.user_id = $1
  AND er.registration_status = 'REGISTERED'
  AND er.deleted_at IS NULL
  AND e.start_time > now()
  AND e.deleted_at IS NULL
ORDER BY e.start_time ASC
LIMIT 5;

-- name: ListAllPendingApprovalEvents :many
SELECT id, title
FROM events
WHERE state = 'PENDING_APPROVAL'
  AND deleted_at IS NULL
ORDER BY created_at ASC
LIMIT 10;

-- name: ListClubPendingApprovalEvents :many
SELECT DISTINCT e.id, e.title, e.created_at
FROM events e
JOIN event_clubs ec ON ec.event_id = e.id
WHERE e.state = 'PENDING_APPROVAL'
  AND e.deleted_at IS NULL
  AND ec.club_id = ANY($1::uuid[])
ORDER BY e.created_at ASC
LIMIT 10;

-- name: ListUserClubsWithMemberCount :many
SELECT
  c.id,
  c.name,
  (SELECT COUNT(*)::bigint FROM club_memberships cm2 WHERE cm2.club_id = c.id AND cm2.deleted_at IS NULL) AS member_count
FROM club_memberships cm
JOIN clubs c ON c.id = cm.club_id
WHERE cm.user_id = $1
  AND cm.deleted_at IS NULL
ORDER BY c.name ASC
LIMIT 10;

-- name: CountDistinctAttendedEvents :one
SELECT COUNT(DISTINCT s.event_id)::bigint AS count
FROM attendance_records ar
JOIN attendance_sessions s ON s.id = ar.session_id
WHERE ar.user_id = $1
  AND ar.status = 'PRESENT';

