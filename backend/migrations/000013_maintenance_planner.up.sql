-- Step 23 AI maintenance planner foundation.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS app.property_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    property_type TEXT NOT NULL,
    bedrooms INTEGER NOT NULL DEFAULT 0,
    bathrooms INTEGER NOT NULL DEFAULT 0,
    year_built INTEGER,
    location TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT property_profiles_bedrooms_check CHECK (bedrooms >= 0),
    CONSTRAINT property_profiles_bathrooms_check CHECK (bathrooms >= 0),
    CONSTRAINT property_profiles_year_built_check CHECK (year_built IS NULL OR (year_built >= 1800 AND year_built <= 2100))
);

CREATE INDEX IF NOT EXISTS property_profiles_user_id_idx
    ON app.property_profiles (user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS app.maintenance_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL REFERENCES app.property_profiles(id) ON DELETE CASCADE,
    task_type TEXT NOT NULL,
    recommended_interval_months INTEGER NOT NULL,
    last_completed_at TIMESTAMP,
    next_due_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT maintenance_tasks_interval_check CHECK (recommended_interval_months > 0),
    CONSTRAINT maintenance_tasks_unique_property_task UNIQUE (property_id, task_type)
);

CREATE INDEX IF NOT EXISTS maintenance_tasks_property_id_idx
    ON app.maintenance_tasks (property_id, next_due_at ASC);

CREATE INDEX IF NOT EXISTS maintenance_tasks_due_idx
    ON app.maintenance_tasks (next_due_at ASC);

INSERT INTO app.feature_flags (key, name, description, is_enabled, scope, config_json)
VALUES (
    'ai_maintenance_planner',
    'AI Maintenance Planner',
    'Property-aware maintenance planning and schedule timeline for homeowners.',
    FALSE,
    'global',
    '{}'::JSONB
)
ON CONFLICT (key) DO NOTHING;
