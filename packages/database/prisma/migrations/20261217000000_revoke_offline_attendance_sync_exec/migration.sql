-- DEC-04: Disable V1 unverified offline attendance sync at the database privilege boundary.
-- Preserves both functions and all historical migrations; revokes EXECUTE from PUBLIC, nst_app, and nst_worker.
REVOKE ALL ON FUNCTION public.sync_offline_attendance(jsonb) FROM PUBLIC, nst_app, nst_worker;
REVOKE ALL ON FUNCTION public.sync_offline_attendance_v9(jsonb) FROM PUBLIC, nst_app, nst_worker;

