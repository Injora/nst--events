-- Drop obsolete team-invitation batch availability RPC whose underlying
-- public.team_invitations relation was removed in 20260902213638_remove_invitations_add_normalized_name.
DROP FUNCTION IF EXISTS public.is_users_available_for_team(uuid, uuid, uuid[]);

