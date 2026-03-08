ALTER TABLE generation_jobs
    ADD COLUMN IF NOT EXISTS locked_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS worker_id VARCHAR(128);

CREATE INDEX IF NOT EXISTS idx_generation_jobs_status_locked_at ON generation_jobs(status, locked_at);
