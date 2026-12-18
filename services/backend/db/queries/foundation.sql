-- Foundational Phase B queries for connectivity, RLS context verification, and RPC smoke tests.

-- name: Ping :one
SELECT 1::int AS ok;

-- name: CurrentUserID :one
SELECT COALESCE(NULLIF(current_setting('app.user_id', true), ''), '')::text AS user_id;

-- name: GetUserByID :one
SELECT id, email, full_name, global_role, security_version, deleted_at
FROM users
WHERE id = $1
LIMIT 1;

-- name: CountVisibleClubs :one
SELECT COUNT(*)::bigint AS total
FROM clubs;

-- name: RegisterEventRPC :one
SELECT register_event($1::uuid)::text AS result;

-- name: CheckAttendanceEligibilityRPC :exec
SELECT check_attendance_eligibility($1::uuid, $2::uuid);

