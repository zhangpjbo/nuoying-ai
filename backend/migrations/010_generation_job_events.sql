CREATE TABLE IF NOT EXISTS generation_job_events (
    id BIGSERIAL PRIMARY KEY,
    job_id BIGINT NOT NULL REFERENCES generation_jobs(id),
    attempt_no INT NOT NULL DEFAULT 0,
    event_type VARCHAR(64) NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_generation_job_events_job_id ON generation_job_events(job_id);
CREATE INDEX IF NOT EXISTS idx_generation_job_events_event_type ON generation_job_events(event_type);
CREATE INDEX IF NOT EXISTS idx_generation_job_events_created_at ON generation_job_events(created_at DESC);
