# Nuoying AI

[中文](README.md) | English

This repository is the runnable project skeleton for `Nuoying AI`.

## Structure

- `backend/`: Go backend services and APIs
- `frontend/site/`: runnable multi-page interactive prototype
- `docs/`: product, architecture, backend, and commercialization docs
- `deploy/`: deployment-related files

## What Is Already Done

- Base Go backend scaffold
- `api-server` and `worker` entry points
- First batch of mock APIs for health, login, upload, templates, jobs, orders, and payments
- Go server directly hosts the `frontend/site` prototype pages
- Upload page supports real file selection, upload-token request, asset registration, and asset listing
- Template page is connected to `GET /api/v1/templates`
- Studio page is connected to `POST /api/v1/generation-jobs` and `GET /api/v1/generation-jobs/:id`
- Pricing page supports global payment methods, order creation, checkout session creation, and simulated webhook callbacks
- Payment success page can restore payment status from backend order number or payment number
- Payment failure page can restore failure reason and status from backend order number or payment number
- Payment processing page can auto-poll order and payment status and redirect to result pages
- Account page links to order detail, payment attempts, fulfillment center, admin console, and reconciliation view
- Payment backend includes a provider abstraction layer, webhook entry scaffold, and basic idempotency protection
- Ops now includes an AI Provider configuration page for dynamically wiring any OpenAI-compatible platform instead of hardcoding Gemini or Grok
- Frontend prototype now covers subscription, credits, printing, payment, fulfillment, and back-office operations
- `repository / service / memory-repository` skeleton started for backend layering
- Optional current-user middleware now reads `X-Demo-User-Id` for user-scoped queries
- `.env.example` and initial deployment files are included
- Bootstrap provider wiring now connects `db repository skeleton -> service -> handler`
- Account page now includes an auth/session panel for quickly switching into an admin role
- Frontend now supports five themes: `system / light / warm / dark / midnight`, including day/night preference switching
- Frontend now supports five locales: Simplified Chinese, Traditional Chinese, English, Japanese, and Korean; the AI Provider page already has page-level coverage for all five
- Backend fixes are in place for the `go.mod` encoding issue and missing job model fields, so `go build ./...` works now
- Ticket sync no longer recreates duplicate issue tickets after a fulfillment remains in `issue_hold`

## Local Run

### 1. Start the Go server

```bash
cd backend
go mod tidy
go run ./cmd/api-server
```

### 2. Open the pages

After the server starts, visit:

- `http://localhost:8080/`

Direct page links are also available:

- `http://localhost:8080/upload.html`
- `http://localhost:8080/templates.html`
- `http://localhost:8080/studio.html`
- `http://localhost:8080/pricing.html`
- `http://localhost:8080/account.html`
- `http://localhost:8080/payment-success.html`
- `http://localhost:8080/payment-failed.html`
- `http://localhost:8080/payment-processing.html`
- `http://localhost:8080/order-detail.html`
- `http://localhost:8080/payment-attempts.html`
- `http://localhost:8080/fulfillment.html`
- `http://localhost:8080/admin-console.html`
- `http://localhost:8080/ai-provider-config.html`
- `http://localhost:8080/reconciliation.html`

### 3. API examples

- `GET /api/v1/health`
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
- `GET /api/v1/ops/ai-gateway/config`
- `PUT /api/v1/ops/ai-gateway/config`
- `POST /api/v1/ops/ai-gateway/config/test`
- `POST /api/v1/ops/ai-gateway/simulate`

## Current Frontend/Backend Integration

- Upload page supports local image selection and calls the upload-token and asset registration APIs
- Upload page shows asset IDs returned by the backend
- Template page prefers backend data and falls back to built-in frontend data if needed
- Studio page polls job status and unlocks preview results when generation succeeds
- Pricing page loads payment methods dynamically by country and currency
- Payment flow creates an order, creates a checkout session, and simulates success/failure through webhook callbacks
- Payment success and failure pages auto-poll order and payment status, and the account page supports retrying failed orders
- Fulfillment center can move orders through print, QC, shipping, and digital-delivery stages
- Admin console shows queue items, issue tickets, refund requests, and AI Gateway scheduling data
- AI Provider config page can maintain Base URL, API key, headers JSON, model aliases, and trial / paid key pools at runtime
- AI Provider config page supports testing without saving first by syncing current form values and then calling OpenAI-compatible `/models`, `/chat/completions`, and image test requests
- Reconciliation view shows payment entries, refund entries, and estimated net revenue
- Global top-bar preferences now make it easy to verify theme and locale switching across pages

## Recent Validation

- Verified end to end: health check, login, order creation, checkout session, successful payment webhook, fulfillment creation, ops overview, reconciliation overview, AI Gateway overview, and AI simulation API
- Verified that a successful payment pushes an order into the fulfillment queue and creates a payment ledger entry; creating a refund adds a refund ledger entry
- Verified the exception flow: moving an order into `issue_hold` auto-creates a ticket, and marking the ticket `resolved` no longer causes it to reopen on the next overview refresh
- Admin role can be entered using an account containing `admin` or an email ending in `@nuoying.ai`, which makes it easy to validate `admin-console.html` and `reconciliation.html`
- Verified syntax for the new AI Provider page scripts and its page-scoped i18n bundle, so the page is ready for continued UI iteration

## Environment Variables

See `./.env.example`:

- `APP_PORT`: Go service port
- `APP_BASE_URL`: application base URL
- `FRONTEND_DIR`: frontend page directory, default is `../frontend/site`
- `AUTH_JWT_SECRET` / `AUTH_JWT_ISSUER`
- `AI_GATEWAY_ENABLED` / `AI_PROVIDER` / `AI_MODEL_MAP_PATH`
- `AI_TRIAL_KEYS` / `AI_PAID_KEYS`
- `STRIPE_SECRET_KEY` / `STRIPE_WEBHOOK_SECRET`
- `PAYPAL_CLIENT_ID` / `PAYPAL_SECRET` / `PAYPAL_WEBHOOK_ID`
- `WECHAT_MCH_ID` / `WECHAT_API_V3_KEY`
- `ALIPAY_APP_ID` / `ALIPAY_PUBLIC_KEY`

## Recommended Next Steps

- Integrate real Stripe / PayPal provider implementations
- Add proper signing and webhook verification for WeChat Pay and Alipay
- Introduce real user auth state and asset ownership
- Add failed, canceled, and retry paths for jobs and payments
- Migrate the frontend prototype into a formal framework project later
