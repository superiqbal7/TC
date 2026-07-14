-- Step 11 quote system foundation.

CREATE TABLE IF NOT EXISTS app.quotes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES app.jobs(id) ON DELETE CASCADE,
    tradie_id UUID NOT NULL REFERENCES app.tradie_profiles(id) ON DELETE CASCADE,
    amount NUMERIC(12,2) NOT NULL,
    message TEXT NOT NULL DEFAULT '',
    estimated_timeline TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'submitted',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT quotes_status_check CHECK (status IN ('submitted', 'accepted', 'rejected', 'withdrawn')),
    CONSTRAINT quotes_unique_job_tradie UNIQUE (job_id, tradie_id)
);

CREATE INDEX IF NOT EXISTS quotes_job_id_idx ON app.quotes (job_id);
CREATE INDEX IF NOT EXISTS quotes_tradie_id_idx ON app.quotes (tradie_id);
CREATE INDEX IF NOT EXISTS quotes_status_idx ON app.quotes (status);
