ALTER TABLE payments
    ADD COLUMN IF NOT EXISTS method_code VARCHAR(64),
    ADD COLUMN IF NOT EXISTS provider_mode VARCHAR(32),
    ADD COLUMN IF NOT EXISTS checkout_url TEXT,
    ADD COLUMN IF NOT EXISTS client_token TEXT,
    ADD COLUMN IF NOT EXISTS last_event VARCHAR(128),
    ADD COLUMN IF NOT EXISTS failure_reason TEXT,
    ADD COLUMN IF NOT EXISTS idempotency_key VARCHAR(255),
    ADD COLUMN IF NOT EXISTS attempt_no INT NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS confirmed_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_payments_user_id ON payments(user_id);
CREATE INDEX IF NOT EXISTS idx_payments_order_id ON payments(order_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_payments_idempotency_key ON payments(idempotency_key);

CREATE UNIQUE INDEX IF NOT EXISTS uk_fulfillments_order_id ON fulfillments(order_id);
