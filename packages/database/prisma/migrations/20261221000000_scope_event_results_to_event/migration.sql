BEGIN;
DROP POLICY "Allow INSERT on event_results" ON public.event_results;
CREATE POLICY "Allow INSERT on event_results" ON public.event_results FOR INSERT WITH CHECK (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_results.event_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));
DROP POLICY "Allow UPDATE on event_results" ON public.event_results;
CREATE POLICY "Allow UPDATE on event_results" ON public.event_results FOR UPDATE USING (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_results.event_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"]))))))) WITH CHECK (((EXISTS ( SELECT 1
   FROM public.event_clubs ec
  WHERE ((ec.event_id = event_results.event_id) AND public.has_club_role(ec.club_id, public.current_user_id(), ARRAY['CLUB_ADMIN'::text, 'FACULTY_MENTOR'::text])))) OR (EXISTS ( SELECT 1
   FROM public.users u
  WHERE ((u.id = public.current_user_id()) AND (u.global_role = ANY (ARRAY['PLATFORM_ADMIN'::public."GlobalRole", 'FACULTY_ADMIN'::public."GlobalRole"])))))));
COMMIT;
