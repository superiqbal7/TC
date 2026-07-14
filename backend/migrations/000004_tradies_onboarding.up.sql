-- Step 07 tradie onboarding foundation.
-- user_id uses BIGINT to stay consistent with Step 05 auth users.id type.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS app.tradie_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL UNIQUE REFERENCES app.users(id) ON DELETE CASCADE,
    business_name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    website TEXT NOT NULL DEFAULT '',
    rating DOUBLE PRECISION NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app.tradie_categories (
    tradie_id UUID NOT NULL REFERENCES app.tradie_profiles(id) ON DELETE CASCADE,
    category_id INT NOT NULL REFERENCES app.categories(id) ON DELETE RESTRICT,
    PRIMARY KEY (tradie_id, category_id)
);

CREATE TABLE IF NOT EXISTS app.service_areas (
    id SERIAL PRIMARY KEY,
    tradie_id UUID NOT NULL REFERENCES app.tradie_profiles(id) ON DELETE CASCADE,
    city TEXT NOT NULL,
    postcode TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE (tradie_id, city, postcode)
);
