-- Step 12 review system foundation.

CREATE TABLE IF NOT EXISTS app.reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES app.jobs(id) ON DELETE CASCADE,
    customer_id UUID NOT NULL REFERENCES app.customer_profiles(id) ON DELETE CASCADE,
    tradie_id UUID NOT NULL REFERENCES app.tradie_profiles(id) ON DELETE CASCADE,
    rating INT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    comment TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'published',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT reviews_rating_check CHECK (rating >= 1 AND rating <= 5),
    CONSTRAINT reviews_status_check CHECK (status IN ('published', 'hidden', 'flagged')),
    CONSTRAINT reviews_unique_job_customer_tradie UNIQUE (job_id, customer_id, tradie_id)
);

CREATE INDEX IF NOT EXISTS reviews_tradie_status_created_idx ON app.reviews (tradie_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS reviews_job_id_idx ON app.reviews (job_id);
CREATE INDEX IF NOT EXISTS reviews_status_idx ON app.reviews (status);
