-- Phase D Authorization (RBAC) & Compatibility queries.

-- name: HasClubMembershipRole :one
SELECT EXISTS (
  SELECT 1
  FROM club_memberships
  WHERE club_id = $1
    AND user_id = $2
    AND deleted_at IS NULL
    AND role::text = ANY($3::text[])
) AS allowed;

-- name: HasPrimaryEventClubRole :one
SELECT EXISTS (
  SELECT 1
  FROM event_clubs ec
  JOIN club_memberships cm ON cm.club_id = ec.club_id
  WHERE ec.event_id = $1
    AND ec.is_primary = true
    AND cm.user_id = $2
    AND cm.deleted_at IS NULL
    AND cm.role::text = ANY($3::text[])
) AS allowed;

-- name: GetTeamForInvitationsCheck :one
SELECT id, leader_id, event_id
FROM teams
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

