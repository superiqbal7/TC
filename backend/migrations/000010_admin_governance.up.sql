-- Step 13 admin governance foundation.

ALTER TABLE app.tradie_profiles
    ADD COLUMN IF NOT EXISTS verification_status TEXT NOT NULL DEFAULT 'pending',
    ADD COLUMN IF NOT EXISTS is_featured BOOLEAN NOT NULL DEFAULT FALSE;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'tradie_profiles_verification_status_check'
    ) THEN
        ALTER TABLE app.tradie_profiles
            ADD CONSTRAINT tradie_profiles_verification_status_check
                CHECK (verification_status IN ('pending', 'verified', 'rejected'));
    END IF;
END
$$;

CREATE TABLE IF NOT EXISTS app.admin_actions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    action_type TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id TEXT NOT NULL,
    details TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS admin_actions_admin_user_id_created_at_idx
    ON app.admin_actions (admin_user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS admin_actions_target_idx
    ON app.admin_actions (target_type, target_id, created_at DESC);

CREATE INDEX IF NOT EXISTS tradie_profiles_verification_status_idx
    ON app.tradie_profiles (verification_status);

CREATE INDEX IF NOT EXISTS tradie_profiles_is_featured_idx
    ON app.tradie_profiles (is_featured);
