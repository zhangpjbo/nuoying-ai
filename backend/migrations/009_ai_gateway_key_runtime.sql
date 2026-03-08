CREATE TABLE IF NOT EXISTS ai_gateway_key_runtime (
    alias VARCHAR(128) PRIMARY KEY,
    provider VARCHAR(64) NOT NULL,
    key_group VARCHAR(32) NOT NULL,
    inflight INT NOT NULL DEFAULT 0,
    success_count INT NOT NULL DEFAULT 0,
    failure_count INT NOT NULL DEFAULT 0,
    rate_limit_count INT NOT NULL DEFAULT 0,
    timeout_count INT NOT NULL DEFAULT 0,
    total_latency_ms BIGINT NOT NULL DEFAULT 0,
    completed_count BIGINT NOT NULL DEFAULT 0,
    cooldown_until TIMESTAMPTZ,
    last_selected_at TIMESTAMPTZ,
    last_error TEXT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ai_gateway_key_runtime_provider ON ai_gateway_key_runtime(provider);
CREATE INDEX IF NOT EXISTS idx_ai_gateway_key_runtime_group ON ai_gateway_key_runtime(key_group);
