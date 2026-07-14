-- Step 09 job posting foundation.

CREATE TABLE IF NOT EXISTS app.jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id UUID NOT NULL REFERENCES app.customer_profiles(id) ON DELETE CASCADE,
    category_id INT NOT NULL REFERENCES app.categories(id) ON DELETE RESTRICT,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    urgency TEXT NOT NULL,
    preferred_time TEXT NOT NULL DEFAULT '',
    suburb TEXT NOT NULL,
    postcode TEXT NOT NULL,
    budget_min NUMERIC(12,2),
    budget_max NUMERIC(12,2),
    property_type TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'open',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT jobs_status_check CHECK (status IN ('open', 'cancelled', 'completed')),
    CONSTRAINT jobs_urgency_check CHECK (urgency IN ('urgent', 'within_week', 'flexible')),
    CONSTRAINT jobs_property_type_check CHECK (property_type IN ('house', 'apartment', 'commercial', 'other'))
);

CREATE INDEX IF NOT EXISTS jobs_customer_id_created_at_idx ON app.jobs (customer_id, created_at DESC);
CREATE INDEX IF NOT EXISTS jobs_category_id_idx ON app.jobs (category_id);

-- Future-ready media references for job posting attachments.
CREATE TABLE IF NOT EXISTS app.job_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES app.jobs(id) ON DELETE CASCADE,
    image_url TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS job_images_job_id_idx ON app.job_images (job_id);
