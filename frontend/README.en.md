# Frontend

[中文](README.md) | English

The frontend has been upgraded from static placeholders into a runnable multi-page interactive prototype, with part of the real backend integration already connected.

## Current Pages

- `site/index.html`: landing page and product value overview
- `site/upload.html`: real file selection, upload-token request, asset registration, and asset list
- `site/templates.html`: wedding template selection
- `site/studio.html`: generation progress, result selection, and retouch preferences
- `site/pricing.html`: global payment methods, order creation, checkout session creation, and payment confirmation
- `site/account.html`: orders, entitlements, downloads, print requests, payment channel info, failed-order retry, and auth/session role panel
- `site/payment-success.html`: payment success page with polling and state recovery
- `site/payment-failed.html`: payment failure page with failure reason, polling, and retry entry
- `site/payment-processing.html`: payment processing page with polling and manual success/failure simulation
- `site/order-detail.html`: order detail page and same-order payment attempt timeline
- `site/payment-attempts.html`: payment attempt history and global payment attempt overview
- `site/fulfillment.html`: fulfillment center for print, QC, shipping, and digital-delivery stages
- `site/admin-console.html`: admin console for queue, issue tickets, refund requests, and AI Gateway scheduling
- `site/reconciliation.html`: reconciliation view for payments, refunds, and estimated net revenue
- `site/assets/app.js`: shared prototype state, API calls, and mock data
- `site/assets/styles.css`: unified visual style system

## Two Ways to Try It

### Option 1: Open the file directly

- `nuoying-ai/frontend/site/index.html`

### Option 2: Access through the Go server

After starting `backend/cmd/api-server`, visit:

- `http://localhost:8080/`

## Connected APIs

- Asset list: `GET /api/v1/assets`
- Upload token: `POST /api/v1/assets/upload-token`
- Asset registration: `POST /api/v1/assets`
- Templates: `GET /api/v1/templates`
- Create generation job: `POST /api/v1/generation-jobs`
- Query generation job: `GET /api/v1/generation-jobs/:id`
- Payment methods: `GET /api/v1/payment-methods`
- Create order: `POST /api/v1/orders`
- Query order: `GET /api/v1/orders/:orderNo`
- Checkout session: `POST /api/v1/payments/checkout-sessions`
- Payment confirmation: `POST /api/v1/payments/:paymentNo/confirm`
- Payment webhook: `POST /api/v1/payments/webhooks/:provider`
- Fulfillment list: `GET /api/v1/fulfillments`
- Ensure fulfillment: `POST /api/v1/fulfillments/ensure`
- Fulfillment detail: `GET /api/v1/fulfillments/:orderNo`
- Fulfillment update: `PATCH /api/v1/fulfillments/:orderNo`
- Ops overview: `GET /api/v1/ops/overview`
- Issue list: `GET /api/v1/ops/issues`
- Issue update: `PATCH /api/v1/ops/issues/:ticketNo`
- Refund list: `GET /api/v1/refunds`
- Create refund: `POST /api/v1/refunds`
- Reconciliation overview: `GET /api/v1/ops/reconciliation`
- AI Gateway overview: `GET /api/v1/ops/ai-gateway`
- AI Gateway simulation: `POST /api/v1/ops/ai-gateway/simulate`

## Still Mocked on the Frontend Side

- Real object storage direct-upload target
- Real payment-platform webhook verification
- Full authentication and user-account system
- Formal backend entitlement issuance for credits, subscription, and printing
- Production-grade componentized frontend project structure

## Recent Validation Notes

- The missing account-page auth/session DOM nodes are now fixed, so the page can switch directly into admin mode for validation
- After a successful payment, the linked results are visible in the fulfillment center, admin console, and reconciliation page
- The exception chain `issue_hold -> auto ticket creation -> resolved` has been validated end to end, and resolved tickets no longer reopen on refresh
- Admin role can be entered using an account containing `admin` or an email ending in `@nuoying.ai`

## Recommended Next Steps

- Connect real object storage and real payment callbacks first
- Then connect credits, subscriptions, and fulfillment logic more formally
- Finally migrate the prototype into a proper `Next.js` or `Vue` project
