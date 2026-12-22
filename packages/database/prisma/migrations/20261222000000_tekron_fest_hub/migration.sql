-- Migration: 20261222000000_tekron_fest_hub
-- Purpose:
-- 1. Tekron 3.0 (inter-college fest) tables, isolated from campus users/events and their RLS.
-- 2. Students are identified by verified email (app.tekron_email), never by a users row, so the
--    institutional domain rule on NST Events sign-in is untouched.
-- 3. Staff access reuses campus roles through is_tekron_admin().

-- =========================================================================
-- 1. Tables
-- =========================================================================

CREATE TABLE "tekron_events" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "title" TEXT NOT NULL,
    "slug" TEXT NOT NULL,
    "description" TEXT NOT NULL,
    "venue" TEXT NOT NULL,
    "start_time" TIMESTAMPTZ(6) NOT NULL,
    "end_time" TIMESTAMPTZ(6) NOT NULL,
    "unstop_url" TEXT,
    "submission_instructions" TEXT,
    "status" TEXT NOT NULL DEFAULT 'draft',
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "tekron_events_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "tekron_events_status_check" CHECK ("status" IN ('draft', 'published', 'cancelled')),
    CONSTRAINT "tekron_events_time_check" CHECK ("end_time" > "start_time")
);
CREATE UNIQUE INDEX "tekron_events_slug_key" ON "tekron_events"("slug");

CREATE TABLE "tekron_profiles" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "email" TEXT NOT NULL,
    "name" TEXT,
    "age" INTEGER,
    "gender" TEXT,
    "college" TEXT,
    "phone" TEXT,
    "avatar_url" TEXT,
    "is_onboarded" BOOLEAN NOT NULL DEFAULT false,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "tekron_profiles_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "tekron_profiles_email_check" CHECK ("email" = lower("email")),
    CONSTRAINT "tekron_profiles_age_check" CHECK ("age" BETWEEN 10 AND 100),
    CONSTRAINT "tekron_profiles_gender_check" CHECK ("gender" IN ('female', 'male', 'non_binary', 'undisclosed')),
    CONSTRAINT "tekron_profiles_onboarded_check" CHECK (
        NOT "is_onboarded"
        OR num_nulls("name", "age", "gender", "college", "phone") = 0
    )
);
CREATE UNIQUE INDEX "tekron_profiles_email_key" ON "tekron_profiles"("email");

CREATE TABLE "tekron_registrations" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "tekron_event_id" UUID NOT NULL,
    "email" TEXT NOT NULL,
    "team_name" TEXT,
    "unstop_registration_id" TEXT,
    "source" TEXT NOT NULL,
    "status" TEXT NOT NULL DEFAULT 'registered',
    "imported_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "tekron_registrations_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "tekron_registrations_tekron_event_id_fkey" FOREIGN KEY ("tekron_event_id") REFERENCES "tekron_events"("id") ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT "tekron_registrations_email_check" CHECK ("email" = lower("email")),
    CONSTRAINT "tekron_registrations_source_check" CHECK ("source" IN ('unstop_csv', 'direct')),
    CONSTRAINT "tekron_registrations_status_check" CHECK ("status" IN ('registered', 'interested'))
);
CREATE UNIQUE INDEX "tekron_registrations_tekron_event_id_email_key" ON "tekron_registrations"("tekron_event_id", "email");
CREATE INDEX "tekron_registrations_email_idx" ON "tekron_registrations"("email");

-- Doubles as the send queue: one row per recipient and template makes duplicate sends impossible.
CREATE TABLE "tekron_email_logs" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "recipient_email" TEXT NOT NULL,
    "recipient_name" TEXT,
    "template" TEXT NOT NULL DEFAULT 'welcome',
    "subject" TEXT NOT NULL,
    "body_text" TEXT,
    "status" TEXT NOT NULL DEFAULT 'queued',
    "sent_at" TIMESTAMPTZ(6),
    "error_message" TEXT,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "tekron_email_logs_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "tekron_email_logs_status_check" CHECK ("status" IN ('queued', 'sent', 'failed'))
);
CREATE UNIQUE INDEX "tekron_email_logs_recipient_email_template_key" ON "tekron_email_logs"("recipient_email", "template");
CREATE INDEX "tekron_email_logs_status_created_at_idx" ON "tekron_email_logs"("status", "created_at");

-- Single-use sign-in links and student sessions. Only SHA-256 hashes are stored.
CREATE TABLE "tekron_auth_tokens" (
    "token_hash" TEXT NOT NULL,
    "kind" TEXT NOT NULL,
    "email" TEXT NOT NULL,
    "expires_at" TIMESTAMPTZ(6) NOT NULL,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "tekron_auth_tokens_pkey" PRIMARY KEY ("token_hash"),
    CONSTRAINT "tekron_auth_tokens_kind_check" CHECK ("kind" IN ('sign_in_link', 'session'))
);
CREATE INDEX "tekron_auth_tokens_email_kind_idx" ON "tekron_auth_tokens"("email", "kind");
CREATE INDEX "tekron_auth_tokens_expires_at_idx" ON "tekron_auth_tokens"("expires_at");

-- =========================================================================
-- 2. Principals
-- =========================================================================

CREATE FUNCTION public.current_tekron_email() RETURNS text
    LANGUAGE sql STABLE
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT nullif(current_setting('app.tekron_email', true), '');
$$;

-- Platform/faculty admins, or CLUB_ADMIN of any active club.
CREATE FUNCTION public.is_tekron_admin() RETURNS boolean
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT EXISTS (
    SELECT 1 FROM public.users u
    WHERE u.id = public.current_user_id()
      AND u.deleted_at IS NULL
      AND (
        u.global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
        OR EXISTS (
          SELECT 1 FROM public.club_memberships cm
          JOIN public.clubs c ON c.id = cm.club_id
          WHERE cm.user_id = u.id
            AND cm.role = 'CLUB_ADMIN'
            AND cm.deleted_at IS NULL
            AND c.status = 'ACTIVE'
            AND c.deleted_at IS NULL
        )
      )
  );
$$;

-- True only for server-internal work (sign-in, email sending): no staff or student principal is set.
CREATE FUNCTION public.is_tekron_system() RETURNS boolean
    LANGUAGE sql STABLE
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT public.current_user_id() IS NULL AND public.current_tekron_email() IS NULL;
$$;

REVOKE ALL ON FUNCTION public.current_tekron_email() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.is_tekron_admin() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.is_tekron_system() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.current_tekron_email() TO nst_app;
GRANT EXECUTE ON FUNCTION public.is_tekron_admin() TO nst_app;
GRANT EXECUTE ON FUNCTION public.is_tekron_system() TO nst_app;

-- =========================================================================
-- 3. Grants and Row Level Security
-- =========================================================================

GRANT SELECT ON TABLE "tekron_events" TO nst_app;
GRANT SELECT, INSERT, UPDATE ON TABLE "tekron_profiles" TO nst_app;
GRANT SELECT, INSERT, UPDATE ON TABLE "tekron_registrations" TO nst_app;
GRANT SELECT, INSERT, UPDATE ON TABLE "tekron_email_logs" TO nst_app;
GRANT SELECT, INSERT, DELETE ON TABLE "tekron_auth_tokens" TO nst_app;

ALTER TABLE "tekron_events" ENABLE ROW LEVEL SECURITY;
ALTER TABLE "tekron_profiles" ENABLE ROW LEVEL SECURITY;
ALTER TABLE "tekron_registrations" ENABLE ROW LEVEL SECURITY;
ALTER TABLE "tekron_email_logs" ENABLE ROW LEVEL SECURITY;
ALTER TABLE "tekron_auth_tokens" ENABLE ROW LEVEL SECURITY;

CREATE POLICY "Anyone reads non-draft tekron_events" ON "tekron_events"
FOR SELECT USING (status <> 'draft' OR is_tekron_admin());

CREATE POLICY "Owner or admin reads tekron_profiles" ON "tekron_profiles"
FOR SELECT USING (email = current_tekron_email() OR is_tekron_admin());

-- Staff may pre-fill a profile, but never create or change a completed one.
CREATE POLICY "Owner or admin inserts tekron_profiles" ON "tekron_profiles"
FOR INSERT WITH CHECK (email = current_tekron_email() OR (is_tekron_admin() AND NOT is_onboarded));

CREATE POLICY "Owner or admin updates tekron_profiles" ON "tekron_profiles"
FOR UPDATE USING (email = current_tekron_email() OR (is_tekron_admin() AND NOT is_onboarded))
WITH CHECK (email = current_tekron_email() OR (is_tekron_admin() AND NOT is_onboarded));

CREATE POLICY "Owner or admin reads tekron_registrations" ON "tekron_registrations"
FOR SELECT USING (email = current_tekron_email() OR is_tekron_admin());

CREATE POLICY "Owner registers directly, admin imports tekron_registrations" ON "tekron_registrations"
FOR INSERT WITH CHECK (
  (
    email = current_tekron_email()
    AND source = 'direct'
    AND EXISTS (SELECT 1 FROM tekron_events e WHERE e.id = tekron_event_id AND e.status = 'published')
  )
  OR is_tekron_admin()
);

CREATE POLICY "Admin updates tekron_registrations" ON "tekron_registrations"
FOR UPDATE USING (is_tekron_admin()) WITH CHECK (is_tekron_admin());

CREATE POLICY "Admin or system reads tekron_email_logs" ON "tekron_email_logs"
FOR SELECT USING (is_tekron_admin() OR is_tekron_system());

CREATE POLICY "Admin queues tekron_email_logs" ON "tekron_email_logs"
FOR INSERT WITH CHECK (is_tekron_admin());

CREATE POLICY "Admin or system updates tekron_email_logs" ON "tekron_email_logs"
FOR UPDATE USING (is_tekron_admin() OR is_tekron_system())
WITH CHECK (is_tekron_admin() OR is_tekron_system());

CREATE POLICY "System manages tekron_auth_tokens" ON "tekron_auth_tokens"
FOR ALL USING (is_tekron_system()) WITH CHECK (is_tekron_system());
