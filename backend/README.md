# Backend

中文 | [English](README.en.md)

这里是 `Nuoying AI` 的 Go 后端目录，负责 API 服务、支付流程、履约流程、运营总览、对账视图与 AI Gateway 调度能力。

## 当前结构

- `cmd/api-server/`：HTTP 服务启动入口
- `cmd/worker/`：Worker 启动入口，目前为心跳型占位实现
- `internal/app/`：应用启动装配
- `internal/config/`：配置加载
- `internal/http/`：Router、Handler、Response
- `internal/middleware/`：当前用户注入等中间件
- `internal/auth/`：Demo 登录、JWT 签发与解析、角色识别
- `internal/asset/`：素材上传签名与素材登记
- `internal/template/`：模板数据
- `internal/job/`：生成任务模型与任务状态推进
- `internal/payment/`：支付方式、订单支付会话、Webhook、确认逻辑
- `internal/fulfillment/`：履约阶段、物流信息、数字交付/打印交付
- `internal/ticket/`：异常工单
- `internal/refund/`：退款请求
- `internal/ops/`：运营总览与对账聚合
- `internal/aigateway/`：AI Gateway 调度入口
- `internal/service/aigwsvc/runtime_config.go`：AI Provider 运行时配置加载、校验与落盘
- `internal/service/`：领域服务实现，如 `aigwsvc`、`opssvc`
- `internal/repository/`：仓储抽象与 memory / db skeleton
- `migrations/`：数据库迁移草案

## 当前能力

- 支持健康检查、登录、用户信息获取
- 支持上传签名申请、素材登记、素材列表
- 支持模板列表、生成任务创建与查询
- 支持订单创建、支付方式列表、收银台会话创建、支付确认、Webhook 回调模拟
- 支持履约创建、履约详情读取、履约状态推进
- 支持运营总览、工单列表/更新、退款列表/创建、对账总览
- 支持 AI Gateway 总览与模拟接口
- 支持 AI Gateway 运行时配置读写接口，可动态维护 OpenAI-compatible Provider
- 支持对 OpenAI-compatible Provider 发起真实 `/models` 与 `/chat/completions` 探活测试
- 默认通过 Gin 托管 `../frontend/site` 多页面原型

## 启动方式

### API 服务

```bash
cd backend
go mod tidy
go run ./cmd/api-server
```

默认端口：`8080`

### Worker

```bash
cd backend
go run ./cmd/worker
```

当前 Worker 仍是轻量占位实现，会定时输出 heartbeat 日志。

## 主要接口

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
- `GET /api/v1/ops/ai-gateway/config`
- `PUT /api/v1/ops/ai-gateway/config`
- `POST /api/v1/ops/ai-gateway/config/test`
- `POST /api/v1/ops/ai-gateway/simulate`

## 配置与环境变量

参考根目录 `../.env.example`：

- `APP_PORT`：服务端口
- `APP_BASE_URL`：应用基础地址
- `FRONTEND_DIR`：前端页面目录
- `AUTH_JWT_SECRET` / `AUTH_JWT_ISSUER`
- `AI_GATEWAY_ENABLED` / `AI_PROVIDER` / `AI_MODEL_MAP_PATH`
- `AI_RUNTIME_CONFIG_PATH`
- `AI_TRIAL_KEYS` / `AI_PAID_KEYS`
- `STRIPE_SECRET_KEY` / `STRIPE_WEBHOOK_SECRET`
- `PAYPAL_CLIENT_ID` / `PAYPAL_SECRET` / `PAYPAL_WEBHOOK_ID`
- `WECHAT_MCH_ID` / `WECHAT_API_V3_KEY`
- `ALIPAY_APP_ID` / `ALIPAY_PUBLIC_KEY`
- `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_PASSWORD` / `DB_NAME`

## 当前实现说明

- 当前默认数据流仍以内存实现为主，便于快速联调与原型验证
- AI Gateway 现在支持运行时动态 Provider 配置，默认协议按 OpenAI-compatible 处理
- 登录与角色体系是 Demo 级实现，支持通过包含 `admin` 的账号或 `@nuoying.ai` 邮箱进入管理员角色
- 支付、履约、工单、退款、对账、AI Gateway 已形成可联调的原型闭环
- `db repository` 与 migration 已开始搭骨架，但尚未完全切到真实持久化

## 最近修复与验证

- 已修复 `go.mod` 编码问题，当前可正常执行 `go build ./...`
- 已补齐生成任务模型中的 `UsePackageEntitlement` / `UsePoints` 字段，恢复 AI Gateway 积分补偿逻辑的编译链路
- 已修复异常工单重复开单问题：履约单保持在 `issue_hold` 时，已解决工单不会在刷新运营总览后被自动重新创建
- 已实测跑通：登录、下单、支付成功 webhook、履约创建、运营总览、退款、对账、AI Gateway 模拟
- 已新增 AI Provider 配置接口与后台配置页支撑，可动态配置 Base URL、API Key、模型别名与试用 / 付费 key 池
- 已新增真实 OpenAI-compatible 探活测试能力，可直接验证 `/models` 与 `/chat/completions` 是否通畅

## 后续建议

- 将 payment / fulfillment / refund / ticket 切换到真实持久化存储
- 接入真实 Stripe / PayPal / WeChat Pay / Alipay 签名与回调验签
- 为 Worker 增加真实异步任务消费能力
- 完善错误码、审计日志、重试策略与监控指标
