-- Break circular RLS evaluation between event_forms ("Allow SELECT on event_forms")
-- and event_registrations ("Worker system access to event_registrations") for nst_worker,
-- and allow reading registrations for events whose form has been released (including
-- immediately after ClaimReleasedEventForms sets notified_at = now()).

CREATE OR REPLACE FUNCTION public.event_has_released_form(p_event_id uuid)
RETURNS boolean
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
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

REVOKE ALL ON FUNCTION public.event_has_released_form(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.event_has_released_form(uuid) TO nst_worker;

DROP POLICY IF EXISTS "Worker system access to event_registrations" ON public.event_registrations;
CREATE POLICY "Worker system access to event_registrations" ON public.event_registrations
  FOR SELECT TO nst_worker
  USING (public.event_has_released_form(event_registrations.event_id));

-- Scope application user policies on event_forms to nst_app so nst_worker
-- does not evaluate nst_app subqueries against tables (e.g. event_clubs)
-- that nst_worker intentionally lacks SELECT privileges on.
ALTER POLICY "Allow SELECT on event_forms" ON public.event_forms TO nst_app;
ALTER POLICY "Allow organizers to UPDATE event_forms" ON public.event_forms TO nst_app;
ALTER POLICY "Allow SELECT on event_registrations" ON public.event_registrations TO nst_app;
ALTER POLICY "Allow PLATFORM_ADMIN SELECT on auth_events" ON public.auth_events TO nst_app;

DROP POLICY IF EXISTS "Allow nst_worker SELECT on auth_events" ON public.auth_events;
CREATE POLICY "Allow nst_worker SELECT on auth_events" ON public.auth_events
  FOR SELECT TO nst_worker USING (true);

-- Grant DELETE on notification_jobs to nst_worker for 7-day retention purges
-- (Worker system access to notification_jobs policy is already FOR ALL TO nst_worker).
GRANT DELETE ON TABLE public.notification_jobs TO nst_worker;

