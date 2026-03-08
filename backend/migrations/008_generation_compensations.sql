CREATE TABLE IF NOT EXISTS generation_compensations (
    id BIGSERIAL PRIMARY KEY,
    job_id BIGINT NOT NULL REFERENCES generation_jobs(id),
    attempt_no INT NOT NULL,
    user_id BIGINT NOT NULL,
    job_no VARCHAR(64) NOT NULL,
    refund_points INT NOT NULL DEFAULT 0,
    reason TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_generation_compensations_job_id ON generation_compensations(job_id);
CREATE INDEX IF NOT EXISTS idx_generation_compensations_user_id ON generation_compensations(user_id);
