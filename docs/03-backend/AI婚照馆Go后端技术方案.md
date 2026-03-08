# AI婚照馆 Go 后端技术方案

## 1. 文档目标

这份文档用于明确 AI 婚照馆在采用 Go 技术栈时的后端实现方案，重点解决以下问题：

- 服务器资源较小，如何节省内存与运行成本
- 如何支撑婚照生成、支付、积分、会员、打印等核心业务
- 如何兼顾前期快速上线与后期扩展性
- 如何与 Gemini 多 Key 调度方案配合

本文档的目标不是直接拆成微服务，而是先给出一套适合 0 到 1 的、能稳定上线的 Go 后端架构。

---

## 2. 先给结论

### 2.1 推荐方案

对你这个项目，我建议采用：

- 语言：Go
- 架构形态：模块化单体 + 异步 Worker
- API 框架：Gin 或 Echo
- 数据库：PostgreSQL
- 对象存储：S3 / OSS / COS / R2 这类对象存储
- 队列：前期用 PostgreSQL 任务表即可，后期再升级
- AI 调度：独立的 AI Gateway 模块，统一调度 Gemini 多 Key
- 反向代理：Caddy 或 Nginx
- 部署方式：Docker Compose 起步

### 2.2 为什么不是一开始就上微服务

因为你当前阶段更重要的是：

- 快速做出 MVP
- 控制运维复杂度
- 避免服务过多带来的资源浪费
- 让核心链路先跑通：上传 -> 生成 -> 支付 -> 下载

所以最合理的方案是：

- 一个 API 服务
- 一个 Worker 服务
- 一个 PostgreSQL
- 一个对象存储

已经足够。

---

## 3. 选择 Go 的原因

### 3.1 资源占用更适合小机器

Go 的优势很适合你：

- 常驻内存比 Java/Spring Boot 更轻
- 编译后单二进制部署简单
- 高并发网络请求和异步任务处理表现稳定
- 适合做 API 服务、任务消费、AI 网关、支付回调这类后端工作

### 3.2 非常适合你这个业务形态

你的核心业务不是复杂计算，而是：

- 收请求
- 写数据库
- 调第三方模型
- 异步处理任务
- 回写状态
- 发通知

这种 IO 密集型场景非常适合 Go。

### 3.3 可扩展性够用

后续如果业务量上来，可以自然拆分：

- `api` 服务
- `worker` 服务
- `admin` 服务
- `ai-gateway` 服务
- `billing` 服务

但第一阶段不必一开始就拆。

---

## 4. 推荐的总体架构

## 4.1 架构原则

- 前端不直传图片给业务服务器，改为直传对象存储
- 后端只负责签名、任务创建、支付、状态管理
- 生成任务全部异步化
- AI Key 不暴露给前端
- 高价值任务与免费任务分优先级处理

## 4.2 架构组件

### Web / H5 前端

负责：

- 上传照片
- 选择场景
- 下单支付
- 查看任务和作品

### API Server（Go）

负责：

- 用户登录
- 获取上传签名
- 创建生成任务
- 下单与支付回调
- 查询任务结果
- 作品管理
- 积分、会员、订单接口

### Worker（Go）

负责：

- 消费生成任务
- 调用 AI Gateway
- 更新任务状态
- 失败重试
- 自动返积分
- 触发高清图生成

### AI Gateway（可先做成 Worker 内部模块）

负责：

- Gemini 多 Key 调度
- 限流、重试、熔断、降级
- 记录每个 Key 的健康状态和耗时

### PostgreSQL

负责：

- 用户
- 订单
- 会员
- 积分账本
- 生成任务
- 模板配置
- 打印订单

### Object Storage

负责：

- 原始上传素材
- 生成后的预览图
- 高清图和打印版文件

---

## 5. 推荐的服务拆分方式

## 5.1 第一阶段：模块化单体

一个仓库，两个可执行程序：

- `api-server`
- `worker`

好处：

- 结构清晰
- 节省机器资源
- 部署简单
- 后期可以自然拆服务

## 5.2 第二阶段：逻辑解耦

当流量变大后，可以把以下模块逐渐独立：

- `ai-gateway`
- `billing`
- `admin`
- `print-fulfillment`

但在首版阶段，这些模块都可以先在一个仓库中实现。

---

## 6. 推荐目录结构

建议采用标准 Go 项目结构：

```text
cmd/
  api-server/
  worker/
internal/
  app/
  config/
  http/
  middleware/
  auth/
  user/
  template/
  asset/
  job/
  ai/
  billing/
  points/
  membership/
  order/
  print/
  notification/
  repository/
  service/
  scheduler/
  pkg/
migrations/
deploy/
configs/
```

### 说明

- `cmd`：程序入口
- `internal/http`：路由、handler、response
- `repository`：数据库访问层
- `service`：业务逻辑层
- `ai`：Gemini 多 Key 网关、调用器、重试逻辑
- `job`：任务模型与调度逻辑
- `billing` / `points` / `membership`：商业化核心模块

---

## 7. 推荐的中间件与库

## 7.1 HTTP 框架

推荐优先级：

- `Gin`：成熟、资料多、生态足够
- `Echo`：轻量、简洁、性能也很好

如果你更看重保守和资料多，选 `Gin`。
如果你更喜欢更轻一点的 API 风格，选 `Echo`。

## 7.2 数据库访问

建议：

- 驱动：`pgx`
- SQL 生成：`sqlc` 或手写 SQL

原因：

- 比重量 ORM 更省资源
- SQL 可控
- 对性能和查询优化更友好

如果你想前期快一些，可以用 GORM，但从长期和资源角度，我更建议 `pgx + sqlc`。

## 7.3 日志与配置

建议：

- 日志：`zap` 或 `zerolog`
- 配置：环境变量 + 配置文件
- ID 生成：UUID / KSUID

## 7.4 任务与调度

第一阶段建议：

- 用 PostgreSQL 任务表 + `FOR UPDATE SKIP LOCKED`
- Worker 轮询消费任务

这样你可以先不引入 Redis / Kafka / RabbitMQ，省掉一整套额外资源。

## 7.5 对象存储

建议使用对象存储 SDK，不在本地磁盘长时间存图片。

原则：

- 用户上传拿签名直传
- Worker 只处理文件 URL，不处理中转大文件

---

## 8. 为什么我建议前期不用 Redis

如果你的服务器资源比较小，Redis 不一定是第一阶段的必须项。

你完全可以先用：

- PostgreSQL 存业务数据
- PostgreSQL 任务表做简单队列
- 本地内存缓存做极小量热点缓存

什么时候再引入 Redis：

- 你需要更强的限流
- 你需要高频缓存
- 你需要更复杂的延迟任务
- 你发现 PostgreSQL 承载队列已经吃力

这样做的好处是：

- 少一个常驻服务
- 节省内存
- 部署复杂度低
- 备份与维护更简单

---

## 9. 核心业务模块设计

## 9.1 用户与认证模块

功能：

- 登录注册
- Token 签发与校验
- 账号信息管理
- 隐私协议确认

建议：

- 前期以 JWT + Refresh Token 即可
- 不必一上来做特别复杂的 OAuth 中心

## 9.2 素材模块

功能：

- 获取上传签名
- 记录素材元数据
- 查询素材列表
- 删除素材
- 标记素材类型：新郎 / 新娘 / 历史素材

注意：

- 图片直传对象存储
- 后端只存文件地址、尺寸、哈希、状态等元信息

## 9.3 模板模块

功能：

- 模板分类
- 模板上架 / 下架
- 模板排序
- 模板权益控制：普通 / 高级 / 会员专享

## 9.4 生成任务模块

功能：

- 创建生成任务
- 任务状态流转
- 失败重试
- 高清任务派生
- 免费 / 付费 / 高清优先级区分

建议状态：

- CREATED
- QUEUED
- RUNNING
- SUCCEEDED
- FAILED
- REFUND_COMPLETED

## 9.5 AI Gateway 模块

功能：

- 管理 Gemini Key 池
- 按模型与任务类型分组
- Key 健康评分
- 切 Key 重试
- 429 / 超时熔断
- 成本统计

建议：

- 先作为 `internal/ai` 模块实现
- 当流量大了再独立成服务

## 9.6 订单与支付模块

功能：

- 创建订单
- 支付回调
- 幂等处理
- 套餐发放
- 积分发放
- 会员生效
- 打印加购

建议：

- 所有支付状态变化写审计日志
- 所有权益变更写流水

## 9.7 积分账本模块

功能：

- 积分发放
- 积分扣减
- 失败返还
- 过期处理
- 来源追踪

原则：

- 不能只改余额，必须记账本

## 9.8 会员模块

功能：

- 会员开通
- 到期时间管理
- 会员赠送积分
- 权益判定
- 续费提醒

## 9.9 打印模块

功能：

- 打印订单创建
- 收货地址
- 履约状态
- 售后处理

MVP 阶段建议：

- 先支持高清打印版导出
- 打印履约后置实现

---

## 10. 推荐的数据表

至少需要以下核心表：

- `users`
- `user_profiles`
- `assets`
- `templates`
- `template_categories`
- `generation_jobs`
- `generation_attempts`
- `orders`
- `payments`
- `packages`
- `user_package_entitlements`
- `credit_wallets`
- `credit_ledger`
- `memberships`
- `print_orders`
- `addresses`
- `ai_keys`
- `ai_key_runtime`
- `audit_logs`

说明：

- `credit_wallets` 只存余额快照
- `credit_ledger` 存每一笔流水
- `generation_attempts` 用于记录任务重试和 Key 使用情况
- `ai_keys` 与 `ai_key_runtime` 用于多 Key 调度

---

## 11. 请求与任务流转设计

## 11.1 上传流程

1. 前端请求上传签名
2. 后端返回对象存储上传签名
3. 前端直接上传到对象存储
4. 上传成功后回调后端登记素材

## 11.2 生成流程

1. 用户选择模板
2. 前端提交生成请求
3. API 服务校验权益
4. 写入 `generation_jobs`
5. Worker 轮询领取任务
6. Worker 调 `AI Gateway`
7. AI Gateway 选择 Gemini Key 并发起调用
8. 成功后写回结果和文件地址
9. 前端轮询任务状态并展示结果

## 11.3 支付流程

1. 用户选择套餐或积分包
2. API 创建订单
3. 前端发起支付
4. 支付回调通知后端
5. 后端幂等更新订单状态
6. 发放套餐、积分或会员权益

## 11.4 失败返还流程

1. Worker 标记任务失败
2. 触发返积分逻辑
3. 写 `credit_ledger`
4. 更新任务状态
5. 通知用户失败并可重试

---

## 12. 节省资源的关键做法

如果你真想把资源压下来，以下几点最关键：

### 12.1 不中转图片

- 前端直传对象存储
- 后端不要接收和转发大图片

### 12.2 少开常驻组件

前期只保留：

- API 服务
- Worker 服务
- PostgreSQL
- Caddy / Nginx

### 12.3 小连接池

数据库连接池不要配置过大。

原则：

- 小机器优先控制连接数
- 多数时候瓶颈不在连接数，而在第三方模型与任务执行

### 12.4 Worker 并发显式控制

- 不要默认放开很多 goroutine 并发跑模型请求
- 要显式设定 worker 并发上限
- 免费任务和付费任务用不同消费并发

### 12.5 控制日志量

- 请求日志保留关键字段
- 不要对大响应体、图片元数据做无意义日志打印
- 错误日志要结构化

### 12.6 内存友好的 JSON 处理

- 避免把大对象长期挂在内存里
- 尽量短生命周期处理请求对象

### 12.7 不要过早做复杂缓存

- 没有明确热点前，不要一开始就堆缓存系统
- 先把读写路径做简单清晰

---

## 13. 部署建议

## 13.1 最推荐的起步部署

如果你是小规模起步，建议：

- 1 台小服务器：部署 `api-server` + `worker` + `Caddy`
- PostgreSQL：如果预算允许，优先托管数据库
- 对象存储：使用云对象存储

这是性价比最好的方案。

## 13.2 如果数据库也要自建

也可以先自建 PostgreSQL，但要注意：

- 单独做数据卷
- 做自动备份
- 控制连接数
- 不把大文件存数据库

## 13.3 Docker Compose 组合建议

可包含：

- `api`
- `worker`
- `postgres`
- `caddy`

前期就足够。

---

## 14. 开发顺序建议

## 第一阶段：先把主流程跑通

优先做：

- 登录
- 上传签名
- 模板列表
- 创建生成任务
- Worker 消费任务
- 接 Gemini 生成
- 结果回写
- 套餐订单
- 积分扣减与返还

## 第二阶段：补商业化与稳定性

继续做：

- 会员模块
- 积分流水
- 支付回调幂等
- 失败重试
- AI Gateway 多 Key 调度
- 后台任务管理

## 第三阶段：补运营与履约

继续做：

- 打印订单
- 邀请裂变
- 模板运营后台
- 客诉与补偿后台

---

## 15. 最终推荐

如果你要在小机器、低运维压力、较好扩展性之间找平衡，我建议你这样落地：

- 用 Go 做主后端
- 用 PostgreSQL 做业务库和前期任务队列
- 用对象存储存所有图片
- 用模块化单体 + Worker 起步
- 把 Gemini 多 Key 调度做成独立 AI Gateway 模块

这是我认为最适合你当前阶段的方案：

- 比 Java 更省资源
- 比 Node 自托管更稳一些
- 比 Rust 更容易快速落地
- 比一开始上微服务更务实

如果你的目标是先把产品做出来并验证商业模式，这套方案是很合适的。
---

## 本轮补充：当前用户上下文

- API 层已接入 optional current-user middleware
- 生产形态优先解析 `Authorization: Bearer <access_token>`
- 原型阶段仍保留 `X-Demo-User-Id` / `X-Demo-User-Target` 作为演示回退头
- `POST /api/v1/auth/login/code` 已能签发最小可用 HS256 access token
- `POST /api/v1/auth/refresh` / `/logout` 当前使用 in-memory refresh session，适合原型验证。
- 上传素材与生成任务也已按 `user_id` 做隔离与校验。
- 支付会话已补充 checkout 幂等键与终态保护，避免重复创建收银台或终态回滚。
- 当前角色骨架支持 `customer` / `admin`，管理员视角可查看全局运营与对账数据。
- 已新增 AI Gateway 多 Key 调度骨架，支持 trial / paid Key 池、并发上限、冷却恢复与任务可观测。
- 生成任务会记录 `queue_tier`、`model_target`、`current_key_alias`，方便运营台排查模型与 Key 分配。
- 已补 provider adapter 骨架，包含模型映射加载、失败分类、重试/冷却/返积分策略判断。
- AI Gateway 已记录最近 attempts 与 compensation 记录，便于后续接真实 Gemini / Grok Provider。
- 已提供 AI Gateway 模拟执行入口，可演示成功、429/超时重试、鉴权失败返积分链路。
- 订单、支付、履约、工单、退款等查询已开始按 `user_id` 过滤


## Repository Provider Wiring

- `bootstrap.Init(cfg)` now prepares a shared provider container.
- The current `db repository skeleton` is already wired into `service/opssvc`.
- The implementation still falls back to memory readers for now, but future database work only needs changes under `internal/repository/db`.



## AI Gateway Mock Executor

- `provider.go` now contains a mock-executor abstraction with built-in `gemini` and `grok` executors.
- Each executor returns provider-specific failure messages, synthetic latency profiles, and fallback-model hints.
- `service.go` now assembles a `ProviderRequest` for simulation so the same execution context can be reused when real SDK adapters are added.
