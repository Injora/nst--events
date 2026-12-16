-- Reproducible sqlc schema input (Phase B).
-- Authoritative schema lives in packages/database/prisma/migrations/ (DEC-06).
-- Regenerated deterministically via services/backend/db/generate-schema.sh against
-- a Prisma-migrated PostgreSQL 16 + PostGIS database.

CREATE TYPE public."GlobalRole" AS ENUM (
    'STUDENT',
    'FACULTY_MENTOR',
    'FACULTY_ADMIN',
    'PLATFORM_ADMIN'
);

CREATE TYPE public."ClubStatus" AS ENUM (
    'ACTIVE',
    'ARCHIVED'
);

CREATE TABLE public.users (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    google_sub text NOT NULL,
    email text NOT NULL,
    full_name text NOT NULL,
    avatar_url text,
    global_role public."GlobalRole" DEFAULT 'STUDENT'::public."GlobalRole" NOT NULL,
    security_version integer DEFAULT 1 NOT NULL,
    created_at timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(3) with time zone NOT NULL,
    deleted_at timestamp(3) with time zone
);

CREATE TABLE public.clubs (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    name text NOT NULL,
    description text,
    logo_url text,
    banner_url text,
    status public."ClubStatus" DEFAULT 'ACTIVE'::public."ClubStatus" NOT NULL,
    created_at timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(3) with time zone NOT NULL,
    deleted_at timestamp(3) with time zone
);

CREATE FUNCTION public.register_event(p_event_id uuid) RETURNS json
    LANGUAGE plpgsql
    AS $$
BEGIN
    RETURN '{}'::json;
END;
$$;

CREATE FUNCTION public.check_attendance_eligibility(p_event_id uuid, p_user_id uuid) RETURNS void
    LANGUAGE plpgsql
    AS $$
BEGIN
    RETURN;
END;
$$;

