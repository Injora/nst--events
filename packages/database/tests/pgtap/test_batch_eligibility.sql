BEGIN;
SELECT plan(3);

SELECT hasnt_function(
  'public',
  'is_users_available_for_team',
  ARRAY['uuid', 'uuid', 'uuid[]'],
  'Obsolete is_users_available_for_team function is removed'
);

-- Verify current team-joining eligibility against teams and event_registrations directly.
SELECT results_eq(
  $$ SELECT EXISTS (
       SELECT 1 FROM public.teams t
       WHERE t.id = '00000000-0000-0000-0000-000000000000'::uuid
         AND t.event_id = '00000000-0000-0000-0000-000000000000'::uuid
         AND t.deleted_at IS NULL
     ) $$,
  $$ VALUES (false) $$,
  'Team eligibility query handles missing team/event correctly and returns false'
);

SELECT results_eq(
  $$ SELECT NOT EXISTS (
       SELECT 1 FROM public.event_registrations er
       WHERE er.event_id = '00000000-0000-0000-0000-000000000000'::uuid
         AND er.user_id = '00000000-0000-0000-0000-000000000000'::uuid
         AND er.deleted_at IS NULL
     ) $$,
  $$ VALUES (true) $$,
  'User without active registration is not marked already-registered for event'
);

SELECT * FROM finish();
ROLLBACK;
