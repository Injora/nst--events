BEGIN;
SELECT plan(20);

-- Setup (as the migration owner). Fixed ids, rolled back at the end.
INSERT INTO users (id, email, google_sub, full_name, global_role) VALUES
('7e570000-0000-4000-8000-000000000001', 'tk-rls-admin@test.com', 'tk_rls_admin', 'Admin', 'PLATFORM_ADMIN'),
('7e570000-0000-4000-8000-000000000002', 'tk-rls-student@test.com', 'tk_rls_student', 'Campus Student', 'STUDENT');

INSERT INTO tekron_events (id, title, slug, description, venue, start_time, end_time, status) VALUES
('7e570000-0000-4000-8000-00000000000a', 'Open', 'tk-rls-open', 'd', 'v', now(), now() + interval '1 hour', 'published'),
('7e570000-0000-4000-8000-00000000000b', 'Draft', 'tk-rls-draft', 'd', 'v', now(), now() + interval '1 hour', 'draft');

INSERT INTO tekron_profiles (email, name, age, gender, college, phone, is_onboarded) VALUES
('tk-a@example.com', 'A', 20, 'female', 'C', '9800000001', false),
('tk-b@example.com', 'B', 20, 'male', 'C', '9800000002', true);

INSERT INTO tekron_registrations (tekron_event_id, email, source) VALUES
('7e570000-0000-4000-8000-00000000000a', 'tk-b@example.com', 'direct');

INSERT INTO tekron_email_logs (recipient_email, subject) VALUES ('tk-b@example.com', 's');
INSERT INTO tekron_auth_tokens (token_hash, kind, email, expires_at)
VALUES ('tk-rls-hash', 'session', 'tk-b@example.com', now() + interval '1 hour');

SET LOCAL ROLE nst_app;

-- Student A (external, identified by email only)
SELECT set_config('app.tekron_email', 'tk-a@example.com', true);

SELECT results_eq(
    $$ SELECT email FROM tekron_profiles WHERE email LIKE 'tk-%' $$,
    ARRAY['tk-a@example.com'],
    'student sees only their own profile'
);
SELECT results_eq(
    $$ SELECT count(*)::int FROM tekron_registrations WHERE tekron_event_id = '7e570000-0000-4000-8000-00000000000a' $$,
    ARRAY[0],
    'student cannot see another student''s registration'
);
SELECT throws_matching(
    $$ INSERT INTO tekron_registrations (tekron_event_id, email, source) VALUES ('7e570000-0000-4000-8000-00000000000a', 'tk-b2@example.com', 'direct') $$,
    'row-level security',
    'student cannot register another email'
);
SELECT throws_matching(
    $$ INSERT INTO tekron_registrations (tekron_event_id, email, source) VALUES ('7e570000-0000-4000-8000-00000000000a', 'tk-a@example.com', 'unstop_csv') $$,
    'row-level security',
    'student cannot forge an Unstop registration'
);
SELECT throws_matching(
    $$ INSERT INTO tekron_registrations (tekron_event_id, email, source) VALUES ('7e570000-0000-4000-8000-00000000000b', 'tk-a@example.com', 'direct') $$,
    'row-level security',
    'student cannot register for a draft event'
);
INSERT INTO tekron_registrations (tekron_event_id, email, source, status)
VALUES ('7e570000-0000-4000-8000-00000000000a', 'tk-a@example.com', 'direct', 'interested');
UPDATE tekron_registrations SET status = 'registered' WHERE email = 'tk-a@example.com';
SELECT results_eq(
    $$ SELECT status FROM tekron_registrations WHERE tekron_event_id = '7e570000-0000-4000-8000-00000000000a' $$,
    ARRAY['interested'],
    'student can register themselves but cannot change the status afterwards'
);
SELECT results_eq(
    $$ SELECT count(*)::int FROM tekron_events WHERE id = '7e570000-0000-4000-8000-00000000000b' $$,
    ARRAY[0],
    'student cannot see draft events'
);
SELECT results_eq(
    $$ SELECT count(*)::int FROM tekron_email_logs $$,
    ARRAY[0],
    'student cannot read email logs'
);
SELECT results_eq(
    $$ SELECT count(*)::int FROM tekron_auth_tokens $$,
    ARRAY[0],
    'student cannot read auth tokens'
);

-- Ordinary campus STUDENT
SELECT set_config('app.tekron_email', '', true);
SELECT set_config('app.user_id', '7e570000-0000-4000-8000-000000000002', true);

SELECT results_eq($$ SELECT is_tekron_admin() $$, ARRAY[false], 'campus student is not a Tekron admin');
SELECT results_eq(
    $$ SELECT count(*)::int FROM tekron_profiles WHERE email LIKE 'tk-%' $$,
    ARRAY[0],
    'campus student cannot read Tekron profiles'
);
SELECT results_eq(
    $$ SELECT count(*)::int FROM tekron_email_logs $$,
    ARRAY[0],
    'campus student cannot read email logs'
);
SELECT results_eq(
    $$ SELECT count(*)::int FROM tekron_auth_tokens $$,
    ARRAY[0],
    'campus student cannot read auth tokens'
);

-- Platform admin
SELECT set_config('app.user_id', '7e570000-0000-4000-8000-000000000001', true);

SELECT results_eq($$ SELECT is_tekron_admin() $$, ARRAY[true], 'platform admin is a Tekron admin');
SELECT results_eq(
    $$ SELECT count(*)::int FROM tekron_auth_tokens $$,
    ARRAY[0],
    'admin cannot read auth tokens'
);
UPDATE tekron_profiles SET name = 'Changed' WHERE email LIKE 'tk-%';
SELECT results_eq(
    $$ SELECT name FROM tekron_profiles WHERE email = 'tk-b@example.com' $$,
    ARRAY['B'],
    'admin cannot modify an onboarded profile'
);
SELECT results_eq(
    $$ SELECT name FROM tekron_profiles WHERE email = 'tk-a@example.com' $$,
    ARRAY['Changed'],
    'admin can modify a pre-filled profile'
);
SELECT throws_matching(
    $$ UPDATE tekron_profiles SET is_onboarded = true WHERE email = 'tk-a@example.com' $$,
    'row-level security',
    'admin cannot complete onboarding for a student'
);
SELECT throws_matching(
    $$ INSERT INTO tekron_profiles (email, name, age, gender, college, phone, is_onboarded) VALUES ('tk-c@example.com', 'C', 20, 'male', 'C', '9800000003', true) $$,
    'row-level security',
    'admin cannot create a completed profile'
);

-- Server-internal work (no principal)
SELECT set_config('app.user_id', '', true);
SELECT results_eq(
    $$ SELECT count(*)::int FROM tekron_auth_tokens WHERE token_hash = 'tk-rls-hash' $$,
    ARRAY[1],
    'system context can read auth tokens'
);

SELECT * FROM finish();
ROLLBACK;
