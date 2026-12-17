-- Phase F Increment 2: Teams & Admin Teams

-- name: GetTeamByID :one
SELECT id, event_id, name, leader_id, status::text AS status, deleted_at
FROM teams
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetTeamEventID :one
SELECT event_id
FROM teams
WHERE id = $1
LIMIT 1;

-- name: GetEventForTeams :one
SELECT id, deleted_at, metadata, created_by, state::text AS state,
       is_locked, end_time, registration_start_time, registration_end_time
FROM events
WHERE id = $1
LIMIT 1;

-- name: IsEventOrganizerForTeams :one
SELECT EXISTS (
  SELECT 1
  FROM event_clubs ec
  JOIN club_memberships cm ON cm.club_id = ec.club_id
  WHERE ec.event_id = $1
    AND cm.user_id = $2
    AND cm.deleted_at IS NULL
    AND (
      cm.role IN ('CLUB_ADMIN', 'CORE_MEMBER')
      OR (cm.role = 'FACULTY_MENTOR' AND ec.is_primary = true)
    )
) AS is_organizer;

-- name: GetUserActiveTeamForEvent :one
SELECT team_id
FROM event_registrations
WHERE event_id = $1
  AND user_id = $2
  AND deleted_at IS NULL
  AND registration_status <> 'CANCELLED'
  AND team_id IS NOT NULL
LIMIT 1;

-- name: GetUserActiveRegistrationForEvent :one
SELECT id, team_id
FROM event_registrations
WHERE event_id = $1
  AND user_id = $2
  AND deleted_at IS NULL
  AND registration_status <> 'CANCELLED'
LIMIT 1;

-- name: ListEventTeamsAsc :many
SELECT id, name, leader_id, status::text AS status, created_at
FROM teams
WHERE event_id = $1
  AND deleted_at IS NULL
  AND (
    sqlc.narg('cursor_created_at')::timestamptz IS NULL
    OR (created_at, id) > (sqlc.narg('cursor_created_at')::timestamptz, sqlc.narg('cursor_id')::uuid)
  )
ORDER BY created_at ASC, id ASC
LIMIT $2;

-- name: GetActiveTeamMemberIDs :many
SELECT user_id
FROM event_registrations
WHERE team_id = $1
  AND deleted_at IS NULL;

-- name: CreateTeamAuditLog :exec
INSERT INTO audit_logs (action, entity_type, entity_id, actor_id, new_state, created_at)
VALUES ($1, 'TEAM', $2, $3, $4::text::jsonb, now());
