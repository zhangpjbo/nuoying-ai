ALTER TABLE generation_jobs
    ADD COLUMN IF NOT EXISTS next_retry_at TIMESTAMPTZ;
