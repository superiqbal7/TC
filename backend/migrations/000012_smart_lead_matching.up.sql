-- Step 21 smart lead matching persistence extensions.

ALTER TABLE app.job_matches
    ADD COLUMN IF NOT EXISTS lead_score INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS lead_reason TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS score_breakdown JSONB NOT NULL DEFAULT '{}'::JSONB,
    ADD COLUMN IF NOT EXISTS routed_at TIMESTAMP;

UPDATE app.job_matches
SET
    lead_score = match_score,
    lead_reason = CASE
        WHEN TRIM(COALESCE(lead_reason, '')) = '' THEN match_reason
        ELSE lead_reason
    END,
    routed_at = COALESCE(routed_at, created_at)
WHERE lead_score = 0
   OR TRIM(COALESCE(lead_reason, '')) = ''
   OR routed_at IS NULL;

ALTER TABLE app.job_matches
    DROP CONSTRAINT IF EXISTS job_matches_lead_score_non_negative_check;

ALTER TABLE app.job_matches
    ADD CONSTRAINT job_matches_lead_score_non_negative_check CHECK (lead_score >= 0);

CREATE INDEX IF NOT EXISTS job_matches_lead_score_idx ON app.job_matches (job_id, lead_score DESC);
