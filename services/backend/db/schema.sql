--
-- PostgreSQL database dump
--

--
-- Name: public; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA public;

--
-- Name: SCHEMA public; Type: COMMENT; Schema: -; Owner: -
--

COMMENT ON SCHEMA public IS 'standard public schema';

--
-- Name: AssignmentSource; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."AssignmentSource" AS ENUM (
    'INSTITUTIONAL_EMAIL_INFERENCE',
    'ADMIN_OVERRIDE'
);

--
-- Name: AttendanceMethod; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."AttendanceMethod" AS ENUM (
    'QR',
    'MANUAL',
    'SYSTEM'
);

--
-- Name: AttendanceStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."AttendanceStatus" AS ENUM (
    'PRESENT',
    'ABSENT',
    'EXCUSED'
);

--
-- Name: AttendanceType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."AttendanceType" AS ENUM (
    'SINGLE',
    'MULTI_SESSION'
);

--
-- Name: AwardRecipientType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."AwardRecipientType" AS ENUM (
    'INDIVIDUAL',
    'TEAM',
    'EXTERNAL'
);

--
-- Name: AwardType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."AwardType" AS ENUM (
    'RANKED_PLACEMENT',
    'SPECIAL_AWARD',
    'HONORABLE_MENTION',
    'CUSTOM'
);

--
-- Name: ClubRole; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ClubRole" AS ENUM (
    'MEMBER',
    'CORE_MEMBER',
    'CLUB_ADMIN',
    'FACULTY_MENTOR'
);

--
-- Name: ClubStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ClubStatus" AS ENUM (
    'ACTIVE',
    'INACTIVE',
    'DISSOLVED'
);

--
-- Name: CompetitionResult; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."CompetitionResult" AS ENUM (
    'WINNER',
    'RUNNER_UP',
    'SECOND_RUNNER_UP',
    'TOP_10',
    'PARTICIPANT'
);

--
-- Name: ContributorStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ContributorStatus" AS ENUM (
    'PENDING',
    'ACCEPTED',
    'DECLINED'
);

--
-- Name: DirectoryStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."DirectoryStatus" AS ENUM (
    'ACTIVE',
    'REVOKED'
);

--
-- Name: DisputeStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."DisputeStatus" AS ENUM (
    'PENDING',
    'APPROVED',
    'REJECTED'
);

--
-- Name: EventAudience; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."EventAudience" AS ENUM (
    'ALL_STUDENTS',
    'SPECIFIC_BATCHES'
);

--
-- Name: EventState; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."EventState" AS ENUM (
    'DRAFT',
    'PENDING_APPROVAL',
    'PUBLISHED',
    'ARCHIVED',
    'CANCELLED'
);

--
-- Name: EventType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."EventType" AS ENUM (
    'WORKSHOP',
    'SEMINAR',
    'COMPETITION',
    'MEETUP',
    'HACKATHON',
    'OTHER',
    'CULTURAL',
    'SPORTS'
);

--
-- Name: EventVisibility; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."EventVisibility" AS ENUM (
    'PUBLIC',
    'UNLISTED',
    'RESTRICTED'
);

--
-- Name: FieldType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."FieldType" AS ENUM (
    'TEXT',
    'URL',
    'EMAIL',
    'NUMBER',
    'PHONE',
    'SELECT',
    'MULTI_SELECT',
    'RADIO'
);

--
-- Name: FormPurpose; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."FormPurpose" AS ENUM (
    'REGISTRATION',
    'SUBMISSION',
    'FEEDBACK',
    'CUSTOM'
);

--
-- Name: GlobalRole; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."GlobalRole" AS ENUM (
    'STUDENT',
    'FACULTY_ADMIN',
    'PLATFORM_ADMIN',
    'FACULTY_MENTOR'
);

--
-- Name: HandoverStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."HandoverStatus" AS ENUM (
    'PENDING',
    'APPROVED',
    'REJECTED'
);

--
-- Name: ModerationActionType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ModerationActionType" AS ENUM (
    'HIDE',
    'RESTORE',
    'REMOVE',
    'INVALIDATE_LIKES',
    'UPDATE_METADATA'
);

--
-- Name: NotificationJobStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."NotificationJobStatus" AS ENUM (
    'PENDING',
    'PROCESSING',
    'WAITING_FOR_RECEIPTS',
    'COMPLETED',
    'RETRY_PENDING',
    'FAILED',
    'DEAD_LETTER',
    'ARCHIVED'
);

--
-- Name: ParticipationRole; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ParticipationRole" AS ENUM (
    'ATTENDEE',
    'VOLUNTEER',
    'ORGANIZER',
    'SPEAKER',
    'MENTOR'
);

--
-- Name: ProfileItemType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ProfileItemType" AS ENUM (
    'PROJECT',
    'ACHIEVEMENT',
    'CLUB',
    'LINK'
);

--
-- Name: ProjectLinkType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ProjectLinkType" AS ENUM (
    'DEMO',
    'REPOSITORY',
    'VIDEO',
    'DOCUMENTATION',
    'OTHER'
);

--
-- Name: ProjectStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ProjectStatus" AS ENUM (
    'IDEA',
    'IN_PROGRESS',
    'PROTOTYPE',
    'LIVE',
    'COMPLETED',
    'ARCHIVED'
);

--
-- Name: ProjectType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ProjectType" AS ENUM (
    'PERSONAL',
    'COURSEWORK',
    'HACKATHON',
    'OPEN_SOURCE',
    'RESEARCH',
    'HARDWARE',
    'DESIGN',
    'CASE_STUDY'
);

--
-- Name: ProjectVisibility; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ProjectVisibility" AS ENUM (
    'DRAFT',
    'PUBLISHED',
    'UNPUBLISHED',
    'REMOVED'
);

--
-- Name: RegistrationMode; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."RegistrationMode" AS ENUM (
    'REQUIRED',
    'NOT_REQUIRED'
);

--
-- Name: RegistrationStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."RegistrationStatus" AS ENUM (
    'REGISTERED',
    'WAITLISTED',
    'CANCELLED'
);

--
-- Name: RegistrationType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."RegistrationType" AS ENUM (
    'INDIVIDUAL',
    'TEAM'
);

--
-- Name: ReportReason; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ReportReason" AS ENUM (
    'PLAGIARISM',
    'SPAM',
    'ABUSIVE',
    'VOTE_MANIPULATION',
    'MALICIOUS_LINKS',
    'IP_PRIVACY',
    'OTHER'
);

--
-- Name: ReportStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ReportStatus" AS ENUM (
    'PENDING',
    'REVIEWED',
    'RESOLVED',
    'DISMISSED'
);

--
-- Name: ResultLifecycleState; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ResultLifecycleState" AS ENUM (
    'NOT_CONFIGURED',
    'DRAFT',
    'PUBLISHED',
    'WITHDRAWN'
);

--
-- Name: ResultNotificationStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ResultNotificationStatus" AS ENUM (
    'PENDING',
    'DELIVERED',
    'FAILED',
    'DEAD_LETTER'
);

--
-- Name: ResultNotificationType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ResultNotificationType" AS ENUM (
    'WINNER_NOTIFICATION',
    'CORRECTION_NOTIFICATION',
    'EVENT_ANNOUNCEMENT'
);

--
-- Name: ResultReportStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ResultReportStatus" AS ENUM (
    'PENDING',
    'REVIEWED',
    'RESOLVED',
    'DISMISSED'
);

--
-- Name: ResultRevisionStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."ResultRevisionStatus" AS ENUM (
    'DRAFT',
    'PUBLISHED',
    'SUPERSEDED',
    'WITHDRAWN'
);

--
-- Name: TeamStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."TeamStatus" AS ENUM (
    'FORMING',
    'REGISTERED',
    'WAITLISTED',
    'CANCELLED'
);

--
-- Name: TieRankingType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."TieRankingType" AS ENUM (
    'COMPETITION',
    'DENSE'
);

--
-- Name: events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.events (
    id uuid NOT NULL,
    title text NOT NULL,
    description text,
    start_time timestamp with time zone NOT NULL,
    end_time timestamp with time zone NOT NULL,
    location_name text,
    location_geofence public.geography(Point,4326),
    event_type public."EventType" NOT NULL,
    state public."EventState" DEFAULT 'DRAFT'::public."EventState" NOT NULL,
    visibility public."EventVisibility",
    registration_type public."RegistrationType" DEFAULT 'INDIVIDUAL'::public."RegistrationType" NOT NULL,
    attendance_type public."AttendanceType" DEFAULT 'SINGLE'::public."AttendanceType" NOT NULL,
    is_locked boolean DEFAULT false NOT NULL,
    max_capacity integer,
    registration_count integer DEFAULT 0 NOT NULL,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    search_vector tsvector GENERATED ALWAYS AS (to_tsvector('english'::regconfig, ((COALESCE(title, ''::text) || ' '::text) || COALESCE(description, ''::text)))) STORED,
    audience public."EventAudience" DEFAULT 'ALL_STUDENTS'::public."EventAudience" NOT NULL,
    registration_start_time timestamp(6) with time zone,
    registration_end_time timestamp(6) with time zone,
    max_participants integer,
    slug text,
    registration_mode public."RegistrationMode" DEFAULT 'REQUIRED'::public."RegistrationMode" NOT NULL
);

ALTER TABLE ONLY public.events FORCE ROW LEVEL SECURITY;

--
-- Name: approve_event(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.approve_event(p_event_id uuid) RETURNS public.events
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_event events;
  v_caller_id UUID := current_user_id();
  v_is_global_admin BOOLEAN;
  v_is_mentor BOOLEAN;
BEGIN
  SELECT * INTO v_event FROM events WHERE id = p_event_id FOR UPDATE;
  
  IF NOT FOUND OR v_event.deleted_at IS NOT NULL THEN
    RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0032';
  END IF;

  IF v_event.state != 'PENDING_APPROVAL' THEN
    RAISE EXCEPTION 'Event must be in PENDING_APPROVAL state' USING ERRCODE = 'U0044';
  END IF;

  IF v_event.visibility IS NULL OR v_event.visibility::text NOT IN ('PUBLIC', 'UNLISTED', 'RESTRICTED') THEN
    RAISE EXCEPTION 'Event visibility must be selected before publication' USING ERRCODE = 'U0046';
  END IF;

  -- For REQUIRED events, valid registration window is required before publication
  IF v_event.registration_mode = 'REQUIRED' THEN
    IF v_event.registration_start_time IS NULL OR v_event.registration_end_time IS NULL OR v_event.registration_start_time >= v_event.registration_end_time THEN
      RAISE EXCEPTION 'Registration window must be configured before publication for registration-required events' USING ERRCODE = 'U0056';
    END IF;
  END IF;

  SELECT EXISTS (
    SELECT 1 FROM users u WHERE u.id = v_caller_id AND u.global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) INTO v_is_global_admin;

  SELECT EXISTS (
    SELECT 1 FROM event_clubs ec
    WHERE ec.event_id = p_event_id
    AND ec.is_primary = true
    AND has_club_role(ec.club_id, v_caller_id, ARRAY['FACULTY_MENTOR'])
  ) INTO v_is_mentor;

  IF NOT v_is_global_admin AND NOT v_is_mentor THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  UPDATE events SET state = 'PUBLISHED' WHERE id = p_event_id AND state = 'PENDING_APPROVAL' RETURNING * INTO v_event;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'Race condition: Event state changed during transaction' USING ERRCODE = 'U0045';
  END IF;

  RETURN v_event;
END;
$$;

--
-- Name: archive_event(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.archive_event(p_event_id uuid) RETURNS public.events
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_event events;
  v_caller_id UUID := current_user_id();
  v_is_global_admin BOOLEAN := false;
  v_is_club_admin BOOLEAN := false;
  v_old_state "EventState";
BEGIN
  IF v_caller_id IS NULL THEN
    RAISE EXCEPTION 'UNAUTHORIZED' USING ERRCODE = 'U0001';
  END IF;

  -- Lock row exclusively
  SELECT * INTO v_event FROM events WHERE id = p_event_id FOR UPDATE;
  IF NOT FOUND OR v_event.deleted_at IS NOT NULL THEN
    RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0032';
  END IF;

  -- Role check: PLATFORM_ADMIN, FACULTY_ADMIN or primary club CLUB_ADMIN
  SELECT EXISTS (
    SELECT 1 FROM users u WHERE u.id = v_caller_id AND u.global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) INTO v_is_global_admin;

  SELECT EXISTS (
    SELECT 1 FROM event_clubs ec
    WHERE ec.event_id = p_event_id
      AND ec.is_primary = true
      AND has_club_role(ec.club_id, v_caller_id, ARRAY['CLUB_ADMIN'])
  ) INTO v_is_club_admin;

  IF NOT v_is_global_admin AND NOT v_is_club_admin THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  -- Idempotency: if already ARCHIVED, return immediately
  IF v_event.state = 'ARCHIVED' THEN
    RETURN v_event;
  END IF;

  IF v_event.state IN ('DRAFT', 'PENDING_APPROVAL') THEN
    RAISE EXCEPTION 'Only completed or cancelled events can be archived' USING ERRCODE = 'U0043';
  END IF;

  IF v_event.state = 'PUBLISHED' AND now() < v_event.end_time THEN
    RAISE EXCEPTION 'Cannot archive an event before its scheduled end time' USING ERRCODE = 'U0046';
  END IF;

  v_old_state := v_event.state;

  UPDATE events
  SET state = 'ARCHIVED',
      metadata = COALESCE(metadata, '{}'::jsonb) || jsonb_build_object(
        'archived_by', v_caller_id,
        'archived_at', now()
      ),
      updated_at = now()
  WHERE id = p_event_id AND (state = 'CANCELLED' OR (state = 'PUBLISHED' AND end_time <= now()))
  RETURNING * INTO v_event;

  IF NOT FOUND THEN
    SELECT * INTO v_event FROM events WHERE id = p_event_id;
    IF v_event.state = 'ARCHIVED' THEN
      RETURN v_event;
    END IF;
    RAISE EXCEPTION 'Race condition: Event state changed during transaction' USING ERRCODE = 'U0045';
  END IF;

  INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, created_at)
  VALUES (
    v_caller_id,
    'EVENT_ARCHIVED',
    'event',
    p_event_id,
    jsonb_build_object('state', v_old_state),
    jsonb_build_object('state', 'ARCHIVED'),
    now()
  );

  RETURN v_event;
END;
$$;

--
-- Name: audit_attendance_records_changes(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.audit_attendance_records_changes() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  IF (TG_OP = 'DELETE') THEN
    INSERT INTO public.audit_logs (actor_id, action, entity_type, entity_id, previous_state, ip_address, created_at)
    VALUES (public.current_user_id(), 'DELETE', 'attendance_record', OLD.id, row_to_json(OLD)::jsonb, null, now());
    RETURN OLD;
  ELSIF (TG_OP = 'UPDATE') THEN
    INSERT INTO public.audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, ip_address, created_at)
    VALUES (public.current_user_id(), 'UPDATE', 'attendance_record', NEW.id, row_to_json(OLD)::jsonb, row_to_json(NEW)::jsonb, null, now());
    RETURN NEW;
  ELSIF (TG_OP = 'INSERT') THEN
    INSERT INTO public.audit_logs (actor_id, action, entity_type, entity_id, new_state, ip_address, created_at)
    VALUES (public.current_user_id(), 'INSERT', 'attendance_record', NEW.id, row_to_json(NEW)::jsonb, null, now());
    RETURN NEW;
  END IF;
  RETURN NULL;
END;
$$;

--
-- Name: audit_club_membership_changes(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.audit_club_membership_changes() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  IF (TG_OP = 'DELETE') THEN
    INSERT INTO public.audit_logs (actor_id, action, entity_type, entity_id, previous_state, ip_address, created_at)
    VALUES (public.current_user_id(), 'DELETE', 'club_membership', OLD.id, row_to_json(OLD)::jsonb, null, now());
    RETURN OLD;
  ELSIF (TG_OP = 'UPDATE') THEN
    INSERT INTO public.audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, ip_address, created_at)
    VALUES (public.current_user_id(), 'UPDATE', 'club_membership', NEW.id, row_to_json(OLD)::jsonb, row_to_json(NEW)::jsonb, null, now());
    RETURN NEW;
  ELSIF (TG_OP = 'INSERT') THEN
    INSERT INTO public.audit_logs (actor_id, action, entity_type, entity_id, new_state, ip_address, created_at)
    VALUES (public.current_user_id(), 'INSERT', 'club_membership', NEW.id, row_to_json(NEW)::jsonb, null, now());
    RETURN NEW;
  END IF;
  RETURN NULL;
END;
$$;

--
-- Name: bulk_manual_mark_attendance(uuid, uuid[], text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.bulk_manual_mark_attendance(p_session_id uuid, p_user_ids uuid[], p_reason text DEFAULT NULL::text) RETURNS jsonb
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_user_id UUID;
  v_processed INT := 0;
  v_rec attendance_records;
  v_deduped_ids UUID[];
BEGIN
  IF p_user_ids IS NULL OR array_length(p_user_ids, 1) = 0 THEN
    RETURN jsonb_build_object('processed', 0);
  END IF;

  -- Enforce 200-item maximum batch size
  IF array_length(p_user_ids, 1) > 200 THEN
    RAISE EXCEPTION 'BATCH_SIZE_EXCEEDED' USING ERRCODE = 'U0004';
  END IF;

  -- Deduplicate user IDs so duplicate submissions do not process twice
  SELECT COALESCE(array_agg(DISTINCT u), ARRAY[]::uuid[]) INTO v_deduped_ids
  FROM unnest(p_user_ids) AS u;

  FOREACH v_user_id IN ARRAY v_deduped_ids
  LOOP
    v_rec := public.manual_mark_attendance(p_session_id, v_user_id, 'PRESENT', p_reason);
    v_processed := v_processed + 1;
  END LOOP;

  RETURN jsonb_build_object('processed', v_processed);
END;
$$;

--
-- Name: can_see_user_as_organizer(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.can_see_user_as_organizer(target_user_id uuid) RETURNS boolean
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  RETURN EXISTS (
    SELECT 1 FROM public.event_clubs ec
    JOIN public.club_memberships cm ON ec.club_id = cm.club_id
    WHERE cm.user_id = public.current_user_id()
    AND cm.role IN ('CLUB_ADMIN', 'CORE_MEMBER', 'FACULTY_MENTOR')
    AND (
        EXISTS (
            SELECT 1 FROM public.event_registrations er
            WHERE er.event_id = ec.event_id
            AND er.user_id = target_user_id
        )
        OR EXISTS (
            SELECT 1 FROM public.attendance_sessions asess
            JOIN public.attendance_records ar ON ar.session_id = asess.id
            WHERE asess.event_id = ec.event_id
            AND ar.user_id = target_user_id
        )
    )
  );
END;
$$;

--
-- Name: can_view_team_event(uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.can_view_team_event(p_event_id uuid, p_user_id uuid) RETURNS boolean
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT CASE
    WHEN p_event_id IS NULL OR p_user_id IS NULL THEN FALSE
    ELSE EXISTS (
      SELECT 1
      FROM public.events e
      WHERE e.id = p_event_id
        AND e.deleted_at IS NULL
        AND (
          e.state IN ('PUBLISHED', 'ARCHIVED')
          OR e.created_by = p_user_id
          OR EXISTS (
            SELECT 1
            FROM public.event_clubs ec
            WHERE ec.event_id = e.id
              AND public.has_club_role(ec.club_id, p_user_id, ARRAY['CLUB_ADMIN', 'CORE_MEMBER', 'FACULTY_MENTOR'])
          )
          OR public.current_user_global_role() IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
        )
    )
  END;
$$;

--
-- Name: can_view_team_roster(uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.can_view_team_roster(p_team_id uuid, p_user_id uuid) RETURNS boolean
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT CASE
    WHEN p_team_id IS NULL OR p_user_id IS NULL THEN FALSE
    ELSE EXISTS (
      SELECT 1
      FROM public.teams t
      WHERE t.id = p_team_id
        AND t.deleted_at IS NULL
        AND (
          t.leader_id = p_user_id
          OR public.is_team_member(t.id, p_user_id)
          OR EXISTS (
            SELECT 1
            FROM public.events e
            WHERE e.id = t.event_id
              AND e.deleted_at IS NULL
              AND e.created_by = p_user_id
          )
          OR EXISTS (
            SELECT 1
            FROM public.event_clubs ec
            WHERE ec.event_id = t.event_id
              AND public.has_club_role(ec.club_id, p_user_id, ARRAY['CLUB_ADMIN', 'CORE_MEMBER', 'FACULTY_MENTOR'])
          )
          OR public.current_user_global_role() IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
        )
    )
  END;
$$;

--
-- Name: cancel_event(uuid, text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.cancel_event(p_event_id uuid, p_reason text) RETURNS public.events
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_event events;
  v_caller_id UUID := current_user_id();
  v_is_global_admin BOOLEAN := false;
  v_is_club_admin BOOLEAN := false;
  v_old_state "EventState";
BEGIN
  IF v_caller_id IS NULL THEN
    RAISE EXCEPTION 'UNAUTHORIZED' USING ERRCODE = 'U0001';
  END IF;

  -- Lock row exclusively
  SELECT * INTO v_event FROM events WHERE id = p_event_id FOR UPDATE;
  IF NOT FOUND OR v_event.deleted_at IS NOT NULL THEN
    RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0032';
  END IF;

  -- Role check: PLATFORM_ADMIN, FACULTY_ADMIN or primary club CLUB_ADMIN
  SELECT EXISTS (
    SELECT 1 FROM users u WHERE u.id = v_caller_id AND u.global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) INTO v_is_global_admin;

  SELECT EXISTS (
    SELECT 1 FROM event_clubs ec
    WHERE ec.event_id = p_event_id
      AND ec.is_primary = true
      AND has_club_role(ec.club_id, v_caller_id, ARRAY['CLUB_ADMIN'])
  ) INTO v_is_club_admin;

  IF NOT v_is_global_admin AND NOT v_is_club_admin THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  -- Idempotency: if already CANCELLED, return immediately
  IF v_event.state = 'CANCELLED' THEN
    RETURN v_event;
  END IF;

  IF v_event.state = 'DRAFT' THEN
    RAISE EXCEPTION 'Draft events cannot be cancelled; delete the draft instead' USING ERRCODE = 'U0043';
  END IF;

  IF v_event.state = 'ARCHIVED' THEN
    RAISE EXCEPTION 'Archived events cannot be cancelled' USING ERRCODE = 'U0044';
  END IF;

  v_old_state := v_event.state;

  UPDATE events
  SET state = 'CANCELLED',
      metadata = COALESCE(metadata, '{}'::jsonb) || jsonb_build_object(
        'cancellation_reason', p_reason,
        'cancelled_by', v_caller_id,
        'cancelled_at', now()
      ),
      updated_at = now()
  WHERE id = p_event_id AND state IN ('PUBLISHED', 'PENDING_APPROVAL')
  RETURNING * INTO v_event;

  IF NOT FOUND THEN
    SELECT * INTO v_event FROM events WHERE id = p_event_id;
    IF v_event.state = 'CANCELLED' THEN
      RETURN v_event;
    END IF;
    RAISE EXCEPTION 'Race condition: Event state changed during transaction' USING ERRCODE = 'U0045';
  END IF;

  INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, created_at)
  VALUES (
    v_caller_id,
    'EVENT_CANCELLED',
    'event',
    p_event_id,
    jsonb_build_object('state', v_old_state),
    jsonb_build_object('state', 'CANCELLED', 'cancellation_reason', p_reason),
    now()
  );

  RETURN v_event;
END;
$$;

--
-- Name: cancel_registration(uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.cancel_registration(p_event_id uuid, p_user_id uuid) RETURNS uuid[]
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_caller_id UUID := current_user_id();
  v_reg event_registrations;
  v_promoted UUID[] := ARRAY[]::UUID[];
  v_new_count INT;
BEGIN
  IF v_caller_id != p_user_id AND NOT EXISTS (
    SELECT 1 FROM users WHERE id = v_caller_id AND global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  PERFORM 1 FROM events WHERE id = p_event_id FOR UPDATE;

  SELECT * INTO v_reg FROM event_registrations 
  WHERE event_id = p_event_id AND user_id = p_user_id AND deleted_at IS NULL;

  IF NOT FOUND THEN RAISE EXCEPTION 'Registration not found' USING ERRCODE = 'U0038'; END IF;

  UPDATE event_registrations 
  SET deleted_at = now(), registration_status = 'CANCELLED' 
  WHERE id = v_reg.id;

  IF v_reg.registration_status = 'REGISTERED' THEN
    UPDATE events SET registration_count = registration_count - 1 WHERE id = p_event_id;
    v_promoted := process_waitlist(p_event_id);
    SELECT registration_count INTO v_new_count FROM events WHERE id = p_event_id;
    PERFORM emit_event_live_update(p_event_id, 'registration_count', jsonb_build_object('count', v_new_count));
  END IF;

  RETURN v_promoted;
END;
$$;

--
-- Name: cancel_team(uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.cancel_team(p_event_id uuid, p_team_id uuid) RETURNS uuid[]
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_caller_id UUID := current_user_id();
  v_team teams;
  v_event events;
  v_promoted UUID[] := ARRAY[]::UUID[];
BEGIN
  SELECT * INTO v_event FROM events WHERE id = p_event_id FOR UPDATE;
  IF v_event.is_locked = true OR now() >= v_event.end_time + interval '24 hours' THEN 
    RAISE EXCEPTION 'Event is locked' USING ERRCODE = 'U0030'; 
  END IF;

  SELECT * INTO v_team FROM teams WHERE id = p_team_id AND event_id = p_event_id AND deleted_at IS NULL FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'Team not found' USING ERRCODE = 'U0034'; END IF;

  -- Ensure caller is authorized (Leader or Admin)
  IF v_caller_id != v_team.leader_id AND NOT EXISTS (
    SELECT 1 FROM users WHERE id = v_caller_id AND global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  IF v_team.status = 'REGISTERED' THEN
    -- Release 1 team slot
    UPDATE events SET registration_count = GREATEST(0, registration_count - 1) WHERE id = p_event_id;
  END IF;

  UPDATE teams SET status = 'CANCELLED', deleted_at = now() WHERE id = p_team_id;
  UPDATE event_registrations SET deleted_at = now(), registration_status = 'CANCELLED' WHERE team_id = p_team_id AND deleted_at IS NULL;

  IF v_team.status = 'REGISTERED' THEN
    v_promoted := process_waitlist(p_event_id);
  END IF;

  RETURN v_promoted;
END;
$$;

--
-- Name: check_attendance_eligibility(uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.check_attendance_eligibility(p_event_id uuid, p_user_id uuid) RETURNS void
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_reg_status TEXT;
  v_eligibility_scope_snapshot TEXT;
  v_academic_batch_id_snapshot UUID;
  v_event_audience TEXT;
  v_user_batch_id UUID;
  v_batch_match BOOLEAN;
BEGIN
  -- ── ENFORCE: Primary Club Admin cannot participate in their own event ──
  IF EXISTS (
    SELECT 1 FROM event_clubs ec
    JOIN club_memberships cm ON cm.club_id = ec.club_id
    WHERE ec.event_id = p_event_id 
      AND ec.is_primary = true 
      AND cm.user_id = p_user_id 
      AND cm.role = 'CLUB_ADMIN' 
      AND cm.deleted_at IS NULL
  ) THEN
    RAISE EXCEPTION 'Primary Club Admin cannot participate in their own event' USING ERRCODE = 'U0004';
  END IF;

  -- ── Registration Check ──────────────────────────────────────────
  SELECT registration_status::text, eligibility_scope_snapshot::text, academic_batch_id_snapshot
  INTO v_reg_status, v_eligibility_scope_snapshot, v_academic_batch_id_snapshot
  FROM event_registrations
  WHERE event_id = p_event_id
    AND user_id = p_user_id
    AND deleted_at IS NULL;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'NOT_REGISTERED' USING ERRCODE = 'U0003';
  END IF;

  IF v_reg_status = 'WAITLISTED' THEN
    RAISE EXCEPTION 'WAITLISTED' USING ERRCODE = 'U0002';
  END IF;

  IF v_reg_status != 'REGISTERED' THEN
    -- Fail closed: CANCELLED or any future unknown status
    RAISE EXCEPTION 'REGISTRATION_NOT_ELIGIBLE' USING ERRCODE = 'U0004';
  END IF;

  -- ── Registration-Time Eligibility Snapshot Check ───────────────────
  IF v_eligibility_scope_snapshot IS NOT NULL THEN
    -- Snapshot exists, meaning eligibility was verified at registration time.
    -- We trust the snapshot entirely. No dynamic recomputation.
    RETURN;
  END IF;

  -- ── Fallback Academic Eligibility Check for Historical Registrations ──────────────────────────────────
  SELECT audience::text INTO v_event_audience
  FROM events
  WHERE id = p_event_id;

  IF v_event_audience = 'ALL_STUDENTS' THEN
    -- No batch restriction applies
    RETURN;
  END IF;

  -- Event audience = SPECIFIC_BATCHES: require matching batch
  SELECT batch_id INTO v_user_batch_id
  FROM user_academic_profiles
  WHERE user_id = p_user_id;

  IF NOT FOUND OR v_user_batch_id IS NULL THEN
    RAISE EXCEPTION 'ACADEMIC_PROFILE_MISSING' USING ERRCODE = 'U0012';
  END IF;

  SELECT EXISTS (
    SELECT 1 FROM event_audience_batches
    WHERE event_id = p_event_id
      AND batch_id = v_user_batch_id
  ) INTO v_batch_match;

  IF NOT v_batch_match THEN
    RAISE EXCEPTION 'ACADEMICALLY_INELIGIBLE' USING ERRCODE = 'U0013';
  END IF;

  -- All checks passed
  RETURN;
END;
$$;

--
-- Name: check_event_registration_mode_invariants(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.check_event_registration_mode_invariants() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  -- 1. Guard REQUIRED -> NOT_REQUIRED transition when active registrations or teams exist
  IF NEW.registration_mode = 'NOT_REQUIRED' AND (OLD.registration_mode = 'REQUIRED' OR OLD.registration_mode IS NULL) THEN
    IF EXISTS (
      SELECT 1 FROM event_registrations 
      WHERE event_id = NEW.id AND deleted_at IS NULL
    ) OR EXISTS (
      SELECT 1 FROM teams 
      WHERE event_id = NEW.id AND deleted_at IS NULL
    ) THEN
      RAISE EXCEPTION 'Cannot change registration mode to NOT_REQUIRED when registrations or teams exist'
        USING ERRCODE = 'U0059';
    END IF;
  END IF;

  -- 2. Guard PUBLISHED events entering or remaining in REQUIRED mode: must have a valid registration window
  IF NEW.state = 'PUBLISHED' AND NEW.registration_mode = 'REQUIRED' THEN
    IF NEW.registration_start_time IS NULL 
       OR NEW.registration_end_time IS NULL 
       OR NEW.registration_start_time >= NEW.registration_end_time 
       OR NEW.registration_end_time > NEW.end_time THEN
      RAISE EXCEPTION 'Published events in REQUIRED registration mode must have a valid registration window'
        USING ERRCODE = 'U0056';
    END IF;
  END IF;

  RETURN NEW;
END;
$$;

--
-- Name: check_event_registration_mode_transition(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.check_event_registration_mode_transition() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  IF NEW.registration_mode = 'NOT_REQUIRED' AND OLD.registration_mode = 'REQUIRED' THEN
    IF EXISTS (
      SELECT 1 FROM event_registrations 
      WHERE event_id = NEW.id AND deleted_at IS NULL
    ) OR EXISTS (
      SELECT 1 FROM teams 
      WHERE event_id = NEW.id AND deleted_at IS NULL
    ) THEN
      RAISE EXCEPTION 'Cannot change registration mode to NOT_REQUIRED when registrations or teams exist'
        USING ERRCODE = 'U0059';
    END IF;
  END IF;
  RETURN NEW;
END;
$$;

--
-- Name: classify_leaderboard_score_category(text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.classify_leaderboard_score_category(p_reason text) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE
    AS $$
  SELECT CASE
    -- 1. ATTENDANCE CATEGORY
    WHEN trim(COALESCE(p_reason, '')) = 'ATTENDANCE'
      OR p_reason ILIKE 'ATTENDANCE:%'
      OR p_reason ILIKE 'ATTENDANCE -%'
      OR p_reason ILIKE 'ATTENDED:%'
      OR trim(COALESCE(p_reason, '')) = 'Attended Tech Symposium'
      THEN 'ATTENDANCE'

    -- 2. COMPETITION CATEGORY
    WHEN trim(COALESCE(p_reason, '')) = 'COMPETITION'
      OR p_reason ILIKE 'COMPETITION:%'
      OR p_reason ILIKE 'COMPETITION -%'
      OR trim(COALESCE(p_reason, '')) = 'RESULT'
      OR p_reason ILIKE 'RESULT:%'
      OR trim(COALESCE(p_reason, '')) = 'AWARD'
      OR p_reason ILIKE 'AWARD:%'
      OR trim(COALESCE(p_reason, '')) = 'PODIUM'
      OR p_reason ILIKE 'PODIUM:%'
      OR trim(COALESCE(p_reason, '')) IN ('1ST_PLACE', '2ND_PLACE', '3RD_PLACE')
      THEN 'COMPETITION'

    -- 3. CONTRIBUTION CATEGORY
    WHEN trim(COALESCE(p_reason, '')) = 'CONTRIBUTION'
      OR p_reason ILIKE 'CONTRIBUTION:%'
      OR p_reason ILIKE 'CONTRIBUTION -%'
      OR trim(COALESCE(p_reason, '')) = 'PROJECT_CONTRIBUTION'
      OR p_reason ILIKE 'PROJECT_CONTRIBUTION:%'
      OR trim(COALESCE(p_reason, '')) = 'OPEN_SOURCE'
      OR p_reason ILIKE 'OPEN_SOURCE:%'
      OR trim(COALESCE(p_reason, '')) = 'VOLUNTEER'
      OR p_reason ILIKE 'VOLUNTEER:%'
      OR trim(COALESCE(p_reason, '')) = 'MENTORSHIP'
      OR p_reason ILIKE 'MENTORSHIP:%'
      THEN 'CONTRIBUTION'

    -- 4. UNKNOWN / OTHER (Unknown reasons must NOT silently become contribution points)
    ELSE 'OTHER'
  END;
$$;

--
-- Name: create_team(uuid, text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.create_team(p_event_id uuid, p_name text) RETURNS json
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_caller_id UUID := current_user_id();
  v_team teams;
  v_reg event_registrations;
  v_event events;
  v_normalized_name TEXT := lower(trim(p_name));
  v_min_team_size INT;
  v_initial_status TEXT := 'FORMING';
  v_reg_status TEXT := 'WAITLISTED';
  v_active_participants INT;
BEGIN
  IF v_caller_id IS NULL THEN RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001'; END IF;

  SELECT * INTO v_event FROM events WHERE id = p_event_id FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0032'; END IF;

  -- ENFORCE: Primary Club Admin cannot participate in their own event
  IF EXISTS (
    SELECT 1 FROM event_clubs ec
    JOIN club_memberships cm ON cm.club_id = ec.club_id
    WHERE ec.event_id = p_event_id 
      AND ec.is_primary = true 
      AND cm.user_id = v_caller_id 
      AND cm.role = 'CLUB_ADMIN' 
      AND cm.deleted_at IS NULL
  ) THEN
    RAISE EXCEPTION 'Primary Club Admin cannot participate in their own event' USING ERRCODE = 'U0004';
  END IF;

  IF v_event.state != 'PUBLISHED' THEN RAISE EXCEPTION 'Event not published' USING ERRCODE = 'U0033'; END IF;

  IF v_event.registration_mode = 'NOT_REQUIRED' THEN
    RAISE EXCEPTION 'Registration is not required for this event' USING ERRCODE = 'U0056';
  END IF;

  IF v_event.registration_type != 'TEAM' THEN RAISE EXCEPTION 'Event does not support teams' USING ERRCODE = 'U0035'; END IF;
  IF v_event.is_locked = true OR now() >= v_event.end_time + interval '24 hours' THEN 
    RAISE EXCEPTION 'Event is locked' USING ERRCODE = 'U0030'; 
  END IF;

  -- ENFORCE: Registration window must be configured and open (now >= registration_start_time AND now < registration_end_time)
  IF v_event.registration_start_time IS NULL OR v_event.registration_end_time IS NULL THEN
    RAISE EXCEPTION 'Registration is closed for this event' USING ERRCODE = 'U0056';
  END IF;
  IF now() < v_event.registration_start_time THEN
    RAISE EXCEPTION 'Registration has not opened yet' USING ERRCODE = 'U0056';
  END IF;
  IF now() >= v_event.registration_end_time THEN
    RAISE EXCEPTION 'Registration is closed for this event' USING ERRCODE = 'U0056';
  END IF;

  -- ENFORCE: Registration Eligibility
  IF v_event.audience = 'SPECIFIC_BATCHES' THEN
    IF NOT EXISTS (
      SELECT 1 FROM user_academic_profiles uap
      JOIN event_audience_batches eab ON eab.batch_id = uap.batch_id
      WHERE uap.user_id = v_caller_id AND eab.event_id = p_event_id
    ) THEN
      RAISE EXCEPTION 'ACADEMICALLY_INELIGIBLE' USING ERRCODE = 'U0031';
    END IF;
  END IF;

  -- User cannot already be in an active team for this event
  IF EXISTS (
    SELECT 1 FROM event_registrations 
    WHERE event_id = p_event_id AND user_id = v_caller_id AND deleted_at IS NULL AND registration_status != 'CANCELLED'
  ) THEN
    RAISE EXCEPTION 'Already in a team for this event.' USING ERRCODE = 'U0020';
  END IF;

  -- ENFORCE: Team Name Uniqueness
  IF EXISTS (SELECT 1 FROM teams WHERE event_id = p_event_id AND normalized_name = v_normalized_name AND deleted_at IS NULL) THEN
    RAISE EXCEPTION 'TEAM_NAME_TAKEN' USING ERRCODE = 'U0055';
  END IF;

  -- Count only active REGISTERED participants (WAITLISTED and CANCELLED do NOT consume participant capacity)
  SELECT count(*) INTO v_active_participants
  FROM event_registrations
  WHERE event_id = p_event_id
    AND deleted_at IS NULL
    AND registration_status = 'REGISTERED';

  v_min_team_size := COALESCE((v_event.metadata->>'minimum_team_size')::INT, 1);

  -- Initial team size with leader is 1
  IF 1 >= v_min_team_size THEN
    -- Minimum satisfied on creation: verify both team capacity and participant capacity
    IF (v_event.max_capacity IS NULL OR v_event.registration_count < v_event.max_capacity)
       AND (v_event.max_participants IS NULL OR v_active_participants < v_event.max_participants) THEN
      v_initial_status := 'REGISTERED';
      v_reg_status := 'REGISTERED';
      UPDATE events SET registration_count = registration_count + 1 WHERE id = p_event_id;
    ELSE
      -- Capacity full (either team slots or participant cap reached) -> waitlist
      v_initial_status := 'WAITLISTED';
      v_reg_status := 'WAITLISTED';
    END IF;
  ELSE
    v_initial_status := 'FORMING';
    v_reg_status := 'WAITLISTED';
  END IF;

  BEGIN
    INSERT INTO teams (id, event_id, name, normalized_name, leader_id, status)
    VALUES (gen_random_uuid(), p_event_id, p_name, v_normalized_name, v_caller_id, v_initial_status::"TeamStatus")
    RETURNING * INTO v_team;
  EXCEPTION WHEN unique_violation THEN
    RAISE EXCEPTION 'TEAM_NAME_TAKEN' USING ERRCODE = 'U0055';
  END;

  INSERT INTO event_registrations (id, event_id, user_id, team_id, registration_status, eligibility_scope_snapshot, academic_batch_id_snapshot)
  VALUES (
    gen_random_uuid(), p_event_id, v_caller_id, v_team.id, v_reg_status::"RegistrationStatus",
    CASE WHEN v_reg_status = 'REGISTERED' THEN v_event.audience ELSE NULL END,
    CASE WHEN v_reg_status = 'REGISTERED' AND v_event.audience = 'SPECIFIC_BATCHES' THEN (SELECT batch_id FROM user_academic_profiles WHERE user_id = v_caller_id) ELSE NULL END
  )
  RETURNING * INTO v_reg;

  RETURN json_build_object('team_id', v_team.id, 'status', v_initial_status, 'registration_id', v_reg.id);
END;
$$;

--
-- Name: current_tekron_email(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.current_tekron_email() RETURNS text
    LANGUAGE sql STABLE
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT nullif(current_setting('app.tekron_email', true), '');
$$;

--
-- Name: current_user_global_role(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.current_user_global_role() RETURNS text
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT global_role::text FROM public.users WHERE id = public.current_user_id();
$$;

--
-- Name: current_user_id(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.current_user_id() RETURNS uuid
    LANGUAGE sql STABLE
    AS $$
  SELECT nullif(current_setting('app.user_id', true), '')::uuid;
$$;

--
-- Name: delete_event(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.delete_event(p_event_id uuid) RETURNS public.events
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_caller_id UUID := current_user_id();
  v_event events;
  v_reg_count INT;
  v_team_count INT;
  v_att_count INT;
  v_result_count INT;
  v_is_global_admin BOOLEAN := false;
  v_is_club_admin BOOLEAN := false;
BEGIN
  IF v_caller_id IS NULL THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  -- Exclusively lock the event row
  SELECT * INTO v_event FROM events WHERE id = p_event_id FOR UPDATE;
  IF NOT FOUND OR v_event.deleted_at IS NOT NULL THEN
    RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0032';
  END IF;

  -- Verify caller has CLUB_ADMIN role on primary club or is PLATFORM_ADMIN / FACULTY_ADMIN
  SELECT EXISTS (
    SELECT 1 FROM users u WHERE u.id = v_caller_id AND u.global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) INTO v_is_global_admin;

  SELECT EXISTS (
    SELECT 1 FROM event_clubs ec
    WHERE ec.event_id = p_event_id
      AND ec.is_primary = true
      AND has_club_role(ec.club_id, v_caller_id, ARRAY['CLUB_ADMIN'])
  ) INTO v_is_club_admin;

  IF NOT v_is_global_admin AND NOT v_is_club_admin THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  IF v_event.state != 'DRAFT' THEN
    RAISE EXCEPTION 'Cannot delete a non-draft event. Published or past events must be cancelled or archived instead.' USING ERRCODE = 'U0043';
  END IF;

  -- Verify active dependent records while holding the row lock
  SELECT count(*) INTO v_reg_count FROM event_registrations WHERE event_id = p_event_id AND deleted_at IS NULL;
  SELECT count(*) INTO v_team_count FROM teams WHERE event_id = p_event_id AND deleted_at IS NULL;
  SELECT count(*) INTO v_att_count FROM attendance_sessions WHERE event_id = p_event_id AND deleted_at IS NULL;
  SELECT count(*) INTO v_result_count FROM event_results WHERE event_id = p_event_id;

  IF v_event.registration_count > 0 OR v_reg_count > 0 OR v_team_count > 0 OR v_att_count > 0 OR v_result_count > 0 THEN
    RAISE EXCEPTION 'Cannot delete an event with existing registrations or historical records.' USING ERRCODE = 'U0058';
  END IF;

  UPDATE events SET deleted_at = now() WHERE id = p_event_id RETURNING * INTO v_event;

  INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, created_at)
  VALUES (
    v_caller_id, 'EVENT_DELETE', 'events', p_event_id,
    jsonb_build_object('state', 'DRAFT', 'deleted_at', null),
    jsonb_build_object('state', 'DRAFT', 'deleted_at', v_event.deleted_at),
    now()
  );

  RETURN v_event;
END;
$$;

--
-- Name: emit_event_live_update(uuid, text, jsonb); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.emit_event_live_update(p_event_id uuid, p_type text, p_payload jsonb) RETURNS void
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  PERFORM pg_catalog.pg_notify(
    'event_' || p_event_id || '_live',
    json_build_object('type', p_type, 'payload', p_payload)::text
  );
END;
$$;

--
-- Name: event_has_released_form(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.event_has_released_form(p_event_id uuid) RETURNS boolean
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
  SELECT EXISTS (
    SELECT 1
    FROM public.event_forms ef
    WHERE ef.event_id = p_event_id
      AND ef.published_at IS NOT NULL
      AND ef.release_at IS NOT NULL
      AND ef.release_at <= now()
  );
$$;

--
-- Name: find_user_by_institutional_email(text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.find_user_by_institutional_email(p_email text) RETURNS TABLE(id uuid, email text, full_name text, avatar_url text)
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
BEGIN
  IF p_email IS NULL THEN
    RETURN;
  END IF;

  -- Strictly enforce institutional domains
  IF NOT (LOWER(p_email) LIKE '%@adypu.edu.in' OR LOWER(p_email) LIKE '%@newtonschool.co') THEN
    RETURN;
  END IF;

  RETURN QUERY
  SELECT u.id, u.email, u.full_name, u.avatar_url
  FROM users u
  WHERE LOWER(u.email) = LOWER(p_email)
    AND u.deleted_at IS NULL;
END;
$$;

--
-- Name: get_active_rate_limit_overrides(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.get_active_rate_limit_overrides() RETURNS TABLE(id uuid, subject_type text, subject text, mode text, custom_max integer, expires_at timestamp with time zone, reason text, created_by uuid, created_at timestamp with time zone)
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT id, subject_type, subject, mode, custom_max, expires_at, reason, created_by, created_at
  FROM rate_limit_overrides
  WHERE expires_at > CURRENT_TIMESTAMP;
$$;

--
-- Name: get_authorized_team_rosters(uuid[]); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.get_authorized_team_rosters(p_team_ids uuid[]) RETURNS TABLE(team_id uuid, user_id uuid, full_name text, registration_status text)
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT
    er.team_id,
    er.user_id,
    COALESCE(u.full_name, 'Unknown') AS full_name,
    er.registration_status::text AS registration_status
  FROM public.teams t
  INNER JOIN public.event_registrations er
    ON er.team_id = t.id
    AND er.deleted_at IS NULL
  LEFT JOIN public.users u
    ON u.id = er.user_id
  WHERE public.current_user_id() IS NOT NULL
    AND p_team_ids IS NOT NULL
    AND t.id = ANY(p_team_ids)
    AND t.deleted_at IS NULL
    AND public.can_view_team_roster(t.id, public.current_user_id())
  ORDER BY er.registered_at ASC, er.id ASC;
$$;

--
-- Name: get_event_participant_count(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.get_event_participant_count(p_event_id uuid) RETURNS integer
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT COUNT(*)::int
  FROM event_registrations
  WHERE event_id = p_event_id
    AND deleted_at IS NULL
    AND registration_status = 'REGISTERED';
$$;

--
-- Name: get_events_participant_counts(uuid[]); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.get_events_participant_counts(p_event_ids uuid[]) RETURNS TABLE(event_id uuid, participant_count integer)
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT event_id, COUNT(*)::int as participant_count
  FROM event_registrations
  WHERE event_id = ANY(p_event_ids)
    AND deleted_at IS NULL
    AND registration_status = 'REGISTERED'
  GROUP BY event_id;
$$;

--
-- Name: get_rate_limit_settings(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.get_rate_limit_settings() RETURNS TABLE(bucket text, max_total integer, enabled boolean, updated_by uuid, updated_at timestamp with time zone)
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT bucket, max_total, enabled, updated_by, updated_at
  FROM rate_limit_settings;
$$;

--
-- Name: get_session_qr_context(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.get_session_qr_context(p_session_id uuid) RETURNS TABLE(qr_secret text, open_at timestamp with time zone, close_at timestamp with time zone, event_id uuid)
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  RETURN QUERY
  SELECT s.qr_secret, s.open_at, s.close_at, s.event_id
  FROM attendance_sessions s
  WHERE s.id = p_session_id AND s.deleted_at IS NULL;
END;
$$;

--
-- Name: get_student_leaderboard_base(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.get_student_leaderboard_base() RETURNS TABLE(user_id uuid, display_name text, total_points integer, attendance_points integer, contribution_points integer, competition_points integer, last_refreshed_at timestamp with time zone)
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
  SELECT
    u.id AS user_id,
    CASE
      WHEN is_student_identity_hidden(u.id) THEN 'Anonymous Student'
      ELSE u.full_name
    END AS display_name,
    COALESCE(SUM(ls.points), 0)::INTEGER AS total_points,
    COALESCE(SUM(CASE WHEN classify_leaderboard_score_category(ls.reason) = 'ATTENDANCE' THEN ls.points ELSE 0 END), 0)::INTEGER AS attendance_points,
    COALESCE(SUM(CASE WHEN classify_leaderboard_score_category(ls.reason) = 'CONTRIBUTION' THEN ls.points ELSE 0 END), 0)::INTEGER AS contribution_points,
    COALESCE(SUM(CASE WHEN classify_leaderboard_score_category(ls.reason) = 'COMPETITION' THEN ls.points ELSE 0 END), 0)::INTEGER AS competition_points,
    now() AS last_refreshed_at
  FROM users u
  LEFT JOIN leaderboard_scores ls ON u.id = ls.user_id
  WHERE u.deleted_at IS NULL
  GROUP BY u.id, u.full_name;
$$;

--
-- Name: get_team_leader_display_names(uuid[]); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.get_team_leader_display_names(p_team_ids uuid[]) RETURNS TABLE(team_id uuid, leader_name text)
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT
    t.id AS team_id,
    CASE
      WHEN public.can_view_team_roster(t.id, public.current_user_id())
        OR u.id = public.current_user_id()
        OR public.is_student_profile_public(u.id)
        OR public.is_published_project_participant(u.id)
        OR public.is_published_result_winner(u.id)
      THEN COALESCE(u.full_name, 'Team Leader')
      ELSE 'Team Leader'
    END AS leader_name
  FROM public.teams t
  LEFT JOIN public.users u ON u.id = t.leader_id
  WHERE public.current_user_id() IS NOT NULL
    AND p_team_ids IS NOT NULL
    AND t.id = ANY(p_team_ids)
    AND t.deleted_at IS NULL
    AND (
      t.leader_id = public.current_user_id()
      OR public.is_team_member(t.id, public.current_user_id())
      OR public.can_view_team_event(t.event_id, public.current_user_id())
    );
$$;

--
-- Name: get_team_member_counts(uuid[]); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.get_team_member_counts(p_team_ids uuid[]) RETURNS TABLE(team_id uuid, member_count integer)
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT
    t.id AS team_id,
    COUNT(er.id)::integer AS member_count
  FROM public.teams t
  LEFT JOIN public.event_registrations er
    ON er.team_id = t.id
    AND er.deleted_at IS NULL
  WHERE public.current_user_id() IS NOT NULL
    AND p_team_ids IS NOT NULL
    AND t.id = ANY(p_team_ids)
    AND t.deleted_at IS NULL
    AND (
      t.leader_id = public.current_user_id()
      OR public.is_team_member(t.id, public.current_user_id())
      OR public.can_view_team_event(t.event_id, public.current_user_id())
    )
  GROUP BY t.id;
$$;

--
-- Name: get_team_member_ids(uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.get_team_member_ids(p_event_id uuid, p_team_id uuid) RETURNS TABLE(user_id uuid)
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
    v_caller_id uuid := current_user_id();
BEGIN
    -- Verify the team belongs to the event and the requesting user is a member/leader
    IF NOT EXISTS (
        SELECT 1 FROM public.teams t
        LEFT JOIN public.event_registrations er ON er.team_id = t.id AND er.user_id = v_caller_id AND er.deleted_at IS NULL
        WHERE t.id = p_team_id
          AND t.event_id = p_event_id
          AND t.deleted_at IS NULL
          AND (t.leader_id = v_caller_id OR er.id IS NOT NULL)
    ) THEN
        RETURN;
    END IF;

    -- Return only the user_ids of active team members
    RETURN QUERY
    SELECT er.user_id
    FROM public.event_registrations er
    WHERE er.team_id = p_team_id
      AND er.event_id = p_event_id
      AND er.deleted_at IS NULL;
END;
$$;

--
-- Name: get_team_members(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.get_team_members(p_team_id uuid) RETURNS uuid[]
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT COALESCE(array_agg(user_id), ARRAY[]::UUID[]) FROM event_registrations WHERE team_id = p_team_id AND deleted_at IS NULL;
$$;

--
-- Name: has_club_role(uuid, uuid, text[]); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.has_club_role(p_club_id uuid, p_user_id uuid, p_roles text[]) RETURNS boolean
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT EXISTS (
    SELECT 1 FROM club_memberships
    WHERE club_id = p_club_id
      AND user_id = p_user_id
      AND role::text = ANY(p_roles)
      AND deleted_at IS NULL
  );
$$;

--
-- Name: increment_project_view_count(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.increment_project_view_count(p_project_id uuid) RETURNS void
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
BEGIN
  UPDATE projects
  SET view_count = view_count + 1
  WHERE id = p_project_id
    AND visibility = 'PUBLISHED'
    AND deleted_at IS NULL;
END;
$$;

--
-- Name: increment_user_security_version(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.increment_user_security_version(p_user_id uuid) RETURNS void
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  UPDATE users SET security_version = security_version + 1 WHERE id = p_user_id;
END;
$$;

--
-- Name: is_active_club_member(uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.is_active_club_member(p_club_id uuid, p_user_id uuid) RETURNS boolean
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT EXISTS (
    SELECT 1 FROM club_memberships
    WHERE club_id = p_club_id
      AND user_id = p_user_id
      AND deleted_at IS NULL
  );
$$;

--
-- Name: is_event_results_manager(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.is_event_results_manager(p_event_id uuid) RETURNS boolean
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
DECLARE
    v_user_id uuid;
    v_role "GlobalRole";
BEGIN
    BEGIN
        v_user_id := NULLIF(current_setting('app.user_id', true), '')::uuid;
    EXCEPTION WHEN OTHERS THEN
        RETURN false;
    END;

    IF v_user_id IS NULL THEN
        RETURN false;
    END IF;

    SELECT global_role INTO v_role FROM users WHERE id = v_user_id;
    IF v_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN') THEN
        RETURN true;
    END IF;

    -- Check if user is primary club admin or core member
    RETURN EXISTS (
        SELECT 1 FROM event_clubs ec
        JOIN club_memberships cm ON cm.club_id = ec.club_id
        WHERE ec.event_id = p_event_id
          AND ec.is_primary = true
          AND cm.user_id = v_user_id
          AND cm.deleted_at IS NULL
          AND cm.role IN ('CLUB_ADMIN', 'CORE_MEMBER')
    );
END;
$$;

--
-- Name: is_event_results_publicly_visible(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.is_event_results_publicly_visible(p_event_id uuid) RETURNS boolean
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
DECLARE
    v_state "EventState";
    v_visibility "EventVisibility";
    v_user_id uuid;
BEGIN
    SELECT state, visibility INTO v_state, v_visibility
    FROM events WHERE id = p_event_id;

    IF v_state NOT IN ('PUBLISHED', 'ARCHIVED') THEN
        RETURN false;
    END IF;

    IF v_visibility IN ('PUBLIC', 'UNLISTED') THEN
        RETURN true;
    END IF;

    IF v_visibility = 'RESTRICTED' THEN
        BEGIN
            v_user_id := NULLIF(current_setting('app.user_id', true), '')::uuid;
        EXCEPTION WHEN OTHERS THEN
            RETURN false;
        END;

        IF v_user_id IS NOT NULL THEN
            RETURN true;
        END IF;
    END IF;

    RETURN false;
END;
$$;

--
-- Name: is_published_project_participant(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.is_published_project_participant(target_user_id uuid) RETURNS boolean
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
BEGIN
  RETURN EXISTS (
    SELECT 1 FROM projects
    WHERE owner_id = target_user_id
      AND visibility = 'PUBLISHED'
      AND deleted_at IS NULL
  )
  OR EXISTS (
    SELECT 1 FROM project_contributors pc
    JOIN projects p ON p.id = pc.project_id
    WHERE pc.user_id = target_user_id
      AND pc.status = 'ACCEPTED'
      AND p.visibility = 'PUBLISHED'
      AND p.deleted_at IS NULL
  )
  OR (
    current_user_id() IS NOT NULL AND EXISTS (
      SELECT 1 FROM project_contributors pc
      JOIN projects p ON p.id = pc.project_id
      WHERE pc.user_id = target_user_id
        AND p.owner_id = current_user_id()
        AND p.deleted_at IS NULL
    )
  );
END;
$$;

--
-- Name: is_published_result_winner(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.is_published_result_winner(target_user_id uuid) RETURNS boolean
    LANGUAGE plpgsql SECURITY DEFINER
    AS $$
BEGIN
  RETURN EXISTS (
    SELECT 1 FROM student_achievements
    WHERE user_id = target_user_id
      AND is_active = true
  )
  OR EXISTS (
    SELECT 1 FROM award_recipients ar
    JOIN event_awards ea ON ea.id = ar.award_id
    JOIN event_result_revisions err ON err.id = ea.revision_id
    WHERE ar.user_id = target_user_id
      AND err.status = 'PUBLISHED'
  )
  OR EXISTS (
    SELECT 1 FROM award_recipient_members arm
    JOIN award_recipients ar ON ar.id = arm.recipient_id
    JOIN event_awards ea ON ea.id = ar.award_id
    JOIN event_result_revisions err ON err.id = ea.revision_id
    WHERE arm.user_id = target_user_id
      AND err.status = 'PUBLISHED'
  );
END;
$$;

--
-- Name: is_student_identity_hidden(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.is_student_identity_hidden(p_user_id uuid) RETURNS boolean
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
  SELECT COALESCE(
    (COALESCE((sp.section_visibility->>'identity')::boolean, (sp.section_visibility->>'name')::boolean) IS FALSE),
    false
  )
  FROM student_profiles sp
  WHERE sp.user_id = p_user_id;
$$;

--
-- Name: is_student_profile_public(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.is_student_profile_public(target_user_id uuid) RETURNS boolean
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  RETURN EXISTS (
    SELECT 1 FROM student_profiles sp
    WHERE sp.user_id = target_user_id
      AND (
        sp.directory_listed = true
        OR coalesce((sp.section_visibility->>'clubs')::boolean, false) IS TRUE
        OR coalesce(coalesce((sp.section_visibility->>'identity')::boolean, (sp.section_visibility->>'name')::boolean), true) IS TRUE
      )
  );
END;
$$;

--
-- Name: is_student_slug_taken(text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.is_student_slug_taken(p_slug text) RETURNS boolean
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
BEGIN
  RETURN EXISTS (
    SELECT 1 FROM student_profiles WHERE slug = p_slug
  ) OR EXISTS (
    SELECT 1 FROM student_slug_history WHERE slug = p_slug
  );
END;
$$;

--
-- Name: is_team_member(uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.is_team_member(p_team_id uuid, p_user_id uuid) RETURNS boolean
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT CASE
    WHEN p_team_id IS NULL OR p_user_id IS NULL THEN FALSE
    ELSE EXISTS (
      SELECT 1
      FROM public.teams t
      WHERE t.id = p_team_id
        AND t.deleted_at IS NULL
        AND (
          t.leader_id = p_user_id
          OR EXISTS (
            SELECT 1
            FROM public.event_registrations er
            WHERE er.team_id = t.id
              AND er.user_id = p_user_id
              AND er.deleted_at IS NULL
          )
        )
    )
  END;
$$;

--
-- Name: is_tekron_admin(); Type: FUNCTION; Schema: public; Owner: -
--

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

--
-- Name: is_tekron_system(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.is_tekron_system() RETURNS boolean
    LANGUAGE sql STABLE
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT public.current_user_id() IS NULL AND public.current_tekron_email() IS NULL;
$$;

--
-- Name: is_user_available_for_team(uuid, uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.is_user_available_for_team(p_event_id uuid, p_team_id uuid, p_target_user_id uuid) RETURNS boolean
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
    v_caller_id uuid := current_user_id();
    v_max_size int;
    v_current_size int;
    v_is_locked boolean;
    v_end_time timestamptz;
BEGIN
    -- 1. Verify caller is leader/member of the requesting team
    IF NOT EXISTS (
        SELECT 1 FROM public.teams t
        LEFT JOIN public.event_registrations er ON er.team_id = t.id AND er.user_id = v_caller_id AND er.deleted_at IS NULL
        WHERE t.id = p_team_id
          AND t.event_id = p_event_id
          AND t.deleted_at IS NULL
          AND (t.leader_id = v_caller_id OR er.id IS NOT NULL)
    ) THEN
        RETURN FALSE;
    END IF;

    -- 2. Verify Event Lock and Team Maximum Size
    SELECT 
        is_locked, 
        end_time,
        (metadata->>'maximum_team_size')::int
    INTO v_is_locked, v_end_time, v_max_size
    FROM public.events
    WHERE id = p_event_id AND state = 'PUBLISHED' AND deleted_at IS NULL;

    IF NOT FOUND THEN RETURN FALSE; END IF;
    IF v_is_locked OR now() >= v_end_time + interval '24 hours' THEN RETURN FALSE; END IF;

    IF v_max_size IS NOT NULL THEN
        SELECT count(*) INTO v_current_size
        FROM public.event_registrations
        WHERE team_id = p_team_id AND deleted_at IS NULL;
        
        IF v_current_size >= v_max_size THEN RETURN FALSE; END IF;
    END IF;

    -- 3. Reject if target is already an active member of ANY team for this event
    IF EXISTS (
        SELECT 1 FROM public.event_registrations
        WHERE event_id = p_event_id
          AND user_id = p_target_user_id
          AND deleted_at IS NULL
    ) THEN
        RETURN FALSE;
    END IF;

    -- 4. Reject if target has an active pending invitation for THIS event
    IF EXISTS (
        SELECT 1 FROM public.team_invitations ti
        JOIN public.teams t ON t.id = ti.team_id
        WHERE ti.invitee_id = p_target_user_id
          AND ti.status = 'PENDING'
          AND ti.expires_at > now()
          AND t.event_id = p_event_id
          AND t.deleted_at IS NULL
    ) THEN
        RETURN FALSE;
    END IF;

    RETURN TRUE;
END;
$$;

--
-- Name: join_team(uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.join_team(p_event_id uuid, p_team_id uuid) RETURNS json
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_caller_id UUID := current_user_id();
  v_reg event_registrations;
  v_event events;
  v_team teams;
  v_team_size INT;
  v_team_size_max INT;
  v_team_size_min INT;
  v_active_participants INT;
BEGIN
  IF v_caller_id IS NULL THEN RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001'; END IF;

  SELECT * INTO v_event FROM events WHERE id = p_event_id FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0032'; END IF;

  -- ENFORCE: Primary Club Admin cannot participate in their own event
  IF EXISTS (
    SELECT 1 FROM event_clubs ec
    JOIN club_memberships cm ON cm.club_id = ec.club_id
    WHERE ec.event_id = p_event_id 
      AND ec.is_primary = true 
      AND cm.user_id = v_caller_id 
      AND cm.role = 'CLUB_ADMIN' 
      AND cm.deleted_at IS NULL
  ) THEN
    RAISE EXCEPTION 'Primary Club Admin cannot participate in their own event' USING ERRCODE = 'U0004';
  END IF;

  IF v_event.state != 'PUBLISHED' THEN RAISE EXCEPTION 'Event not published' USING ERRCODE = 'U0033'; END IF;

  -- ENFORCE: Events with NOT_REQUIRED registration cannot accept team joins
  IF v_event.registration_mode = 'NOT_REQUIRED' THEN
    RAISE EXCEPTION 'Registration is not required for this event' USING ERRCODE = 'U0056';
  END IF;

  IF v_event.registration_type != 'TEAM' THEN RAISE EXCEPTION 'Event does not support teams' USING ERRCODE = 'U0035'; END IF;
  IF v_event.is_locked = true OR now() >= v_event.end_time + interval '24 hours' THEN 
    RAISE EXCEPTION 'Event is locked' USING ERRCODE = 'U0006'; 
  END IF;

  -- ENFORCE: Registration window must be configured and open (now >= registration_start_time AND now < registration_end_time)
  IF v_event.registration_start_time IS NULL OR v_event.registration_end_time IS NULL THEN
    RAISE EXCEPTION 'Registration is closed for this event' USING ERRCODE = 'U0056';
  END IF;
  IF now() < v_event.registration_start_time THEN
    RAISE EXCEPTION 'Registration has not opened yet' USING ERRCODE = 'U0056';
  END IF;
  IF now() >= v_event.registration_end_time THEN
    RAISE EXCEPTION 'Registration is closed for this event' USING ERRCODE = 'U0056';
  END IF;

  -- ENFORCE: Registration Eligibility
  IF v_event.audience = 'SPECIFIC_BATCHES' THEN
    IF NOT EXISTS (
      SELECT 1 FROM user_academic_profiles uap
      JOIN event_audience_batches eab ON eab.batch_id = uap.batch_id
      WHERE uap.user_id = v_caller_id AND eab.event_id = p_event_id
    ) THEN
      RAISE EXCEPTION 'ACADEMICALLY_INELIGIBLE' USING ERRCODE = 'U0013';
    END IF;
  END IF;

  SELECT * INTO v_team FROM teams WHERE id = p_team_id AND event_id = p_event_id AND deleted_at IS NULL FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'Team not found' USING ERRCODE = 'U0034'; END IF;
  IF v_team.status = 'CANCELLED' THEN RAISE EXCEPTION 'Team is cancelled' USING ERRCODE = 'U0023'; END IF;

  -- Ensure user not already registered in an active team
  PERFORM 1 FROM event_registrations 
  WHERE event_id = p_event_id AND user_id = v_caller_id AND deleted_at IS NULL AND registration_status != 'CANCELLED';
  IF FOUND THEN RAISE EXCEPTION 'Already in a team' USING ERRCODE = 'U0020'; END IF;

  v_team_size_max := (v_event.metadata->>'maximum_team_size')::INT;
  v_team_size_min := COALESCE((v_event.metadata->>'minimum_team_size')::INT, 1);

  SELECT count(*) INTO v_team_size FROM event_registrations WHERE team_id = p_team_id AND deleted_at IS NULL AND registration_status != 'CANCELLED';
  IF v_team_size_max IS NOT NULL AND v_team_size >= v_team_size_max THEN
    RAISE EXCEPTION 'Team is full' USING ERRCODE = 'U0021';
  END IF;

  -- Count only active REGISTERED participants
  SELECT count(*) INTO v_active_participants
  FROM event_registrations
  WHERE event_id = p_event_id
    AND deleted_at IS NULL
    AND registration_status = 'REGISTERED';

  v_team_size := v_team_size + 1;

  IF v_team.status = 'FORMING' THEN
    IF v_team_size >= v_team_size_min THEN
      -- Minimum team size reached, check if team slot AND participant slots are available
      IF (v_event.max_capacity IS NULL OR v_event.registration_count < v_event.max_capacity)
         AND (v_event.max_participants IS NULL OR (v_active_participants + v_team_size) <= v_event.max_participants) THEN
        UPDATE teams SET status = 'REGISTERED' WHERE id = p_team_id;
        UPDATE event_registrations 
        SET registration_status = 'REGISTERED', 
            eligibility_scope_snapshot = v_event.audience, 
            academic_batch_id_snapshot = CASE WHEN v_event.audience = 'SPECIFIC_BATCHES' THEN (SELECT batch_id FROM user_academic_profiles WHERE user_id = event_registrations.user_id) ELSE NULL END 
        WHERE team_id = p_team_id AND deleted_at IS NULL;
        
        UPDATE events SET registration_count = registration_count + 1 WHERE id = p_event_id;
        
        INSERT INTO event_registrations (id, event_id, user_id, team_id, registration_status, eligibility_scope_snapshot, academic_batch_id_snapshot)
        VALUES (gen_random_uuid(), p_event_id, v_caller_id, p_team_id, 'REGISTERED', v_event.audience, CASE WHEN v_event.audience = 'SPECIFIC_BATCHES' THEN (SELECT batch_id FROM user_academic_profiles WHERE user_id = v_caller_id) ELSE NULL END) RETURNING * INTO v_reg;
        RETURN json_build_object('registration_id', v_reg.id, 'status', 'REGISTERED');
      ELSE
        -- Capacity full -> transition to WAITLISTED
        UPDATE teams SET status = 'WAITLISTED' WHERE id = p_team_id;
        INSERT INTO event_registrations (id, event_id, user_id, team_id, registration_status)
        VALUES (gen_random_uuid(), p_event_id, v_caller_id, p_team_id, 'WAITLISTED') RETURNING * INTO v_reg;
        RETURN json_build_object('registration_id', v_reg.id, 'status', 'WAITLISTED');
      END IF;
    ELSE
      -- Still FORMING below minimum size
      INSERT INTO event_registrations (id, event_id, user_id, team_id, registration_status)
      VALUES (gen_random_uuid(), p_event_id, v_caller_id, p_team_id, 'WAITLISTED') RETURNING * INTO v_reg;
      RETURN json_build_object('registration_id', v_reg.id, 'status', 'FORMING');
    END IF;
  ELSIF v_team.status = 'REGISTERED' THEN
    -- Team is already registered: joining member will consume 1 active participant slot
    IF v_event.max_participants IS NOT NULL AND v_active_participants >= v_event.max_participants THEN
      RAISE EXCEPTION 'Event participant capacity is full' USING ERRCODE = 'U0057';
    END IF;

    INSERT INTO event_registrations (id, event_id, user_id, team_id, registration_status, eligibility_scope_snapshot, academic_batch_id_snapshot)
    VALUES (gen_random_uuid(), p_event_id, v_caller_id, p_team_id, 'REGISTERED', v_event.audience, CASE WHEN v_event.audience = 'SPECIFIC_BATCHES' THEN (SELECT batch_id FROM user_academic_profiles WHERE user_id = v_caller_id) ELSE NULL END) RETURNING * INTO v_reg;
    RETURN json_build_object('registration_id', v_reg.id, 'status', 'REGISTERED');
  ELSE
    -- Team is WAITLISTED: joining member is added to the waitlisted team without consuming registered capacity
    INSERT INTO event_registrations (id, event_id, user_id, team_id, registration_status)
    VALUES (gen_random_uuid(), p_event_id, v_caller_id, p_team_id, 'WAITLISTED') RETURNING * INTO v_reg;
    RETURN json_build_object('registration_id', v_reg.id, 'status', 'WAITLISTED');
  END IF;
END;
$$;

--
-- Name: leave_team(uuid, uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.leave_team(p_event_id uuid, p_team_id uuid, p_user_id uuid) RETURNS uuid[]
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_caller_id UUID := current_user_id();
  v_team teams;
  v_event events;
  v_promoted UUID[] := ARRAY[]::UUID[];
BEGIN
  IF v_caller_id IS NULL THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  SELECT * INTO v_event FROM events WHERE id = p_event_id FOR UPDATE;
  IF NOT FOUND THEN 
    RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0024'; 
  END IF;

  IF v_event.is_locked = true OR now() >= v_event.end_time + interval '24 hours' THEN 
    RAISE EXCEPTION 'Event is locked' USING ERRCODE = 'U0030'; 
  END IF;

  SELECT * INTO v_team FROM teams WHERE id = p_team_id AND event_id = p_event_id AND deleted_at IS NULL FOR UPDATE;
  IF NOT FOUND THEN 
    RAISE EXCEPTION 'Team not found' USING ERRCODE = 'U0034'; 
  END IF;

  -- Authorization check:
  -- Caller must be:
  --   a) The member themselves departing voluntarily (v_caller_id = p_user_id)
  --   b) The team leader of this specific team (v_caller_id = v_team.leader_id)
  --   c) Platform Admin or Faculty Admin
  IF v_caller_id != p_user_id 
     AND v_team.leader_id != v_caller_id 
     AND NOT EXISTS (
       SELECT 1 FROM users WHERE id = v_caller_id AND global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
     ) THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  IF v_team.leader_id = p_user_id THEN
    -- Leader leaving dissolves the entire team
    IF v_team.status = 'REGISTERED' THEN
      UPDATE events SET registration_count = GREATEST(0, registration_count - 1) WHERE id = p_event_id;
    END IF;

    UPDATE teams SET status = 'CANCELLED', deleted_at = now() WHERE id = p_team_id;
    UPDATE event_registrations SET deleted_at = now(), registration_status = 'CANCELLED' WHERE team_id = p_team_id AND deleted_at IS NULL;
    
    INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, new_state)
    VALUES (v_caller_id, 'TEAM_CANCELLED_BY_LEADER', 'TEAM', p_team_id, jsonb_build_object('team_id', p_team_id));
    
    IF v_team.status = 'REGISTERED' THEN
      v_promoted := process_waitlist(p_event_id);
    END IF;

    RETURN v_promoted;
  END IF;

  UPDATE event_registrations SET deleted_at = now(), registration_status = 'CANCELLED' 
  WHERE team_id = p_team_id AND user_id = p_user_id AND deleted_at IS NULL;

  IF NOT FOUND THEN 
    RAISE EXCEPTION 'Member not found in team' USING ERRCODE = 'U0039'; 
  END IF;

  -- Audit log for leader-initiated member removal
  IF v_caller_id != p_user_id THEN
    INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, new_state)
    VALUES (v_caller_id, 'TEAM_MEMBER_REMOVED_BY_LEADER', 'TEAM', p_team_id, jsonb_build_object('team_id', p_team_id, 'user_id', p_user_id));
  END IF;

  -- A member leaving or being removed from a registered team does NOT release an event capacity slot,
  -- and does NOT demote a REGISTERED team to WAITLISTED. The team remains REGISTERED.
  RETURN v_promoted;
END;
$$;

--
-- Name: lock_event(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.lock_event(p_event_id uuid) RETURNS public.events
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public'
    AS $$
DECLARE
  v_event events;
  v_caller_id UUID := current_user_id();
BEGIN
  SELECT * INTO v_event FROM events WHERE id = p_event_id;
  
  IF NOT FOUND THEN
    RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0032';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM event_clubs ec
    WHERE ec.event_id = p_event_id
    AND ec.is_primary = true
    AND has_club_role(ec.club_id, v_caller_id, ARRAY['CLUB_ADMIN', 'CORE_MEMBER', 'FACULTY_MENTOR'])
  ) AND NOT EXISTS (
    SELECT 1 FROM users u WHERE u.id = v_caller_id AND u.global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  UPDATE events SET is_locked = true WHERE id = p_event_id AND is_locked = false RETURNING * INTO v_event;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'Race condition: Event is already locked' USING ERRCODE = 'U0046';
  END IF;

  INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, created_at)
  VALUES (v_caller_id, 'EVENT_LOCKED', 'event', p_event_id, jsonb_build_object('is_locked', false), jsonb_build_object('is_locked', true), now());

  RETURN v_event;
END;
$$;

--
-- Name: lookup_authorized_student(text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.lookup_authorized_student(p_normalized_email text) RETURNS TABLE(status public."DirectoryStatus")
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  RETURN QUERY
  SELECT a.status FROM authorized_students a WHERE a.normalized_email = p_normalized_email LIMIT 1;
END;
$$;

--
-- Name: lookup_public_student_clubs(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.lookup_public_student_clubs(p_user_id uuid) RETURNS TABLE(club_id uuid, club_name text, role text, banner_url text, status text, joined_at timestamp with time zone)
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT 
    cm.club_id,
    c.name AS club_name,
    cm.role::text,
    c.banner_url,
    c.status::text,
    cm.created_at AS joined_at
  FROM club_memberships cm
  JOIN clubs c ON c.id = cm.club_id
  WHERE cm.user_id = p_user_id
    AND cm.deleted_at IS NULL
    AND c.deleted_at IS NULL
    AND c.status = 'ACTIVE'
  ORDER BY cm.created_at ASC;
$$;

--
-- Name: lookup_public_student_profile_by_slug(text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.lookup_public_student_profile_by_slug(p_slug text) RETURNS TABLE(profile_id uuid, user_id uuid, slug text, headline text, bio text, skills text[], interests text[], external_links jsonb, section_visibility jsonb, directory_listed boolean, settings_version integer, created_at timestamp with time zone, updated_at timestamp with time zone, full_name text, avatar_url text, graduation_year integer, batch_id uuid, program_name text, program_code text, admission_year integer)
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
  SELECT 
    sp.id AS profile_id,
    sp.user_id,
    sp.slug,
    CASE 
      WHEN coalesce((sp.section_visibility->>'bio')::boolean, false) IS TRUE THEN sp.headline 
      ELSE NULL 
    END AS headline,
    CASE 
      WHEN coalesce((sp.section_visibility->>'bio')::boolean, false) IS TRUE THEN sp.bio 
      ELSE NULL 
    END AS bio,
    CASE 
      WHEN coalesce((sp.section_visibility->>'skills')::boolean, false) IS TRUE THEN sp.skills 
      ELSE ARRAY[]::TEXT[] 
    END AS skills,
    CASE 
      WHEN coalesce((sp.section_visibility->>'skills')::boolean, false) IS TRUE THEN sp.interests 
      ELSE ARRAY[]::TEXT[] 
    END AS interests,
    CASE 
      WHEN coalesce(coalesce((sp.section_visibility->>'links')::boolean, (sp.section_visibility->>'external_links')::boolean), false) IS TRUE THEN sp.external_links 
      ELSE '[]'::jsonb 
    END AS external_links,
    sp.section_visibility,
    sp.directory_listed,
    sp.settings_version,
    sp.created_at,
    sp.updated_at,
    CASE 
      WHEN coalesce(coalesce((sp.section_visibility->>'identity')::boolean, (sp.section_visibility->>'name')::boolean), true) IS TRUE THEN u.full_name 
      ELSE NULL 
    END AS full_name,
    CASE 
      WHEN (COALESCE((sp.section_visibility->>'avatar')::boolean, true) IS TRUE)
       AND (COALESCE((sp.section_visibility->>'avatar_url')::boolean, true) IS TRUE)
      THEN u.avatar_url 
      ELSE NULL 
    END AS avatar_url,
    CASE 
      WHEN coalesce((sp.section_visibility->>'academic')::boolean, true) IS TRUE THEN b.graduation_year 
      ELSE NULL 
    END AS graduation_year,
    ap.batch_id,
    CASE 
      WHEN coalesce((sp.section_visibility->>'academic')::boolean, true) IS TRUE THEN prog.name 
      ELSE NULL 
    END AS program_name,
    CASE 
      WHEN coalesce((sp.section_visibility->>'academic')::boolean, true) IS TRUE THEN prog.code 
      ELSE NULL 
    END AS program_code,
    CASE 
      WHEN coalesce((sp.section_visibility->>'academic')::boolean, true) IS TRUE THEN b.admission_year 
      ELSE NULL 
    END AS admission_year
  FROM student_profiles sp
  JOIN users u ON u.id = sp.user_id
  LEFT JOIN user_academic_profiles ap ON ap.user_id = sp.user_id
  LEFT JOIN academic_batches b ON b.id = ap.batch_id
  LEFT JOIN academic_programs prog ON prog.id = b.program_id
  WHERE sp.slug = p_slug
    AND u.deleted_at IS NULL
    AND u.global_role = 'STUDENT';
$$;

--
-- Name: lookup_refresh_token(text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.lookup_refresh_token(p_token_hash text) RETURNS TABLE(id uuid, user_id uuid, family_id uuid, expires_at timestamp with time zone, revoked_at timestamp with time zone)
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  RETURN QUERY
  SELECT r.id, r.user_id, r.family_id, r.expires_at, r.revoked_at
  FROM refresh_tokens r
  WHERE r.token_hash = p_token_hash
  FOR UPDATE LIMIT 1;
END;
$$;

--
-- Name: lookup_student_slug_redirect(text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.lookup_student_slug_redirect(p_slug text) RETURNS TABLE(canonical_slug text)
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $_$
BEGIN
  RETURN QUERY
  SELECT sp.slug AS canonical_slug
  FROM student_slug_history ssh
  JOIN student_profiles sp ON sp.user_id = ssh.user_id
  JOIN users u ON u.id = sp.user_id
  WHERE ssh.slug = p_slug
    AND sp.slug <> p_slug
    AND u.deleted_at IS NULL
    AND u.global_role = 'STUDENT'
    -- Only allow redirect if identity is visible and current slug is not an anonymous handle
    AND COALESCE(COALESCE((sp.section_visibility->>'identity')::boolean, (sp.section_visibility->>'name')::boolean), true) IS TRUE
    AND sp.slug !~ '^student-[a-f0-9]{6,12}(-[0-9]+)?$'
  LIMIT 1;
END;
$_$;

--
-- Name: attendance_records; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attendance_records (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    session_id uuid NOT NULL,
    user_id uuid NOT NULL,
    marked_by uuid,
    marked_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    method public."AttendanceMethod" NOT NULL,
    status public."AttendanceStatus" NOT NULL,
    audit_metadata jsonb DEFAULT '{}'::jsonb NOT NULL
);

ALTER TABLE ONLY public.attendance_records FORCE ROW LEVEL SECURITY;

--
-- Name: manual_mark_attendance(uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.manual_mark_attendance(p_session_id uuid, p_user_id uuid) RETURNS public.attendance_records
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
  SELECT public.manual_mark_attendance(p_session_id, p_user_id, 'PRESENT', NULL);
$$;

--
-- Name: manual_mark_attendance(uuid, uuid, text, text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.manual_mark_attendance(p_session_id uuid, p_user_id uuid, p_status text, p_reason text) RETURNS public.attendance_records
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_admin_id UUID;
  v_event_id UUID;
  v_event_state text;
  v_is_locked boolean;
  v_end_time timestamptz;
  v_is_effective_locked boolean;
  v_target_status "AttendanceStatus";
  v_new_record attendance_records;
  v_existing_record attendance_records;
BEGIN
  v_admin_id := current_user_id();
  IF v_admin_id IS NULL THEN
    RAISE EXCEPTION 'UNAUTHORIZED' USING ERRCODE = 'U0001';
  END IF;

  -- 1. Validate status argument
  IF p_status NOT IN ('PRESENT', 'ABSENT') THEN
    RAISE EXCEPTION 'INVALID_ATTENDANCE_STATUS' USING ERRCODE = 'U0004';
  END IF;
  v_target_status := p_status::"AttendanceStatus";

  -- 2. Authorization check: Platform Admin, Faculty Admin, or Primary Club Admin
  IF NOT EXISTS (
    SELECT 1 FROM users u WHERE u.id = v_admin_id AND u.global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) AND NOT EXISTS (
    SELECT 1 FROM attendance_sessions s
    JOIN event_clubs ec ON ec.event_id = s.event_id
    JOIN club_memberships cm ON ec.club_id = cm.club_id
    WHERE s.id = p_session_id
      AND ec.is_primary = true
      AND cm.user_id = v_admin_id
      AND cm.role = 'CLUB_ADMIN'
      AND cm.deleted_at IS NULL
  ) THEN
    RAISE EXCEPTION 'UNAUTHORIZED' USING ERRCODE = 'U0001';
  END IF;

  -- 3. Fetch session and event state
  SELECT e.id, e.state::text, e.is_locked, e.end_time
  INTO v_event_id, v_event_state, v_is_locked, v_end_time
  FROM attendance_sessions s
  JOIN events e ON s.event_id = e.id
  WHERE s.id = p_session_id AND s.deleted_at IS NULL AND e.deleted_at IS NULL;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'SESSION_CLOSED' USING ERRCODE = 'U0005';
  END IF;

  -- 4. Check event state and lock policies
  IF v_event_state = 'CANCELLED' THEN
    RAISE EXCEPTION 'EVENT_CANCELLED (EVENT_LOCKED)' USING ERRCODE = 'U0006';
  END IF;

  v_is_effective_locked := (
    v_is_locked = true 
    OR v_event_state IN ('COMPLETED', 'ARCHIVED') 
    OR now() >= v_end_time + interval '24 hours'
  );

  IF v_is_effective_locked THEN
    IF p_reason IS NULL OR trim(p_reason) = '' THEN
      RAISE EXCEPTION 'REASON_REQUIRED_FOR_LOCKED_EVENT' USING ERRCODE = 'U0006';
    END IF;
  ELSIF v_event_state != 'PUBLISHED' THEN
    RAISE EXCEPTION 'EVENT_LOCKED' USING ERRCODE = 'U0006';
  END IF;

  -- 5. Shared eligibility check (must be registered, not waitlisted/cancelled, not primary club admin participating)
  PERFORM check_attendance_eligibility(v_event_id, p_user_id);

  -- 6. Check existing attendance record
  SELECT * INTO v_existing_record
  FROM attendance_records
  WHERE session_id = p_session_id AND user_id = p_user_id;

  IF v_existing_record.id IS NOT NULL THEN
    -- Prevent silently overwriting EXCUSED dispute records
    IF v_existing_record.status = 'EXCUSED' AND v_target_status != 'EXCUSED' THEN
      RAISE EXCEPTION 'EXCUSED_STATUS_PROTECTED' USING ERRCODE = 'U0004';
    END IF;

    -- Idempotent check: if status is already target status, no state change
    IF v_existing_record.status = v_target_status THEN
      PERFORM set_config('app.attendance_is_new', 'false', true);
      RETURN v_existing_record;
    END IF;

    -- Update existing record to new status
    UPDATE attendance_records
    SET status = v_target_status,
        marked_by = v_admin_id,
        marked_at = now(),
        method = 'MANUAL',
        audit_metadata = COALESCE(audit_metadata, '{}'::jsonb) || jsonb_build_object(
          'method', 'MANUAL',
          'previous_status', v_existing_record.status,
          'reason', p_reason
        )
    WHERE id = v_existing_record.id
    RETURNING * INTO v_new_record;

    PERFORM set_config('app.attendance_is_new', 'false', true);

    -- Log update to audit_logs
    INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, created_at)
    VALUES (
      v_admin_id,
      'ATTENDANCE_MANUAL_UPDATE',
      'attendance_records',
      v_new_record.id,
      jsonb_build_object(
        'id', v_existing_record.id,
        'session_id', v_existing_record.session_id,
        'user_id', v_existing_record.user_id,
        'event_id', v_event_id,
        'status', v_existing_record.status,
        'method', v_existing_record.method,
        'marked_by', v_existing_record.marked_by,
        'marked_at', v_existing_record.marked_at
      ),
      jsonb_build_object(
        'id', v_new_record.id,
        'session_id', v_new_record.session_id,
        'user_id', v_new_record.user_id,
        'event_id', v_event_id,
        'status', v_new_record.status,
        'method', v_new_record.method,
        'marked_by', v_new_record.marked_by,
        'marked_at', v_new_record.marked_at,
        'reason', p_reason
      ),
      now()
    );

    RETURN v_new_record;
  ELSE
    -- Insert new record
    INSERT INTO attendance_records (
      id, session_id, user_id, marked_by, marked_at, method, status, audit_metadata
    ) VALUES (
      gen_random_uuid(),
      p_session_id,
      p_user_id,
      v_admin_id,
      now(),
      'MANUAL',
      v_target_status,
      jsonb_build_object('method', 'MANUAL', 'reason', p_reason)
    )
    RETURNING * INTO v_new_record;

    PERFORM set_config('app.attendance_is_new', 'true', true);

    -- Log creation to audit_logs
    INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, created_at)
    VALUES (
      v_admin_id,
      'ATTENDANCE_MANUAL_MARK',
      'attendance_records',
      v_new_record.id,
      NULL,
      jsonb_build_object(
        'id', v_new_record.id,
        'session_id', v_new_record.session_id,
        'user_id', v_new_record.user_id,
        'event_id', v_event_id,
        'status', v_new_record.status,
        'method', v_new_record.method,
        'marked_by', v_new_record.marked_by,
        'marked_at', v_new_record.marked_at,
        'reason', p_reason
      ),
      now()
    );

    RETURN v_new_record;
  END IF;
END;
$$;

--
-- Name: manual_promote_team(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.manual_promote_team(p_team_id uuid) RETURNS json
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_team RECORD;
  v_event RECORD;
  v_member_count INT;
  v_capacity_left INT;
BEGIN
  -- 1. Read team
  SELECT * INTO v_team FROM teams WHERE id = p_team_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'Team not found' USING ERRCODE = 'U0034';
  END IF;

  IF v_team.status != 'WAITLISTED' THEN
    RAISE EXCEPTION 'Team is not waitlisted' USING ERRCODE = 'U0050';
  END IF;

  -- 2. Lock event row
  SELECT * INTO v_event FROM events WHERE id = v_team.event_id FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0032';
  END IF;

  IF v_event.is_locked OR now() >= v_event.end_time + interval '24 hours' THEN
    RAISE EXCEPTION 'Event is locked' USING ERRCODE = 'U0030';
  END IF;

  -- 3. Check capacity
  SELECT count(*) INTO v_member_count
  FROM event_registrations 
  WHERE team_id = p_team_id AND deleted_at IS NULL;

  IF v_event.max_capacity IS NOT NULL THEN
    v_capacity_left := v_event.max_capacity - v_event.registration_count;
    IF v_member_count > v_capacity_left THEN
      RAISE EXCEPTION 'Event capacity is full' USING ERRCODE = 'U0022';
    END IF;
  END IF;

  -- 4. Promote team
  UPDATE teams SET status = 'REGISTERED' WHERE id = p_team_id;

  -- 5. Promote registrations & Snapshot
  UPDATE event_registrations
  SET 
    registration_status = 'REGISTERED',
    eligibility_scope_snapshot = v_event.audience,
    academic_batch_id_snapshot = CASE WHEN v_event.audience = 'SPECIFIC_BATCHES' THEN (SELECT batch_id FROM user_academic_profiles WHERE user_id = event_registrations.user_id) ELSE NULL END 
  WHERE team_id = p_team_id AND deleted_at IS NULL;

  -- 6. Update event capacity
  UPDATE events 
  SET registration_count = registration_count + v_member_count 
  WHERE id = v_event.id;

  RETURN json_build_object('success', true, 'promoted_member_count', v_member_count);
END;
$$;

--
-- Name: mark_attendance(uuid, text, double precision, double precision, text, text, double precision, boolean, text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.mark_attendance(p_session_id uuid, p_totp_token text, p_latitude double precision, p_longitude double precision, p_device_id text, p_device_os text, p_gps_accuracy double precision, p_mock_location_detected boolean, p_app_version text) RETURNS public.attendance_records
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_user_id UUID;
  v_event_id UUID;
  v_session_open_at TIMESTAMPTZ;
  v_session_close_at TIMESTAMPTZ;
  v_geofence_radius FLOAT;
  v_venue_latitude FLOAT;
  v_venue_longitude FLOAT;
  v_event_state text;
  v_is_locked BOOLEAN;
  v_event_end_time TIMESTAMPTZ;
  v_existing_record attendance_records;
  v_collision_detected BOOLEAN := false;
  v_colliding_user_id UUID;
  v_new_record attendance_records;
  v_audit_metadata JSONB;
BEGIN
  v_user_id := current_user_id();
  IF v_user_id IS NULL THEN
    RAISE EXCEPTION 'UNAUTHORIZED' USING ERRCODE = 'U0001';
  END IF;

  SELECT
    s.event_id, s.open_at, s.close_at, s.geofence_radius, s.venue_latitude, s.venue_longitude,
    e.state, e.is_locked, e.end_time
  INTO
    v_event_id, v_session_open_at, v_session_close_at, v_geofence_radius, v_venue_latitude, v_venue_longitude,
    v_event_state, v_is_locked, v_event_end_time
  FROM attendance_sessions s
  JOIN events e ON s.event_id = e.id
  WHERE s.id = p_session_id AND s.deleted_at IS NULL AND e.deleted_at IS NULL;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'SESSION_CLOSED' USING ERRCODE = 'U0005';
  END IF;

  IF now() < v_session_open_at OR now() > v_session_close_at THEN
    RAISE EXCEPTION 'SESSION_CLOSED' USING ERRCODE = 'U0005';
  END IF;

  IF v_event_state != 'PUBLISHED' OR v_is_locked OR now() >= v_event_end_time + interval '24 hours' THEN
    RAISE EXCEPTION 'EVENT_LOCKED' USING ERRCODE = 'U0006';
  END IF;

  -- GEOLOCATION INTEGRITY HARDENING --
  IF p_latitude IS NULL OR p_longitude IS NULL THEN
    RAISE EXCEPTION 'LOCATION_UNAVAILABLE' USING ERRCODE = 'U0009';
  END IF;

  IF (p_latitude >= -90 AND p_latitude <= 90 AND p_longitude >= -180 AND p_longitude <= 180) IS NOT TRUE THEN
    RAISE EXCEPTION 'INVALID_LOCATION' USING ERRCODE = 'U0010';
  END IF;

  IF p_gps_accuracy IS NULL OR (p_gps_accuracy >= 0 AND p_gps_accuracy <= 100) IS NOT TRUE THEN
    RAISE EXCEPTION 'LOCATION_UNRELIABLE' USING ERRCODE = 'U0011';
  END IF;

  IF p_mock_location_detected = true THEN
    RAISE EXCEPTION 'MOCK_LOCATION_REJECTED' USING ERRCODE = 'U0008';
  END IF;

  IF v_venue_latitude IS NOT NULL AND v_venue_longitude IS NOT NULL THEN
    IF NOT ST_DWithin(ST_SetSRID(ST_MakePoint(v_venue_longitude, v_venue_latitude), 4326)::geography, ST_SetSRID(ST_MakePoint(p_longitude, p_latitude), 4326)::geography, v_geofence_radius) THEN
      RAISE EXCEPTION 'OUTSIDE_GEOFENCE' USING ERRCODE = 'U0007';
    END IF;
  END IF;

  PERFORM check_attendance_eligibility(v_event_id, v_user_id);

  PERFORM pg_advisory_xact_lock(hashtext(p_session_id::text), hashtext(p_device_id));

  SELECT user_id INTO v_colliding_user_id
  FROM attendance_records
  WHERE session_id = p_session_id
    AND audit_metadata->>'device_id' = p_device_id
    AND user_id != v_user_id
  LIMIT 1;

  IF FOUND THEN
    v_collision_detected := true;

    INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, new_state, ip_address, created_at)
    VALUES (
      v_user_id,
      'ATTENDANCE_DEVICE_COLLISION',
      'attendance_session',
      p_session_id,
      jsonb_build_object(
        'flagged_user_id', v_user_id,
        'colliding_user_id', v_colliding_user_id,
        'device_id', p_device_id
      ),
      NULL,
      now()
    );
  END IF;

  v_audit_metadata := jsonb_build_object(
    'device_id', p_device_id,
    'device_os', p_device_os,
    'gps_accuracy', p_gps_accuracy,
    'mock_location_detected', p_mock_location_detected,
    'app_version', p_app_version
  );

  IF v_collision_detected THEN
    v_audit_metadata := jsonb_set(v_audit_metadata, '{device_collision_detected}', 'true'::jsonb);
  END IF;

  INSERT INTO attendance_records (
    session_id, user_id, marked_by, marked_at, method, status, audit_metadata
  ) VALUES (
    p_session_id, v_user_id, NULL, now(), 'QR', 'PRESENT', v_audit_metadata
  )
  ON CONFLICT (session_id, user_id) DO NOTHING
  RETURNING * INTO v_new_record;

  IF FOUND THEN
    PERFORM set_config('app.attendance_is_new', 'true', true);

    RETURN v_new_record;
  ELSE
    PERFORM set_config('app.attendance_is_new', 'false', true);

    SELECT * INTO v_existing_record
    FROM attendance_records
    WHERE session_id = p_session_id AND user_id = v_user_id;

    RETURN v_existing_record;
  END IF;
END;
$$;

--
-- Name: mark_attendance_v5(uuid, text, double precision, double precision, text, text, double precision, boolean, text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.mark_attendance_v5(p_session_id uuid, p_totp_token text, p_latitude double precision, p_longitude double precision, p_device_id text, p_device_os text, p_gps_accuracy double precision, p_mock_location_detected boolean, p_app_version text) RETURNS public.attendance_records
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_user_id UUID;
  v_event_id UUID;
  v_session_open_at TIMESTAMPTZ;
  v_session_close_at TIMESTAMPTZ;
  v_geofence_radius FLOAT;
  v_venue_latitude FLOAT;
  v_venue_longitude FLOAT;
  v_event_state text;
  v_is_locked BOOLEAN;
  v_event_end_time TIMESTAMPTZ;
  v_existing_record attendance_records;
  v_collision_detected BOOLEAN := false;
  v_colliding_user_id UUID;
  v_new_record attendance_records;
  v_audit_metadata JSONB;
BEGIN
  v_user_id := current_user_id();
  IF v_user_id IS NULL THEN
    RAISE EXCEPTION 'UNAUTHORIZED' USING ERRCODE = 'U0001';
  END IF;

  SELECT
    s.event_id, s.open_at, s.close_at, s.geofence_radius, s.venue_latitude, s.venue_longitude,
    e.state, e.is_locked, e.end_time
  INTO
    v_event_id, v_session_open_at, v_session_close_at, v_geofence_radius, v_venue_latitude, v_venue_longitude,
    v_event_state, v_is_locked, v_event_end_time
  FROM attendance_sessions s
  JOIN events e ON s.event_id = e.id
  WHERE s.id = p_session_id AND s.deleted_at IS NULL AND e.deleted_at IS NULL;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'SESSION_CLOSED' USING ERRCODE = 'U0005';
  END IF;

  IF now() < v_session_open_at OR now() > v_session_close_at THEN
    RAISE EXCEPTION 'SESSION_CLOSED' USING ERRCODE = 'U0005';
  END IF;

  IF v_event_state != 'PUBLISHED' OR v_is_locked OR now() >= v_event_end_time + interval '24 hours' THEN
    RAISE EXCEPTION 'EVENT_LOCKED' USING ERRCODE = 'U0006';
  END IF;

  -- GEOLOCATION INTEGRITY HARDENING --
  IF p_latitude IS NULL OR p_longitude IS NULL THEN
    RAISE EXCEPTION 'LOCATION_UNAVAILABLE' USING ERRCODE = 'U0009';
  END IF;

  IF (p_latitude >= -90 AND p_latitude <= 90 AND p_longitude >= -180 AND p_longitude <= 180) IS NOT TRUE THEN
    RAISE EXCEPTION 'INVALID_LOCATION' USING ERRCODE = 'U0010';
  END IF;

  IF p_gps_accuracy IS NULL OR (p_gps_accuracy >= 0 AND p_gps_accuracy <= 100) IS NOT TRUE THEN
    RAISE EXCEPTION 'LOCATION_UNRELIABLE' USING ERRCODE = 'U0011';
  END IF;

  IF p_mock_location_detected = true THEN
    RAISE EXCEPTION 'MOCK_LOCATION_REJECTED' USING ERRCODE = 'U0008';
  END IF;

  IF v_venue_latitude IS NOT NULL AND v_venue_longitude IS NOT NULL THEN
    IF NOT ST_DWithin(ST_SetSRID(ST_MakePoint(v_venue_longitude, v_venue_latitude), 4326)::geography, ST_SetSRID(ST_MakePoint(p_longitude, p_latitude), 4326)::geography, v_geofence_radius) THEN
      RAISE EXCEPTION 'OUTSIDE_GEOFENCE' USING ERRCODE = 'U0007';
    END IF;
  END IF;

  PERFORM check_attendance_eligibility(v_event_id, v_user_id);

  PERFORM pg_advisory_xact_lock(hashtext(p_session_id::text), hashtext(p_device_id));

  SELECT user_id INTO v_colliding_user_id
  FROM attendance_records
  WHERE session_id = p_session_id
    AND audit_metadata->>'device_id' = p_device_id
    AND user_id != v_user_id
  LIMIT 1;

  IF FOUND THEN
    v_collision_detected := true;

    INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, new_state, ip_address, created_at)
    VALUES (
      v_user_id,
      'ATTENDANCE_DEVICE_COLLISION',
      'attendance_session',
      p_session_id,
      jsonb_build_object(
        'flagged_user_id', v_user_id,
        'colliding_user_id', v_colliding_user_id,
        'device_id', p_device_id
      ),
      NULL,
      now()
    );
  END IF;

  v_audit_metadata := jsonb_build_object(
    'device_id', p_device_id,
    'device_os', p_device_os,
    'gps_accuracy', p_gps_accuracy,
    'mock_location_detected', p_mock_location_detected,
    'app_version', p_app_version
  );

  IF v_collision_detected THEN
    v_audit_metadata := jsonb_set(v_audit_metadata, '{device_collision_detected}', 'true'::jsonb);
  END IF;

  INSERT INTO attendance_records (
    session_id, user_id, marked_by, marked_at, method, status, audit_metadata
  ) VALUES (
    p_session_id, v_user_id, NULL, now(), 'QR', 'PRESENT', v_audit_metadata
  )
  ON CONFLICT (session_id, user_id) DO NOTHING
  RETURNING * INTO v_new_record;

  IF FOUND THEN
    PERFORM set_config('app.attendance_is_new', 'true', true);

    RETURN v_new_record;
  ELSE
    PERFORM set_config('app.attendance_is_new', 'false', true);

    SELECT * INTO v_existing_record
    FROM attendance_records
    WHERE session_id = p_session_id AND user_id = v_user_id;

    RETURN v_existing_record;
  END IF;
END;
$$;

--
-- Name: notify_rate_limit_changed(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.notify_rate_limit_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  PERFORM pg_notify('rate_limit_changed', '{}');
  RETURN NEW;
END;
$$;

--
-- Name: on_user_student_provision(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.on_user_student_provision() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
BEGIN
  IF NEW.global_role = 'STUDENT' AND NEW.deleted_at IS NULL THEN
    PERFORM provision_student_profile(NEW.id);
  END IF;
  RETURN NEW;
END;
$$;

--
-- Name: prevent_global_role_escalation(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.prevent_global_role_escalation() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  IF NEW.global_role IS DISTINCT FROM OLD.global_role THEN
    IF session_user = 'nst_app' THEN
      IF current_setting('app.user_id', true) IS NULL OR current_setting('app.user_id', true) = '' THEN
        RAISE EXCEPTION 'Unauthorized: global_role mutation requires app.user_id context';
      END IF;
      
      IF (SELECT global_role FROM users WHERE id = current_setting('app.user_id', true)::uuid) != 'PLATFORM_ADMIN' THEN
        RAISE EXCEPTION 'Unauthorized: only PLATFORM_ADMIN can mutate global roles.';
      END IF;
    END IF;
  END IF;
  
  RETURN NEW;
END;
$$;

--
-- Name: process_waitlist(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.process_waitlist(p_event_id uuid) RETURNS uuid[]
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_promoted_ids UUID[] := ARRAY[]::UUID[];
  v_team RECORD;
  v_individual RECORD;
  v_member_ids UUID[];
  v_capacity_left INT;
  v_event events;
  v_active_participants INT;
  v_team_size INT;
BEGIN
  -- Re-read event capacity to ensure we don't violate bounds
  SELECT * INTO v_event FROM events WHERE id = p_event_id FOR UPDATE;
  IF NOT FOUND OR v_event.deleted_at IS NOT NULL OR v_event.state != 'PUBLISHED' OR v_event.registration_mode = 'NOT_REQUIRED' THEN
    RETURN ARRAY[]::UUID[];
  END IF;

  IF v_event.registration_type = 'INDIVIDUAL' THEN
    LOOP
      -- Calculate capacity left
      IF v_event.max_capacity IS NULL THEN
        v_capacity_left := 999999;
      ELSE
        v_capacity_left := v_event.max_capacity - v_event.registration_count;
      END IF;

      IF v_capacity_left <= 0 THEN
        EXIT;
      END IF;

      -- Find the oldest waitlisted individual
      SELECT er.id, er.user_id
      INTO v_individual
      FROM event_registrations er
      WHERE er.event_id = p_event_id 
        AND er.registration_status = 'WAITLISTED'
        AND er.deleted_at IS NULL
        AND er.team_id IS NULL
      ORDER BY er.registered_at ASC, er.id ASC
      LIMIT 1
      FOR UPDATE SKIP LOCKED;

      IF NOT FOUND THEN
        EXIT;
      END IF;

      -- Promote the individual
      UPDATE event_registrations 
      SET 
        registration_status = 'REGISTERED', 
        eligibility_scope_snapshot = v_event.audience, 
        academic_batch_id_snapshot = CASE WHEN v_event.audience = 'SPECIFIC_BATCHES' THEN (SELECT batch_id FROM user_academic_profiles WHERE user_id = event_registrations.user_id) ELSE NULL END 
      WHERE id = v_individual.id;
      
      v_promoted_ids := array_append(v_promoted_ids, v_individual.user_id);
      
      -- Update event registration count locally
      v_event.registration_count := v_event.registration_count + 1;
      UPDATE events SET registration_count = v_event.registration_count WHERE id = p_event_id;
    END LOOP;

  ELSIF v_event.registration_type = 'TEAM' THEN
    LOOP
      -- Calculate capacity left (1 team = 1 slot)
      IF v_event.max_capacity IS NULL THEN
        v_capacity_left := 999999;
      ELSE
        v_capacity_left := v_event.max_capacity - v_event.registration_count;
      END IF;

      IF v_capacity_left <= 0 THEN
        EXIT;
      END IF;

      -- Find the oldest waitlisted team
      SELECT t.id
      INTO v_team
      FROM teams t
      WHERE t.event_id = p_event_id 
        AND t.status = 'WAITLISTED'
        AND t.deleted_at IS NULL
      ORDER BY (
          SELECT min(er.registered_at) FROM event_registrations er 
          WHERE er.team_id = t.id AND er.deleted_at IS NULL
      ) ASC, t.id ASC
      LIMIT 1
      FOR UPDATE SKIP LOCKED;

      IF NOT FOUND THEN
        EXIT;
      END IF;

      -- ENFORCE: Check max_participants limit before promoting waitlisted team
      IF v_event.max_participants IS NOT NULL THEN
        SELECT count(*) INTO v_active_participants
        FROM event_registrations
        WHERE event_id = p_event_id
          AND deleted_at IS NULL
          AND registration_status = 'REGISTERED';

        SELECT count(*) INTO v_team_size
        FROM event_registrations
        WHERE team_id = v_team.id AND deleted_at IS NULL;

        IF (v_active_participants + v_team_size) > v_event.max_participants THEN
          -- Promoting this team would exceed the max_participants cap; stop promoting (strict FIFO, head-of-line blocking)
          EXIT;
        END IF;
      END IF;

      -- Promote the team (1 team consumes 1 capacity slot)
      UPDATE teams SET status = 'REGISTERED' WHERE id = v_team.id;
      
      UPDATE event_registrations 
      SET 
        registration_status = 'REGISTERED', 
        eligibility_scope_snapshot = v_event.audience, 
        academic_batch_id_snapshot = CASE WHEN v_event.audience = 'SPECIFIC_BATCHES' THEN (SELECT batch_id FROM user_academic_profiles WHERE user_id = event_registrations.user_id) ELSE NULL END 
      WHERE team_id = v_team.id AND deleted_at IS NULL;
      
      -- Add team members to promoted list
      SELECT array_agg(user_id) INTO v_member_ids
      FROM event_registrations 
      WHERE team_id = v_team.id AND deleted_at IS NULL;
      
      v_promoted_ids := array_cat(v_promoted_ids, v_member_ids);
      
      -- Update event registration count by +1 team slot
      v_event.registration_count := v_event.registration_count + 1;
      UPDATE events SET registration_count = v_event.registration_count WHERE id = p_event_id;
    END LOOP;
  END IF;
  
  RETURN v_promoted_ids;
END;
$$;

--
-- Name: provision_student_profile(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.provision_student_profile(p_user_id uuid) RETURNS void
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
DECLARE
  v_user users%ROWTYPE;
  v_base_slug TEXT;
  v_slug TEXT;
  v_counter INT;
BEGIN
  SELECT * INTO v_user FROM users WHERE id = p_user_id AND deleted_at IS NULL;
  IF NOT FOUND OR v_user.global_role <> 'STUDENT' THEN
    RETURN;
  END IF;

  IF EXISTS (SELECT 1 FROM student_profiles WHERE user_id = p_user_id) THEN
    RETURN;
  END IF;

  v_base_slug := lower(regexp_replace(coalesce(nullif(trim(v_user.full_name), ''), split_part(v_user.email, '@', 1)), '[^a-zA-Z0-9]+', '-', 'g'));
  v_base_slug := trim(both '-' from v_base_slug);
  IF length(v_base_slug) < 3 THEN
    v_base_slug := 'student-' || substr(replace(v_user.id::text, '-', ''), 1, 8);
  END IF;

  IF v_base_slug IN ('admin', 'api', 'dashboard', 'settings', 'profile', 'students', 'projects', 'events', 'clubs', 'auth', 'login', 'register', 'public', 'my') THEN
    v_base_slug := 'student-' || v_base_slug;
  END IF;

  v_slug := v_base_slug;
  v_counter := 1;

  WHILE EXISTS (SELECT 1 FROM student_profiles WHERE slug = v_slug) 
     OR EXISTS (SELECT 1 FROM student_slug_history WHERE slug = v_slug) LOOP
    v_slug := v_base_slug || '-' || v_counter;
    v_counter := v_counter + 1;
  END LOOP;

  INSERT INTO student_profiles (
    user_id,
    slug,
    headline,
    bio,
    skills,
    interests,
    external_links,
    section_visibility,
    directory_listed
  )
  VALUES (
    v_user.id,
    v_slug,
    NULL,
    NULL,
    ARRAY[]::TEXT[],
    ARRAY[]::TEXT[],
    '[]'::jsonb,
    '{"identity":true,"avatar":true,"academic":true,"bio":false,"skills":false,"links":false,"projects":false,"achievements":false,"clubs":false}'::jsonb,
    true
  )
  ON CONFLICT (user_id) DO NOTHING;
END;
$$;

--
-- Name: register_event(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.register_event(p_event_id uuid) RETURNS json
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_user_id UUID := current_user_id();
  v_event events;
  v_reg event_registrations;
BEGIN
  IF v_user_id IS NULL THEN RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001'; END IF;

  -- Lock the event row exclusively
  SELECT * INTO v_event FROM events WHERE id = p_event_id FOR UPDATE;
  IF NOT FOUND OR v_event.deleted_at IS NOT NULL THEN 
    RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0032'; 
  END IF;
  
  IF v_event.state != 'PUBLISHED' THEN 
    RAISE EXCEPTION 'Event not published' USING ERRCODE = 'U0033'; 
  END IF;

  IF v_event.registration_mode = 'NOT_REQUIRED' THEN
    RAISE EXCEPTION 'Registration is not required for this event' USING ERRCODE = 'U0056';
  END IF;

  IF v_event.registration_type = 'TEAM' THEN 
    RAISE EXCEPTION 'Individual registration is not permitted for team events' USING ERRCODE = 'U0035'; 
  END IF;

  -- ENFORCE: Cannot register for permanently or temporarily locked events
  IF v_event.is_locked OR now() >= v_event.end_time + interval '24 hours' THEN 
    RAISE EXCEPTION 'EVENT_LOCKED' USING ERRCODE = 'U0006'; 
  END IF;

  -- ENFORCE: Registration window must be configured and open (now >= registration_start_time AND now < registration_end_time)
  IF v_event.registration_start_time IS NULL OR v_event.registration_end_time IS NULL THEN
    RAISE EXCEPTION 'Registration is closed for this event' USING ERRCODE = 'U0056';
  END IF;
  IF now() < v_event.registration_start_time THEN
    RAISE EXCEPTION 'Registration has not opened yet' USING ERRCODE = 'U0056';
  END IF;
  IF now() >= v_event.registration_end_time THEN
    RAISE EXCEPTION 'Registration is closed for this event' USING ERRCODE = 'U0056';
  END IF;

  -- Registration Eligibility
  IF v_event.audience = 'SPECIFIC_BATCHES' THEN
    IF NOT EXISTS (
      SELECT 1 FROM user_academic_profiles uap
      JOIN event_audience_batches eab ON eab.batch_id = uap.batch_id
      WHERE uap.user_id = v_user_id AND eab.event_id = p_event_id
    ) THEN
      RAISE EXCEPTION 'ACADEMICALLY_INELIGIBLE' USING ERRCODE = 'U0031';
    END IF;
  END IF;

  -- Check existing active registration
  IF EXISTS (
    SELECT 1 FROM event_registrations
    WHERE event_id = p_event_id AND user_id = v_user_id AND deleted_at IS NULL
  ) THEN
    RAISE EXCEPTION 'ALREADY_REGISTERED' USING ERRCODE = 'U0034';
  END IF;

  -- Capacity check and atomic insert
  IF v_event.max_capacity IS NOT NULL AND v_event.registration_count >= v_event.max_capacity THEN
    -- Insert into waitlist
    INSERT INTO event_registrations (id, event_id, user_id, registration_status)
    VALUES (gen_random_uuid(), p_event_id, v_user_id, 'WAITLISTED')
    RETURNING * INTO v_reg;

    RETURN json_build_object('registration_id', v_reg.id, 'status', 'WAITLISTED');
  ELSE
    -- Increment registration_count and insert REGISTERED
    UPDATE events SET registration_count = registration_count + 1 WHERE id = p_event_id;

    INSERT INTO event_registrations (id, event_id, user_id, registration_status)
    VALUES (gen_random_uuid(), p_event_id, v_user_id, 'REGISTERED')
    RETURNING * INTO v_reg;

    RETURN json_build_object('registration_id', v_reg.id, 'status', 'REGISTERED');
  END IF;
END;
$$;

--
-- Name: reject_event(uuid, text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.reject_event(p_event_id uuid, p_reason text) RETURNS public.events
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public'
    AS $$
DECLARE
  v_event events;
  v_caller_id UUID := current_user_id();
  v_is_global_admin BOOLEAN;
  v_is_mentor BOOLEAN;
BEGIN
  SELECT * INTO v_event FROM events WHERE id = p_event_id;
  
  IF NOT FOUND THEN
    RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0032';
  END IF;

  IF v_event.state != 'PENDING_APPROVAL' THEN
    RAISE EXCEPTION 'Event must be in PENDING_APPROVAL state' USING ERRCODE = 'U0044';
  END IF;

  SELECT EXISTS (
    SELECT 1 FROM users u WHERE u.id = v_caller_id AND u.global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) INTO v_is_global_admin;

  SELECT EXISTS (
    SELECT 1 FROM event_clubs ec
    WHERE ec.event_id = p_event_id
    AND ec.is_primary = true
    AND has_club_role(ec.club_id, v_caller_id, ARRAY['FACULTY_MENTOR'])
  ) INTO v_is_mentor;

  IF NOT v_is_global_admin AND NOT v_is_mentor THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  UPDATE events SET state = 'DRAFT' WHERE id = p_event_id AND state = 'PENDING_APPROVAL' RETURNING * INTO v_event;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'Race condition: Event state changed during transaction' USING ERRCODE = 'U0045';
  END IF;

  INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, created_at)
  VALUES (v_caller_id, 'EVENT_REJECTED', 'event', p_event_id, jsonb_build_object('state', 'PENDING_APPROVAL'), jsonb_build_object('state', 'DRAFT', 'rejection_reason', p_reason), now());

  RETURN v_event;
END;
$$;

--
-- Name: attendance_disputes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attendance_disputes (
    id uuid NOT NULL,
    attendance_record_id uuid,
    session_id uuid NOT NULL,
    event_id uuid NOT NULL,
    user_id uuid NOT NULL,
    reason text NOT NULL,
    evidence_urls text[],
    status public."DisputeStatus" DEFAULT 'PENDING'::public."DisputeStatus" NOT NULL,
    dispute_window_expires_at timestamp with time zone NOT NULL,
    submitted_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    reviewed_at timestamp with time zone,
    reviewed_by uuid,
    review_notes text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

ALTER TABLE ONLY public.attendance_disputes FORCE ROW LEVEL SECURITY;

--
-- Name: resolve_attendance_dispute(uuid, text, text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.resolve_attendance_dispute(p_dispute_id uuid, p_resolution text, p_review_notes text) RETURNS public.attendance_disputes
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_dispute attendance_disputes;
  v_actor_id UUID;
  v_previous_state JSONB;
BEGIN
  v_actor_id := current_user_id();
  IF v_actor_id IS NULL THEN
    RAISE EXCEPTION 'UNAUTHORIZED' USING ERRCODE = 'U0001';
  END IF;

  SELECT * INTO v_dispute FROM attendance_disputes WHERE id = p_dispute_id FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'DISPUTE_NOT_FOUND' USING ERRCODE = 'U0051';
  END IF;

  v_previous_state := row_to_json(v_dispute)::jsonb;

  IF v_dispute.status != 'PENDING' THEN
    RAISE EXCEPTION 'DISPUTE_ALREADY_RESOLVED' USING ERRCODE = 'U0052';
  END IF;

  IF p_resolution NOT IN ('APPROVED', 'REJECTED') THEN
    RAISE EXCEPTION 'INVALID_RESOLUTION' USING ERRCODE = 'U0053';
  END IF;

  -- BOLA FIX: Normal student cannot resolve their own dispute
  IF v_actor_id = v_dispute.user_id THEN
    RAISE EXCEPTION 'UNAUTHORIZED' USING ERRCODE = 'U0001';
  END IF;

  -- BOLA FIX: Verify actor has administrative rights for this event
  IF NOT EXISTS (
    SELECT 1 FROM users u WHERE u.id = v_actor_id AND u.global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) AND NOT EXISTS (
    SELECT 1 FROM event_clubs ec
    JOIN club_memberships cm ON ec.club_id = cm.club_id
    WHERE ec.event_id = v_dispute.event_id
      AND cm.user_id = v_actor_id
      AND cm.role IN ('CLUB_ADMIN', 'FACULTY_MENTOR')
      AND cm.deleted_at IS NULL
  ) THEN
    RAISE EXCEPTION 'UNAUTHORIZED' USING ERRCODE = 'U0001';
  END IF;

  UPDATE attendance_disputes
  SET status = p_resolution::"DisputeStatus",
      reviewed_by = v_actor_id,
      reviewed_at = now(),
      review_notes = p_review_notes
  WHERE id = p_dispute_id
  RETURNING * INTO v_dispute;

  -- Explicit Audit Log for Dispute Entity
  INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, created_at)
  VALUES (
    v_actor_id, 'RESOLVE_DISPUTE', 'attendance_disputes', v_dispute.id, v_previous_state, row_to_json(v_dispute)::jsonb, now()
  );

  IF p_resolution = 'APPROVED' THEN
    INSERT INTO attendance_records (
      session_id, user_id, marked_by, marked_at, method, status, audit_metadata
    ) VALUES (
      v_dispute.session_id, v_dispute.user_id, v_actor_id, now(), 'SYSTEM', 'EXCUSED', '{"dispute_resolved": true}'::jsonb
    )
    ON CONFLICT (session_id, user_id) DO UPDATE
    SET status = 'EXCUSED',
        marked_by = v_actor_id,
        marked_at = now(),
        audit_metadata = attendance_records.audit_metadata || '{"dispute_resolved": true}'::jsonb;
    -- Note: 0 Points awarded by design.
  END IF;

  RETURN v_dispute;
END;
$$;

--
-- Name: review_flagged_attendance(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.review_flagged_attendance(p_attendance_id uuid) RETURNS public.attendance_records
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_record attendance_records;
  v_event_id UUID;
  v_club_admin_authorized BOOLEAN;
  v_global_authorized BOOLEAN;
  v_actor_id UUID;
BEGIN
  v_actor_id := current_user_id();
  IF v_actor_id IS NULL THEN
    RAISE EXCEPTION 'UNAUTHORIZED';
  END IF;

  -- 1. Get Attendance Record
  SELECT *
  INTO v_record
  FROM attendance_records
  WHERE id = p_attendance_id;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'ATTENDANCE_NOT_FOUND';
  END IF;

  SELECT event_id INTO v_event_id
  FROM attendance_sessions
  WHERE id = v_record.session_id;

  -- 2. Verify Authorization
  -- Check Global Admin
  SELECT EXISTS (
    SELECT 1 FROM users WHERE id = v_actor_id AND global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) INTO v_global_authorized;

  -- Check Club Role (CLUB_ADMIN, CORE_MEMBER, FACULTY_MENTOR)
  SELECT EXISTS (
    SELECT 1 FROM event_clubs ec
    WHERE ec.event_id = v_event_id
      AND has_club_role(ec.club_id, v_actor_id, ARRAY['CLUB_ADMIN', 'CORE_MEMBER', 'FACULTY_MENTOR'])
  ) INTO v_club_admin_authorized;

  IF NOT v_global_authorized AND NOT v_club_admin_authorized THEN
    RAISE EXCEPTION 'UNAUTHORIZED_REVIEWER';
  END IF;

  -- 3. Verify Flag State
  IF NOT (v_record.audit_metadata ? 'device_collision_detected' AND (v_record.audit_metadata->>'device_collision_detected')::boolean = true) THEN
    RAISE EXCEPTION 'ATTENDANCE_NOT_FLAGGED';
  END IF;

  -- 4. Clear the flag and update
  UPDATE attendance_records
  SET audit_metadata = audit_metadata - 'device_collision_detected'
  WHERE id = p_attendance_id
  RETURNING * INTO v_record;

  -- 5. Audit Log
  INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, new_state, ip_address, created_at)
  VALUES (
    v_actor_id,
    'ATTENDANCE_REVIEWED',
    'attendance_record',
    p_attendance_id,
    jsonb_build_object('reviewed_by', v_actor_id, 'previous_flag', 'device_collision'),
    NULL,
    now()
  );

  RETURN v_record;
END;
$$;

--
-- Name: revoke_refresh_token_by_hash(text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.revoke_refresh_token_by_hash(p_token_hash text) RETURNS void
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  UPDATE refresh_tokens
  SET revoked_at = now()
  WHERE token_hash = p_token_hash AND revoked_at IS NULL;
END;
$$;

--
-- Name: revoke_refresh_token_family(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.revoke_refresh_token_family(p_family_id uuid) RETURNS void
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
BEGIN
  UPDATE refresh_tokens
  SET revoked_at = now()
  WHERE family_id = p_family_id AND revoked_at IS NULL;
END;
$$;

--
-- Name: rotate_student_to_anonymous_slug(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.rotate_student_to_anonymous_slug(p_user_id uuid) RETURNS text
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $_$
DECLARE
  v_current_slug text;
  v_short text;
  v_base text;
  v_candidate text;
  v_counter int := 1;
BEGIN
  -- Strict caller authorization check:
  -- 1. Anonymous callers (no active session) cannot invoke slug rotation
  IF current_user_id() IS NULL THEN
    RAISE EXCEPTION 'Access denied: anonymous caller cannot rotate student profile' USING ERRCODE = '42501';
  END IF;

  -- 2. Authenticated users can only rotate their own profile unless PLATFORM_ADMIN or FACULTY_ADMIN
  IF current_user_id() <> p_user_id THEN
    IF current_user_global_role() NOT IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN') THEN
      RAISE EXCEPTION 'Access denied: cannot rotate another student profile' USING ERRCODE = '42501';
    END IF;
  END IF;

  -- Row lock prevents concurrent race conditions on the same profile
  SELECT slug INTO v_current_slug
  FROM student_profiles
  WHERE user_id = p_user_id
  FOR UPDATE;

  IF v_current_slug IS NULL THEN
    RETURN NULL;
  END IF;

  -- If already anonymous, return existing without re-rotating
  IF v_current_slug ~ '^student-[a-f0-9]{6,12}(-[0-9]+)?$' THEN
    RETURN v_current_slug;
  END IF;

  -- Record current name-derived slug in history
  INSERT INTO student_slug_history (user_id, slug)
  VALUES (p_user_id, v_current_slug)
  ON CONFLICT (slug) DO NOTHING;

  v_short := substr(replace(p_user_id::text, '-', ''), 1, 8);
  v_base := 'student-' || lower(v_short);
  v_candidate := v_base;

  LOOP
    BEGIN
      -- Check slug history first to avoid colliding with old handles
      IF NOT EXISTS (SELECT 1 FROM student_slug_history WHERE slug = v_candidate) THEN
        UPDATE student_profiles
        SET slug = v_candidate
        WHERE user_id = p_user_id;

        RETURN v_candidate;
      END IF;
    EXCEPTION WHEN unique_violation THEN
      -- If another concurrent transaction claimed v_candidate, catch and retry with counter
      NULL;
    END;

    v_candidate := v_base || '-' || v_counter;
    v_counter := v_counter + 1;
  END LOOP;
END;
$_$;

--
-- Name: submit_attendance_dispute(uuid, text, text[]); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.submit_attendance_dispute(p_session_id uuid, p_reason text, p_evidence_urls text[] DEFAULT NULL::text[]) RETURNS public.attendance_disputes
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_user_id UUID;
  v_event_id UUID;
  v_event_end_time TIMESTAMPTZ;
  v_event_state text;
  v_dispute_window_expires_at TIMESTAMPTZ;
  v_new_dispute attendance_disputes;
  v_existing_status "AttendanceStatus";
BEGIN
  v_user_id := current_user_id();
  IF v_user_id IS NULL THEN
    RAISE EXCEPTION 'UNAUTHORIZED' USING ERRCODE = 'U0001';
  END IF;

  SELECT e.id, e.end_time, e.state
  INTO v_event_id, v_event_end_time, v_event_state
  FROM attendance_sessions s
  JOIN events e ON s.event_id = e.id
  WHERE s.id = p_session_id AND s.deleted_at IS NULL AND e.deleted_at IS NULL;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'SESSION_CLOSED' USING ERRCODE = 'U0049';
  END IF;

  IF v_event_state != 'PUBLISHED' THEN
    RAISE EXCEPTION 'EVENT_LOCKED' USING ERRCODE = 'U0006';
  END IF;

  -- Check Attendance Eligibility
  PERFORM check_attendance_eligibility(v_event_id, v_user_id);

  -- Prevent disputes if already marked PRESENT or EXCUSED
  SELECT status INTO v_existing_status
  FROM attendance_records
  WHERE session_id = p_session_id AND user_id = v_user_id;

  IF FOUND AND v_existing_status IN ('PRESENT', 'EXCUSED') THEN
    RAISE EXCEPTION 'ATTENDANCE_ALREADY_RECORDED' USING ERRCODE = 'U0054';
  END IF;

  v_dispute_window_expires_at := v_event_end_time + INTERVAL '24 hours';

  IF now() > v_dispute_window_expires_at THEN
    RAISE EXCEPTION 'DISPUTE_WINDOW_EXPIRED' USING ERRCODE = 'U0048';
  END IF;

  INSERT INTO attendance_disputes (
    id, session_id, event_id, user_id, reason, evidence_urls, status, dispute_window_expires_at, created_at
  ) VALUES (
    gen_random_uuid(), p_session_id, v_event_id, v_user_id, p_reason, p_evidence_urls, 'PENDING', v_dispute_window_expires_at, now()
  )
  RETURNING * INTO v_new_dispute;

  INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, new_state, created_at)
  VALUES (
    v_user_id, 'DISPUTE_SUBMIT', 'attendance_disputes', v_new_dispute.id, row_to_json(v_new_dispute)::jsonb, now()
  );

  RETURN v_new_dispute;
END;
$$;

--
-- Name: submit_event_for_approval(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.submit_event_for_approval(p_event_id uuid) RETURNS public.events
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public'
    AS $$
DECLARE
  v_event events;
  v_caller_id UUID := current_user_id();
BEGIN
  SELECT * INTO v_event FROM events WHERE id = p_event_id;
  
  IF NOT FOUND THEN
    RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0032';
  END IF;

  IF v_event.state != 'DRAFT' THEN
    RAISE EXCEPTION 'Event must be in DRAFT state' USING ERRCODE = 'U0043';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM event_clubs ec
    WHERE ec.event_id = p_event_id
    AND ec.is_primary = true
    AND has_club_role(ec.club_id, v_caller_id, ARRAY['CLUB_ADMIN', 'CORE_MEMBER'])
  ) AND NOT EXISTS (
    SELECT 1 FROM users u WHERE u.id = v_caller_id AND u.global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  UPDATE events SET state = 'PENDING_APPROVAL' WHERE id = p_event_id AND state = 'DRAFT' RETURNING * INTO v_event;
  
  IF NOT FOUND THEN
    RAISE EXCEPTION 'Race condition: Event state changed during transaction' USING ERRCODE = 'U0045';
  END IF;

  INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, created_at)
  VALUES (v_caller_id, 'EVENT_SUBMITTED', 'event', p_event_id, jsonb_build_object('state', 'DRAFT'), jsonb_build_object('state', 'PENDING_APPROVAL'), now());

  RETURN v_event;
END;
$$;

--
-- Name: submit_project_report(uuid, uuid, public."ReportReason", text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.submit_project_report(p_project_id uuid, p_reporter_id uuid, p_reason public."ReportReason", p_details text) RETURNS uuid
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
DECLARE
  v_report_id uuid;
BEGIN
  -- Verify project exists and is not soft-deleted
  IF NOT EXISTS (SELECT 1 FROM projects WHERE id = p_project_id AND deleted_at IS NULL) THEN
    RAISE EXCEPTION 'Project not found' USING ERRCODE = 'P0002';
  END IF;

  INSERT INTO project_reports (project_id, reporter_id, reason, details, status)
  VALUES (p_project_id, p_reporter_id, p_reason, p_details, 'PENDING')
  RETURNING id INTO v_report_id;

  RETURN v_report_id;
END;
$$;

--
-- Name: sync_offline_attendance(jsonb); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.sync_offline_attendance(p_payloads jsonb) RETURNS jsonb
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_actor_id UUID;
  v_event_id UUID;
  v_session_id UUID;
  v_is_locked BOOLEAN;
  v_venue_latitude FLOAT;
  v_venue_longitude FLOAT;
  v_geofence_radius FLOAT;
  v_event_end_time TIMESTAMPTZ;
  v_payload JSONB;
  v_user_id UUID;
  v_scan_timestamp TIMESTAMPTZ;
  v_device_id TEXT;
  v_lat FLOAT;
  v_lng FLOAT;
  v_gps_accuracy FLOAT;
  v_mock_location_detected BOOLEAN;
  v_collision_detected BOOLEAN;
  v_colliding_user_id UUID;
  v_audit_metadata JSONB;
  v_new_record attendance_records;
  v_processed INT := 0;
  v_skipped INT := 0;
  v_errors JSONB := '[]'::jsonb;
  v_signature TEXT;
BEGIN
  v_actor_id := current_user_id();
  IF v_actor_id IS NULL THEN
    RAISE EXCEPTION 'UNAUTHORIZED' USING ERRCODE = 'U0001';
  END IF;

  FOR v_payload IN SELECT * FROM jsonb_array_elements(p_payloads) ORDER BY value->>'device_id'
  LOOP
    BEGIN
      v_session_id := (v_payload->>'session_id')::UUID;
      v_user_id := v_actor_id; -- MANDATORY FIX: BIND TO CURRENT USER ONLY
      v_scan_timestamp := (v_payload->>'scan_timestamp')::TIMESTAMPTZ;

      SELECT s.event_id, e.is_locked, s.geofence_radius, s.venue_latitude, s.venue_longitude, e.end_time
      INTO v_event_id, v_is_locked, v_geofence_radius, v_venue_latitude, v_venue_longitude, v_event_end_time
      FROM attendance_sessions s
      JOIN events e ON s.event_id = e.id
      WHERE s.id = v_session_id AND s.deleted_at IS NULL AND e.deleted_at IS NULL;

      IF NOT FOUND THEN
        RAISE EXCEPTION 'SESSION_CLOSED' USING ERRCODE = 'U0005';
      END IF;

      -- MANDATORY FIX: USE v_scan_timestamp INSTEAD OF now()
      IF v_is_locked OR v_scan_timestamp >= v_event_end_time + interval '24 hours' THEN
        RAISE EXCEPTION 'EVENT_LOCKED' USING ERRCODE = 'U0006';
      END IF;

      v_device_id := v_payload->>'device_id';
      v_lat := (v_payload->>'gps_lat')::FLOAT;
      v_lng := (v_payload->>'gps_lng')::FLOAT;
      v_gps_accuracy := (v_payload->>'gps_accuracy')::FLOAT;
      v_mock_location_detected := (v_payload->>'mock_location_detected')::BOOLEAN;
      v_signature := v_payload->>'scanned_token';

      -- GEOLOCATION INTEGRITY HARDENING --
      IF v_lat IS NULL OR v_lng IS NULL THEN
        RAISE EXCEPTION 'LOCATION_UNAVAILABLE' USING ERRCODE = 'U0009';
      END IF;

      IF (v_lat >= -90 AND v_lat <= 90 AND v_lng >= -180 AND v_lng <= 180) IS NOT TRUE THEN
        RAISE EXCEPTION 'INVALID_LOCATION' USING ERRCODE = 'U0010';
      END IF;

      IF v_gps_accuracy IS NULL OR (v_gps_accuracy >= 0 AND v_gps_accuracy <= 100) IS NOT TRUE THEN
        RAISE EXCEPTION 'LOCATION_UNRELIABLE' USING ERRCODE = 'U0011';
      END IF;

      IF v_mock_location_detected = true THEN
        RAISE EXCEPTION 'MOCK_LOCATION_REJECTED' USING ERRCODE = 'U0008';
      END IF;

      BEGIN
        INSERT INTO consumed_qr_signatures (session_id, signature)
        VALUES (v_session_id, v_signature);
      EXCEPTION WHEN unique_violation THEN
        RAISE EXCEPTION 'SIGNATURE_ALREADY_CONSUMED' USING ERRCODE = 'U0014';
      END;

      IF v_venue_latitude IS NOT NULL AND v_venue_longitude IS NOT NULL THEN
        IF NOT ST_DWithin(ST_SetSRID(ST_MakePoint(v_venue_longitude, v_venue_latitude), 4326)::geography, ST_SetSRID(ST_MakePoint(v_lng, v_lat), 4326)::geography, v_geofence_radius) THEN
          RAISE EXCEPTION 'OUTSIDE_GEOFENCE' USING ERRCODE = 'U0007';
        END IF;
      END IF;

      PERFORM check_attendance_eligibility(v_event_id, v_user_id);

      PERFORM pg_advisory_xact_lock(hashtext(v_session_id::text), hashtext(v_device_id));

      v_collision_detected := false;
      SELECT user_id INTO v_colliding_user_id
      FROM attendance_records
      WHERE session_id = v_session_id 
        AND audit_metadata->>'device_id' = v_device_id
        AND user_id != v_user_id
      LIMIT 1;

      IF FOUND THEN
        v_collision_detected := true;
        INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, new_state, ip_address, created_at)
        VALUES (
          v_user_id, 
          'ATTENDANCE_DEVICE_COLLISION', 
          'attendance_session', 
          v_session_id, 
          jsonb_build_object(
            'flagged_user_id', v_user_id,
            'colliding_user_id', v_colliding_user_id,
            'device_id', v_device_id,
            'offline_sync', true
          ), 
          NULL, 
          now()
        );
      END IF;

      v_audit_metadata := jsonb_build_object(
        'device_id', v_device_id,
        'gps_accuracy', v_gps_accuracy,
        'mock_location_detected', v_mock_location_detected,
        'offline_sync', true,
        'offline_seq', (v_payload->>'offline_seq')::INT
      );

      IF v_collision_detected THEN
        v_audit_metadata := jsonb_set(v_audit_metadata, '{device_collision_detected}', 'true'::jsonb);
      END IF;

      INSERT INTO public.attendance_records (
        session_id, user_id, marked_by, marked_at, method, status, audit_metadata
      ) VALUES (
        v_session_id, v_user_id, v_actor_id, v_scan_timestamp, 'QR', 'PRESENT', v_audit_metadata
      )
      ON CONFLICT (session_id, user_id) DO NOTHING
      RETURNING * INTO v_new_record;

      IF FOUND THEN
        v_processed := v_processed + 1;
      ELSE
        v_skipped := v_skipped + 1;
      END IF;

    EXCEPTION WHEN OTHERS THEN
      v_errors := v_errors || jsonb_build_object(
        'user_id', v_actor_id,
        'error_code', SQLSTATE
      );
    END;
  END LOOP;

  RETURN jsonb_build_object(
    'processed', v_processed,
    'skipped', v_skipped,
    'errors', v_errors
  );
END;
$$;

--
-- Name: sync_offline_attendance_v9(jsonb); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.sync_offline_attendance_v9(p_payloads jsonb) RETURNS jsonb
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_actor_id UUID;
  v_event_id UUID;
  v_session_id UUID;
  v_event_state text;
  v_is_locked BOOLEAN;
  v_venue_latitude FLOAT;
  v_venue_longitude FLOAT;
  v_geofence_radius FLOAT;
  v_event_end_time TIMESTAMPTZ;
  v_session_open_at TIMESTAMPTZ;
  v_session_close_at TIMESTAMPTZ;
  v_payload JSONB;
  v_user_id UUID;
  v_scan_timestamp TIMESTAMPTZ;
  v_device_id TEXT;
  v_lat FLOAT;
  v_lng FLOAT;
  v_gps_accuracy FLOAT;
  v_mock_location_detected BOOLEAN;
  v_collision_detected BOOLEAN;
  v_colliding_user_id UUID;
  v_audit_metadata JSONB;
  v_new_record attendance_records;
  v_processed INT := 0;
  v_skipped INT := 0;
  v_errors JSONB := '[]'::jsonb;
  v_signature TEXT;
  v_max_gps_buffer FLOAT := 100.0;
  v_batch_index INT;
  v_record_user_id UUID;
BEGIN
  v_actor_id := current_user_id();
  IF v_actor_id IS NULL THEN
    RAISE EXCEPTION 'UNAUTHORIZED' USING ERRCODE = 'U0001';
  END IF;

  FOR v_payload IN SELECT * FROM jsonb_array_elements(p_payloads) ORDER BY (value->>'batch_index')::INT NULLS LAST, value->>'device_id'
  LOOP
    BEGIN
      v_session_id := (v_payload->>'session_id')::UUID;
      v_record_user_id := COALESCE((v_payload->>'user_id')::UUID, v_actor_id);
      v_user_id := v_actor_id; -- MANDATORY FIX: BIND TO CURRENT ACTOR ONLY
      v_scan_timestamp := (v_payload->>'scan_timestamp')::TIMESTAMPTZ;
      v_batch_index := (v_payload->>'batch_index')::INT;

      SELECT s.event_id, e.is_locked, s.geofence_radius, s.venue_latitude, s.venue_longitude, e.end_time, s.open_at, s.close_at, e.state
      INTO v_event_id, v_is_locked, v_geofence_radius, v_venue_latitude, v_venue_longitude, v_event_end_time, v_session_open_at, v_session_close_at, v_event_state
      FROM attendance_sessions s
      JOIN events e ON s.event_id = e.id
      WHERE s.id = v_session_id AND s.deleted_at IS NULL AND e.deleted_at IS NULL;

      IF NOT FOUND THEN
        RAISE EXCEPTION 'SESSION_CLOSED' USING ERRCODE = 'U0005';
      END IF;

      -- Attendance only permitted for PUBLISHED events that are unlocked and within 24h of end_time
      IF v_event_state != 'PUBLISHED' OR v_is_locked OR v_scan_timestamp >= v_event_end_time + interval '24 hours' THEN
        RAISE EXCEPTION 'EVENT_LOCKED' USING ERRCODE = 'U0006';
      END IF;

      -- ENFORCE: Authoritative session window (with +-30s TOTP drift tolerance matching verifyQrPayload)
      IF (v_session_open_at IS NOT NULL AND v_scan_timestamp < v_session_open_at - interval '30 seconds')
         OR (v_session_close_at IS NOT NULL AND v_scan_timestamp > v_session_close_at + interval '30 seconds') THEN
        RAISE EXCEPTION 'SESSION_CLOSED' USING ERRCODE = 'U0005';
      END IF;

      -- ENFORCE: Reject future timestamps (cannot scan in the future relative to server time)
      IF v_scan_timestamp > now() + interval '5 minutes' THEN
        RAISE EXCEPTION 'INVALID_TIMESTAMP' USING ERRCODE = 'U0010';
      END IF;

      v_device_id := v_payload->>'device_id';
      v_lat := (v_payload->>'gps_lat')::FLOAT;
      v_lng := (v_payload->>'gps_lng')::FLOAT;
      v_gps_accuracy := (v_payload->>'gps_accuracy')::FLOAT;
      v_mock_location_detected := (v_payload->>'mock_location_detected')::BOOLEAN;
      v_signature := v_payload->>'scanned_token';

      -- GEOLOCATION INTEGRITY HARDENING --
      IF v_lat IS NULL OR v_lng IS NULL THEN
        RAISE EXCEPTION 'LOCATION_UNAVAILABLE' USING ERRCODE = 'U0009';
      END IF;

      IF (v_lat >= -90 AND v_lat <= 90 AND v_lng >= -180 AND v_lng <= 180) IS NOT TRUE THEN
        RAISE EXCEPTION 'INVALID_LOCATION' USING ERRCODE = 'U0010';
      END IF;

      IF v_gps_accuracy IS NULL OR (v_gps_accuracy >= 0 AND v_gps_accuracy <= 100) IS NOT TRUE THEN
        RAISE EXCEPTION 'LOCATION_UNRELIABLE' USING ERRCODE = 'U0011';
      END IF;

      IF v_mock_location_detected = true THEN
        RAISE EXCEPTION 'MOCK_LOCATION_REJECTED' USING ERRCODE = 'U0008';
      END IF;

      IF v_venue_latitude IS NOT NULL AND v_venue_longitude IS NOT NULL THEN
        IF NOT ST_DWithin(ST_SetSRID(ST_MakePoint(v_venue_longitude, v_venue_latitude), 4326)::geography, ST_SetSRID(ST_MakePoint(v_lng, v_lat), 4326)::geography, v_geofence_radius + LEAST(v_gps_accuracy, v_max_gps_buffer)) THEN
          RAISE EXCEPTION 'OUTSIDE_GEOFENCE' USING ERRCODE = 'U0007';
        END IF;
      END IF;

      PERFORM check_attendance_eligibility(v_event_id, v_user_id);

      PERFORM pg_advisory_xact_lock(hashtext(v_session_id::text), hashtext(v_device_id));

      v_collision_detected := false;
      SELECT user_id INTO v_colliding_user_id
      FROM attendance_records
      WHERE session_id = v_session_id 
        AND audit_metadata->>'device_id' = v_device_id
        AND user_id != v_user_id
      LIMIT 1;

      IF FOUND THEN
        v_collision_detected := true;
        INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, new_state, ip_address, created_at)
        VALUES (
          v_user_id, 
          'ATTENDANCE_DEVICE_COLLISION', 
          'attendance_session', 
          v_session_id, 
          jsonb_build_object(
            'flagged_user_id', v_user_id,
            'colliding_user_id', v_colliding_user_id,
            'device_id', v_device_id,
            'offline_sync', true
          ), 
          NULL, 
          now()
        );
      END IF;

      v_audit_metadata := jsonb_build_object(
        'device_id', v_device_id,
        'gps_accuracy', v_gps_accuracy,
        'mock_location_detected', v_mock_location_detected,
        'offline_sync', true,
        'offline_seq', (v_payload->>'offline_seq')::INT,
        'batch_index', v_batch_index
      );

      IF v_collision_detected THEN
        v_audit_metadata := jsonb_set(v_audit_metadata, '{device_collision_detected}', 'true'::jsonb);
      END IF;

      INSERT INTO public.attendance_records (
        session_id, user_id, marked_by, marked_at, method, status, audit_metadata
      ) VALUES (
        v_session_id, v_user_id, v_actor_id, v_scan_timestamp, 'QR', 'PRESENT', v_audit_metadata
      )
      ON CONFLICT (session_id, user_id) DO NOTHING
      RETURNING * INTO v_new_record;

      IF FOUND THEN
        v_processed := v_processed + 1;
      ELSE
        v_skipped := v_skipped + 1;
      END IF;

    EXCEPTION WHEN OTHERS THEN
      v_errors := v_errors || jsonb_build_object(
        'user_id', v_record_user_id,
        'session_id', v_session_id,
        'offline_seq', (v_payload->>'offline_seq')::INT,
        'batch_index', (v_payload->>'batch_index')::INT,
        'error_code', SQLSTATE
      );
    END;
  END LOOP;

  RETURN jsonb_build_object(
    'processed', v_processed,
    'skipped', v_skipped,
    'errors', v_errors
  );
END;
$$;

--
-- Name: sync_project_like_count(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.sync_project_like_count() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
BEGIN
  IF (TG_OP = 'INSERT') THEN
    UPDATE projects
    SET like_count = (SELECT count(*)::int FROM project_likes WHERE project_id = NEW.project_id)
    WHERE id = NEW.project_id;
    RETURN NEW;
  ELSIF (TG_OP = 'DELETE') THEN
    UPDATE projects
    SET like_count = (SELECT count(*)::int FROM project_likes WHERE project_id = OLD.project_id)
    WHERE id = OLD.project_id;
    RETURN OLD;
  END IF;
  RETURN NULL;
END;
$$;

--
-- Name: transfer_leadership(uuid, uuid, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.transfer_leadership(p_event_id uuid, p_team_id uuid, p_new_leader_id uuid) RETURNS json
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public'
    AS $$
DECLARE
  v_caller_id UUID := current_user_id();
  v_team teams;
  v_event events;
BEGIN
  IF v_caller_id IS NULL THEN RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001'; END IF;
  -- Express middleware handles caller role validation (Leader or Admin)

  SELECT * INTO v_event FROM events WHERE id = p_event_id;
  IF v_event.is_locked = true OR now() >= v_event.end_time + interval '24 hours' THEN 
    RAISE EXCEPTION 'Event is locked' USING ERRCODE = 'U0030'; 
  END IF;

  SELECT * INTO v_team FROM teams WHERE id = p_team_id AND event_id = p_event_id AND deleted_at IS NULL FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'Team not found' USING ERRCODE = 'U0034'; END IF;

  -- Verify new leader is a member
  PERFORM 1 FROM event_registrations 
  WHERE team_id = p_team_id AND user_id = p_new_leader_id AND deleted_at IS NULL;
  IF NOT FOUND THEN RAISE EXCEPTION 'New leader must be an active member' USING ERRCODE = 'U0041'; END IF;

  UPDATE teams SET leader_id = p_new_leader_id WHERE id = p_team_id RETURNING * INTO v_team;

  RETURN row_to_json(v_team);
END;
$$;

--
-- Name: unlock_event(uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.unlock_event(p_event_id uuid) RETURNS public.events
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_event events;
  v_caller_id UUID := current_user_id();
BEGIN
  SELECT * INTO v_event FROM events WHERE id = p_event_id;
  
  IF NOT FOUND THEN
    RAISE EXCEPTION 'Event not found' USING ERRCODE = 'U0032';
  END IF;

  IF v_event.end_time IS NOT NULL AND now() >= (v_event.end_time + interval '24 hours') THEN
    RAISE EXCEPTION 'EVENT_LOCKED' USING ERRCODE = 'U0006';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM event_clubs ec
    WHERE ec.event_id = p_event_id
    AND ec.is_primary = true
    AND has_club_role(ec.club_id, v_caller_id, ARRAY['CLUB_ADMIN', 'CORE_MEMBER', 'FACULTY_MENTOR'])
  ) AND NOT EXISTS (
    SELECT 1 FROM users u WHERE u.id = v_caller_id AND u.global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN')
  ) THEN
    RAISE EXCEPTION 'Unauthorized' USING ERRCODE = 'U0001';
  END IF;

  UPDATE events SET is_locked = false WHERE id = p_event_id AND is_locked = true RETURNING * INTO v_event;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'Race condition: Event is already unlocked' USING ERRCODE = 'U0047';
  END IF;

  INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, previous_state, new_state, created_at)
  VALUES (v_caller_id, 'EVENT_UNLOCKED', 'event', p_event_id, jsonb_build_object('is_locked', true), jsonb_build_object('is_locked', false), now());

  RETURN v_event;
END;
$$;

--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id uuid NOT NULL,
    google_sub text NOT NULL,
    email text NOT NULL,
    full_name text NOT NULL,
    avatar_url text,
    global_role public."GlobalRole" DEFAULT 'STUDENT'::public."GlobalRole" NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    security_version integer DEFAULT 1 NOT NULL
);

ALTER TABLE ONLY public.users FORCE ROW LEVEL SECURITY;

--
-- Name: upsert_oauth_user(text, text, text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.upsert_oauth_user(p_google_sub text, p_email text, p_full_name text) RETURNS SETOF public.users
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_catalog'
    AS $$
DECLARE
  v_role "GlobalRole" := 'STUDENT'::"GlobalRole";
  v_user users%ROWTYPE;
BEGIN
  IF p_email LIKE '%@newtonschool.co' THEN
    v_role := 'FACULTY_MENTOR'::"GlobalRole";
  END IF;

  -- First, try to find an existing user by email
  SELECT * INTO v_user FROM users WHERE email = p_email AND deleted_at IS NULL;

  IF FOUND THEN
    -- If they exist, check whether google_sub differs
    IF v_user.google_sub IS DISTINCT FROM p_google_sub THEN
      -- Only permit linking if the existing account has a placeholder/provisioned sub
      IF v_user.google_sub LIKE 'provisioned:%' 
         OR v_user.google_sub LIKE 'pending-oauth-%'
         OR v_user.google_sub LIKE 'unverified%'
         OR v_user.google_sub IS NULL THEN
        UPDATE users
        SET google_sub = p_google_sub, full_name = p_full_name, updated_at = NOW()
        WHERE id = v_user.id
        RETURNING * INTO v_user;
      ELSE
        -- Established Google identity cannot be replaced by a different subject
        RAISE EXCEPTION 'ACCOUNT_LINK_CONFLICT: Email is already linked to another Google identity'
          USING ERRCODE = 'U0001';
      END IF;
    ELSIF v_user.full_name IS DISTINCT FROM p_full_name THEN
      UPDATE users
      SET full_name = p_full_name, updated_at = NOW()
      WHERE id = v_user.id
      RETURNING * INTO v_user;
    END IF;
    RETURN NEXT v_user;
    RETURN;
  END IF;

  -- Otherwise, try to insert new user
  RETURN QUERY
  INSERT INTO users (id, google_sub, email, full_name, global_role)
  VALUES (gen_random_uuid(), p_google_sub, p_email, p_full_name, v_role)
  ON CONFLICT (google_sub) DO UPDATE
  SET
    email = EXCLUDED.email,
    full_name = EXCLUDED.full_name,
    updated_at = NOW()
  WHERE users.deleted_at IS NULL
  RETURNING *;
END;
$$;

--
-- Name: validate_section_visibility(jsonb); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.validate_section_visibility(val jsonb) RETURNS boolean
    LANGUAGE plpgsql IMMUTABLE
    AS $$
DECLARE
  k text;
  allowed text[] := ARRAY['identity', 'name', 'avatar', 'avatar_url', 'academic', 'bio', 'skills', 'links', 'external_links', 'projects', 'achievements', 'clubs'];
BEGIN
  IF jsonb_typeof(val) <> 'object' THEN
    RETURN false;
  END IF;
  FOR k IN SELECT jsonb_object_keys(val) LOOP
    IF NOT (k = ANY(allowed)) THEN
      RETURN false;
    END IF;
    IF jsonb_typeof(val -> k) <> 'boolean' THEN
      RETURN false;
    END IF;
  END LOOP;
  RETURN true;
END;
$$;

--
-- Name: academic_batches; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.academic_batches (
    id uuid NOT NULL,
    program_id uuid NOT NULL,
    admission_year integer NOT NULL,
    graduation_year integer NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone
);

--
-- Name: academic_programs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.academic_programs (
    id uuid NOT NULL,
    name text NOT NULL,
    code text NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone
);

--
-- Name: announcements; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.announcements (
    id uuid NOT NULL,
    club_id uuid,
    title text NOT NULL,
    content text NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

ALTER TABLE ONLY public.announcements FORCE ROW LEVEL SECURITY;

--
-- Name: attendance_attempts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attendance_attempts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    session_id uuid NOT NULL,
    user_id uuid NOT NULL,
    attempted_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    is_success boolean NOT NULL,
    failure_reason text,
    latitude double precision,
    longitude double precision,
    distance_meters double precision,
    gps_accuracy double precision,
    device_id text,
    device_os text,
    app_version text,
    is_offline_sync boolean DEFAULT false NOT NULL
);

ALTER TABLE ONLY public.attendance_attempts FORCE ROW LEVEL SECURITY;

--
-- Name: attendance_sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attendance_sessions (
    id uuid NOT NULL,
    event_id uuid NOT NULL,
    title text NOT NULL,
    start_time timestamp with time zone NOT NULL,
    end_time timestamp with time zone NOT NULL,
    open_at timestamp with time zone NOT NULL,
    close_at timestamp with time zone NOT NULL,
    geofence_radius double precision DEFAULT 50 NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    qr_secret text NOT NULL,
    created_by uuid NOT NULL,
    venue_latitude double precision,
    venue_longitude double precision,
    location_accuracy double precision,
    CONSTRAINT attendance_sessions_open_close_check CHECK ((open_at < close_at)),
    CONSTRAINT attendance_sessions_time_check CHECK ((start_time < end_time))
);

ALTER TABLE ONLY public.attendance_sessions FORCE ROW LEVEL SECURITY;

--
-- Name: audit_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.audit_logs (
    id bigint NOT NULL,
    actor_id uuid,
    action text NOT NULL,
    entity_type text NOT NULL,
    entity_id uuid,
    previous_state jsonb,
    new_state jsonb,
    ip_address text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

ALTER TABLE ONLY public.audit_logs FORCE ROW LEVEL SECURITY;

--
-- Name: audit_logs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.audit_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

--
-- Name: audit_logs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.audit_logs_id_seq OWNED BY public.audit_logs.id;

--
-- Name: auth_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.auth_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid,
    event_type text NOT NULL,
    platform text NOT NULL,
    app_version text,
    user_agent_family text,
    device_class text,
    ip_hash text NOT NULL,
    raw_ip text,
    network_class text NOT NULL,
    failure_reason text,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT auth_events_event_type_check CHECK ((event_type = ANY (ARRAY['LOGIN_SUCCESS'::text, 'LOGIN_FAILED'::text, 'REFRESH_FAILED'::text, 'REUSE_DETECTED'::text, 'LOGOUT'::text, 'SESSION_REVOKED'::text]))),
    CONSTRAINT auth_events_network_class_check CHECK ((network_class = ANY (ARRAY['campus'::text, 'off_campus'::text, 'unknown'::text]))),
    CONSTRAINT auth_events_platform_check CHECK ((platform = ANY (ARRAY['web'::text, 'mobile'::text])))
);

ALTER TABLE ONLY public.auth_events FORCE ROW LEVEL SECURITY;

--
-- Name: authorized_students; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.authorized_students (
    id uuid NOT NULL,
    normalized_email text NOT NULL,
    status public."DirectoryStatus" DEFAULT 'ACTIVE'::public."DirectoryStatus" NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) with time zone,
    created_by uuid,
    updated_by uuid
);

ALTER TABLE ONLY public.authorized_students FORCE ROW LEVEL SECURITY;

--
-- Name: award_project_links; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.award_project_links (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    award_id uuid NOT NULL,
    project_id uuid,
    external_project_url text,
    project_title_snapshot text,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT check_award_project_link_target CHECK (((project_id IS NOT NULL) OR (external_project_url IS NOT NULL)))
);

--
-- Name: award_recipient_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.award_recipient_members (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    recipient_id uuid NOT NULL,
    user_id uuid,
    registration_id uuid,
    display_name_snapshot text NOT NULL,
    avatar_url_snapshot text,
    roll_number_snapshot text,
    team_role_snapshot text,
    is_authorized_exception boolean DEFAULT false NOT NULL,
    exception_reason text,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: award_recipients; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.award_recipients (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    award_id uuid NOT NULL,
    recipient_type public."AwardRecipientType" NOT NULL,
    user_id uuid,
    registration_id uuid,
    team_id uuid,
    external_name text,
    external_details text,
    is_authorized_exception boolean DEFAULT false NOT NULL,
    exception_reason text,
    exception_authorized_by uuid,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT check_recipient_type_consistency CHECK ((((recipient_type = 'INDIVIDUAL'::public."AwardRecipientType") AND (user_id IS NOT NULL) AND (registration_id IS NOT NULL) AND (team_id IS NULL) AND (external_name IS NULL)) OR ((recipient_type = 'TEAM'::public."AwardRecipientType") AND (team_id IS NOT NULL) AND (user_id IS NULL) AND (registration_id IS NULL) AND (external_name IS NULL)) OR ((recipient_type = 'EXTERNAL'::public."AwardRecipientType") AND (external_name IS NOT NULL) AND (user_id IS NULL) AND (registration_id IS NULL) AND (team_id IS NULL))))
);

--
-- Name: club_memberships; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.club_memberships (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    club_id uuid NOT NULL,
    role public."ClubRole" NOT NULL,
    joined_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone
);

ALTER TABLE ONLY public.club_memberships FORCE ROW LEVEL SECURITY;

--
-- Name: clubs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.clubs (
    id uuid NOT NULL,
    name text NOT NULL,
    description text,
    banner_url text,
    status public."ClubStatus" DEFAULT 'ACTIVE'::public."ClubStatus" NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone
);

ALTER TABLE ONLY public.clubs FORCE ROW LEVEL SECURITY;

--
-- Name: consumed_sse_tickets; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.consumed_sse_tickets (
    jti uuid NOT NULL,
    user_id uuid NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    consumed_at timestamp with time zone DEFAULT now() NOT NULL
);

--
-- Name: event_audience_batches; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.event_audience_batches (
    id uuid NOT NULL,
    event_id uuid NOT NULL,
    batch_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: event_awards; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.event_awards (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    revision_id uuid NOT NULL,
    title text NOT NULL,
    award_type public."AwardType" DEFAULT 'RANKED_PLACEMENT'::public."AwardType" NOT NULL,
    placement integer,
    description text,
    prize_details text,
    display_order integer DEFAULT 0 NOT NULL,
    is_tied boolean DEFAULT false NOT NULL,
    tie_ranking_type public."TieRankingType",
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) with time zone,
    CONSTRAINT event_awards_placement_positive_check CHECK (((placement IS NULL) OR (placement > 0)))
);

--
-- Name: event_clubs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.event_clubs (
    event_id uuid NOT NULL,
    club_id uuid NOT NULL,
    is_primary boolean DEFAULT false NOT NULL
);

ALTER TABLE ONLY public.event_clubs FORCE ROW LEVEL SECURITY;

--
-- Name: event_form_fields; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.event_form_fields (
    id uuid NOT NULL,
    event_id uuid NOT NULL,
    field_definition_id uuid NOT NULL,
    is_required boolean DEFAULT true NOT NULL,
    "order" integer NOT NULL,
    form_id uuid
);

--
-- Name: event_forms; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.event_forms (
    id uuid NOT NULL,
    event_id uuid NOT NULL,
    purpose public."FormPurpose" NOT NULL,
    title text NOT NULL,
    release_at timestamp(6) with time zone,
    close_at timestamp(6) with time zone,
    notified_at timestamp(6) with time zone,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    published_at timestamp(6) with time zone DEFAULT NULL::timestamp with time zone
);

--
-- Name: event_registration_responses; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.event_registration_responses (
    id uuid NOT NULL,
    event_registration_id uuid NOT NULL,
    field_definition_id uuid NOT NULL,
    value text NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    form_id uuid
);

--
-- Name: event_registrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.event_registrations (
    id uuid NOT NULL,
    event_id uuid NOT NULL,
    user_id uuid NOT NULL,
    team_id uuid,
    registration_status public."RegistrationStatus" DEFAULT 'REGISTERED'::public."RegistrationStatus" NOT NULL,
    participation_role public."ParticipationRole" DEFAULT 'ATTENDEE'::public."ParticipationRole" NOT NULL,
    registered_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    deleted_at timestamp with time zone,
    eligibility_scope_snapshot public."EventAudience",
    academic_batch_id_snapshot uuid
);

ALTER TABLE ONLY public.event_registrations FORCE ROW LEVEL SECURITY;

--
-- Name: event_result_revisions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.event_result_revisions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    result_set_id uuid NOT NULL,
    revision_number integer NOT NULL,
    status public."ResultRevisionStatus" DEFAULT 'DRAFT'::public."ResultRevisionStatus" NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    created_by uuid NOT NULL,
    published_at timestamp(6) with time zone,
    published_by uuid,
    correction_reason text,
    withdrawn_at timestamp(6) with time zone,
    withdrawn_by uuid,
    withdrawal_reason text,
    restored_at timestamp(6) with time zone,
    restored_by uuid,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) with time zone
);

--
-- Name: event_result_sets; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.event_result_sets (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    event_id uuid NOT NULL,
    status public."ResultLifecycleState" DEFAULT 'NOT_CONFIGURED'::public."ResultLifecycleState" NOT NULL,
    current_draft_revision_id uuid,
    active_published_revision_id uuid,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) with time zone
);

--
-- Name: event_results; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.event_results (
    id uuid NOT NULL,
    event_id uuid NOT NULL,
    user_id uuid NOT NULL,
    result_type public."CompetitionResult" NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: event_slug_history; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.event_slug_history (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    event_id uuid NOT NULL,
    slug text NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: field_definitions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.field_definitions (
    id uuid NOT NULL,
    key text NOT NULL,
    label text NOT NULL,
    field_type public."FieldType" NOT NULL,
    options jsonb,
    is_reusable boolean DEFAULT true NOT NULL,
    created_by_club_id uuid,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: leadership_handover_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.leadership_handover_requests (
    id uuid NOT NULL,
    club_id uuid NOT NULL,
    initiated_by uuid NOT NULL,
    successor_id uuid NOT NULL,
    faculty_mentor_id uuid,
    status public."HandoverStatus" DEFAULT 'PENDING'::public."HandoverStatus" NOT NULL,
    initiated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    reviewed_at timestamp with time zone,
    review_notes text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

ALTER TABLE ONLY public.leadership_handover_requests FORCE ROW LEVEL SECURITY;

--
-- Name: mobile_auth_codes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.mobile_auth_codes (
    code character varying(64) NOT NULL,
    payload jsonb NOT NULL,
    expires_at timestamp(6) with time zone NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

ALTER TABLE ONLY public.mobile_auth_codes FORCE ROW LEVEL SECURITY;

--
-- Name: notification_jobs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notification_jobs (
    id uuid NOT NULL,
    status public."NotificationJobStatus" DEFAULT 'PENDING'::public."NotificationJobStatus" NOT NULL,
    payload jsonb NOT NULL,
    priority text DEFAULT 'NORMAL'::text NOT NULL,
    attempt_count integer DEFAULT 0 NOT NULL,
    max_attempts integer DEFAULT 4 NOT NULL,
    available_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    locked_at timestamp with time zone,
    worker_id text,
    idempotency_key text NOT NULL,
    last_error text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    ticket_ids jsonb
);

ALTER TABLE ONLY public.notification_jobs FORCE ROW LEVEL SECURITY;

--
-- Name: notification_preferences; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notification_preferences (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    push_enabled boolean DEFAULT true NOT NULL,
    event_reminders boolean DEFAULT true NOT NULL,
    club_announcements boolean DEFAULT true NOT NULL,
    attendance_alerts boolean DEFAULT true NOT NULL
);

ALTER TABLE ONLY public.notification_preferences FORCE ROW LEVEL SECURITY;

--
-- Name: notifications; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notifications (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    title text NOT NULL,
    body text NOT NULL,
    type text NOT NULL,
    read_at timestamp with time zone,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    delivered_at timestamp with time zone,
    delivery_failed_at timestamp with time zone,
    delivery_error text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    idempotency_key text
);

ALTER TABLE ONLY public.notifications FORCE ROW LEVEL SECURITY;

--
-- Name: project_contributors; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_contributors (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    user_id uuid,
    invited_email text,
    role text NOT NULL,
    status public."ContributorStatus" DEFAULT 'PENDING'::public."ContributorStatus" NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) with time zone
);

--
-- Name: project_likes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_likes (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    user_id uuid NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: project_links; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_links (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    type public."ProjectLinkType" NOT NULL,
    label text,
    url text NOT NULL,
    "order" integer DEFAULT 0 NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: project_moderation_actions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_moderation_actions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    actor_id uuid NOT NULL,
    action public."ModerationActionType" NOT NULL,
    reason text NOT NULL,
    metadata jsonb,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: project_reports; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_reports (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    reporter_id uuid,
    reason public."ReportReason" NOT NULL,
    details text,
    status public."ReportStatus" DEFAULT 'PENDING'::public."ReportStatus" NOT NULL,
    resolution_notes text,
    resolved_by_id uuid,
    resolved_at timestamp(6) with time zone,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: project_slug_history; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_slug_history (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    slug text NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: projects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.projects (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    owner_id uuid NOT NULL,
    title text NOT NULL,
    slug text NOT NULL,
    tagline text NOT NULL,
    description text NOT NULL,
    problem_statement text,
    solution text,
    implementation_details text,
    personal_contribution text,
    whats_next text,
    category text NOT NULL,
    tags text[] DEFAULT ARRAY[]::text[] NOT NULL,
    project_type public."ProjectType" DEFAULT 'PERSONAL'::public."ProjectType" NOT NULL,
    development_status public."ProjectStatus" DEFAULT 'IN_PROGRESS'::public."ProjectStatus" NOT NULL,
    visibility public."ProjectVisibility" DEFAULT 'DRAFT'::public."ProjectVisibility" NOT NULL,
    published_at timestamp(6) with time zone,
    cover_image_url text NOT NULL,
    gallery_image_urls text[] DEFAULT ARRAY[]::text[] NOT NULL,
    like_count integer DEFAULT 0 NOT NULL,
    view_count integer DEFAULT 0 NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) with time zone,
    deleted_at timestamp(6) with time zone
);

--
-- Name: public_profiles; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.public_profiles AS
 SELECT id,
    full_name,
    avatar_url,
    global_role,
    created_at,
    updated_at,
    deleted_at
   FROM public.users;

--
-- Name: student_profiles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.student_profiles (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    slug text NOT NULL,
    headline text,
    bio text,
    skills text[] DEFAULT ARRAY[]::text[] NOT NULL,
    interests text[] DEFAULT ARRAY[]::text[] NOT NULL,
    external_links jsonb DEFAULT '[]'::jsonb NOT NULL,
    section_visibility jsonb DEFAULT '{"bio": false, "clubs": false, "links": false, "avatar": true, "skills": false, "academic": true, "identity": true, "projects": false, "achievements": false}'::jsonb NOT NULL,
    directory_listed boolean DEFAULT true NOT NULL,
    settings_version integer DEFAULT 1 NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT student_profiles_section_visibility_valid CHECK (public.validate_section_visibility(section_visibility))
);

--
-- Name: user_academic_profiles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_academic_profiles (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    batch_id uuid NOT NULL,
    assignment_source public."AssignmentSource" NOT NULL,
    assigned_by uuid,
    assigned_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone
);

ALTER TABLE ONLY public.user_academic_profiles FORCE ROW LEVEL SECURITY;

--
-- Name: public_student_profiles_view; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.public_student_profiles_view AS
 SELECT sp.id AS profile_id,
    sp.user_id,
    sp.slug,
        CASE
            WHEN (COALESCE(((sp.section_visibility ->> 'bio'::text))::boolean, false) IS TRUE) THEN sp.headline
            ELSE NULL::text
        END AS headline,
        CASE
            WHEN (COALESCE(((sp.section_visibility ->> 'bio'::text))::boolean, false) IS TRUE) THEN sp.bio
            ELSE NULL::text
        END AS bio,
        CASE
            WHEN (COALESCE(((sp.section_visibility ->> 'skills'::text))::boolean, false) IS TRUE) THEN sp.skills
            ELSE ARRAY[]::text[]
        END AS skills,
        CASE
            WHEN (COALESCE(((sp.section_visibility ->> 'skills'::text))::boolean, false) IS TRUE) THEN sp.interests
            ELSE ARRAY[]::text[]
        END AS interests,
        CASE
            WHEN (COALESCE(COALESCE(((sp.section_visibility ->> 'links'::text))::boolean, ((sp.section_visibility ->> 'external_links'::text))::boolean), false) IS TRUE) THEN sp.external_links
            ELSE '[]'::jsonb
        END AS external_links,
    sp.section_visibility,
    sp.directory_listed,
    sp.settings_version,
    sp.created_at,
    sp.updated_at,
        CASE
            WHEN (COALESCE(COALESCE(((sp.section_visibility ->> 'identity'::text))::boolean, ((sp.section_visibility ->> 'name'::text))::boolean), true) IS TRUE) THEN u.full_name
            ELSE NULL::text
        END AS full_name,
        CASE
            WHEN ((COALESCE(((sp.section_visibility ->> 'avatar'::text))::boolean, true) IS TRUE) AND (COALESCE(((sp.section_visibility ->> 'avatar_url'::text))::boolean, true) IS TRUE)) THEN u.avatar_url
            ELSE NULL::text
        END AS avatar_url,
        CASE
            WHEN (COALESCE(((sp.section_visibility ->> 'academic'::text))::boolean, true) IS TRUE) THEN b.graduation_year
            ELSE NULL::integer
        END AS graduation_year,
    ap.batch_id,
        CASE
            WHEN (COALESCE(((sp.section_visibility ->> 'academic'::text))::boolean, true) IS TRUE) THEN prog.name
            ELSE NULL::text
        END AS program_name,
        CASE
            WHEN (COALESCE(((sp.section_visibility ->> 'academic'::text))::boolean, true) IS TRUE) THEN prog.code
            ELSE NULL::text
        END AS program_code,
        CASE
            WHEN (COALESCE(((sp.section_visibility ->> 'academic'::text))::boolean, true) IS TRUE) THEN b.admission_year
            ELSE NULL::integer
        END AS admission_year
   FROM ((((public.student_profiles sp
     JOIN public.users u ON ((u.id = sp.user_id)))
     LEFT JOIN public.user_academic_profiles ap ON ((ap.user_id = sp.user_id)))
     LEFT JOIN public.academic_batches b ON ((b.id = ap.batch_id)))
     LEFT JOIN public.academic_programs prog ON ((prog.id = b.program_id)))
  WHERE ((u.deleted_at IS NULL) AND (u.global_role = 'STUDENT'::public."GlobalRole") AND (sp.directory_listed = true));

--
-- Name: push_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.push_tokens (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    device_id text NOT NULL,
    expo_token text NOT NULL,
    platform text NOT NULL,
    last_seen_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone
);

ALTER TABLE ONLY public.push_tokens FORCE ROW LEVEL SECURITY;

--
-- Name: rate_limit_overrides; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rate_limit_overrides (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    subject_type text NOT NULL,
    subject text NOT NULL,
    mode text NOT NULL,
    custom_max integer,
    expires_at timestamp(6) with time zone NOT NULL,
    reason text NOT NULL,
    created_by uuid,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT rate_limit_overrides_mode_check CHECK ((mode = ANY (ARRAY['block'::text, 'allow'::text, 'custom_max'::text]))),
    CONSTRAINT rate_limit_overrides_subject_type_check CHECK ((subject_type = ANY (ARRAY['user'::text, 'ip'::text])))
);

ALTER TABLE ONLY public.rate_limit_overrides FORCE ROW LEVEL SECURITY;

--
-- Name: rate_limit_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rate_limit_settings (
    bucket text NOT NULL,
    max_total integer NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    updated_by uuid,
    updated_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

ALTER TABLE ONLY public.rate_limit_settings FORCE ROW LEVEL SECURITY;

--
-- Name: refresh_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.refresh_tokens (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    token_hash text NOT NULL,
    family_id uuid NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    revoked_at timestamp with time zone,
    user_agent text,
    ip_address text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

ALTER TABLE ONLY public.refresh_tokens FORCE ROW LEVEL SECURITY;

--
-- Name: result_audit_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.result_audit_logs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    result_set_id uuid NOT NULL,
    revision_id uuid,
    actor_id uuid NOT NULL,
    action text NOT NULL,
    reason text,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: result_notification_outbox; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.result_notification_outbox (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    result_set_id uuid NOT NULL,
    revision_id uuid NOT NULL,
    recipient_user_id uuid NOT NULL,
    notification_type public."ResultNotificationType" NOT NULL,
    idempotency_key text NOT NULL,
    delivery_status public."ResultNotificationStatus" DEFAULT 'PENDING'::public."ResultNotificationStatus" NOT NULL,
    attempt_count integer DEFAULT 0 NOT NULL,
    max_attempts integer DEFAULT 4 NOT NULL,
    last_attempt_at timestamp(6) with time zone,
    last_error text,
    error_category text,
    payload jsonb NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: result_reports; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.result_reports (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    result_set_id uuid NOT NULL,
    revision_id uuid NOT NULL,
    reporter_id uuid,
    reason text NOT NULL,
    details text NOT NULL,
    status public."ResultReportStatus" DEFAULT 'PENDING'::public."ResultReportStatus" NOT NULL,
    resolution_notes text,
    resolved_by_id uuid,
    resolved_at timestamp(6) with time zone,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: student_achievements; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.student_achievements (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    event_id uuid NOT NULL,
    result_set_id uuid NOT NULL,
    revision_id uuid NOT NULL,
    award_id uuid NOT NULL,
    recipient_id uuid NOT NULL,
    award_title text NOT NULL,
    award_type text NOT NULL,
    placement integer,
    is_team_award boolean DEFAULT false NOT NULL,
    team_id uuid,
    team_name_snapshot text,
    linked_project_id uuid,
    published_at timestamp(6) with time zone NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    superseded_by_revision_id uuid,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: student_profile_curated_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.student_profile_curated_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    item_type public."ProfileItemType" NOT NULL,
    source_id text NOT NULL,
    is_visible boolean DEFAULT true NOT NULL,
    is_featured boolean DEFAULT false NOT NULL,
    display_order integer DEFAULT 0 NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: student_profile_values; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.student_profile_values (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    field_definition_id uuid NOT NULL,
    value text NOT NULL,
    updated_at timestamp(6) with time zone NOT NULL
);

--
-- Name: student_slug_history; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.student_slug_history (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    slug text NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: system_policies; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.system_policies (
    slug character varying(64) NOT NULL,
    title character varying(128) NOT NULL,
    published_content text NOT NULL,
    draft_content text NOT NULL,
    concurrency_revision integer DEFAULT 1 NOT NULL,
    published_version integer DEFAULT 1 NOT NULL,
    published_at timestamp(6) with time zone,
    published_by_id uuid,
    updated_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

ALTER TABLE ONLY public.system_policies FORCE ROW LEVEL SECURITY;

--
-- Name: teams; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.teams (
    id uuid NOT NULL,
    event_id uuid NOT NULL,
    name text NOT NULL,
    leader_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    deleted_at timestamp with time zone,
    status public."TeamStatus" DEFAULT 'FORMING'::public."TeamStatus" NOT NULL,
    normalized_name text NOT NULL
);

ALTER TABLE ONLY public.teams FORCE ROW LEVEL SECURITY;

--
-- Name: tekron_auth_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tekron_auth_tokens (
    token_hash text NOT NULL,
    kind text NOT NULL,
    email text NOT NULL,
    expires_at timestamp(6) with time zone NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT tekron_auth_tokens_kind_check CHECK ((kind = ANY (ARRAY['sign_in_link'::text, 'session'::text])))
);

--
-- Name: tekron_email_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tekron_email_logs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    recipient_email text NOT NULL,
    recipient_name text,
    template text DEFAULT 'welcome'::text NOT NULL,
    subject text NOT NULL,
    body_text text,
    status text DEFAULT 'queued'::text NOT NULL,
    sent_at timestamp(6) with time zone,
    error_message text,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT tekron_email_logs_status_check CHECK ((status = ANY (ARRAY['queued'::text, 'sent'::text, 'failed'::text])))
);

--
-- Name: tekron_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tekron_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    title text NOT NULL,
    slug text NOT NULL,
    description text NOT NULL,
    venue text NOT NULL,
    start_time timestamp(6) with time zone NOT NULL,
    end_time timestamp(6) with time zone NOT NULL,
    unstop_url text,
    submission_instructions text,
    status text DEFAULT 'draft'::text NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT tekron_events_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'published'::text, 'cancelled'::text]))),
    CONSTRAINT tekron_events_time_check CHECK ((end_time > start_time))
);

--
-- Name: tekron_profiles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tekron_profiles (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    email text NOT NULL,
    name text,
    age integer,
    gender text,
    college text,
    phone text,
    avatar_url text,
    is_onboarded boolean DEFAULT false NOT NULL,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT tekron_profiles_age_check CHECK (((age >= 10) AND (age <= 100))),
    CONSTRAINT tekron_profiles_email_check CHECK ((email = lower(email))),
    CONSTRAINT tekron_profiles_gender_check CHECK ((gender = ANY (ARRAY['female'::text, 'male'::text, 'non_binary'::text, 'undisclosed'::text]))),
    CONSTRAINT tekron_profiles_onboarded_check CHECK (((NOT is_onboarded) OR (num_nulls(name, age, gender, college, phone) = 0)))
);

--
-- Name: tekron_registrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tekron_registrations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tekron_event_id uuid NOT NULL,
    email text NOT NULL,
    team_name text,
    unstop_registration_id text,
    source text NOT NULL,
    status text DEFAULT 'registered'::text NOT NULL,
    imported_at timestamp(6) with time zone,
    created_at timestamp(6) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT tekron_registrations_email_check CHECK ((email = lower(email))),
    CONSTRAINT tekron_registrations_source_check CHECK ((source = ANY (ARRAY['unstop_csv'::text, 'direct'::text]))),
    CONSTRAINT tekron_registrations_status_check CHECK ((status = ANY (ARRAY['registered'::text, 'interested'::text])))
);

--
-- Name: audit_logs id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs ALTER COLUMN id SET DEFAULT nextval('public.audit_logs_id_seq'::regclass);

--
-- Name: academic_batches academic_batches_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.academic_batches
    ADD CONSTRAINT academic_batches_pkey PRIMARY KEY (id);

--
-- Name: academic_programs academic_programs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.academic_programs
    ADD CONSTRAINT academic_programs_pkey PRIMARY KEY (id);

--
-- Name: announcements announcements_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.announcements
    ADD CONSTRAINT announcements_pkey PRIMARY KEY (id);

--
-- Name: attendance_attempts attendance_attempts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_attempts
    ADD CONSTRAINT attendance_attempts_pkey PRIMARY KEY (id);

--
-- Name: attendance_disputes attendance_disputes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_disputes
    ADD CONSTRAINT attendance_disputes_pkey PRIMARY KEY (id);

--
-- Name: attendance_records attendance_records_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_records
    ADD CONSTRAINT attendance_records_pkey PRIMARY KEY (id);

--
-- Name: attendance_sessions attendance_sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_sessions
    ADD CONSTRAINT attendance_sessions_pkey PRIMARY KEY (id);

--
-- Name: audit_logs audit_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_pkey PRIMARY KEY (id);

--
-- Name: auth_events auth_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.auth_events
    ADD CONSTRAINT auth_events_pkey PRIMARY KEY (id);

--
-- Name: authorized_students authorized_students_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.authorized_students
    ADD CONSTRAINT authorized_students_pkey PRIMARY KEY (id);

--
-- Name: award_project_links award_project_links_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_project_links
    ADD CONSTRAINT award_project_links_pkey PRIMARY KEY (id);

--
-- Name: award_recipient_members award_recipient_members_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_recipient_members
    ADD CONSTRAINT award_recipient_members_pkey PRIMARY KEY (id);

--
-- Name: award_recipients award_recipients_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_recipients
    ADD CONSTRAINT award_recipients_pkey PRIMARY KEY (id);

--
-- Name: club_memberships club_memberships_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.club_memberships
    ADD CONSTRAINT club_memberships_pkey PRIMARY KEY (id);

--
-- Name: clubs clubs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.clubs
    ADD CONSTRAINT clubs_pkey PRIMARY KEY (id);

--
-- Name: consumed_sse_tickets consumed_sse_tickets_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.consumed_sse_tickets
    ADD CONSTRAINT consumed_sse_tickets_pkey PRIMARY KEY (jti);

--
-- Name: event_audience_batches event_audience_batches_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_audience_batches
    ADD CONSTRAINT event_audience_batches_pkey PRIMARY KEY (id);

--
-- Name: event_awards event_awards_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_awards
    ADD CONSTRAINT event_awards_pkey PRIMARY KEY (id);

--
-- Name: event_clubs event_clubs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_clubs
    ADD CONSTRAINT event_clubs_pkey PRIMARY KEY (event_id, club_id);

--
-- Name: event_form_fields event_form_fields_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_form_fields
    ADD CONSTRAINT event_form_fields_pkey PRIMARY KEY (id);

--
-- Name: event_forms event_forms_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_forms
    ADD CONSTRAINT event_forms_pkey PRIMARY KEY (id);

--
-- Name: event_registration_responses event_registration_responses_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_registration_responses
    ADD CONSTRAINT event_registration_responses_pkey PRIMARY KEY (id);

--
-- Name: event_registrations event_registrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_registrations
    ADD CONSTRAINT event_registrations_pkey PRIMARY KEY (id);

--
-- Name: event_result_revisions event_result_revisions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_result_revisions
    ADD CONSTRAINT event_result_revisions_pkey PRIMARY KEY (id);

--
-- Name: event_result_revisions event_result_revisions_result_set_id_revision_number_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_result_revisions
    ADD CONSTRAINT event_result_revisions_result_set_id_revision_number_key UNIQUE (result_set_id, revision_number);

--
-- Name: event_result_sets event_result_sets_event_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_result_sets
    ADD CONSTRAINT event_result_sets_event_id_key UNIQUE (event_id);

--
-- Name: event_result_sets event_result_sets_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_result_sets
    ADD CONSTRAINT event_result_sets_pkey PRIMARY KEY (id);

--
-- Name: event_results event_results_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_results
    ADD CONSTRAINT event_results_pkey PRIMARY KEY (id);

--
-- Name: event_slug_history event_slug_history_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_slug_history
    ADD CONSTRAINT event_slug_history_pkey PRIMARY KEY (id);

--
-- Name: events events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.events
    ADD CONSTRAINT events_pkey PRIMARY KEY (id);

--
-- Name: field_definitions field_definitions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.field_definitions
    ADD CONSTRAINT field_definitions_pkey PRIMARY KEY (id);

--
-- Name: leadership_handover_requests leadership_handover_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leadership_handover_requests
    ADD CONSTRAINT leadership_handover_requests_pkey PRIMARY KEY (id);

--
-- Name: mobile_auth_codes mobile_auth_codes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mobile_auth_codes
    ADD CONSTRAINT mobile_auth_codes_pkey PRIMARY KEY (code);

--
-- Name: notification_jobs notification_jobs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notification_jobs
    ADD CONSTRAINT notification_jobs_pkey PRIMARY KEY (id);

--
-- Name: notification_preferences notification_preferences_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notification_preferences
    ADD CONSTRAINT notification_preferences_pkey PRIMARY KEY (id);

--
-- Name: notifications notifications_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_pkey PRIMARY KEY (id);

--
-- Name: project_contributors project_contributors_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_contributors
    ADD CONSTRAINT project_contributors_pkey PRIMARY KEY (id);

--
-- Name: project_likes project_likes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_likes
    ADD CONSTRAINT project_likes_pkey PRIMARY KEY (id);

--
-- Name: project_links project_links_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_links
    ADD CONSTRAINT project_links_pkey PRIMARY KEY (id);

--
-- Name: project_moderation_actions project_moderation_actions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_moderation_actions
    ADD CONSTRAINT project_moderation_actions_pkey PRIMARY KEY (id);

--
-- Name: project_reports project_reports_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_reports
    ADD CONSTRAINT project_reports_pkey PRIMARY KEY (id);

--
-- Name: project_slug_history project_slug_history_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_slug_history
    ADD CONSTRAINT project_slug_history_pkey PRIMARY KEY (id);

--
-- Name: projects projects_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_pkey PRIMARY KEY (id);

--
-- Name: push_tokens push_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.push_tokens
    ADD CONSTRAINT push_tokens_pkey PRIMARY KEY (id);

--
-- Name: rate_limit_overrides rate_limit_overrides_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rate_limit_overrides
    ADD CONSTRAINT rate_limit_overrides_pkey PRIMARY KEY (id);

--
-- Name: rate_limit_settings rate_limit_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rate_limit_settings
    ADD CONSTRAINT rate_limit_settings_pkey PRIMARY KEY (bucket);

--
-- Name: refresh_tokens refresh_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refresh_tokens
    ADD CONSTRAINT refresh_tokens_pkey PRIMARY KEY (id);

--
-- Name: result_audit_logs result_audit_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_audit_logs
    ADD CONSTRAINT result_audit_logs_pkey PRIMARY KEY (id);

--
-- Name: result_notification_outbox result_notification_outbox_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_notification_outbox
    ADD CONSTRAINT result_notification_outbox_idempotency_key_key UNIQUE (idempotency_key);

--
-- Name: result_notification_outbox result_notification_outbox_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_notification_outbox
    ADD CONSTRAINT result_notification_outbox_pkey PRIMARY KEY (id);

--
-- Name: result_reports result_reports_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_reports
    ADD CONSTRAINT result_reports_pkey PRIMARY KEY (id);

--
-- Name: student_achievements student_achievements_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_achievements
    ADD CONSTRAINT student_achievements_pkey PRIMARY KEY (id);

--
-- Name: student_achievements student_achievements_user_award_revision_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_achievements
    ADD CONSTRAINT student_achievements_user_award_revision_key UNIQUE (user_id, award_id, revision_id);

--
-- Name: student_profile_curated_items student_profile_curated_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profile_curated_items
    ADD CONSTRAINT student_profile_curated_items_pkey PRIMARY KEY (id);

--
-- Name: student_profile_values student_profile_values_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profile_values
    ADD CONSTRAINT student_profile_values_pkey PRIMARY KEY (id);

--
-- Name: student_profiles student_profiles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profiles
    ADD CONSTRAINT student_profiles_pkey PRIMARY KEY (id);

--
-- Name: student_slug_history student_slug_history_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_slug_history
    ADD CONSTRAINT student_slug_history_pkey PRIMARY KEY (id);

--
-- Name: system_policies system_policies_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_policies
    ADD CONSTRAINT system_policies_pkey PRIMARY KEY (slug);

--
-- Name: teams teams_event_id_normalized_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.teams
    ADD CONSTRAINT teams_event_id_normalized_name_key UNIQUE (event_id, normalized_name);

--
-- Name: teams teams_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.teams
    ADD CONSTRAINT teams_pkey PRIMARY KEY (id);

--
-- Name: tekron_auth_tokens tekron_auth_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tekron_auth_tokens
    ADD CONSTRAINT tekron_auth_tokens_pkey PRIMARY KEY (token_hash);

--
-- Name: tekron_email_logs tekron_email_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tekron_email_logs
    ADD CONSTRAINT tekron_email_logs_pkey PRIMARY KEY (id);

--
-- Name: tekron_events tekron_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tekron_events
    ADD CONSTRAINT tekron_events_pkey PRIMARY KEY (id);

--
-- Name: tekron_profiles tekron_profiles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tekron_profiles
    ADD CONSTRAINT tekron_profiles_pkey PRIMARY KEY (id);

--
-- Name: tekron_registrations tekron_registrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tekron_registrations
    ADD CONSTRAINT tekron_registrations_pkey PRIMARY KEY (id);

--
-- Name: user_academic_profiles user_academic_profiles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_academic_profiles
    ADD CONSTRAINT user_academic_profiles_pkey PRIMARY KEY (id);

--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);

--
-- Name: academic_batches_program_id_admission_year_graduation_year_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX academic_batches_program_id_admission_year_graduation_year_key ON public.academic_batches USING btree (program_id, admission_year, graduation_year);

--
-- Name: academic_batches_program_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX academic_batches_program_id_idx ON public.academic_batches USING btree (program_id);

--
-- Name: academic_programs_code_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX academic_programs_code_key ON public.academic_programs USING btree (code);

--
-- Name: attendance_attempts_failure_reason_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX attendance_attempts_failure_reason_idx ON public.attendance_attempts USING btree (failure_reason);

--
-- Name: attendance_attempts_session_id_is_success_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX attendance_attempts_session_id_is_success_idx ON public.attendance_attempts USING btree (session_id, is_success);

--
-- Name: attendance_attempts_user_id_attempted_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX attendance_attempts_user_id_attempted_at_idx ON public.attendance_attempts USING btree (user_id, attempted_at);

--
-- Name: attendance_disputes_session_id_user_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX attendance_disputes_session_id_user_id_key ON public.attendance_disputes USING btree (session_id, user_id);

--
-- Name: attendance_records_session_id_user_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX attendance_records_session_id_user_id_key ON public.attendance_records USING btree (session_id, user_id);

--
-- Name: attendance_sessions_event_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX attendance_sessions_event_id_idx ON public.attendance_sessions USING btree (event_id);

--
-- Name: audit_logs_actor_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX audit_logs_actor_id_idx ON public.audit_logs USING btree (actor_id);

--
-- Name: audit_logs_entity_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX audit_logs_entity_id_idx ON public.audit_logs USING btree (entity_id);

--
-- Name: auth_events_created_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX auth_events_created_at_idx ON public.auth_events USING btree (created_at DESC);

--
-- Name: auth_events_event_type_created_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX auth_events_event_type_created_at_idx ON public.auth_events USING btree (event_type, created_at DESC);

--
-- Name: auth_events_network_class_created_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX auth_events_network_class_created_at_idx ON public.auth_events USING btree (network_class, created_at DESC);

--
-- Name: auth_events_platform_created_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX auth_events_platform_created_at_idx ON public.auth_events USING btree (platform, created_at DESC);

--
-- Name: auth_events_user_id_created_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX auth_events_user_id_created_at_idx ON public.auth_events USING btree (user_id, created_at DESC);

--
-- Name: authorized_students_normalized_email_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX authorized_students_normalized_email_key ON public.authorized_students USING btree (normalized_email);

--
-- Name: award_project_links_award_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX award_project_links_award_id_idx ON public.award_project_links USING btree (award_id);

--
-- Name: award_project_links_project_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX award_project_links_project_id_idx ON public.award_project_links USING btree (project_id);

--
-- Name: award_recipient_members_recipient_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX award_recipient_members_recipient_id_idx ON public.award_recipient_members USING btree (recipient_id);

--
-- Name: award_recipient_members_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX award_recipient_members_user_id_idx ON public.award_recipient_members USING btree (user_id);

--
-- Name: award_recipients_award_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX award_recipients_award_id_idx ON public.award_recipients USING btree (award_id);

--
-- Name: award_recipients_team_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX award_recipients_team_id_idx ON public.award_recipients USING btree (team_id);

--
-- Name: award_recipients_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX award_recipients_user_id_idx ON public.award_recipients USING btree (user_id);

--
-- Name: club_memberships_club_id_user_id_active_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX club_memberships_club_id_user_id_active_key ON public.club_memberships USING btree (club_id, user_id) WHERE (deleted_at IS NULL);

--
-- Name: club_memberships_club_id_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX club_memberships_club_id_user_id_idx ON public.club_memberships USING btree (club_id, user_id);

--
-- Name: club_memberships_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX club_memberships_user_id_idx ON public.club_memberships USING btree (user_id);

--
-- Name: clubs_name_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX clubs_name_idx ON public.clubs USING btree (name);

--
-- Name: clubs_name_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX clubs_name_key ON public.clubs USING btree (name);

--
-- Name: consumed_sse_tickets_expires_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX consumed_sse_tickets_expires_at_idx ON public.consumed_sse_tickets USING btree (expires_at);

--
-- Name: event_audience_batches_event_id_batch_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX event_audience_batches_event_id_batch_id_key ON public.event_audience_batches USING btree (event_id, batch_id);

--
-- Name: event_awards_revision_id_display_order_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX event_awards_revision_id_display_order_idx ON public.event_awards USING btree (revision_id, display_order);

--
-- Name: event_form_fields_event_id_field_definition_id_legacy_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX event_form_fields_event_id_field_definition_id_legacy_key ON public.event_form_fields USING btree (event_id, field_definition_id) WHERE (form_id IS NULL);

--
-- Name: event_form_fields_event_id_form_id_field_definition_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX event_form_fields_event_id_form_id_field_definition_id_key ON public.event_form_fields USING btree (event_id, form_id, field_definition_id);

--
-- Name: event_forms_event_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX event_forms_event_id_idx ON public.event_forms USING btree (event_id);

--
-- Name: event_forms_event_id_published_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX event_forms_event_id_published_at_idx ON public.event_forms USING btree (event_id, published_at);

--
-- Name: event_forms_release_at_notified_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX event_forms_release_at_notified_at_idx ON public.event_forms USING btree (release_at, notified_at);

--
-- Name: event_registration_responses_event_reg_id_field_def_legacy_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX event_registration_responses_event_reg_id_field_def_legacy_key ON public.event_registration_responses USING btree (event_registration_id, field_definition_id) WHERE (form_id IS NULL);

--
-- Name: event_registration_responses_event_registration_id_form_id__key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX event_registration_responses_event_registration_id_form_id__key ON public.event_registration_responses USING btree (event_registration_id, form_id, field_definition_id);

--
-- Name: event_registrations_event_id_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX event_registrations_event_id_user_id_idx ON public.event_registrations USING btree (event_id, user_id);

--
-- Name: event_registrations_event_user_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX event_registrations_event_user_idx ON public.event_registrations USING btree (event_id, user_id) WHERE (deleted_at IS NULL);

--
-- Name: event_registrations_team_id_event_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX event_registrations_team_id_event_id_idx ON public.event_registrations USING btree (team_id, event_id);

--
-- Name: event_registrations_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX event_registrations_user_id_idx ON public.event_registrations USING btree (user_id);

--
-- Name: event_result_revisions_result_set_id_status_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX event_result_revisions_result_set_id_status_idx ON public.event_result_revisions USING btree (result_set_id, status);

--
-- Name: event_results_event_id_user_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX event_results_event_id_user_id_key ON public.event_results USING btree (event_id, user_id);

--
-- Name: event_slug_history_event_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX event_slug_history_event_id_idx ON public.event_slug_history USING btree (event_id);

--
-- Name: event_slug_history_slug_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX event_slug_history_slug_key ON public.event_slug_history USING btree (slug);

--
-- Name: events_search_vector_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX events_search_vector_idx ON public.events USING gin (search_vector);

--
-- Name: events_slug_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX events_slug_key ON public.events USING btree (slug);

--
-- Name: events_start_time_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX events_start_time_idx ON public.events USING btree (start_time);

--
-- Name: events_state_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX events_state_idx ON public.events USING btree (state);

--
-- Name: field_definitions_key_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX field_definitions_key_key ON public.field_definitions USING btree (key);

--
-- Name: idx_notification_jobs_poll; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_jobs_poll ON public.notification_jobs USING btree (status, available_at) WHERE (status = ANY (ARRAY['PENDING'::public."NotificationJobStatus", 'RETRY_PENDING'::public."NotificationJobStatus"]));

--
-- Name: idx_notification_jobs_processing; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_jobs_processing ON public.notification_jobs USING btree (status, locked_at) WHERE (status = 'PROCESSING'::public."NotificationJobStatus");

--
-- Name: leadership_handover_requests_club_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX leadership_handover_requests_club_id_idx ON public.leadership_handover_requests USING btree (club_id);

--
-- Name: mobile_auth_codes_expires_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX mobile_auth_codes_expires_at_idx ON public.mobile_auth_codes USING btree (expires_at);

--
-- Name: notification_jobs_idempotency_key_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX notification_jobs_idempotency_key_key ON public.notification_jobs USING btree (idempotency_key);

--
-- Name: notification_preferences_user_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX notification_preferences_user_id_key ON public.notification_preferences USING btree (user_id);

--
-- Name: notifications_idempotency_key_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX notifications_idempotency_key_key ON public.notifications USING btree (idempotency_key);

--
-- Name: notifications_user_id_created_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX notifications_user_id_created_at_idx ON public.notifications USING btree (user_id, created_at DESC);

--
-- Name: notifications_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX notifications_user_id_idx ON public.notifications USING btree (user_id);

--
-- Name: notifications_user_id_read_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX notifications_user_id_read_at_idx ON public.notifications USING btree (user_id, read_at);

--
-- Name: project_contributors_invited_email_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_contributors_invited_email_idx ON public.project_contributors USING btree (invited_email);

--
-- Name: project_contributors_project_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_contributors_project_id_idx ON public.project_contributors USING btree (project_id);

--
-- Name: project_contributors_project_id_user_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX project_contributors_project_id_user_id_key ON public.project_contributors USING btree (project_id, user_id);

--
-- Name: project_contributors_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_contributors_user_id_idx ON public.project_contributors USING btree (user_id);

--
-- Name: project_likes_project_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_likes_project_id_idx ON public.project_likes USING btree (project_id);

--
-- Name: project_likes_project_id_user_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX project_likes_project_id_user_id_key ON public.project_likes USING btree (project_id, user_id);

--
-- Name: project_likes_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_likes_user_id_idx ON public.project_likes USING btree (user_id);

--
-- Name: project_links_project_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_links_project_id_idx ON public.project_links USING btree (project_id);

--
-- Name: project_moderation_actions_actor_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_moderation_actions_actor_id_idx ON public.project_moderation_actions USING btree (actor_id);

--
-- Name: project_moderation_actions_project_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_moderation_actions_project_id_idx ON public.project_moderation_actions USING btree (project_id);

--
-- Name: project_reports_project_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_reports_project_id_idx ON public.project_reports USING btree (project_id);

--
-- Name: project_reports_project_id_reporter_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX project_reports_project_id_reporter_id_key ON public.project_reports USING btree (project_id, reporter_id) WHERE (reporter_id IS NOT NULL);

--
-- Name: project_reports_status_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_reports_status_idx ON public.project_reports USING btree (status);

--
-- Name: project_slug_history_project_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_slug_history_project_id_idx ON public.project_slug_history USING btree (project_id);

--
-- Name: project_slug_history_slug_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX project_slug_history_slug_key ON public.project_slug_history USING btree (slug);

--
-- Name: projects_category_visibility_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX projects_category_visibility_idx ON public.projects USING btree (category, visibility);

--
-- Name: projects_deleted_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX projects_deleted_at_idx ON public.projects USING btree (deleted_at);

--
-- Name: projects_owner_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX projects_owner_id_idx ON public.projects USING btree (owner_id);

--
-- Name: projects_slug_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX projects_slug_key ON public.projects USING btree (slug);

--
-- Name: projects_visibility_published_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX projects_visibility_published_at_idx ON public.projects USING btree (visibility, published_at);

--
-- Name: push_tokens_device_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX push_tokens_device_id_key ON public.push_tokens USING btree (device_id);

--
-- Name: push_tokens_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX push_tokens_user_id_idx ON public.push_tokens USING btree (user_id);

--
-- Name: rate_limit_overrides_expires_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX rate_limit_overrides_expires_at_idx ON public.rate_limit_overrides USING btree (expires_at);

--
-- Name: rate_limit_overrides_subject_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX rate_limit_overrides_subject_idx ON public.rate_limit_overrides USING btree (subject_type, subject, expires_at);

--
-- Name: refresh_tokens_expires_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX refresh_tokens_expires_at_idx ON public.refresh_tokens USING btree (expires_at);

--
-- Name: refresh_tokens_family_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX refresh_tokens_family_id_idx ON public.refresh_tokens USING btree (family_id);

--
-- Name: refresh_tokens_token_hash_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX refresh_tokens_token_hash_key ON public.refresh_tokens USING btree (token_hash);

--
-- Name: refresh_tokens_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX refresh_tokens_user_id_idx ON public.refresh_tokens USING btree (user_id);

--
-- Name: result_audit_logs_actor_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX result_audit_logs_actor_id_idx ON public.result_audit_logs USING btree (actor_id);

--
-- Name: result_audit_logs_result_set_id_created_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX result_audit_logs_result_set_id_created_at_idx ON public.result_audit_logs USING btree (result_set_id, created_at);

--
-- Name: result_notification_outbox_result_set_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX result_notification_outbox_result_set_id_idx ON public.result_notification_outbox USING btree (result_set_id);

--
-- Name: result_notification_outbox_status_attempt_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX result_notification_outbox_status_attempt_idx ON public.result_notification_outbox USING btree (delivery_status, attempt_count);

--
-- Name: result_reports_result_set_id_status_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX result_reports_result_set_id_status_idx ON public.result_reports USING btree (result_set_id, status);

--
-- Name: result_reports_set_rev_reporter_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX result_reports_set_rev_reporter_key ON public.result_reports USING btree (result_set_id, revision_id, reporter_id) WHERE (reporter_id IS NOT NULL);

--
-- Name: student_achievements_event_id_is_active_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX student_achievements_event_id_is_active_idx ON public.student_achievements USING btree (event_id, is_active);

--
-- Name: student_achievements_user_id_is_active_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX student_achievements_user_id_is_active_idx ON public.student_achievements USING btree (user_id, is_active);

--
-- Name: student_profile_curated_items_user_id_item_type_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX student_profile_curated_items_user_id_item_type_idx ON public.student_profile_curated_items USING btree (user_id, item_type);

--
-- Name: student_profile_curated_items_user_id_item_type_source_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX student_profile_curated_items_user_id_item_type_source_id_key ON public.student_profile_curated_items USING btree (user_id, item_type, source_id);

--
-- Name: student_profile_values_user_id_field_definition_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX student_profile_values_user_id_field_definition_id_key ON public.student_profile_values USING btree (user_id, field_definition_id);

--
-- Name: student_profiles_directory_listed_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX student_profiles_directory_listed_idx ON public.student_profiles USING btree (directory_listed);

--
-- Name: student_profiles_slug_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX student_profiles_slug_key ON public.student_profiles USING btree (slug);

--
-- Name: student_profiles_user_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX student_profiles_user_id_key ON public.student_profiles USING btree (user_id);

--
-- Name: student_slug_history_slug_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX student_slug_history_slug_key ON public.student_slug_history USING btree (slug);

--
-- Name: student_slug_history_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX student_slug_history_user_id_idx ON public.student_slug_history USING btree (user_id);

--
-- Name: system_policies_published_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX system_policies_published_at_idx ON public.system_policies USING btree (published_at);

--
-- Name: teams_id_event_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX teams_id_event_id_key ON public.teams USING btree (id, event_id);

--
-- Name: tekron_auth_tokens_email_kind_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX tekron_auth_tokens_email_kind_idx ON public.tekron_auth_tokens USING btree (email, kind);

--
-- Name: tekron_auth_tokens_expires_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX tekron_auth_tokens_expires_at_idx ON public.tekron_auth_tokens USING btree (expires_at);

--
-- Name: tekron_email_logs_recipient_email_template_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX tekron_email_logs_recipient_email_template_key ON public.tekron_email_logs USING btree (recipient_email, template);

--
-- Name: tekron_email_logs_status_created_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX tekron_email_logs_status_created_at_idx ON public.tekron_email_logs USING btree (status, created_at);

--
-- Name: tekron_events_slug_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX tekron_events_slug_key ON public.tekron_events USING btree (slug);

--
-- Name: tekron_profiles_email_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX tekron_profiles_email_key ON public.tekron_profiles USING btree (email);

--
-- Name: tekron_registrations_email_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX tekron_registrations_email_idx ON public.tekron_registrations USING btree (email);

--
-- Name: tekron_registrations_tekron_event_id_email_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX tekron_registrations_tekron_event_id_email_key ON public.tekron_registrations USING btree (tekron_event_id, email);

--
-- Name: user_academic_profiles_batch_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX user_academic_profiles_batch_id_idx ON public.user_academic_profiles USING btree (batch_id);

--
-- Name: user_academic_profiles_user_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX user_academic_profiles_user_id_key ON public.user_academic_profiles USING btree (user_id);

--
-- Name: users_email_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX users_email_idx ON public.users USING btree (email);

--
-- Name: users_email_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX users_email_key ON public.users USING btree (email);

--
-- Name: users_google_sub_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX users_google_sub_idx ON public.users USING btree (google_sub);

--
-- Name: users_google_sub_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX users_google_sub_key ON public.users USING btree (google_sub);

--
-- Name: attendance_records audit_attendance_records_trigger; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER audit_attendance_records_trigger AFTER INSERT OR DELETE OR UPDATE ON public.attendance_records FOR EACH ROW EXECUTE FUNCTION public.audit_attendance_records_changes();

--
-- Name: club_memberships audit_club_memberships_trigger; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER audit_club_memberships_trigger AFTER INSERT OR DELETE OR UPDATE ON public.club_memberships FOR EACH ROW EXECUTE FUNCTION public.audit_club_membership_changes();

--
-- Name: users enforce_global_role_protection; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER enforce_global_role_protection BEFORE UPDATE ON public.users FOR EACH ROW EXECUTE FUNCTION public.prevent_global_role_escalation();

--
-- Name: events trg_check_event_registration_mode_invariants; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trg_check_event_registration_mode_invariants BEFORE UPDATE OF registration_mode, state, registration_start_time, registration_end_time, end_time ON public.events FOR EACH ROW EXECUTE FUNCTION public.check_event_registration_mode_invariants();

--
-- Name: rate_limit_overrides trg_rate_limit_overrides_notify; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trg_rate_limit_overrides_notify AFTER INSERT OR DELETE OR UPDATE ON public.rate_limit_overrides FOR EACH STATEMENT EXECUTE FUNCTION public.notify_rate_limit_changed();

--
-- Name: rate_limit_settings trg_rate_limit_settings_notify; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trg_rate_limit_settings_notify AFTER INSERT OR DELETE OR UPDATE ON public.rate_limit_settings FOR EACH STATEMENT EXECUTE FUNCTION public.notify_rate_limit_changed();

--
-- Name: project_likes trigger_sync_project_like_count; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trigger_sync_project_like_count AFTER INSERT OR DELETE ON public.project_likes FOR EACH ROW EXECUTE FUNCTION public.sync_project_like_count();

--
-- Name: users trigger_user_student_provision; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trigger_user_student_provision AFTER INSERT OR UPDATE OF global_role, deleted_at ON public.users FOR EACH ROW EXECUTE FUNCTION public.on_user_student_provision();

--
-- Name: academic_batches academic_batches_program_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.academic_batches
    ADD CONSTRAINT academic_batches_program_id_fkey FOREIGN KEY (program_id) REFERENCES public.academic_programs(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: announcements announcements_club_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.announcements
    ADD CONSTRAINT announcements_club_id_fkey FOREIGN KEY (club_id) REFERENCES public.clubs(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: announcements announcements_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.announcements
    ADD CONSTRAINT announcements_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: attendance_attempts attendance_attempts_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_attempts
    ADD CONSTRAINT attendance_attempts_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.attendance_sessions(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: attendance_attempts attendance_attempts_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_attempts
    ADD CONSTRAINT attendance_attempts_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: attendance_disputes attendance_disputes_attendance_record_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_disputes
    ADD CONSTRAINT attendance_disputes_attendance_record_id_fkey FOREIGN KEY (attendance_record_id) REFERENCES public.attendance_records(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: attendance_disputes attendance_disputes_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_disputes
    ADD CONSTRAINT attendance_disputes_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: attendance_disputes attendance_disputes_reviewed_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_disputes
    ADD CONSTRAINT attendance_disputes_reviewed_by_fkey FOREIGN KEY (reviewed_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: attendance_disputes attendance_disputes_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_disputes
    ADD CONSTRAINT attendance_disputes_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.attendance_sessions(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: attendance_disputes attendance_disputes_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_disputes
    ADD CONSTRAINT attendance_disputes_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: attendance_records attendance_records_marked_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_records
    ADD CONSTRAINT attendance_records_marked_by_fkey FOREIGN KEY (marked_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: attendance_records attendance_records_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_records
    ADD CONSTRAINT attendance_records_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.attendance_sessions(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: attendance_records attendance_records_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_records
    ADD CONSTRAINT attendance_records_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: attendance_sessions attendance_sessions_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_sessions
    ADD CONSTRAINT attendance_sessions_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: attendance_sessions attendance_sessions_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_sessions
    ADD CONSTRAINT attendance_sessions_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: audit_logs audit_logs_actor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: auth_events auth_events_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.auth_events
    ADD CONSTRAINT auth_events_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: award_project_links award_project_links_award_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_project_links
    ADD CONSTRAINT award_project_links_award_id_fkey FOREIGN KEY (award_id) REFERENCES public.event_awards(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: award_project_links award_project_links_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_project_links
    ADD CONSTRAINT award_project_links_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: award_recipient_members award_recipient_members_recipient_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_recipient_members
    ADD CONSTRAINT award_recipient_members_recipient_id_fkey FOREIGN KEY (recipient_id) REFERENCES public.award_recipients(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: award_recipient_members award_recipient_members_registration_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_recipient_members
    ADD CONSTRAINT award_recipient_members_registration_id_fkey FOREIGN KEY (registration_id) REFERENCES public.event_registrations(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: award_recipient_members award_recipient_members_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_recipient_members
    ADD CONSTRAINT award_recipient_members_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: award_recipients award_recipients_award_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_recipients
    ADD CONSTRAINT award_recipients_award_id_fkey FOREIGN KEY (award_id) REFERENCES public.event_awards(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: award_recipients award_recipients_exception_authorized_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_recipients
    ADD CONSTRAINT award_recipients_exception_authorized_by_fkey FOREIGN KEY (exception_authorized_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: award_recipients award_recipients_registration_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_recipients
    ADD CONSTRAINT award_recipients_registration_id_fkey FOREIGN KEY (registration_id) REFERENCES public.event_registrations(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: award_recipients award_recipients_team_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_recipients
    ADD CONSTRAINT award_recipients_team_id_fkey FOREIGN KEY (team_id) REFERENCES public.teams(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: award_recipients award_recipients_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.award_recipients
    ADD CONSTRAINT award_recipients_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: club_memberships club_memberships_club_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.club_memberships
    ADD CONSTRAINT club_memberships_club_id_fkey FOREIGN KEY (club_id) REFERENCES public.clubs(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: club_memberships club_memberships_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.club_memberships
    ADD CONSTRAINT club_memberships_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_audience_batches event_audience_batches_batch_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_audience_batches
    ADD CONSTRAINT event_audience_batches_batch_id_fkey FOREIGN KEY (batch_id) REFERENCES public.academic_batches(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_audience_batches event_audience_batches_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_audience_batches
    ADD CONSTRAINT event_audience_batches_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_awards event_awards_revision_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_awards
    ADD CONSTRAINT event_awards_revision_id_fkey FOREIGN KEY (revision_id) REFERENCES public.event_result_revisions(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: event_clubs event_clubs_club_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_clubs
    ADD CONSTRAINT event_clubs_club_id_fkey FOREIGN KEY (club_id) REFERENCES public.clubs(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_clubs event_clubs_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_clubs
    ADD CONSTRAINT event_clubs_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_form_fields event_form_fields_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_form_fields
    ADD CONSTRAINT event_form_fields_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_form_fields event_form_fields_field_definition_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_form_fields
    ADD CONSTRAINT event_form_fields_field_definition_id_fkey FOREIGN KEY (field_definition_id) REFERENCES public.field_definitions(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_form_fields event_form_fields_form_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_form_fields
    ADD CONSTRAINT event_form_fields_form_id_fkey FOREIGN KEY (form_id) REFERENCES public.event_forms(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: event_forms event_forms_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_forms
    ADD CONSTRAINT event_forms_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_registration_responses event_registration_responses_event_registration_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_registration_responses
    ADD CONSTRAINT event_registration_responses_event_registration_id_fkey FOREIGN KEY (event_registration_id) REFERENCES public.event_registrations(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: event_registration_responses event_registration_responses_field_definition_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_registration_responses
    ADD CONSTRAINT event_registration_responses_field_definition_id_fkey FOREIGN KEY (field_definition_id) REFERENCES public.field_definitions(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_registration_responses event_registration_responses_form_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_registration_responses
    ADD CONSTRAINT event_registration_responses_form_id_fkey FOREIGN KEY (form_id) REFERENCES public.event_forms(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_registrations event_registrations_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_registrations
    ADD CONSTRAINT event_registrations_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_registrations event_registrations_team_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_registrations
    ADD CONSTRAINT event_registrations_team_id_fkey FOREIGN KEY (team_id) REFERENCES public.teams(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: event_registrations event_registrations_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_registrations
    ADD CONSTRAINT event_registrations_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_result_revisions event_result_revisions_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_result_revisions
    ADD CONSTRAINT event_result_revisions_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_result_revisions event_result_revisions_published_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_result_revisions
    ADD CONSTRAINT event_result_revisions_published_by_fkey FOREIGN KEY (published_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: event_result_revisions event_result_revisions_restored_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_result_revisions
    ADD CONSTRAINT event_result_revisions_restored_by_fkey FOREIGN KEY (restored_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: event_result_revisions event_result_revisions_result_set_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_result_revisions
    ADD CONSTRAINT event_result_revisions_result_set_id_fkey FOREIGN KEY (result_set_id) REFERENCES public.event_result_sets(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: event_result_revisions event_result_revisions_withdrawn_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_result_revisions
    ADD CONSTRAINT event_result_revisions_withdrawn_by_fkey FOREIGN KEY (withdrawn_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: event_result_sets event_result_sets_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_result_sets
    ADD CONSTRAINT event_result_sets_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: event_results event_results_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_results
    ADD CONSTRAINT event_results_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_results event_results_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_results
    ADD CONSTRAINT event_results_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_results event_results_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_results
    ADD CONSTRAINT event_results_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: event_slug_history event_slug_history_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_slug_history
    ADD CONSTRAINT event_slug_history_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: events events_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.events
    ADD CONSTRAINT events_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: field_definitions field_definitions_created_by_club_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.field_definitions
    ADD CONSTRAINT field_definitions_created_by_club_id_fkey FOREIGN KEY (created_by_club_id) REFERENCES public.clubs(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: event_registrations fk_team_event; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_registrations
    ADD CONSTRAINT fk_team_event FOREIGN KEY (team_id, event_id) REFERENCES public.teams(id, event_id);

--
-- Name: leadership_handover_requests leadership_handover_requests_club_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leadership_handover_requests
    ADD CONSTRAINT leadership_handover_requests_club_id_fkey FOREIGN KEY (club_id) REFERENCES public.clubs(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: leadership_handover_requests leadership_handover_requests_faculty_mentor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leadership_handover_requests
    ADD CONSTRAINT leadership_handover_requests_faculty_mentor_id_fkey FOREIGN KEY (faculty_mentor_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: leadership_handover_requests leadership_handover_requests_initiated_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leadership_handover_requests
    ADD CONSTRAINT leadership_handover_requests_initiated_by_fkey FOREIGN KEY (initiated_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: leadership_handover_requests leadership_handover_requests_successor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leadership_handover_requests
    ADD CONSTRAINT leadership_handover_requests_successor_id_fkey FOREIGN KEY (successor_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: notification_preferences notification_preferences_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notification_preferences
    ADD CONSTRAINT notification_preferences_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: notifications notifications_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: project_contributors project_contributors_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_contributors
    ADD CONSTRAINT project_contributors_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: project_contributors project_contributors_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_contributors
    ADD CONSTRAINT project_contributors_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: project_likes project_likes_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_likes
    ADD CONSTRAINT project_likes_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: project_likes project_likes_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_likes
    ADD CONSTRAINT project_likes_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: project_links project_links_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_links
    ADD CONSTRAINT project_links_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: project_moderation_actions project_moderation_actions_actor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_moderation_actions
    ADD CONSTRAINT project_moderation_actions_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: project_moderation_actions project_moderation_actions_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_moderation_actions
    ADD CONSTRAINT project_moderation_actions_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: project_reports project_reports_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_reports
    ADD CONSTRAINT project_reports_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: project_reports project_reports_reporter_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_reports
    ADD CONSTRAINT project_reports_reporter_id_fkey FOREIGN KEY (reporter_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: project_reports project_reports_resolved_by_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_reports
    ADD CONSTRAINT project_reports_resolved_by_id_fkey FOREIGN KEY (resolved_by_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: project_slug_history project_slug_history_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_slug_history
    ADD CONSTRAINT project_slug_history_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: projects projects_owner_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: push_tokens push_tokens_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.push_tokens
    ADD CONSTRAINT push_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: rate_limit_overrides rate_limit_overrides_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rate_limit_overrides
    ADD CONSTRAINT rate_limit_overrides_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: rate_limit_settings rate_limit_settings_updated_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rate_limit_settings
    ADD CONSTRAINT rate_limit_settings_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: refresh_tokens refresh_tokens_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refresh_tokens
    ADD CONSTRAINT refresh_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: result_audit_logs result_audit_logs_actor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_audit_logs
    ADD CONSTRAINT result_audit_logs_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: result_audit_logs result_audit_logs_result_set_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_audit_logs
    ADD CONSTRAINT result_audit_logs_result_set_id_fkey FOREIGN KEY (result_set_id) REFERENCES public.event_result_sets(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: result_audit_logs result_audit_logs_revision_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_audit_logs
    ADD CONSTRAINT result_audit_logs_revision_id_fkey FOREIGN KEY (revision_id) REFERENCES public.event_result_revisions(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: result_notification_outbox result_notification_outbox_recipient_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_notification_outbox
    ADD CONSTRAINT result_notification_outbox_recipient_user_id_fkey FOREIGN KEY (recipient_user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: result_notification_outbox result_notification_outbox_result_set_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_notification_outbox
    ADD CONSTRAINT result_notification_outbox_result_set_id_fkey FOREIGN KEY (result_set_id) REFERENCES public.event_result_sets(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: result_notification_outbox result_notification_outbox_revision_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_notification_outbox
    ADD CONSTRAINT result_notification_outbox_revision_id_fkey FOREIGN KEY (revision_id) REFERENCES public.event_result_revisions(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: result_reports result_reports_reporter_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_reports
    ADD CONSTRAINT result_reports_reporter_id_fkey FOREIGN KEY (reporter_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: result_reports result_reports_resolved_by_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_reports
    ADD CONSTRAINT result_reports_resolved_by_id_fkey FOREIGN KEY (resolved_by_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: result_reports result_reports_result_set_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_reports
    ADD CONSTRAINT result_reports_result_set_id_fkey FOREIGN KEY (result_set_id) REFERENCES public.event_result_sets(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: result_reports result_reports_revision_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.result_reports
    ADD CONSTRAINT result_reports_revision_id_fkey FOREIGN KEY (revision_id) REFERENCES public.event_result_revisions(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: student_achievements student_achievements_award_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_achievements
    ADD CONSTRAINT student_achievements_award_id_fkey FOREIGN KEY (award_id) REFERENCES public.event_awards(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: student_achievements student_achievements_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_achievements
    ADD CONSTRAINT student_achievements_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: student_achievements student_achievements_linked_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_achievements
    ADD CONSTRAINT student_achievements_linked_project_id_fkey FOREIGN KEY (linked_project_id) REFERENCES public.projects(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: student_achievements student_achievements_recipient_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_achievements
    ADD CONSTRAINT student_achievements_recipient_id_fkey FOREIGN KEY (recipient_id) REFERENCES public.award_recipients(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: student_achievements student_achievements_result_set_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_achievements
    ADD CONSTRAINT student_achievements_result_set_id_fkey FOREIGN KEY (result_set_id) REFERENCES public.event_result_sets(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: student_achievements student_achievements_revision_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_achievements
    ADD CONSTRAINT student_achievements_revision_id_fkey FOREIGN KEY (revision_id) REFERENCES public.event_result_revisions(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: student_achievements student_achievements_team_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_achievements
    ADD CONSTRAINT student_achievements_team_id_fkey FOREIGN KEY (team_id) REFERENCES public.teams(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: student_achievements student_achievements_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_achievements
    ADD CONSTRAINT student_achievements_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: student_profile_curated_items student_profile_curated_items_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profile_curated_items
    ADD CONSTRAINT student_profile_curated_items_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: student_profile_values student_profile_values_field_definition_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profile_values
    ADD CONSTRAINT student_profile_values_field_definition_id_fkey FOREIGN KEY (field_definition_id) REFERENCES public.field_definitions(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: student_profile_values student_profile_values_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profile_values
    ADD CONSTRAINT student_profile_values_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: student_profiles student_profiles_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profiles
    ADD CONSTRAINT student_profiles_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: student_slug_history student_slug_history_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_slug_history
    ADD CONSTRAINT student_slug_history_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: system_policies system_policies_published_by_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_policies
    ADD CONSTRAINT system_policies_published_by_id_fkey FOREIGN KEY (published_by_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: teams teams_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.teams
    ADD CONSTRAINT teams_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: teams teams_leader_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.teams
    ADD CONSTRAINT teams_leader_id_fkey FOREIGN KEY (leader_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: tekron_registrations tekron_registrations_tekron_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tekron_registrations
    ADD CONSTRAINT tekron_registrations_tekron_event_id_fkey FOREIGN KEY (tekron_event_id) REFERENCES public.tekron_events(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: user_academic_profiles user_academic_profiles_assigned_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_academic_profiles
    ADD CONSTRAINT user_academic_profiles_assigned_by_fkey FOREIGN KEY (assigned_by) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: user_academic_profiles user_academic_profiles_batch_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_academic_profiles
    ADD CONSTRAINT user_academic_profiles_batch_id_fkey FOREIGN KEY (batch_id) REFERENCES public.academic_batches(id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: user_academic_profiles user_academic_profiles_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_academic_profiles
    ADD CONSTRAINT user_academic_profiles_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: tekron_email_logs Admin or system reads tekron_email_logs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Admin or system reads tekron_email_logs" ON public.tekron_email_logs FOR SELECT USING ((public.is_tekron_admin() OR public.is_tekron_system()));

--
-- Name: tekron_email_logs Admin or system updates tekron_email_logs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Admin or system updates tekron_email_logs" ON public.tekron_email_logs FOR UPDATE USING ((public.is_tekron_admin() OR public.is_tekron_system())) WITH CHECK ((public.is_tekron_admin() OR public.is_tekron_system()));

--
-- Name: tekron_email_logs Admin queues tekron_email_logs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Admin queues tekron_email_logs" ON public.tekron_email_logs FOR INSERT WITH CHECK (public.is_tekron_admin());

--
-- Name: tekron_registrations Admin updates tekron_registrations; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Admin updates tekron_registrations" ON public.tekron_registrations FOR UPDATE USING (public.is_tekron_admin()) WITH CHECK (public.is_tekron_admin());

--
-- Name: project_contributors Allow ALL on project_contributors; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow ALL on project_contributors" ON public.project_contributors USING ((((public.current_user_id() IS NOT NULL) AND (user_id = public.current_user_id())) OR ((public.current_user_id() IS NOT NULL) AND (invited_email = ( SELECT users.email
   FROM public.users
  WHERE (users.id = public.current_user_id())))) OR ((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.projects p
  WHERE ((p.id = project_contributors.project_id) AND (p.owner_id = public.current_user_id()))))) OR ((public.current_user_id() IS NOT NULL) AND (public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text])))));

--
-- Name: project_links Allow ALL on project_links; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow ALL on project_links" ON public.project_links USING ((EXISTS ( SELECT 1
   FROM public.projects p
  WHERE ((p.id = project_links.project_id) AND (((public.current_user_id() IS NOT NULL) AND (p.owner_id = public.current_user_id())) OR ((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
           FROM public.users u
          WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))))))));

--
-- Name: project_slug_history Allow ALL on project_slug_history; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow ALL on project_slug_history" ON public.project_slug_history USING (((public.current_user_id() IS NOT NULL) AND ((EXISTS ( SELECT 1
   FROM public.projects p
  WHERE ((p.id = project_slug_history.project_id) AND (p.owner_id = public.current_user_id())))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))));

--
-- Name: clubs Allow CLUB_ADMIN to UPDATE clubs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow CLUB_ADMIN to UPDATE clubs" ON public.clubs FOR UPDATE USING (public.has_club_role(id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text])) WITH CHECK (public.has_club_role(id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text]));

--
-- Name: attendance_records Allow DELETE on attendance_records; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow DELETE on attendance_records" ON public.attendance_records FOR DELETE USING ((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole")))));

--
-- Name: attendance_sessions Allow DELETE on attendance_sessions; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow DELETE on attendance_sessions" ON public.attendance_sessions FOR DELETE USING ((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))));

--
-- Name: event_clubs Allow DELETE on event_clubs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow DELETE on event_clubs" ON public.event_clubs FOR DELETE USING ((public.has_club_role(club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]) OR (EXISTS ( SELECT 1
   FROM public.events e
  WHERE ((e.id = event_clubs.event_id) AND (e.created_by = public.current_user_id())))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs primary_ec
  WHERE ((primary_ec.event_id = primary_ec.event_id) AND (primary_ec.is_primary = true) AND public.has_club_role(primary_ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: event_registrations Allow DELETE on event_registrations; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow DELETE on event_registrations" ON public.event_registrations FOR DELETE USING ((user_id = public.current_user_id()));

--
-- Name: event_results Allow DELETE on event_results; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow DELETE on event_results" ON public.event_results FOR DELETE USING ((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole")))));

--
-- Name: project_likes Allow DELETE on project_likes; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow DELETE on project_likes" ON public.project_likes FOR DELETE USING (((public.current_user_id() IS NOT NULL) AND ((user_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))));

--
-- Name: projects Allow DELETE on projects; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow DELETE on projects" ON public.projects FOR DELETE USING ((((public.current_user_id() IS NOT NULL) AND (owner_id = public.current_user_id())) OR ((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))));

--
-- Name: system_policies Allow DELETE on system_policies; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow DELETE on system_policies" ON public.system_policies FOR DELETE TO nst_app USING (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: teams Allow DELETE on teams; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow DELETE on teams" ON public.teams FOR DELETE USING (((leader_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: attendance_attempts Allow INSERT on attendance_attempts; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on attendance_attempts" ON public.attendance_attempts FOR INSERT TO nst_app WITH CHECK (((user_id = public.current_user_id()) OR (public.current_user_id() IS NULL)));

--
-- Name: attendance_disputes Allow INSERT on attendance_disputes; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on attendance_disputes" ON public.attendance_disputes FOR INSERT WITH CHECK ((user_id = public.current_user_id()));

--
-- Name: attendance_records Allow INSERT on attendance_records; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on attendance_records" ON public.attendance_records FOR INSERT WITH CHECK (((marked_by = public.current_user_id()) OR (user_id = public.current_user_id())));

--
-- Name: attendance_sessions Allow INSERT on attendance_sessions; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on attendance_sessions" ON public.attendance_sessions FOR INSERT WITH CHECK (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = ec.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: audit_logs Allow INSERT on audit_logs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on audit_logs" ON public.audit_logs FOR INSERT TO nst_app WITH CHECK (((actor_id = public.current_user_id()) OR (public.current_user_id() IS NULL)));

--
-- Name: event_clubs Allow INSERT on event_clubs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on event_clubs" ON public.event_clubs FOR INSERT WITH CHECK ((public.has_club_role(club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]) OR (EXISTS ( SELECT 1
   FROM public.events e
  WHERE ((e.id = event_clubs.event_id) AND (e.created_by = public.current_user_id())))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs primary_ec
  WHERE ((primary_ec.event_id = primary_ec.event_id) AND (primary_ec.is_primary = true) AND public.has_club_role(primary_ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: event_registrations Allow INSERT on event_registrations; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on event_registrations" ON public.event_registrations FOR INSERT WITH CHECK ((user_id = public.current_user_id()));

--
-- Name: event_results Allow INSERT on event_results; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on event_results" ON public.event_results FOR INSERT WITH CHECK (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_results.event_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: event_slug_history Allow INSERT on event_slug_history; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on event_slug_history" ON public.event_slug_history FOR INSERT WITH CHECK ((public.current_user_id() IS NOT NULL));

--
-- Name: events Allow INSERT on events; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on events" ON public.events FOR INSERT WITH CHECK (((state = 'DRAFT'::public."EventState") AND ((EXISTS ( SELECT 1
   FROM public.club_memberships cm
  WHERE ((cm.user_id = public.current_user_id()) AND ((cm.role)::text = ANY (ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text])) AND (cm.deleted_at IS NULL)))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))));

--
-- Name: project_likes Allow INSERT on project_likes; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on project_likes" ON public.project_likes FOR INSERT WITH CHECK (((public.current_user_id() IS NOT NULL) AND (user_id = public.current_user_id()) AND (EXISTS ( SELECT 1
   FROM public.projects p
  WHERE ((p.id = project_likes.project_id) AND (p.visibility = 'PUBLISHED'::public."ProjectVisibility") AND (p.deleted_at IS NULL) AND (p.owner_id <> public.current_user_id()))))));

--
-- Name: project_moderation_actions Allow INSERT on project_moderation_actions; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on project_moderation_actions" ON public.project_moderation_actions FOR INSERT WITH CHECK (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: project_reports Allow INSERT on project_reports; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on project_reports" ON public.project_reports FOR INSERT WITH CHECK (true);

--
-- Name: projects Allow INSERT on projects; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on projects" ON public.projects FOR INSERT WITH CHECK (((public.current_user_id() IS NOT NULL) AND (owner_id = public.current_user_id())));

--
-- Name: system_policies Allow INSERT on system_policies; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on system_policies" ON public.system_policies FOR INSERT TO nst_app WITH CHECK (((public.current_user_id() IS NULL) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: teams Allow INSERT on teams; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow INSERT on teams" ON public.teams FOR INSERT WITH CHECK ((public.current_user_id() IS NOT NULL));

--
-- Name: rate_limit_overrides Allow PLATFORM_ADMIN DELETE on rate_limit_overrides; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow PLATFORM_ADMIN DELETE on rate_limit_overrides" ON public.rate_limit_overrides FOR DELETE TO nst_app USING (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: rate_limit_settings Allow PLATFORM_ADMIN DELETE on rate_limit_settings; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow PLATFORM_ADMIN DELETE on rate_limit_settings" ON public.rate_limit_settings FOR DELETE TO nst_app USING (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: rate_limit_overrides Allow PLATFORM_ADMIN INSERT on rate_limit_overrides; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow PLATFORM_ADMIN INSERT on rate_limit_overrides" ON public.rate_limit_overrides FOR INSERT TO nst_app WITH CHECK (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: rate_limit_settings Allow PLATFORM_ADMIN INSERT on rate_limit_settings; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow PLATFORM_ADMIN INSERT on rate_limit_settings" ON public.rate_limit_settings FOR INSERT TO nst_app WITH CHECK (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: auth_events Allow PLATFORM_ADMIN SELECT on auth_events; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow PLATFORM_ADMIN SELECT on auth_events" ON public.auth_events FOR SELECT TO nst_app USING (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: rate_limit_overrides Allow PLATFORM_ADMIN SELECT on rate_limit_overrides; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow PLATFORM_ADMIN SELECT on rate_limit_overrides" ON public.rate_limit_overrides FOR SELECT USING (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: rate_limit_settings Allow PLATFORM_ADMIN SELECT on rate_limit_settings; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow PLATFORM_ADMIN SELECT on rate_limit_settings" ON public.rate_limit_settings FOR SELECT USING (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: rate_limit_overrides Allow PLATFORM_ADMIN UPDATE on rate_limit_overrides; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow PLATFORM_ADMIN UPDATE on rate_limit_overrides" ON public.rate_limit_overrides FOR UPDATE TO nst_app USING (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: rate_limit_settings Allow PLATFORM_ADMIN UPDATE on rate_limit_settings; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow PLATFORM_ADMIN UPDATE on rate_limit_settings" ON public.rate_limit_settings FOR UPDATE TO nst_app USING (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: clubs Allow PLATFORM_ADMIN and FACULTY_ADMIN to UPDATE clubs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow PLATFORM_ADMIN and FACULTY_ADMIN to UPDATE clubs" ON public.clubs FOR UPDATE USING ((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))) WITH CHECK ((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))));

--
-- Name: clubs Allow PLATFORM_ADMIN to INSERT clubs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow PLATFORM_ADMIN to INSERT clubs" ON public.clubs FOR INSERT WITH CHECK ((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole")))));

--
-- Name: attendance_attempts Allow SELECT on attendance_attempts; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on attendance_attempts" ON public.attendance_attempts FOR SELECT TO nst_app USING (((user_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM (public.attendance_sessions s
     JOIN public.event_clubs ec ON ((s.event_id = ec.event_id)))
  WHERE ((s.id = attendance_attempts.session_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: attendance_disputes Allow SELECT on attendance_disputes; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on attendance_disputes" ON public.attendance_disputes FOR SELECT USING (((user_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = attendance_disputes.event_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: attendance_records Allow SELECT on attendance_records; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on attendance_records" ON public.attendance_records FOR SELECT USING (((user_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM (public.attendance_sessions s
     JOIN public.event_clubs ec ON ((s.event_id = ec.event_id)))
  WHERE ((s.id = attendance_records.session_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: attendance_sessions Allow SELECT on attendance_sessions; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on attendance_sessions" ON public.attendance_sessions FOR SELECT USING (((public.current_user_id() IS NOT NULL) AND ((EXISTS ( SELECT 1
   FROM public.events e
  WHERE ((e.id = attendance_sessions.event_id) AND (((e.state = ANY (ARRAY['PUBLISHED'::public."EventState", 'ARCHIVED'::public."EventState", 'CANCELLED'::public."EventState"])) AND (e.visibility = ANY (ARRAY['PUBLIC'::public."EventVisibility", 'UNLISTED'::public."EventVisibility"]))) OR ((e.state = ANY (ARRAY['PUBLISHED'::public."EventState", 'ARCHIVED'::public."EventState", 'CANCELLED'::public."EventState"])) AND (e.visibility = 'RESTRICTED'::public."EventVisibility") AND (EXISTS ( SELECT 1
           FROM public.event_registrations er
          WHERE ((er.event_id = e.id) AND (er.user_id = public.current_user_id()) AND (er.registration_status = 'REGISTERED'::public."RegistrationStatus") AND (er.deleted_at IS NULL))))) OR (EXISTS ( SELECT 1
           FROM public.event_clubs ec
          WHERE ((ec.event_id = e.id) AND public.is_active_club_member(ec.club_id, public.current_user_id())))) OR (e.created_by = public.current_user_id()))))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))));

--
-- Name: audit_logs Allow SELECT on audit_logs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on audit_logs" ON public.audit_logs FOR SELECT USING ((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))));

--
-- Name: clubs Allow SELECT on clubs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on clubs" ON public.clubs FOR SELECT USING (true);

--
-- Name: event_clubs Allow SELECT on event_clubs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on event_clubs" ON public.event_clubs FOR SELECT USING (true);

--
-- Name: event_form_fields Allow SELECT on event_form_fields; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on event_form_fields" ON public.event_form_fields FOR SELECT USING (((public.current_user_id() IS NOT NULL) AND ((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_form_fields.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text, 'FACULTY_MENTOR'::text])))) OR ((form_id IS NULL) AND (EXISTS ( SELECT 1
   FROM public.events e
  WHERE ((e.id = event_form_fields.event_id) AND (e.state = 'PUBLISHED'::public."EventState") AND (e.deleted_at IS NULL) AND ((e.audience = 'ALL_STUDENTS'::public."EventAudience") OR (EXISTS ( SELECT 1
           FROM (public.event_audience_batches eab
             JOIN public.user_academic_profiles uap ON ((uap.batch_id = eab.batch_id)))
          WHERE ((eab.event_id = e.id) AND (uap.user_id = public.current_user_id()))))))))) OR ((form_id IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.event_forms ef
  WHERE ((ef.id = event_form_fields.form_id) AND (ef.event_id = event_form_fields.event_id) AND (ef.published_at IS NOT NULL) AND ((ef.release_at IS NULL) OR (ef.release_at <= now())) AND (EXISTS ( SELECT 1
           FROM public.event_registrations er
          WHERE ((er.event_id = event_form_fields.event_id) AND (er.user_id = public.current_user_id()) AND (er.registration_status = 'REGISTERED'::public."RegistrationStatus") AND (er.deleted_at IS NULL)))))))))));

--
-- Name: event_forms Allow SELECT on event_forms; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on event_forms" ON public.event_forms FOR SELECT TO nst_app USING (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_forms.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text, 'FACULTY_MENTOR'::text])))) OR ((published_at IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.event_registrations er
  WHERE ((er.event_id = event_forms.event_id) AND (er.user_id = public.current_user_id()) AND (er.registration_status = 'REGISTERED'::public."RegistrationStatus") AND (er.deleted_at IS NULL)))))));

--
-- Name: event_registration_responses Allow SELECT on event_registration_responses; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on event_registration_responses" ON public.event_registration_responses FOR SELECT USING (((EXISTS ( SELECT 1
   FROM public.event_registrations er
  WHERE ((er.id = event_registration_responses.event_registration_id) AND (er.user_id = public.current_user_id())))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM (public.event_registrations er
     JOIN public.event_clubs ec ON ((ec.event_id = er.event_id)))
  WHERE ((er.id = event_registration_responses.event_registration_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text, 'FACULTY_MENTOR'::text]))))));

--
-- Name: event_registrations Allow SELECT on event_registrations; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on event_registrations" ON public.event_registrations FOR SELECT TO nst_app USING (((user_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_registrations.event_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: event_results Allow SELECT on event_results; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on event_results" ON public.event_results FOR SELECT USING ((public.current_user_id() IS NOT NULL));

--
-- Name: event_slug_history Allow SELECT on event_slug_history; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on event_slug_history" ON public.event_slug_history FOR SELECT USING (true);

--
-- Name: events Allow SELECT on events; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on events" ON public.events FOR SELECT USING ((((state = ANY (ARRAY['PUBLISHED'::public."EventState", 'ARCHIVED'::public."EventState", 'CANCELLED'::public."EventState"])) AND (visibility = ANY (ARRAY['PUBLIC'::public."EventVisibility", 'UNLISTED'::public."EventVisibility"]))) OR ((public.current_user_id() IS NOT NULL) AND (((state = ANY (ARRAY['PUBLISHED'::public."EventState", 'ARCHIVED'::public."EventState", 'CANCELLED'::public."EventState"])) AND (visibility = 'RESTRICTED'::public."EventVisibility")) OR (created_by = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = events.id) AND public.is_active_club_member(ec.club_id, public.current_user_id())))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))))));

--
-- Name: project_contributors Allow SELECT on project_contributors; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on project_contributors" ON public.project_contributors FOR SELECT USING ((((status = 'ACCEPTED'::public."ContributorStatus") AND (EXISTS ( SELECT 1
   FROM public.projects p
  WHERE ((p.id = project_contributors.project_id) AND (p.visibility = 'PUBLISHED'::public."ProjectVisibility") AND (p.deleted_at IS NULL))))) OR ((public.current_user_id() IS NOT NULL) AND (user_id = public.current_user_id())) OR ((public.current_user_id() IS NOT NULL) AND (invited_email = ( SELECT users.email
   FROM public.users
  WHERE (users.id = public.current_user_id())))) OR ((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.projects p
  WHERE ((p.id = project_contributors.project_id) AND (p.owner_id = public.current_user_id()))))) OR ((public.current_user_id() IS NOT NULL) AND (public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text])))));

--
-- Name: project_likes Allow SELECT on project_likes; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on project_likes" ON public.project_likes FOR SELECT USING (true);

--
-- Name: project_links Allow SELECT on project_links; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on project_links" ON public.project_links FOR SELECT USING ((EXISTS ( SELECT 1
   FROM public.projects p
  WHERE ((p.id = project_links.project_id) AND (((p.visibility = 'PUBLISHED'::public."ProjectVisibility") AND (p.deleted_at IS NULL)) OR ((public.current_user_id() IS NOT NULL) AND (p.owner_id = public.current_user_id())) OR ((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
           FROM public.users u
          WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))) OR ((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
           FROM public.project_contributors pc
          WHERE ((pc.project_id = p.id) AND (pc.user_id = public.current_user_id()) AND (pc.status = 'ACCEPTED'::public."ContributorStatus"))))))))));

--
-- Name: project_moderation_actions Allow SELECT on project_moderation_actions; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on project_moderation_actions" ON public.project_moderation_actions FOR SELECT USING (((public.current_user_id() IS NOT NULL) AND ((public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text])) OR (EXISTS ( SELECT 1
   FROM public.projects p
  WHERE ((p.id = project_moderation_actions.project_id) AND (p.owner_id = public.current_user_id())))))));

--
-- Name: project_reports Allow SELECT on project_reports; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on project_reports" ON public.project_reports FOR SELECT USING (((public.current_user_id() IS NOT NULL) AND (public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text]))));

--
-- Name: project_slug_history Allow SELECT on project_slug_history; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on project_slug_history" ON public.project_slug_history FOR SELECT USING (true);

--
-- Name: projects Allow SELECT on projects; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on projects" ON public.projects FOR SELECT USING ((((visibility = 'PUBLISHED'::public."ProjectVisibility") AND (deleted_at IS NULL)) OR ((public.current_user_id() IS NOT NULL) AND (owner_id = public.current_user_id())) OR ((public.current_user_id() IS NOT NULL) AND (public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text])))));

--
-- Name: system_policies Allow SELECT on system_policies; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on system_policies" ON public.system_policies FOR SELECT USING (true);

--
-- Name: teams Allow SELECT on teams; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow SELECT on teams" ON public.teams FOR SELECT USING (((public.current_user_id() IS NOT NULL) AND (deleted_at IS NULL) AND ((leader_id = public.current_user_id()) OR public.is_team_member(id, public.current_user_id()) OR public.can_view_team_event(event_id, public.current_user_id()))));

--
-- Name: attendance_disputes Allow UPDATE on attendance_disputes; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow UPDATE on attendance_disputes" ON public.attendance_disputes FOR UPDATE USING (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = attendance_disputes.event_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))) WITH CHECK (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = attendance_disputes.event_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: attendance_records Allow UPDATE on attendance_records; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow UPDATE on attendance_records" ON public.attendance_records FOR UPDATE USING ((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))) WITH CHECK ((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole")))));

--
-- Name: attendance_sessions Allow UPDATE on attendance_sessions; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow UPDATE on attendance_sessions" ON public.attendance_sessions FOR UPDATE USING (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = ec.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))) WITH CHECK (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = ec.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: event_clubs Allow UPDATE on event_clubs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow UPDATE on event_clubs" ON public.event_clubs FOR UPDATE USING ((public.has_club_role(club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]) OR (EXISTS ( SELECT 1
   FROM public.events e
  WHERE ((e.id = event_clubs.event_id) AND (e.created_by = public.current_user_id())))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs primary_ec
  WHERE ((primary_ec.event_id = primary_ec.event_id) AND (primary_ec.is_primary = true) AND public.has_club_role(primary_ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))) WITH CHECK ((public.has_club_role(club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]) OR (EXISTS ( SELECT 1
   FROM public.events e
  WHERE ((e.id = event_clubs.event_id) AND (e.created_by = public.current_user_id())))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs primary_ec
  WHERE ((primary_ec.event_id = primary_ec.event_id) AND (primary_ec.is_primary = true) AND public.has_club_role(primary_ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: event_registrations Allow UPDATE on event_registrations; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow UPDATE on event_registrations" ON public.event_registrations FOR UPDATE USING (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_registrations.event_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))) WITH CHECK (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_registrations.event_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: event_results Allow UPDATE on event_results; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow UPDATE on event_results" ON public.event_results FOR UPDATE USING (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_results.event_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))) WITH CHECK (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_results.event_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: events Allow UPDATE on events; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow UPDATE on events" ON public.events FOR UPDATE USING ((((state = 'DRAFT'::public."EventState") AND (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = events.id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = events.id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = events.id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text])))))) WITH CHECK ((((state = 'DRAFT'::public."EventState") AND (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = events.id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = events.id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = events.id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text]))))));

--
-- Name: project_reports Allow UPDATE on project_reports; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow UPDATE on project_reports" ON public.project_reports FOR UPDATE USING (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: projects Allow UPDATE on projects; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow UPDATE on projects" ON public.projects FOR UPDATE USING ((((public.current_user_id() IS NOT NULL) AND (owner_id = public.current_user_id())) OR ((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))));

--
-- Name: system_policies Allow UPDATE on system_policies; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow UPDATE on system_policies" ON public.system_policies FOR UPDATE TO nst_app USING (((public.current_user_id() IS NOT NULL) AND (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: teams Allow UPDATE on teams; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow UPDATE on teams" ON public.teams FOR UPDATE USING (((leader_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole")))))) WITH CHECK (((leader_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = 'PLATFORM_ADMIN'::public."GlobalRole"))))));

--
-- Name: user_academic_profiles Allow admins ALL on user_academic_profiles; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow admins ALL on user_academic_profiles" ON public.user_academic_profiles TO nst_app USING ((public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text]))) WITH CHECK ((public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text])));

--
-- Name: field_definitions Allow admins and club organizers to DELETE field_definitions; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow admins and club organizers to DELETE field_definitions" ON public.field_definitions FOR DELETE USING (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR ((created_by_club_id IS NOT NULL) AND public.has_club_role(created_by_club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]))));

--
-- Name: field_definitions Allow admins and club organizers to INSERT field_definitions; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow admins and club organizers to INSERT field_definitions" ON public.field_definitions FOR INSERT WITH CHECK (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR ((created_by_club_id IS NOT NULL) AND public.has_club_role(created_by_club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]))));

--
-- Name: field_definitions Allow admins and club organizers to UPDATE field_definitions; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow admins and club organizers to UPDATE field_definitions" ON public.field_definitions FOR UPDATE USING (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR ((created_by_club_id IS NOT NULL) AND public.has_club_role(created_by_club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text])))) WITH CHECK (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR ((created_by_club_id IS NOT NULL) AND public.has_club_role(created_by_club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]))));

--
-- Name: field_definitions Allow authenticated users to SELECT field_definitions; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow authenticated users to SELECT field_definitions" ON public.field_definitions FOR SELECT USING ((public.current_user_id() IS NOT NULL));

--
-- Name: users Allow global admins to INSERT users; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow global admins to INSERT users" ON public.users FOR INSERT WITH CHECK ((public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text])));

--
-- Name: users Allow global admins to UPDATE users; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow global admins to UPDATE users" ON public.users FOR UPDATE USING ((public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text])));

--
-- Name: club_memberships Allow members DELETE for Admins; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow members DELETE for Admins" ON public.club_memberships FOR DELETE USING (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.deleted_at IS NULL) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (public.has_club_role(club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text]) AND (role <> ALL (ARRAY['FACULTY_MENTOR'::public."ClubRole", 'CLUB_ADMIN'::public."ClubRole"])))));

--
-- Name: club_memberships Allow members INSERT for Admins; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow members INSERT for Admins" ON public.club_memberships FOR INSERT WITH CHECK ((((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.deleted_at IS NULL) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (public.has_club_role(club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text]) AND (role <> ALL (ARRAY['FACULTY_MENTOR'::public."ClubRole", 'CLUB_ADMIN'::public."ClubRole"])))) AND ((role <> 'FACULTY_MENTOR'::public."ClubRole") OR (EXISTS ( SELECT 1
   FROM public.users tu
  WHERE ((tu.id = club_memberships.user_id) AND (tu.deleted_at IS NULL) AND (tu.global_role = ANY (ARRAY['FACULTY_MENTOR'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole", 'PLATFORM_ADMIN'::public."GlobalRole"]))))))));

--
-- Name: club_memberships Allow members UPDATE for Admins; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow members UPDATE for Admins" ON public.club_memberships FOR UPDATE USING (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.deleted_at IS NULL) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (public.has_club_role(club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text]) AND (role <> ALL (ARRAY['FACULTY_MENTOR'::public."ClubRole", 'CLUB_ADMIN'::public."ClubRole"]))))) WITH CHECK ((((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.deleted_at IS NULL) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (public.has_club_role(club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text]) AND (role <> ALL (ARRAY['FACULTY_MENTOR'::public."ClubRole", 'CLUB_ADMIN'::public."ClubRole"])))) AND ((role <> 'FACULTY_MENTOR'::public."ClubRole") OR (EXISTS ( SELECT 1
   FROM public.users tu
  WHERE ((tu.id = club_memberships.user_id) AND (tu.deleted_at IS NULL) AND (tu.global_role = ANY (ARRAY['FACULTY_MENTOR'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole", 'PLATFORM_ADMIN'::public."GlobalRole"]))))))));

--
-- Name: club_memberships Allow members and admins to SELECT club_memberships; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow members and admins to SELECT club_memberships" ON public.club_memberships FOR SELECT USING (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR ((public.current_user_id() IS NOT NULL) AND public.is_active_club_member(club_id, public.current_user_id())) OR (EXISTS ( SELECT 1
   FROM public.student_profiles sp
  WHERE ((sp.user_id = club_memberships.user_id) AND (((sp.section_visibility ->> 'clubs'::text))::boolean = true))))));

--
-- Name: mobile_auth_codes Allow nst_app ALL on mobile_auth_codes; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow nst_app ALL on mobile_auth_codes" ON public.mobile_auth_codes TO nst_app USING (true) WITH CHECK (true);

--
-- Name: auth_events Allow nst_app INSERT on auth_events; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow nst_app INSERT on auth_events" ON public.auth_events FOR INSERT TO nst_app WITH CHECK (true);

--
-- Name: auth_events Allow nst_worker DELETE on auth_events; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow nst_worker DELETE on auth_events" ON public.auth_events FOR DELETE TO nst_worker USING (true);

--
-- Name: auth_events Allow nst_worker SELECT on auth_events; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow nst_worker SELECT on auth_events" ON public.auth_events FOR SELECT TO nst_worker USING (true);

--
-- Name: event_form_fields Allow organizers to DELETE event_form_fields; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow organizers to DELETE event_form_fields" ON public.event_form_fields FOR DELETE USING (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_form_fields.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]))))));

--
-- Name: event_forms Allow organizers to DELETE event_forms; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow organizers to DELETE event_forms" ON public.event_forms FOR DELETE USING (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_forms.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]))))));

--
-- Name: event_form_fields Allow organizers to INSERT event_form_fields; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow organizers to INSERT event_form_fields" ON public.event_form_fields FOR INSERT WITH CHECK ((((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_form_fields.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]))))) AND ((form_id IS NULL) OR (EXISTS ( SELECT 1
   FROM public.event_forms ef
  WHERE ((ef.id = event_form_fields.form_id) AND (ef.event_id = event_form_fields.event_id)))))));

--
-- Name: event_forms Allow organizers to INSERT event_forms; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow organizers to INSERT event_forms" ON public.event_forms FOR INSERT WITH CHECK (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_forms.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]))))));

--
-- Name: event_form_fields Allow organizers to UPDATE event_form_fields; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow organizers to UPDATE event_form_fields" ON public.event_form_fields FOR UPDATE USING (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_form_fields.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text])))))) WITH CHECK ((((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_form_fields.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]))))) AND ((form_id IS NULL) OR (EXISTS ( SELECT 1
   FROM public.event_forms ef
  WHERE ((ef.id = event_form_fields.form_id) AND (ef.event_id = event_form_fields.event_id)))))));

--
-- Name: event_forms Allow organizers to UPDATE event_forms; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow organizers to UPDATE event_forms" ON public.event_forms FOR UPDATE TO nst_app USING (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_forms.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text])))))) WITH CHECK (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_forms.event_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]))))));

--
-- Name: student_profiles Allow owners and admins to DELETE student_profiles; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow owners and admins to DELETE student_profiles" ON public.student_profiles FOR DELETE USING ((((public.current_user_id() IS NOT NULL) AND (user_id = public.current_user_id())) OR (public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text]))));

--
-- Name: student_profiles Allow owners and admins to UPDATE student_profiles; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow owners and admins to UPDATE student_profiles" ON public.student_profiles FOR UPDATE USING ((((public.current_user_id() IS NOT NULL) AND (user_id = public.current_user_id())) OR (public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text]))));

--
-- Name: student_profile_curated_items Allow owners to ALL on student_profile_curated_items; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow owners to ALL on student_profile_curated_items" ON public.student_profile_curated_items USING ((((public.current_user_id() IS NOT NULL) AND (user_id = public.current_user_id())) OR (public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text]))));

--
-- Name: student_slug_history Allow owners to ALL on student_slug_history; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow owners to ALL on student_slug_history" ON public.student_slug_history USING ((((public.current_user_id() IS NOT NULL) AND (user_id = public.current_user_id())) OR (public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text]))));

--
-- Name: student_profiles Allow owners to INSERT student_profiles; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow owners to INSERT student_profiles" ON public.student_profiles FOR INSERT WITH CHECK (((public.current_user_id() IS NOT NULL) AND (user_id = public.current_user_id())));

--
-- Name: authorized_students Allow platform admin ALL on authorized_students; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow platform admin ALL on authorized_students" ON public.authorized_students TO nst_app USING ((public.current_user_global_role() = 'PLATFORM_ADMIN'::text)) WITH CHECK ((public.current_user_global_role() = 'PLATFORM_ADMIN'::text));

--
-- Name: auth_events Allow postgres access to auth_events; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow postgres access to auth_events" ON public.auth_events TO postgres USING (true) WITH CHECK (true);

--
-- Name: student_profiles Allow public SELECT on student_profiles; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow public SELECT on student_profiles" ON public.student_profiles FOR SELECT USING ((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = student_profiles.user_id) AND (u.deleted_at IS NULL)))));

--
-- Name: users Allow scoped SELECT on users; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow scoped SELECT on users" ON public.users FOR SELECT USING (((id = public.current_user_id()) OR (public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text])) OR public.can_see_user_as_organizer(id) OR public.is_published_project_participant(id) OR public.is_published_result_winner(id) OR public.is_student_profile_public(id)));

--
-- Name: events Allow soft-DELETE on events; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow soft-DELETE on events" ON public.events FOR DELETE USING ((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))));

--
-- Name: event_registration_responses Allow students and admins to INSERT event_registration_response; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow students and admins to INSERT event_registration_response" ON public.event_registration_responses FOR INSERT WITH CHECK ((((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_registrations er
  WHERE ((er.id = event_registration_responses.event_registration_id) AND (er.user_id = public.current_user_id()) AND (((event_registration_responses.form_id IS NULL) AND (er.registration_status = ANY (ARRAY['REGISTERED'::public."RegistrationStatus", 'WAITLISTED'::public."RegistrationStatus"]))) OR ((event_registration_responses.form_id IS NOT NULL) AND (er.registration_status = 'REGISTERED'::public."RegistrationStatus"))) AND (er.deleted_at IS NULL))))) AND ((form_id IS NULL) OR (EXISTS ( SELECT 1
   FROM (public.event_forms ef
     JOIN public.event_registrations er ON ((er.event_id = ef.event_id)))
  WHERE ((ef.id = event_registration_responses.form_id) AND (er.id = event_registration_responses.event_registration_id) AND (ef.published_at IS NOT NULL) AND ((ef.release_at IS NULL) OR (ef.release_at <= now())) AND ((ef.close_at IS NULL) OR (ef.close_at > now()))))))));

--
-- Name: event_registration_responses Allow students and admins to UPDATE event_registration_response; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow students and admins to UPDATE event_registration_response" ON public.event_registration_responses FOR UPDATE USING (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_registrations er
  WHERE ((er.id = event_registration_responses.event_registration_id) AND (er.user_id = public.current_user_id()) AND (((event_registration_responses.form_id IS NULL) AND (er.registration_status = ANY (ARRAY['REGISTERED'::public."RegistrationStatus", 'WAITLISTED'::public."RegistrationStatus"]))) OR ((event_registration_responses.form_id IS NOT NULL) AND (er.registration_status = 'REGISTERED'::public."RegistrationStatus"))) AND (er.deleted_at IS NULL)))))) WITH CHECK ((((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_registrations er
  WHERE ((er.id = event_registration_responses.event_registration_id) AND (er.user_id = public.current_user_id()) AND (((event_registration_responses.form_id IS NULL) AND (er.registration_status = ANY (ARRAY['REGISTERED'::public."RegistrationStatus", 'WAITLISTED'::public."RegistrationStatus"]))) OR ((event_registration_responses.form_id IS NOT NULL) AND (er.registration_status = 'REGISTERED'::public."RegistrationStatus"))) AND (er.deleted_at IS NULL))))) AND ((form_id IS NULL) OR (EXISTS ( SELECT 1
   FROM (public.event_forms ef
     JOIN public.event_registrations er ON ((er.event_id = ef.event_id)))
  WHERE ((ef.id = event_registration_responses.form_id) AND (er.id = event_registration_responses.event_registration_id) AND (ef.published_at IS NOT NULL) AND ((ef.release_at IS NULL) OR (ef.release_at <= now())) AND ((ef.close_at IS NULL) OR (ef.close_at > now()))))))));

--
-- Name: student_profile_values Allow students to DELETE own profile values; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow students to DELETE own profile values" ON public.student_profile_values FOR DELETE USING (((user_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: student_profile_values Allow students to INSERT own profile values; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow students to INSERT own profile values" ON public.student_profile_values FOR INSERT WITH CHECK (((user_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: student_profile_values Allow students to SELECT own profile values; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow students to SELECT own profile values" ON public.student_profile_values FOR SELECT USING (((user_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: student_profile_values Allow students to UPDATE own profile values; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow students to UPDATE own profile values" ON public.student_profile_values FOR UPDATE USING (((user_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))) WITH CHECK (((user_id = public.current_user_id()) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));

--
-- Name: event_registration_responses Allow students, organizers, and admins to DELETE event_registra; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow students, organizers, and admins to DELETE event_registra" ON public.event_registration_responses FOR DELETE USING (((EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))) OR (EXISTS ( SELECT 1
   FROM public.event_registrations er
  WHERE ((er.id = event_registration_responses.event_registration_id) AND (er.user_id = public.current_user_id())))) OR (EXISTS ( SELECT 1
   FROM (public.event_registrations er
     JOIN public.event_clubs ec ON ((ec.event_id = er.event_id)))
  WHERE ((er.id = event_registration_responses.event_registration_id) AND (ec.is_primary = true) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'CORE_MEMBER'::text]))))));

--
-- Name: user_academic_profiles Allow users INSERT own user_academic_profiles; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow users INSERT own user_academic_profiles" ON public.user_academic_profiles FOR INSERT TO nst_app WITH CHECK ((user_id = public.current_user_id()));

--
-- Name: user_academic_profiles Allow users SELECT all user_academic_profiles; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow users SELECT all user_academic_profiles" ON public.user_academic_profiles FOR SELECT TO nst_app USING ((public.current_user_id() IS NOT NULL));

--
-- Name: users Allow users to UPDATE own profile; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow users to UPDATE own profile" ON public.users FOR UPDATE USING ((id = public.current_user_id())) WITH CHECK ((id = public.current_user_id()));

--
-- Name: refresh_tokens Allow users to insert own refresh_tokens; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow users to insert own refresh_tokens" ON public.refresh_tokens FOR INSERT TO nst_app WITH CHECK ((user_id = public.current_user_id()));

--
-- Name: refresh_tokens Allow users to read own refresh_tokens; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow users to read own refresh_tokens" ON public.refresh_tokens FOR SELECT TO nst_app USING ((user_id = public.current_user_id()));

--
-- Name: refresh_tokens Allow users to update own refresh_tokens; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Allow users to update own refresh_tokens" ON public.refresh_tokens FOR UPDATE TO nst_app USING ((user_id = public.current_user_id())) WITH CHECK ((user_id = public.current_user_id()));

--
-- Name: tekron_events Anyone reads non-draft tekron_events; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Anyone reads non-draft tekron_events" ON public.tekron_events FOR SELECT USING (((status <> 'draft'::text) OR public.is_tekron_admin()));

--
-- Name: notification_jobs Authenticated users can enqueue jobs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Authenticated users can enqueue jobs" ON public.notification_jobs FOR INSERT WITH CHECK ((public.current_user_id() IS NOT NULL));

--
-- Name: announcements Enable delete for creator and admins; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Enable delete for creator and admins" ON public.announcements FOR DELETE TO nst_app USING (((created_by = public.current_user_id()) OR (public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text]))));

--
-- Name: leadership_handover_requests Enable insert for club admins; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Enable insert for club admins" ON public.leadership_handover_requests FOR INSERT TO nst_app WITH CHECK (public.has_club_role(club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text]));

--
-- Name: announcements Enable insert for club admins and platform admins; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Enable insert for club admins and platform admins" ON public.announcements FOR INSERT TO nst_app WITH CHECK (((public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text])) OR ((club_id IS NOT NULL) AND public.has_club_role(club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'FACULTY_MENTOR'::text]))));

--
-- Name: announcements Enable read for all authenticated users; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Enable read for all authenticated users" ON public.announcements FOR SELECT TO nst_app USING (true);

--
-- Name: leadership_handover_requests Enable read for club admins, faculty, platform admins, and part; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Enable read for club admins, faculty, platform admins, and part" ON public.leadership_handover_requests FOR SELECT TO nst_app USING (((public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text])) OR (initiated_by = public.current_user_id()) OR (successor_id = public.current_user_id()) OR public.has_club_role(club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'FACULTY_MENTOR'::text])));

--
-- Name: leadership_handover_requests Enable update for participants and mentors; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Enable update for participants and mentors" ON public.leadership_handover_requests FOR UPDATE TO nst_app USING (((public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text])) OR (initiated_by = public.current_user_id()) OR (successor_id = public.current_user_id()) OR public.has_club_role(club_id, public.current_user_id(), ARRAY['FACULTY_MENTOR'::text])));

--
-- Name: announcements Enable update/delete for creator and admins; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Enable update/delete for creator and admins" ON public.announcements FOR UPDATE TO nst_app USING (((created_by = public.current_user_id()) OR (public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text]))));

--
-- Name: tekron_profiles Owner or admin inserts tekron_profiles; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Owner or admin inserts tekron_profiles" ON public.tekron_profiles FOR INSERT WITH CHECK (((email = public.current_tekron_email()) OR (public.is_tekron_admin() AND (NOT is_onboarded))));

--
-- Name: tekron_profiles Owner or admin reads tekron_profiles; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Owner or admin reads tekron_profiles" ON public.tekron_profiles FOR SELECT USING (((email = public.current_tekron_email()) OR public.is_tekron_admin()));

--
-- Name: tekron_registrations Owner or admin reads tekron_registrations; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Owner or admin reads tekron_registrations" ON public.tekron_registrations FOR SELECT USING (((email = public.current_tekron_email()) OR public.is_tekron_admin()));

--
-- Name: tekron_profiles Owner or admin updates tekron_profiles; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Owner or admin updates tekron_profiles" ON public.tekron_profiles FOR UPDATE USING (((email = public.current_tekron_email()) OR (public.is_tekron_admin() AND (NOT is_onboarded)))) WITH CHECK (((email = public.current_tekron_email()) OR (public.is_tekron_admin() AND (NOT is_onboarded))));

--
-- Name: tekron_registrations Owner registers directly, admin imports tekron_registrations; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Owner registers directly, admin imports tekron_registrations" ON public.tekron_registrations FOR INSERT WITH CHECK ((((email = public.current_tekron_email()) AND (source = 'direct'::text) AND (EXISTS ( SELECT 1
   FROM public.tekron_events e
  WHERE ((e.id = tekron_registrations.tekron_event_id) AND (e.status = 'published'::text))))) OR public.is_tekron_admin()));

--
-- Name: rate_limit_overrides Postgres superuser access to rate_limit_overrides; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Postgres superuser access to rate_limit_overrides" ON public.rate_limit_overrides TO postgres USING (true) WITH CHECK (true);

--
-- Name: notification_jobs System can insert notification jobs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "System can insert notification jobs" ON public.notification_jobs FOR INSERT TO nst_app WITH CHECK (true);

--
-- Name: notifications System can insert notifications; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "System can insert notifications" ON public.notifications FOR INSERT TO nst_app WITH CHECK (true);

--
-- Name: notification_jobs System can read notification jobs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "System can read notification jobs" ON public.notification_jobs FOR SELECT TO nst_app USING (true);

--
-- Name: notification_jobs System can retry and replay notification jobs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "System can retry and replay notification jobs" ON public.notification_jobs FOR UPDATE TO nst_app USING ((status = ANY (ARRAY['FAILED'::public."NotificationJobStatus", 'DEAD_LETTER'::public."NotificationJobStatus"]))) WITH CHECK (((status = 'PENDING'::public."NotificationJobStatus") AND (attempt_count = 0) AND (last_error IS NULL) AND ((ticket_ids IS NULL) OR (ticket_ids = 'null'::jsonb))));

--
-- Name: notifications System can update notifications; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "System can update notifications" ON public.notifications FOR UPDATE TO nst_app USING (true) WITH CHECK (true);

--
-- Name: tekron_auth_tokens System manages tekron_auth_tokens; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "System manages tekron_auth_tokens" ON public.tekron_auth_tokens USING (public.is_tekron_system()) WITH CHECK (public.is_tekron_system());

--
-- Name: notifications Users can delete their own notifications; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Users can delete their own notifications" ON public.notifications FOR DELETE USING ((user_id = public.current_user_id()));

--
-- Name: push_tokens Users can delete their own push tokens; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Users can delete their own push tokens" ON public.push_tokens FOR DELETE USING ((user_id = public.current_user_id()));

--
-- Name: notification_preferences Users can insert their own notification preferences; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Users can insert their own notification preferences" ON public.notification_preferences FOR INSERT WITH CHECK ((user_id = public.current_user_id()));

--
-- Name: push_tokens Users can insert their own push tokens; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Users can insert their own push tokens" ON public.push_tokens FOR INSERT WITH CHECK ((user_id = public.current_user_id()));

--
-- Name: notification_preferences Users can update their own notification preferences; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Users can update their own notification preferences" ON public.notification_preferences FOR UPDATE USING ((user_id = public.current_user_id()));

--
-- Name: notifications Users can update their own notifications; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Users can update their own notifications" ON public.notifications FOR UPDATE USING ((user_id = public.current_user_id()));

--
-- Name: push_tokens Users can update their own push tokens; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Users can update their own push tokens" ON public.push_tokens FOR UPDATE USING ((user_id = public.current_user_id()));

--
-- Name: notification_preferences Users can view their own notification preferences; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Users can view their own notification preferences" ON public.notification_preferences FOR SELECT USING ((user_id = public.current_user_id()));

--
-- Name: notifications Users can view their own notifications; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Users can view their own notifications" ON public.notifications FOR SELECT USING ((user_id = public.current_user_id()));

--
-- Name: push_tokens Users can view their own push tokens; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Users can view their own push tokens" ON public.push_tokens FOR SELECT USING ((user_id = public.current_user_id()));

--
-- Name: rate_limit_overrides Worker access to rate_limit_overrides; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Worker access to rate_limit_overrides" ON public.rate_limit_overrides TO nst_worker USING (true) WITH CHECK (true);

--
-- Name: event_forms Worker system access to event_forms; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Worker system access to event_forms" ON public.event_forms TO nst_worker USING (true) WITH CHECK (true);

--
-- Name: event_registrations Worker system access to event_registrations; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Worker system access to event_registrations" ON public.event_registrations FOR SELECT TO nst_worker USING (public.event_has_released_form(event_id));

--
-- Name: notification_jobs Worker system access to notification_jobs; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Worker system access to notification_jobs" ON public.notification_jobs TO nst_worker USING (true) WITH CHECK (true);

--
-- Name: notifications Worker system access to notifications; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Worker system access to notifications" ON public.notifications TO nst_worker USING (true) WITH CHECK (true);

--
-- Name: push_tokens Worker system access to push_tokens delete; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Worker system access to push_tokens delete" ON public.push_tokens FOR DELETE TO nst_worker USING (true);

--
-- Name: push_tokens Worker system access to push_tokens select; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Worker system access to push_tokens select" ON public.push_tokens FOR SELECT TO nst_worker USING (true);

--
-- Name: users Worker system access to users; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Worker system access to users" ON public.users FOR SELECT TO nst_worker USING (true);

--
-- Name: notifications Worker system insert notifications; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Worker system insert notifications" ON public.notifications FOR INSERT TO nst_worker WITH CHECK (true);

--
-- Name: notifications Worker system select notifications; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY "Worker system select notifications" ON public.notifications FOR SELECT TO nst_worker USING (true);

--
-- Name: announcements; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.announcements ENABLE ROW LEVEL SECURITY;

--
-- Name: attendance_attempts; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.attendance_attempts ENABLE ROW LEVEL SECURITY;

--
-- Name: attendance_disputes; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.attendance_disputes ENABLE ROW LEVEL SECURITY;

--
-- Name: attendance_records; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.attendance_records ENABLE ROW LEVEL SECURITY;

--
-- Name: attendance_sessions; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.attendance_sessions ENABLE ROW LEVEL SECURITY;

--
-- Name: audit_logs; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.audit_logs ENABLE ROW LEVEL SECURITY;

--
-- Name: auth_events; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.auth_events ENABLE ROW LEVEL SECURITY;

--
-- Name: authorized_students; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.authorized_students ENABLE ROW LEVEL SECURITY;

--
-- Name: award_project_links; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.award_project_links ENABLE ROW LEVEL SECURITY;

--
-- Name: award_project_links award_project_links_all_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY award_project_links_all_policy ON public.award_project_links USING (public.is_event_results_manager(( SELECT ers.event_id
   FROM ((public.event_awards ea
     JOIN public.event_result_revisions err ON ((err.id = ea.revision_id)))
     JOIN public.event_result_sets ers ON ((ers.id = err.result_set_id)))
  WHERE (ea.id = award_project_links.award_id))));

--
-- Name: award_project_links award_project_links_select_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY award_project_links_select_policy ON public.award_project_links FOR SELECT USING (((( SELECT err.status
   FROM (public.event_awards ea
     JOIN public.event_result_revisions err ON ((err.id = ea.revision_id)))
  WHERE (ea.id = award_project_links.award_id)) = 'PUBLISHED'::public."ResultRevisionStatus") OR public.is_event_results_manager(( SELECT ers.event_id
   FROM ((public.event_awards ea
     JOIN public.event_result_revisions err ON ((err.id = ea.revision_id)))
     JOIN public.event_result_sets ers ON ((ers.id = err.result_set_id)))
  WHERE (ea.id = award_project_links.award_id)))));

--
-- Name: award_recipient_members; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.award_recipient_members ENABLE ROW LEVEL SECURITY;

--
-- Name: award_recipient_members award_recipient_members_all_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY award_recipient_members_all_policy ON public.award_recipient_members USING (public.is_event_results_manager(( SELECT ers.event_id
   FROM (((public.award_recipients ar
     JOIN public.event_awards ea ON ((ea.id = ar.award_id)))
     JOIN public.event_result_revisions err ON ((err.id = ea.revision_id)))
     JOIN public.event_result_sets ers ON ((ers.id = err.result_set_id)))
  WHERE (ar.id = award_recipient_members.recipient_id))));

--
-- Name: award_recipient_members award_recipient_members_select_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY award_recipient_members_select_policy ON public.award_recipient_members FOR SELECT USING (((( SELECT err.status
   FROM ((public.award_recipients ar
     JOIN public.event_awards ea ON ((ea.id = ar.award_id)))
     JOIN public.event_result_revisions err ON ((err.id = ea.revision_id)))
  WHERE (ar.id = award_recipient_members.recipient_id)) = 'PUBLISHED'::public."ResultRevisionStatus") OR public.is_event_results_manager(( SELECT ers.event_id
   FROM (((public.award_recipients ar
     JOIN public.event_awards ea ON ((ea.id = ar.award_id)))
     JOIN public.event_result_revisions err ON ((err.id = ea.revision_id)))
     JOIN public.event_result_sets ers ON ((ers.id = err.result_set_id)))
  WHERE (ar.id = award_recipient_members.recipient_id)))));

--
-- Name: award_recipients; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.award_recipients ENABLE ROW LEVEL SECURITY;

--
-- Name: award_recipients award_recipients_all_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY award_recipients_all_policy ON public.award_recipients USING (public.is_event_results_manager(( SELECT ers.event_id
   FROM ((public.event_awards ea
     JOIN public.event_result_revisions err ON ((err.id = ea.revision_id)))
     JOIN public.event_result_sets ers ON ((ers.id = err.result_set_id)))
  WHERE (ea.id = award_recipients.award_id))));

--
-- Name: award_recipients award_recipients_select_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY award_recipients_select_policy ON public.award_recipients FOR SELECT USING (((( SELECT err.status
   FROM (public.event_awards ea
     JOIN public.event_result_revisions err ON ((err.id = ea.revision_id)))
  WHERE (ea.id = award_recipients.award_id)) = 'PUBLISHED'::public."ResultRevisionStatus") OR public.is_event_results_manager(( SELECT ers.event_id
   FROM ((public.event_awards ea
     JOIN public.event_result_revisions err ON ((err.id = ea.revision_id)))
     JOIN public.event_result_sets ers ON ((ers.id = err.result_set_id)))
  WHERE (ea.id = award_recipients.award_id)))));

--
-- Name: club_memberships; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.club_memberships ENABLE ROW LEVEL SECURITY;

--
-- Name: clubs; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.clubs ENABLE ROW LEVEL SECURITY;

--
-- Name: event_awards; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.event_awards ENABLE ROW LEVEL SECURITY;

--
-- Name: event_awards event_awards_all_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY event_awards_all_policy ON public.event_awards USING (public.is_event_results_manager(( SELECT ers.event_id
   FROM (public.event_result_revisions err
     JOIN public.event_result_sets ers ON ((ers.id = err.result_set_id)))
  WHERE (err.id = event_awards.revision_id))));

--
-- Name: event_awards event_awards_select_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY event_awards_select_policy ON public.event_awards FOR SELECT USING (((( SELECT event_result_revisions.status
   FROM public.event_result_revisions
  WHERE (event_result_revisions.id = event_awards.revision_id)) = 'PUBLISHED'::public."ResultRevisionStatus") OR public.is_event_results_manager(( SELECT ers.event_id
   FROM (public.event_result_revisions err
     JOIN public.event_result_sets ers ON ((ers.id = err.result_set_id)))
  WHERE (err.id = event_awards.revision_id)))));

--
-- Name: event_clubs; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.event_clubs ENABLE ROW LEVEL SECURITY;

--
-- Name: event_form_fields; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.event_form_fields ENABLE ROW LEVEL SECURITY;

--
-- Name: event_forms; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.event_forms ENABLE ROW LEVEL SECURITY;

--
-- Name: event_registration_responses; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.event_registration_responses ENABLE ROW LEVEL SECURITY;

--
-- Name: event_registrations; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.event_registrations ENABLE ROW LEVEL SECURITY;

--
-- Name: event_result_revisions; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.event_result_revisions ENABLE ROW LEVEL SECURITY;

--
-- Name: event_result_revisions event_result_revisions_insert_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY event_result_revisions_insert_policy ON public.event_result_revisions FOR INSERT WITH CHECK (public.is_event_results_manager(( SELECT event_result_sets.event_id
   FROM public.event_result_sets
  WHERE (event_result_sets.id = event_result_revisions.result_set_id))));

--
-- Name: event_result_revisions event_result_revisions_select_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY event_result_revisions_select_policy ON public.event_result_revisions FOR SELECT USING ((((status = 'PUBLISHED'::public."ResultRevisionStatus") AND public.is_event_results_publicly_visible(( SELECT event_result_sets.event_id
   FROM public.event_result_sets
  WHERE (event_result_sets.id = event_result_revisions.result_set_id)))) OR public.is_event_results_manager(( SELECT event_result_sets.event_id
   FROM public.event_result_sets
  WHERE (event_result_sets.id = event_result_revisions.result_set_id)))));

--
-- Name: event_result_revisions event_result_revisions_update_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY event_result_revisions_update_policy ON public.event_result_revisions FOR UPDATE USING (public.is_event_results_manager(( SELECT event_result_sets.event_id
   FROM public.event_result_sets
  WHERE (event_result_sets.id = event_result_revisions.result_set_id))));

--
-- Name: event_result_sets; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.event_result_sets ENABLE ROW LEVEL SECURITY;

--
-- Name: event_result_sets event_result_sets_insert_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY event_result_sets_insert_policy ON public.event_result_sets FOR INSERT WITH CHECK (public.is_event_results_manager(event_id));

--
-- Name: event_result_sets event_result_sets_select_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY event_result_sets_select_policy ON public.event_result_sets FOR SELECT USING ((public.is_event_results_publicly_visible(event_id) OR public.is_event_results_manager(event_id)));

--
-- Name: event_result_sets event_result_sets_update_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY event_result_sets_update_policy ON public.event_result_sets FOR UPDATE USING (public.is_event_results_manager(event_id));

--
-- Name: event_results; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.event_results ENABLE ROW LEVEL SECURITY;

--
-- Name: event_slug_history; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.event_slug_history ENABLE ROW LEVEL SECURITY;

--
-- Name: events; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.events ENABLE ROW LEVEL SECURITY;

--
-- Name: field_definitions; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.field_definitions ENABLE ROW LEVEL SECURITY;

--
-- Name: leadership_handover_requests; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.leadership_handover_requests ENABLE ROW LEVEL SECURITY;

--
-- Name: mobile_auth_codes; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.mobile_auth_codes ENABLE ROW LEVEL SECURITY;

--
-- Name: notification_jobs; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.notification_jobs ENABLE ROW LEVEL SECURITY;

--
-- Name: notification_preferences; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.notification_preferences ENABLE ROW LEVEL SECURITY;

--
-- Name: notifications; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.notifications ENABLE ROW LEVEL SECURITY;

--
-- Name: project_contributors; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.project_contributors ENABLE ROW LEVEL SECURITY;

--
-- Name: project_likes; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.project_likes ENABLE ROW LEVEL SECURITY;

--
-- Name: project_links; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.project_links ENABLE ROW LEVEL SECURITY;

--
-- Name: project_moderation_actions; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.project_moderation_actions ENABLE ROW LEVEL SECURITY;

--
-- Name: project_reports; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.project_reports ENABLE ROW LEVEL SECURITY;

--
-- Name: project_slug_history; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.project_slug_history ENABLE ROW LEVEL SECURITY;

--
-- Name: projects; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.projects ENABLE ROW LEVEL SECURITY;

--
-- Name: push_tokens; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.push_tokens ENABLE ROW LEVEL SECURITY;

--
-- Name: rate_limit_overrides; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rate_limit_overrides ENABLE ROW LEVEL SECURITY;

--
-- Name: rate_limit_settings; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rate_limit_settings ENABLE ROW LEVEL SECURITY;

--
-- Name: refresh_tokens; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.refresh_tokens ENABLE ROW LEVEL SECURITY;

--
-- Name: result_audit_logs; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.result_audit_logs ENABLE ROW LEVEL SECURITY;

--
-- Name: result_audit_logs result_audit_logs_insert_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY result_audit_logs_insert_policy ON public.result_audit_logs FOR INSERT WITH CHECK ((actor_id = (NULLIF(current_setting('app.user_id'::text, true), ''::text))::uuid));

--
-- Name: result_audit_logs result_audit_logs_select_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY result_audit_logs_select_policy ON public.result_audit_logs FOR SELECT USING (public.is_event_results_manager(( SELECT event_result_sets.event_id
   FROM public.event_result_sets
  WHERE (event_result_sets.id = result_audit_logs.result_set_id))));

--
-- Name: result_notification_outbox; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.result_notification_outbox ENABLE ROW LEVEL SECURITY;

--
-- Name: result_notification_outbox result_notification_outbox_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY result_notification_outbox_policy ON public.result_notification_outbox USING (public.is_event_results_manager(( SELECT event_result_sets.event_id
   FROM public.event_result_sets
  WHERE (event_result_sets.id = result_notification_outbox.result_set_id))));

--
-- Name: result_reports; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.result_reports ENABLE ROW LEVEL SECURITY;

--
-- Name: result_reports result_reports_insert_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY result_reports_insert_policy ON public.result_reports FOR INSERT WITH CHECK (((reporter_id IS NULL) OR (reporter_id = (NULLIF(current_setting('app.user_id'::text, true), ''::text))::uuid)));

--
-- Name: result_reports result_reports_select_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY result_reports_select_policy ON public.result_reports FOR SELECT USING (((reporter_id IS NULL) OR ((NULLIF(current_setting('app.user_id'::text, true), ''::text) IS NOT NULL) AND (reporter_id = (NULLIF(current_setting('app.user_id'::text, true), ''::text))::uuid)) OR public.is_event_results_manager(( SELECT event_result_sets.event_id
   FROM public.event_result_sets
  WHERE (event_result_sets.id = result_reports.result_set_id)))));

--
-- Name: result_reports result_reports_update_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY result_reports_update_policy ON public.result_reports FOR UPDATE USING (public.is_event_results_manager(( SELECT event_result_sets.event_id
   FROM public.event_result_sets
  WHERE (event_result_sets.id = result_reports.result_set_id))));

--
-- Name: student_achievements; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.student_achievements ENABLE ROW LEVEL SECURITY;

--
-- Name: student_achievements student_achievements_modify_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY student_achievements_modify_policy ON public.student_achievements USING (public.is_event_results_manager(event_id));

--
-- Name: student_achievements student_achievements_select_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY student_achievements_select_policy ON public.student_achievements FOR SELECT USING ((((is_active = true) AND public.is_event_results_publicly_visible(event_id)) OR (user_id = (NULLIF(current_setting('app.user_id'::text, true), ''::text))::uuid) OR public.is_event_results_manager(event_id)));

--
-- Name: student_profile_curated_items; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.student_profile_curated_items ENABLE ROW LEVEL SECURITY;

--
-- Name: student_profile_curated_items student_profile_curated_items_select_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY student_profile_curated_items_select_policy ON public.student_profile_curated_items FOR SELECT USING (true);

--
-- Name: student_profile_values; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.student_profile_values ENABLE ROW LEVEL SECURITY;

--
-- Name: student_profiles; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.student_profiles ENABLE ROW LEVEL SECURITY;

--
-- Name: student_slug_history; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.student_slug_history ENABLE ROW LEVEL SECURITY;

--
-- Name: student_slug_history student_slug_history_select_policy; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY student_slug_history_select_policy ON public.student_slug_history FOR SELECT USING ((((public.current_user_id() IS NOT NULL) AND (user_id = public.current_user_id())) OR (public.current_user_global_role() = ANY (ARRAY['PLATFORM_ADMIN'::text, 'FACULTY_ADMIN'::text]))));

--
-- Name: system_policies; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.system_policies ENABLE ROW LEVEL SECURITY;

--
-- Name: teams; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.teams ENABLE ROW LEVEL SECURITY;

--
-- Name: tekron_auth_tokens; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.tekron_auth_tokens ENABLE ROW LEVEL SECURITY;

--
-- Name: tekron_email_logs; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.tekron_email_logs ENABLE ROW LEVEL SECURITY;

--
-- Name: tekron_events; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.tekron_events ENABLE ROW LEVEL SECURITY;

--
-- Name: tekron_profiles; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.tekron_profiles ENABLE ROW LEVEL SECURITY;

--
-- Name: tekron_registrations; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.tekron_registrations ENABLE ROW LEVEL SECURITY;

--
-- Name: user_academic_profiles; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.user_academic_profiles ENABLE ROW LEVEL SECURITY;

--
-- Name: users; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.users ENABLE ROW LEVEL SECURITY;

--
-- PostgreSQL database dump complete
--
