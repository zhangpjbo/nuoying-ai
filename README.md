# 诺影婚照（Nuoying AI）

中文 | [English](README.en.md)

这是 `诺影婚照` 的可运行项目骨架。

## 目录说明

- `backend/`：Go 后端服务与 API
- `frontend/site/`：当前可直接运行的多页面交互原型
- `docs/`：产品、架构、后端与商业化文档
- `deploy/`：部署相关文件

## 当前已完成内容

- Go 后端基础骨架
- `api-server` 和 `worker` 启动入口
- 健康检查、登录、上传、模板、任务、订单、支付等首批 Mock API
- Go 服务直接托管 `frontend/site` 原型页面
- 上传页已支持真实文件选择、上传签名申请、素材登记、素材列表展示
- 模板页已接 `GET /api/v1/templates`
- 工作台已接 `POST /api/v1/generation-jobs` 与 `GET /api/v1/generation-jobs/:id`
- 支付页已接全球支付方式、订单创建、收银台会话、Webhook 回调模拟流程
- 支付完成页已支持根据后端订单号 / 支付单号恢复支付状态
- 支付失败页已支持根据后端订单号 / 支付单号恢复失败原因与状态
- 支付处理中页已支持自动轮询订单 / 支付状态并跳转结果页
- 账户页已接订单详情页、支付尝试历史页、履约中心、运营管理台与对账视图入口
- ?????? AI Provider ??????????? OpenAI-compatible ??? Base URL?API Key??????Headers JSON ??? / ?? Key ???
- 支付后端已加入 Provider 抽象层、Webhook 入口骨架与基础幂等保护
- 订阅、积分、打印、支付、履约、后台运营闭环的前端交互原型
- `repository / service / memory-repository` skeleton started for backend layering
- optional current-user middleware now reads `X-Demo-User-Id` for user-scoped queries
- `.env.example` 与初版部署文件
- bootstrap provider now wires `db repository skeleton -> service -> handler`
- 账户页已补登录态 / 角色面板，方便直接切管理员角色验证运营能力
- ????? `system / light / warm / dark / midnight` ???????????????
- ???????????English???????????????AI Provider ?????????????????
- 后端已修复 `go.mod` 编码问题与任务模型字段缺失问题，当前可正常 `go build ./...`
- 工单同步已修复重复开单问题：履约单停留在 `issue_hold` 时，已解决工单不会在刷新总览后被自动重新创建

## 本地启动

### 1. 启动 Go 服务

```bash
cd backend
go mod tidy
go run ./cmd/api-server
```

### 2. 打开页面

启动成功后访问：

- `http://localhost:8080/`

也可以直接访问页面：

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

### 3. 接口示例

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

## 当前前后端联动说明

- 上传页支持本地选择图片，并真实调用上传签名与素材登记接口
- 上传页会展示后端返回的素材列表和素材 ID
- 模板页优先读后端模板数据，失败时回退到前端内置数据
- 工作台创建任务后会轮询任务状态，并在成功后自动解锁预览图
- 支付页支持按国家和币种动态加载可用支付方式
- 支付流程会依次执行订单创建、收银台会话创建，并通过 webhook 模拟成功 / 失败回调
- 支付完成页 / 失败页会自动轮询订单与支付状态，账户页支持失败订单重试
- 履约中心可推进打印、质检、发货与数字交付阶段
- 运营管理台可查看订单队列、异常工单、退款请求与 AI Gateway 调度信息
- AI Provider ???????? Base URL?API Key??????Headers JSON ??? / ?? Key ?
- AI Provider ???????? OpenAI-compatible ? `/models`?`/chat/completions` ???????????????????
- 对账视图可查看支付流水、退款流水与估算净收入

## 最近联调验证

- 已实测跑通：健康检查、登录、下单、收银台会话、支付成功 webhook、履约创建、运营总览、对账总览、AI Gateway 总览与模拟接口
- 已验证支付成功后，订单会进入履约队列，对账页会生成支付流水；创建退款后，对账页会新增退款流水
- 已验证异常履约链路：订单打到 `issue_hold` 后会自动生成工单；工单标记 `resolved` 后，刷新总览不会重复 reopen
- 管理员角色可通过包含 `admin` 的账号或 `@nuoying.ai` 邮箱进入，便于直接验证 `admin-console.html` 与 `reconciliation.html`
- AI Gateway 现已支持运行时配置，不再把 Gemini / Grok 写死在页面和默认流程里；只要兼容 OpenAI 风格请求即可接入
- ??? AI Provider ?????????????????????????????????

## 环境变量

参考 `./.env.example`：

- `APP_PORT`：Go 服务端口
- `APP_BASE_URL`：应用基础地址
- `FRONTEND_DIR`：前端页面目录，默认 `../frontend/site`
- `AUTH_JWT_SECRET` / `AUTH_JWT_ISSUER`
- `AI_GATEWAY_ENABLED` / `AI_PROVIDER` / `AI_MODEL_MAP_PATH`
- `AI_TRIAL_KEYS` / `AI_PAID_KEYS`
- `STRIPE_SECRET_KEY` / `STRIPE_WEBHOOK_SECRET`
- `PAYPAL_CLIENT_ID` / `PAYPAL_SECRET` / `PAYPAL_WEBHOOK_ID`
- `WECHAT_MCH_ID` / `WECHAT_API_V3_KEY`
- `ALIPAY_APP_ID` / `ALIPAY_PUBLIC_KEY`

## 下一步最建议补的内容

- 接入真实 Stripe / PayPal Provider 实现
- 接入微信 / 支付宝正式签名与回调验签
- 增加用户登录态与素材归属关系
- 给任务和支付接口增加失败态、取消态与重试逻辑
- 再把前端原型迁移到正式框架项目
