# Backend

[中文](README.md) | English

This is the Go backend for `Nuoying AI`, covering API services, payment flow, fulfillment flow, ops overview, reconciliation, and AI Gateway scheduling.

## Structure

- `cmd/api-server/`: HTTP server entry point
- `cmd/worker/`: worker entry point, currently a heartbeat-style placeholder
- `internal/app/`: app bootstrap wiring
- `internal/config/`: configuration loading
- `internal/http/`: router, handlers, and response helpers
- `internal/middleware/`: middleware such as current-user injection
- `internal/auth/`: demo login, JWT issuing/parsing, and role detection
- `internal/asset/`: upload token and asset registration
- `internal/template/`: template data
- `internal/job/`: generation job model and state progression
- `internal/payment/`: payment methods, checkout sessions, webhooks, and confirmation
- `internal/fulfillment/`: fulfillment stages, shipping info, digital delivery, and print delivery
- `internal/ticket/`: issue tickets
- `internal/refund/`: refund requests
- `internal/ops/`: ops overview and reconciliation aggregation
- `internal/aigateway/`: AI Gateway scheduling entry
- `internal/service/`: domain service implementations such as `aigwsvc` and `opssvc`
- `internal/repository/`: repository abstractions plus memory / db skeletons
- `migrations/`: draft database migrations

## Current Capabilities

- Health check, login, and current-user APIs
- Upload token request, asset registration, and asset listing
- Template listing, generation job creation, and generation job polling
- Order creation, payment method listing, checkout session creation, payment confirmation, and simulated webhook callbacks
- Fulfillment creation, fulfillment detail query, and fulfillment stage updates
- Ops overview, issue list/update, refund list/create, and reconciliation overview
- AI Gateway overview and simulation APIs
- Gin also serves the multi-page prototype from `../frontend/site`

## Run

### API server

```bash
cd backend
go mod tidy
go run ./cmd/api-server
```

Default port: `8080`

### Worker

```bash
cd backend
go run ./cmd/worker
```

The current worker is still a lightweight placeholder that periodically prints heartbeat logs.

## Main APIs

- `GET /api/v1/health`
- `POST /api/v1/auth/login/code`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `GET /api/v1/users/me`
- `GET /api/v1/assets`
- `POST /api/v1/assets/upload-token`
- `POST /api/v1/assets`
- `GET /api/v1/templates`
- `POST /api/v1/generation-jobs`
- `GET /api/v1/generation-jobs/:id`
- `GET /api/v1/payment-methods`
- `POST /api/v1/orders`
- `GET /api/v1/orders/:orderNo`
- `POST /api/v1/payments/checkout-sessions`
- `GET /api/v1/payments/:paymentNo`
- `POST /api/v1/payments/webhooks/:provider`
- `POST /api/v1/payments/:paymentNo/confirm`
- `GET /api/v1/fulfillments`
- `POST /api/v1/fulfillments/ensure`
- `GET /api/v1/fulfillments/:orderNo`
- `PATCH /api/v1/fulfillments/:orderNo`
- `GET /api/v1/ops/overview`
- `GET /api/v1/ops/issues`
- `PATCH /api/v1/ops/issues/:ticketNo`
- `GET /api/v1/refunds`
- `POST /api/v1/refunds`
- `GET /api/v1/ops/reconciliation`
- `GET /api/v1/ops/ai-gateway`
- `POST /api/v1/ops/ai-gateway/simulate`

## Configuration

See the root-level `../.env.example`:

- `APP_PORT`: service port
- `APP_BASE_URL`: application base URL
- `FRONTEND_DIR`: frontend page directory
- `AUTH_JWT_SECRET` / `AUTH_JWT_ISSUER`
- `AI_GATEWAY_ENABLED` / `AI_PROVIDER` / `AI_MODEL_MAP_PATH`
- `AI_TRIAL_KEYS` / `AI_PAID_KEYS`
- `STRIPE_SECRET_KEY` / `STRIPE_WEBHOOK_SECRET`
- `PAYPAL_CLIENT_ID` / `PAYPAL_SECRET` / `PAYPAL_WEBHOOK_ID`
- `WECHAT_MCH_ID` / `WECHAT_API_V3_KEY`
- `ALIPAY_APP_ID` / `ALIPAY_PUBLIC_KEY`
- `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_PASSWORD` / `DB_NAME`

## Implementation Notes

- The current default flow is still largely memory-based, which keeps local integration and prototype validation fast
- Auth and roles are demo-grade and support entering admin mode with an account containing `admin` or an email ending in `@nuoying.ai`
- Payment, fulfillment, tickets, refunds, reconciliation, and AI Gateway already form a runnable prototype loop
- `db repository` and migrations are scaffolded, but the system is not fully switched to real persistence yet

## Recent Fixes and Validation

- The `go.mod` encoding issue has been fixed, and `go build ./...` now works
- The generation job model now includes `UsePackageEntitlement` and `UsePoints`, restoring the AI Gateway compensation build path
- Duplicate issue ticket recreation has been fixed: when a fulfillment stays in `issue_hold`, a resolved ticket is no longer auto-recreated on the next ops overview refresh
- End-to-end validation was completed for login, order creation, successful payment webhook, fulfillment creation, ops overview, refund creation, reconciliation, and AI Gateway simulation

## Recommended Next Steps

- Move payment, fulfillment, refund, and ticket flows onto real persistent storage
- Integrate real Stripe / PayPal / WeChat Pay / Alipay signing and webhook verification
- Add real async task consumption to the worker
- Improve error codes, audit logs, retry policies, and observability
