-- Step 13 admin governance rollback.

DROP INDEX IF EXISTS app.tradie_profiles_is_featured_idx;
DROP INDEX IF EXISTS app.tradie_profiles_verification_status_idx;
DROP INDEX IF EXISTS app.admin_actions_target_idx;
DROP INDEX IF EXISTS app.admin_actions_admin_user_id_created_at_idx;

DROP TABLE IF EXISTS app.admin_actions;

ALTER TABLE app.tradie_profiles
    DROP CONSTRAINT IF EXISTS tradie_profiles_verification_status_check;

ALTER TABLE app.tradie_profiles
    DROP COLUMN IF EXISTS is_featured,
    DROP COLUMN IF EXISTS verification_status;
