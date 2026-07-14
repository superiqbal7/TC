-- Step 10 matching engine v1 foundation.

CREATE TABLE IF NOT EXISTS app.job_matches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES app.jobs(id) ON DELETE CASCADE,
    tradie_id UUID NOT NULL REFERENCES app.tradie_profiles(id) ON DELETE CASCADE,
    match_score INT NOT NULL,
    match_reason TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'suggested',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT job_matches_status_check CHECK (status IN ('suggested', 'viewed', 'quoted', 'rejected')),
    CONSTRAINT job_matches_unique_job_tradie UNIQUE (job_id, tradie_id)
);

CREATE INDEX IF NOT EXISTS job_matches_job_id_idx ON app.job_matches (job_id);
CREATE INDEX IF NOT EXISTS job_matches_tradie_id_idx ON app.job_matches (tradie_id);
CREATE INDEX IF NOT EXISTS job_matches_score_idx ON app.job_matches (job_id, match_score DESC);
