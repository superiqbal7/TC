-- Step 05 authentication foundation.

CREATE TABLE IF NOT EXISTS app.users (
    id BIGSERIAL PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app.roles (
    id SMALLSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS app.user_roles (
    user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    role_id SMALLINT NOT NULL REFERENCES app.roles(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, role_id),
    UNIQUE (user_id)
);

INSERT INTO app.roles (name)
VALUES ('customer'), ('tradie'), ('admin')
ON CONFLICT (name) DO NOTHING;
