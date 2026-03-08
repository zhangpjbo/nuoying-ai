# Go项目目录结构与模块职责

## 1. 文档目标

这份文档用于把 AI 婚照馆的 Go 后端方案进一步落到工程结构上，便于你后续：

- 建仓
- 拆模块
- 拆接口
- 分工开发
- 按模块逐步上线

目标是：

- 前期结构清晰
- 资源占用轻
- 后期可拆分服务

---

## 2. 推荐仓库结构

```text
ai-wedding-backend/
├─ cmd/
│  ├─ api-server/
│  │  └─ main.go
│  └─ worker/
│     └─ main.go
├─ internal/
│  ├─ app/
│  ├─ config/
│  ├─ bootstrap/
│  ├─ middleware/
│  ├─ http/
│  │  ├─ handler/
│  │  ├─ router/
│  │  ├─ request/
│  │  └─ response/
│  ├─ auth/
│  ├─ user/
│  ├─ asset/
│  ├─ template/
│  ├─ job/
│  ├─ ai/
│  ├─ order/
│  ├─ payment/
│  ├─ points/
│  ├─ membership/
│  ├─ print/
│  ├─ notification/
│  ├─ common/
│  ├─ repository/
│  └─ service/
├─ migrations/
├─ scripts/
├─ deploy/
├─ docs/
├─ .env.example
├─ go.mod
└─ README.md
```

---

## 3. 顶层目录职责

### `cmd/`

程序入口目录。

- `cmd/api-server/main.go`：启动 HTTP API 服务
- `cmd/worker/main.go`：启动异步任务消费服务

建议：

- 每个入口只做启动、依赖装配、信号处理
- 不把业务逻辑放在 `main.go`

### `internal/`

核心业务代码目录。

这是整个项目最重要的目录。

### `migrations/`

数据库建表和变更脚本。

建议：

- 每次表结构变更都落脚本
- 不要手工改生产表不留记录

### `scripts/`

本地开发脚本。

例如：

- 本地启动脚本
- 数据初始化脚本
- 导入模板脚本

### `deploy/`

部署相关文件。

例如：

- `docker-compose.yml`
- `Dockerfile.api`
- `Dockerfile.worker`
- 反向代理配置

### `docs/`

项目配套文档。

例如：

- API 说明
- 数据库字典
- 状态机说明
- 运维说明

---

## 4. `internal` 模块职责

## 4.1 `app/`

放应用级别的初始化能力。

例如：

- App 容器
- 依赖装配
- 生命周期管理

## 4.2 `config/`

配置加载与配置结构。

建议包括：

- 数据库配置
- 对象存储配置
- 支付配置
- Gemini / xAI 配置
- Worker 并发配置
- 日志配置

## 4.3 `bootstrap/`

启动时的基础初始化逻辑。

例如：

- 连接数据库
- 初始化对象存储客户端
- 初始化支付客户端
- 初始化 AI Gateway

## 4.4 `middleware/`

HTTP 中间件。

建议包括：

- 认证中间件
- 请求日志中间件
- 错误恢复中间件
- 限流中间件
- 管理后台权限中间件

## 4.5 `http/`

API 层相关代码。

建议拆分：

- `handler/`：控制器
- `router/`：路由注册
- `request/`：请求参数定义
- `response/`：统一响应结构

原则：

- `handler` 只做参数校验、调用 service、返回结果
- 不在 handler 写复杂业务逻辑

---

## 5. 核心业务模块设计

## 5.1 `auth/`

职责：

- 登录注册
- JWT / Refresh Token
- 验证码校验
- 登录态校验

后续可扩展：

- 第三方登录
- 管理后台账号权限

## 5.2 `user/`

职责：

- 用户信息查询
- 用户资料更新
- 账号状态控制
- 用户偏好设置

## 5.3 `asset/`

职责：

- 获取上传签名
- 上传成功登记素材
- 素材列表
- 素材删除
- 素材质量标签

这是你图片业务的入口模块之一。

## 5.4 `template/`

职责：

- 场景模板列表
- 模板分类
- 模板详情
- 普通 / 高级 / 会员模板控制
- 后台模板上下架

## 5.5 `job/`

职责：

- 创建生成任务
- 任务状态管理
- 任务优先级
- Worker 抢占任务
- 失败重试
- 失败返积分触发

这是整个异步链路的核心。

## 5.6 `ai/`

职责：

- Gemini 客户端封装
- xAI 客户端封装
- 多 Key 池管理
- 模型路由
- 限流、重试、熔断、降级
- 请求与响应记录

建议子模块：

```text
internal/ai/
├─ provider/
├─ gateway/
├─ router/
├─ limiter/
├─ breaker/
├─ runtime/
└─ model/
```

## 5.7 `order/`

职责：

- 创建订单
- 查询订单
- 订单状态流转
- 订单明细展示

## 5.8 `payment/`

职责：

- 发起支付
- 支付回调
- 支付幂等
- 支付渠道适配
- 退款处理

建议：

- 订单和支付不要混成一个模块
- 订单是业务实体，支付是金流能力

## 5.9 `points/`

职责：

- 积分余额
- 积分发放
- 积分扣减
- 失败返还
- 过期处理
- 积分流水查询

这是商业化系统的核心模块之一。

## 5.10 `membership/`

职责：

- 会员开通
- 会员到期时间
- 会员权益校验
- 会员赠送积分
- 续费处理

## 5.11 `print/`

职责：

- 打印商品管理
- 打印订单
- 地址管理
- 履约状态
- 售后入口

MVP 可只做“打印版导出”，保留模块结构即可。

## 5.12 `notification/`

职责：

- 任务完成通知
- 支付成功通知
- 失败返积分通知
- 邮件 / 短信 / 站内信能力

## 5.13 `repository/`

职责：

- 数据访问封装
- SQL 查询
- 事务控制

建议：

- 按业务域拆 repository 文件
- 不要做一个巨大的 repository 包含所有 SQL

## 5.14 `service/`

职责：

- 组合多个 repository
- 实现业务流程
- 事务边界
- 跨模块编排

建议：

- service 层才是复杂业务流程真正发生的地方

---

## 6. API Server 职责

`api-server` 主要做同步、快速返回的事情：

- 登录注册
- 上传签名
- 模板列表
- 创建订单
- 支付回调
- 创建生成任务
- 查询任务状态
- 查询作品列表
- 查询积分与会员信息

原则：

- API 服务不直接做重计算
- API 服务不长时间阻塞等待图像生成结果

---

## 7. Worker 职责

`worker` 专门处理异步任务：

- 生成婚照预览图
- 生成高清图
- 重试失败任务
- 自动返还积分
- 调用通知服务

建议 Worker 拆消费类型：

- 免费试拍任务消费者
- 普通付费任务消费者
- 高清任务消费者

这样可以更容易做优先级隔离。

---

## 8. 代码分层建议

推荐分层：

- `handler`：接参数、调 service、返回响应
- `service`：业务编排、事务控制、规则判断
- `repository`：查库写库
- `domain model`：实体和状态定义
- `ai gateway`：第三方模型调用适配

建议不要：

- 在 handler 直接写 SQL
- 在 repository 里写复杂跨模块业务逻辑
- 在 `main.go` 里拼业务代码

---

## 9. 错误码与响应结构

建议统一响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

建议统一错误码分层：

- 1000x：参数错误
- 2000x：认证鉴权错误
- 3000x：支付与订单错误
- 4000x：积分与会员错误
- 5000x：生成任务错误
- 6000x：AI 模型调用错误
- 7000x：系统错误

这样后面前端和后台排障会轻松很多。

---

## 10. 配置管理建议

建议至少拆出以下配置块：

- `server`
- `database`
- `storage`
- `auth`
- `payment`
- `ai.gemini`
- `ai.grok`
- `worker`
- `log`

建议敏感信息使用环境变量：

- 数据库密码
- 对象存储密钥
- 支付密钥
- Gemini Key / 密钥引用

---

## 11. 推荐的最小开发顺序

### 第一批模块

优先完成：

- `config`
- `http`
- `auth`
- `asset`
- `template`
- `job`
- `ai`
- `order`
- `points`

### 第二批模块

继续补：

- `payment`
- `membership`
- `notification`
- `admin` 相关管理接口

### 第三批模块

最后补：

- `print`
- 活动与裂变
- 更复杂的运营能力

---

## 12. 推荐的工程原则

- 先单体，后拆分
- 先跑通链路，后做抽象
- 先可观测，后做优化
- 不为未来的“也许会有”过度设计
- 所有金流、积分、任务都必须可追踪

---

## 13. 最终建议

如果你接下来准备正式开做，我建议第一天就先把以下骨架搭起来：

- `api-server`
- `worker`
- `config`
- `http/router`
- `job`
- `ai`
- `points`
- `order`

因为这些模块一搭好，后面婚照生成的主链路就能真正开始跑了。
---

## 本轮补充的分层骨架

### `internal/repository`

- 放 Repository 接口定义
- 后续可平滑切换到 MySQL / PostgreSQL / Redis 实现

### `internal/repository/memory`

- 当前用于承接内存版 reader 适配器
- 作为正式数据库仓储实现前的过渡层

### `internal/service/opssvc`

- 承接运营看板与对账聚合逻辑
- 统一组合 order / payment / fulfillment / ticket / refund 的读取能力
- 后续可继续拆成 billing / reconciliation / support 子服务
