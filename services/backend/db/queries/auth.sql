-- Phase D Authentication, OAuth/OIDC, Refresh Token, Mobile Auth Code, and Telemetry queries.

-- LookupAuthorizedStudent and LookupRefreshToken are invoked via pgx DBTX helpers
-- because sqlc v1.31.1 does not expand RETURNS TABLE(...) columns from functions.

-- name: UpsertOAuthUser :one
SELECT id, google_sub, email, full_name, global_role::text AS global_role, deleted_at, security_version
FROM upsert_oauth_user($1::text, $2::text, $3::text);

-- name: GetUserAcademicProfileByUserID :one
SELECT id, user_id, batch_id
FROM user_academic_profiles
WHERE user_id = $1
LIMIT 1;

-- name: ListAcademicBatchesByAdmissionYear :many
SELECT id
FROM academic_batches
WHERE admission_year = $1;

-- name: ListAcademicBatchesByProgramAndYears :many
SELECT ab.id
FROM academic_batches ab
JOIN academic_programs ap ON ap.id = ab.program_id
WHERE ab.admission_year = $1
  AND ab.graduation_year = $2
  AND ap.code = $3;

-- name: CreateUserAcademicProfileIgnoreConflict :exec
INSERT INTO user_academic_profiles (id, user_id, batch_id, assignment_source)
VALUES ($1, $2, $3, 'INSTITUTIONAL_EMAIL_INFERENCE')
ON CONFLICT (user_id) DO NOTHING;

-- name: ProvisionStudentProfileRPC :exec
SELECT provision_student_profile($1::uuid);

-- name: CreateRefreshToken :exec
INSERT INTO refresh_tokens (id, user_id, token_hash, family_id, expires_at, user_agent, ip_address)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- LookupRefreshTokenRPC is invoked via pgx DBTX helper (RETURNS TABLE).

-- name: RevokeRefreshTokenByID :exec
UPDATE refresh_tokens
SET revoked_at = $2
WHERE id = $1;

-- name: RevokeRefreshTokenFamilyDirect :exec
UPDATE refresh_tokens
SET revoked_at = $2
WHERE family_id = $1
  AND revoked_at IS NULL;

-- name: RevokeRefreshTokenFamilyRPC :exec
SELECT revoke_refresh_token_family($1::uuid);

-- name: CreateMobileAuthCode :exec
INSERT INTO mobile_auth_codes (code, payload, expires_at)
VALUES ($1, $2::text::jsonb, $3);

-- name: RedeemMobileAuthCode :one
DELETE FROM mobile_auth_codes
WHERE code = $1
  AND expires_at > now()
RETURNING payload::text AS payload;

-- name: CleanupExpiredMobileAuthCodes :exec
DELETE FROM mobile_auth_codes
WHERE expires_at <= now();

-- name: CreateAuthEvent :exec
INSERT INTO auth_events (
  id, user_id, event_type, platform, app_version,
  user_agent_family, device_class, ip_hash, raw_ip, network_class, failure_reason
)
VALUES (
  gen_random_uuid(), $1, $2, $3, $4,
  $5, $6, $7, $8, $9, $10
);
