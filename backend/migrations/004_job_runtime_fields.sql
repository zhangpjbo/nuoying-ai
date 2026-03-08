ALTER TABLE generation_jobs
    ADD COLUMN IF NOT EXISTS execution_mode VARCHAR(64),
    ADD COLUMN IF NOT EXISTS external_managed BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE generation_attempts
    ADD COLUMN IF NOT EXISTS response_payload JSONB NOT NULL DEFAULT '{}'::jsonb;
