-- Phase S (H2): Prevent duplicate active club memberships and enforce DEC-07
-- privilege boundaries in PostgreSQL RLS for club_memberships.

DO $$
DECLARE
  dup_count integer;
BEGIN
  SELECT COUNT(*) INTO dup_count
  FROM (
    SELECT club_id, user_id
    FROM club_memberships
    WHERE deleted_at IS NULL
    GROUP BY club_id, user_id
    HAVING COUNT(*) > 1
  ) dups;

  IF dup_count > 0 THEN
    RAISE EXCEPTION 'Cannot create unique index club_memberships_club_id_user_id_active_key: found % duplicate active (club_id, user_id) pairs in club_memberships. Inspect and reconcile conflicting memberships manually before applying this migration.', dup_count;
  END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS "club_memberships_club_id_user_id_active_key"
  ON "club_memberships" ("club_id", "user_id")
  WHERE "deleted_at" IS NULL;

DROP POLICY IF EXISTS "Allow members INSERT for Admins" ON "club_memberships";
DROP POLICY IF EXISTS "Allow members UPDATE for Admins" ON "club_memberships";
DROP POLICY IF EXISTS "Allow members DELETE for Admins" ON "club_memberships";

CREATE POLICY "Allow members INSERT for Admins" ON "club_memberships"
  FOR INSERT
  WITH CHECK (
    (
      EXISTS (
        SELECT 1 FROM "users" u
        WHERE u."id" = current_user_id()
          AND u."deleted_at" IS NULL
          AND u."global_role" IN ('PLATFORM_ADMIN'::"GlobalRole", 'FACULTY_ADMIN'::"GlobalRole")
      )
      OR (
        has_club_role("club_id", current_user_id(), ARRAY['CLUB_ADMIN'::text])
        AND "role" NOT IN ('FACULTY_MENTOR'::"ClubRole", 'CLUB_ADMIN'::"ClubRole")
      )
    )
    AND (
      "role" <> 'FACULTY_MENTOR'::"ClubRole"
      OR EXISTS (
        SELECT 1 FROM "users" tu
        WHERE tu."id" = "user_id"
          AND tu."deleted_at" IS NULL
          AND tu."global_role" IN (
            'FACULTY_MENTOR'::"GlobalRole",
            'FACULTY_ADMIN'::"GlobalRole",
            'PLATFORM_ADMIN'::"GlobalRole"
          )
      )
    )
  );

CREATE POLICY "Allow members UPDATE for Admins" ON "club_memberships"
  FOR UPDATE
  USING (
    EXISTS (
      SELECT 1 FROM "users" u
      WHERE u."id" = current_user_id()
        AND u."deleted_at" IS NULL
        AND u."global_role" IN ('PLATFORM_ADMIN'::"GlobalRole", 'FACULTY_ADMIN'::"GlobalRole")
    )
    OR (
      has_club_role("club_id", current_user_id(), ARRAY['CLUB_ADMIN'::text])
      AND "role" NOT IN ('FACULTY_MENTOR'::"ClubRole", 'CLUB_ADMIN'::"ClubRole")
    )
  )
  WITH CHECK (
    (
      EXISTS (
        SELECT 1 FROM "users" u
        WHERE u."id" = current_user_id()
          AND u."deleted_at" IS NULL
          AND u."global_role" IN ('PLATFORM_ADMIN'::"GlobalRole", 'FACULTY_ADMIN'::"GlobalRole")
      )
      OR (
        has_club_role("club_id", current_user_id(), ARRAY['CLUB_ADMIN'::text])
        AND "role" NOT IN ('FACULTY_MENTOR'::"ClubRole", 'CLUB_ADMIN'::"ClubRole")
      )
    )
    AND (
      "role" <> 'FACULTY_MENTOR'::"ClubRole"
      OR EXISTS (
        SELECT 1 FROM "users" tu
        WHERE tu."id" = "user_id"
          AND tu."deleted_at" IS NULL
          AND tu."global_role" IN (
            'FACULTY_MENTOR'::"GlobalRole",
            'FACULTY_ADMIN'::"GlobalRole",
            'PLATFORM_ADMIN'::"GlobalRole"
          )
      )
    )
  );

CREATE POLICY "Allow members DELETE for Admins" ON "club_memberships"
  FOR DELETE
  USING (
    EXISTS (
      SELECT 1 FROM "users" u
      WHERE u."id" = current_user_id()
        AND u."deleted_at" IS NULL
        AND u."global_role" IN ('PLATFORM_ADMIN'::"GlobalRole", 'FACULTY_ADMIN'::"GlobalRole")
    )
    OR (
      has_club_role("club_id", current_user_id(), ARRAY['CLUB_ADMIN'::text])
      AND "role" NOT IN ('FACULTY_MENTOR'::"ClubRole", 'CLUB_ADMIN'::"ClubRole")
    )
  );

