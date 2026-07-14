-- Rollback Step 21 smart lead matching persistence extensions.

DROP INDEX IF EXISTS job_matches_lead_score_idx;

ALTER TABLE app.job_matches
    DROP CONSTRAINT IF EXISTS job_matches_lead_score_non_negative_check;

ALTER TABLE app.job_matches
    DROP COLUMN IF EXISTS routed_at,
    DROP COLUMN IF EXISTS score_breakdown,
    DROP COLUMN IF EXISTS lead_reason,
    DROP COLUMN IF EXISTS lead_score;
