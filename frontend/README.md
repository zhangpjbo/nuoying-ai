# Frontend

中文 | [English](README.en.md)

这里已经从静态占位升级为可直接运行的多页面交互原型，并接入了部分真实后端接口。

## 当前内容

- `site/index.html`：首页与产品价值展示
- `site/upload.html`：真实文件选择、上传签名申请、素材登记、素材列表
- `site/templates.html`：婚照模板选择
- `site/studio.html`：生成进度、结果选择、精修偏好
- `site/pricing.html`：全球支付方式、订单创建、收银台会话、支付确认
- `site/account.html`：订单、权益、下载、打印申请、支付通道信息、失败订单重试、登录态 / 角色面板
- `site/payment-success.html`：支付完成页、自动轮询与状态恢复
- `site/payment-failed.html`：支付失败页、失败原因展示、自动轮询与重试入口
- `site/payment-processing.html`：支付处理中页、自动轮询、手动模拟成功/失败
- `site/order-detail.html`：订单详情页、同单支付尝试时间线
- `site/payment-attempts.html`：支付尝试历史页与全局尝试概览
- `site/fulfillment.html`：履约中心，推进打印 / 质检 / 发货 / 数字交付阶段
- `site/admin-console.html`：运营管理台，查看订单队列、异常工单、退款请求、AI Gateway 调度
- `site/ai-provider-config.html`：AI Provider 配置页，动态维护 OpenAI-compatible 平台、模型与 key 池
- `site/reconciliation.html`：对账视图，查看支付流水、退款流水、估算净收入
- `site/assets/app.js`：原型共享状态、API 调用与模拟数据
- `site/assets/styles.css`：统一视觉样式系统

## 两种体验方式

### 方式一：直接打开文件

- `nuoying-ai/frontend/site/index.html`

### 方式二：通过 Go 服务访问

启动 `backend/cmd/api-server` 后访问：

- `http://localhost:8080/`

## 当前已接通的接口

- 素材列表：`GET /api/v1/assets`
- 上传签名：`POST /api/v1/assets/upload-token`
- 素材登记：`POST /api/v1/assets`
- 模板页：`GET /api/v1/templates`
- 工作台创建任务：`POST /api/v1/generation-jobs`
- 工作台查询任务：`GET /api/v1/generation-jobs/:id`
- 支付方式列表：`GET /api/v1/payment-methods`
- 订单创建：`POST /api/v1/orders`
- 订单查询：`GET /api/v1/orders/:orderNo`
- 收银台会话：`POST /api/v1/payments/checkout-sessions`
- 支付确认：`POST /api/v1/payments/:paymentNo/confirm`
- 支付回调：`POST /api/v1/payments/webhooks/:provider`
- 履约列表：`GET /api/v1/fulfillments`
- 履约创建 / 兜底：`POST /api/v1/fulfillments/ensure`
- 履约详情：`GET /api/v1/fulfillments/:orderNo`
- 履约更新：`PATCH /api/v1/fulfillments/:orderNo`
- 运营总览：`GET /api/v1/ops/overview`
- 工单列表：`GET /api/v1/ops/issues`
- 工单更新：`PATCH /api/v1/ops/issues/:ticketNo`
- 退款列表：`GET /api/v1/refunds`
- 创建退款：`POST /api/v1/refunds`
- 对账总览：`GET /api/v1/ops/reconciliation`
- AI Gateway 总览：`GET /api/v1/ops/ai-gateway`
- AI Gateway 配置：`GET /api/v1/ops/ai-gateway/config`
- 更新 AI Gateway 配置：`PUT /api/v1/ops/ai-gateway/config`
- AI Gateway 模拟：`POST /api/v1/ops/ai-gateway/simulate`

## 当前仍是前端模拟的部分

- 真实对象存储直传地址
- 真实支付平台回调验签
- 完整登录态与用户体系
- 积分、订阅、打印的正式后端权益发放
- 正式的组件化前端工程结构

## 最近联调结论

- 账户页脚本依赖的登录态节点已补齐，页面可直接切管理员角色做联调
- 支付成功后，可在履约中心、运营管理台、对账视图看到联动结果
- AI Provider 已支持运行时动态配置，不再局限于 Gemini / Grok 写死方案
- AI Provider 配置页支持直接测试 `/models` 与 `/chat/completions`，可快速验证 OpenAI-compatible 平台是否可用
- `issue_hold -> 自动建工单 -> resolved` 的异常链路已验证通过，且不会在刷新后重复 reopen
- 管理员角色可通过包含 `admin` 的账号或 `@nuoying.ai` 邮箱进入

## 后续建议

- 先把真实对象存储和支付回调接通
- 再把积分、订阅、订单履约接通
- 最后再迁移到 `Next.js` / `Vue` 正式项目
