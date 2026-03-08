BEGIN;

CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    user_no VARCHAR(32) NOT NULL UNIQUE,
    mobile VARCHAR(32),
    email VARCHAR(128),
    password_hash VARCHAR(255),
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    register_source VARCHAR(32) NOT NULL DEFAULT 'mobile',
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uk_users_mobile ON users(mobile) WHERE mobile IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_email ON users(email) WHERE email IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);

CREATE TABLE IF NOT EXISTS user_profiles (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    nickname VARCHAR(64) NOT NULL DEFAULT '',
    avatar_url TEXT,
    gender VARCHAR(16),
    privacy_agreed_at TIMESTAMPTZ,
    marketing_opt_in BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id)
);

CREATE TABLE IF NOT EXISTS template_categories (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    code VARCHAR(32) NOT NULL UNIQUE,
    sort_order INT NOT NULL DEFAULT 0,
    status VARCHAR(32) NOT NULL DEFAULT 'online',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS templates (
    id BIGSERIAL PRIMARY KEY,
    category_id BIGINT REFERENCES template_categories(id),
    name VARCHAR(128) NOT NULL,
    code VARCHAR(64) NOT NULL UNIQUE,
    cover_url TEXT,
    description TEXT,
    template_level VARCHAR(32) NOT NULL DEFAULT 'normal',
    style_tags JSONB NOT NULL DEFAULT '[]'::jsonb,
    prompt_config JSONB NOT NULL DEFAULT '{}'::jsonb,
    sort_order INT NOT NULL DEFAULT 0,
    status VARCHAR(32) NOT NULL DEFAULT 'online',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_templates_category_id ON templates(category_id);
CREATE INDEX IF NOT EXISTS idx_templates_status ON templates(status);

CREATE TABLE IF NOT EXISTS assets (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    asset_type VARCHAR(32) NOT NULL,
    file_key VARCHAR(255) NOT NULL,
    file_url TEXT,
    content_type VARCHAR(128),
    file_size BIGINT NOT NULL DEFAULT 0,
    width INT,
    height INT,
    sha256 VARCHAR(128),
    face_count INT NOT NULL DEFAULT 0,
    quality_score NUMERIC(5,2),
    status VARCHAR(32) NOT NULL DEFAULT 'available',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_assets_user_id ON assets(user_id);
CREATE INDEX IF NOT EXISTS idx_assets_asset_type ON assets(asset_type);
CREATE INDEX IF NOT EXISTS idx_assets_status ON assets(status);

CREATE TABLE IF NOT EXISTS generation_jobs (
    id BIGSERIAL PRIMARY KEY,
    job_no VARCHAR(32) NOT NULL UNIQUE,
    user_id BIGINT NOT NULL REFERENCES users(id),
    template_id BIGINT REFERENCES templates(id),
    job_type VARCHAR(32) NOT NULL,
    priority VARCHAR(32) NOT NULL DEFAULT 'paid',
    status VARCHAR(32) NOT NULL DEFAULT 'created',
    model_target VARCHAR(64),
    input_asset_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
    result_asset_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
    attempt_count INT NOT NULL DEFAULT 0,
    max_attempts INT NOT NULL DEFAULT 3,
    current_key_id BIGINT,
    error_code VARCHAR(64),
    error_message TEXT,
    queued_at TIMESTAMPTZ,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_generation_jobs_user_id ON generation_jobs(user_id);
CREATE INDEX IF NOT EXISTS idx_generation_jobs_status ON generation_jobs(status);
CREATE INDEX IF NOT EXISTS idx_generation_jobs_priority_status ON generation_jobs(priority, status);

CREATE TABLE IF NOT EXISTS generation_attempts (
    id BIGSERIAL PRIMARY KEY,
    job_id BIGINT NOT NULL REFERENCES generation_jobs(id),
    attempt_no INT NOT NULL,
    provider VARCHAR(32) NOT NULL,
    key_id BIGINT,
    model_name VARCHAR(64) NOT NULL,
    request_payload JSONB,
    response_payload JSONB,
    status VARCHAR(32) NOT NULL,
    http_status INT,
    provider_error_code VARCHAR(64),
    provider_error_message TEXT,
    latency_ms INT,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_generation_attempts_job_id ON generation_attempts(job_id);

CREATE TABLE IF NOT EXISTS packages (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    code VARCHAR(32) NOT NULL UNIQUE,
    price NUMERIC(10,2) NOT NULL,
    currency VARCHAR(16) NOT NULL DEFAULT 'CNY',
    points_quota INT NOT NULL DEFAULT 0,
    preview_quota INT NOT NULL DEFAULT 0,
    hd_quota INT NOT NULL DEFAULT 0,
    print_quota INT NOT NULL DEFAULT 0,
    status VARCHAR(32) NOT NULL DEFAULT 'online',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_package_entitlements (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    package_id BIGINT NOT NULL REFERENCES packages(id),
    source_order_id BIGINT,
    preview_quota_total INT NOT NULL DEFAULT 0,
    preview_quota_used INT NOT NULL DEFAULT 0,
    hd_quota_total INT NOT NULL DEFAULT 0,
    hd_quota_used INT NOT NULL DEFAULT 0,
    print_quota_total INT NOT NULL DEFAULT 0,
    print_quota_used INT NOT NULL DEFAULT 0,
    expired_at TIMESTAMPTZ,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS credit_wallets (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) UNIQUE,
    balance INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS credit_ledger (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    change_type VARCHAR(32) NOT NULL,
    amount INT NOT NULL,
    balance_after INT NOT NULL,
    source_type VARCHAR(32) NOT NULL,
    source_id BIGINT,
    biz_no VARCHAR(64),
    expired_at TIMESTAMPTZ,
    remark TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_credit_ledger_user_id ON credit_ledger(user_id);
CREATE INDEX IF NOT EXISTS idx_credit_ledger_source ON credit_ledger(source_type, source_id);

CREATE TABLE IF NOT EXISTS orders (
    id BIGSERIAL PRIMARY KEY,
    order_no VARCHAR(32) NOT NULL UNIQUE,
    user_id BIGINT NOT NULL REFERENCES users(id),
    order_type VARCHAR(32) NOT NULL,
    subject VARCHAR(128) NOT NULL,
    amount NUMERIC(10,2) NOT NULL,
    currency VARCHAR(16) NOT NULL DEFAULT 'CNY',
    status VARCHAR(32) NOT NULL DEFAULT 'created',
    biz_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    paid_at TIMESTAMPTZ,
    closed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS payments (
    id BIGSERIAL PRIMARY KEY,
    payment_no VARCHAR(32) NOT NULL UNIQUE,
    order_id BIGINT NOT NULL REFERENCES orders(id),
    user_id BIGINT NOT NULL REFERENCES users(id),
    channel VARCHAR(32) NOT NULL,
    channel_trade_no VARCHAR(64),
    amount NUMERIC(10,2) NOT NULL,
    currency VARCHAR(16) NOT NULL DEFAULT 'CNY',
    status VARCHAR(32) NOT NULL DEFAULT 'created',
    callback_payload JSONB,
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ai_keys (
    id BIGSERIAL PRIMARY KEY,
    provider VARCHAR(32) NOT NULL,
    key_alias VARCHAR(64) NOT NULL,
    secret_ref VARCHAR(255) NOT NULL,
    group_name VARCHAR(32) NOT NULL,
    model_allowlist JSONB NOT NULL DEFAULT '[]'::jsonb,
    priority_weight INT NOT NULL DEFAULT 100,
    soft_concurrency_limit INT NOT NULL DEFAULT 2,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ai_key_runtime (
    id BIGSERIAL PRIMARY KEY,
    key_id BIGINT NOT NULL REFERENCES ai_keys(id) UNIQUE,
    inflight INT NOT NULL DEFAULT 0,
    recent_success INT NOT NULL DEFAULT 0,
    recent_429 INT NOT NULL DEFAULT 0,
    recent_5xx INT NOT NULL DEFAULT 0,
    avg_latency_ms INT NOT NULL DEFAULT 0,
    cooldown_until TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO template_categories (name, code, sort_order)
VALUES
    ('韩式婚照', 'korean', 10),
    ('草坪婚礼', 'garden', 20),
    ('中式婚照', 'chinese', 30)
ON CONFLICT (code) DO NOTHING;

INSERT INTO templates (category_id, name, code, description, template_level, style_tags, sort_order)
SELECT id, '韩式简约婚照', 'korean-minimal', '适合清新简约风格的双人婚照模板', 'normal', '["korean","minimal"]'::jsonb, 10
FROM template_categories WHERE code = 'korean'
ON CONFLICT (code) DO NOTHING;

INSERT INTO templates (category_id, name, code, description, template_level, style_tags, sort_order)
SELECT id, '森系草坪婚礼', 'garden-forest', '适合草坪、自然光场景的婚照模板', 'premium', '["garden","forest"]'::jsonb, 20
FROM template_categories WHERE code = 'garden'
ON CONFLICT (code) DO NOTHING;

INSERT INTO packages (name, code, price, points_quota, preview_quota, hd_quota, print_quota)
VALUES
    ('体验包', 'starter', 19.90, 60, 1, 1, 0),
    ('标准包', 'standard', 59.90, 180, 3, 3, 1),
    ('进阶包', 'premium', 129.90, 420, 6, 6, 2)
ON CONFLICT (code) DO NOTHING;

COMMIT;
