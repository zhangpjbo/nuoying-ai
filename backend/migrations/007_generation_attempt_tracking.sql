ALTER TABLE generation_attempts
    ADD COLUMN IF NOT EXISTS key_alias VARCHAR(128),
    ADD COLUMN IF NOT EXISTS queue_tier VARCHAR(32);

CREATE UNIQUE INDEX IF NOT EXISTS uk_generation_attempts_job_attempt ON generation_attempts(job_id, attempt_no);
