# Gemini 多 Key 并发调度与降级方案

## 1. 文档目标

这份文档用于解决以下问题：

- 你有多个 Gemini API Key，希望在高并发下减少单 Key 延迟和限流影响
- 你希望避免某个 Key 抖动导致整条婚照生成链路阻塞
- 你需要一套适合 AI 图片生成业务的多 Key 网关、调度、重试、熔断和降级方案

本文档假设你的业务形态是：

- 用户上传照片
- 创建生成任务
- 后端异步调用 Gemini 图像模型生成预览 / 高清图
- 用户查看结果并继续精修或下载

---

## 2. 先说结论

### 2.1 不要让前端直接使用 Key

必须做一个你自己的 `AI Gateway`：

- 前端永远只调用你的业务后端
- 后端统一调度多个 Gemini Key
- 所有调用、错误、消耗、时延都在网关里做记录

### 2.2 多 Key 不等于线性扩容

基于 Google 官方关于模型级 rate limits / usage tiers / 429 的文档，我的判断是：

- 多个 Key 可以帮助你做故障隔离、流量分散、重试切换
- 但如果这些 Key 来自同一额度池或同一受限层级，它们不一定带来线性吞吐增长
- 所以多 Key 更适合作为“调度与容灾方案”，而不是单纯拿来暴力绕过限流

这部分属于我基于官方文档做出的工程推断，最终仍要以你实际账号下的项目额度表现为准。

### 2.3 对你这个产品，最佳方案不是同步直调，而是异步队列

婚照生成是高耗时、高成本、可等待的任务，推荐：

- 生成请求只负责“创建任务”
- 真正的模型调用放入异步队列
- 前端轮询或 WebSocket 收结果

这样比接口同步等待更稳。

---

## 3. 推荐架构

建议的服务拆分如下：

1. `API Service`
   - 接收前端请求
   - 创建任务
   - 校验用户权益
   - 返回任务 ID

2. `Job Queue`
   - 缓冲待生成任务
   - 做优先级分流

3. `AI Gateway`
   - 管理 Key 池
   - 选择合适的 Key
   - 发起 Gemini 调用
   - 处理重试、熔断、降级

4. `Result Store`
   - 保存结果状态
   - 回写图片地址、错误码、耗时

5. `Metrics & Alert`
   - 统计每个 Key 的成功率、429、平均时延、熔断次数

逻辑链路：

前端 -> API Service -> Queue -> AI Gateway -> Gemini API -> 对象存储 / 数据库 -> 前端查询结果

---

## 4. Key 池设计

## 4.1 每个 Key 需要管理的元数据

建议为每个 Key 建立如下字段：

- `key_id`
- `provider`：gemini
- `status`：active / disabled / cooling / broken
- `model_allowlist`
- `priority_weight`
- `max_concurrency`
- `rpm_limit`
- `rpd_limit`
- `inflight`
- `recent_success`
- `recent_429`
- `recent_5xx`
- `avg_latency_ms`
- `last_used_at`
- `cooldown_until`
- `secret_ref`

说明：

- `max_concurrency` 是你自己定义的软限制，不一定等于官方上限
- `rpm_limit` / `rpd_limit` 也建议你维护一份“内部保护值”
- `cooldown_until` 用于把异常 Key 暂时摘掉

## 4.2 Key 分组建议

建议按用途做逻辑分组，而不是所有 Key 混着用：

### Group A：预览图 Key 池

- 用于免费试拍、低清预览、场景重跑
- 主模型：`gemini-2.5-flash-image`

### Group B：高清成片 Key 池

- 用于付费后的高质量输出
- 主模型：`gemini-3-pro-image-preview`

### Group C：实验 / 回退 Key 池

- 用于新模型试验、灰度、容灾
- 例如：`gemini-3.1-flash-image-preview`

这样做的好处：

- 免费流量不会挤占高价值用户的最终成片资源
- 出现某个模型波动时，影响范围更可控
- 成本统计更清晰

---

## 5. 调度策略推荐

## 5.1 不建议的调度方式

不建议简单轮询：

- 轮询不知道某个 Key 当前是否已接近限流
- 轮询无法感知某个 Key 当前错误率是否升高
- 轮询在高并发下会把健康 Key 和不健康 Key 当成一样处理

## 5.2 推荐方案：加权最少在途 + 令牌桶 + 健康分

选 Key 时建议综合以下因素：

- 当前 `inflight` 请求数
- 最近 1 分钟 / 5 分钟的 429 次数
- 最近平均延迟
- 最近成功率
- 模型与任务类型匹配程度
- Key 所属组别

### 建议评分公式

可参考：

`score = group_weight * health_score * remaining_quota_score / (inflight + 1)`

其中：

- `group_weight`：按业务优先级打权重
- `health_score`：根据成功率、延迟、429、5xx 计算
- `remaining_quota_score`：根据你内部维护的令牌桶余额计算
- `inflight + 1`：避免热门 Key 被过度打满

最终选择 `score` 最高的 Key。

## 5.3 每个 Key 要加本地限流器

每个 Key 上挂一个令牌桶或漏桶：

- 每收到 1 个请求先尝试取令牌
- 没有令牌就不再派发到该 Key
- 令牌按你定义的安全速率恢复

这么做的作用：

- 避免频繁撞官方限流
- 让你的网关先自我保护
- 降低 429 风险

---

## 6. 任务优先级设计

建议不要所有任务共用一个大队列。

### P0 队列：付费高清任务

- 优先级最高
- 面向已支付用户
- 允许更快调度

### P1 队列：普通套餐预览任务

- 中等优先级
- 标准用户主要流量

### P2 队列：免费试拍 / 活动流量

- 优先级最低
- 流量大时可被限速或延迟

### P3 队列：运营批量任务 / 内部测试任务

- 最低优先级
- 不能影响线上用户

### 为什么必须做优先级

因为你的产品是有商业化的：

- 付费用户体验必须优先保障
- 免费用户不能拖垮付费通道
- 模型成本高时必须做资源分层

---

## 7. 重试策略

## 7.1 哪些错误可以重试

建议重试的情况：

- 网络超时
- 429 速率限制
- 5xx 服务端错误
- 上游短暂不可用

不建议盲目重试的情况：

- 4xx 参数错误
- 图片本身不合规
- 输入格式错误
- 鉴权错误

## 7.2 重试规则建议

### 第一次尝试

- 选择当前得分最高 Key
- 设定合理超时

### 第二次尝试

- 切换到同组内另一个健康 Key
- 做短暂退避

### 第三次尝试

- 若仍失败，切换到备用模型组或降级输出

### 超过阈值

- 标记任务失败
- 自动返还积分
- 给用户可理解的错误提示

## 7.3 退避策略

建议使用指数退避 + 抖动：

- 第 1 次：立即或 300ms
- 第 2 次：1s 左右
- 第 3 次：2~3s 左右

不要固定间隔重试，否则容易在高峰期放大雪崩。

---

## 8. 熔断与恢复策略

## 8.1 什么时候熔断一个 Key

建议满足以下任一条件就进入短期熔断：

- 连续 429 达到阈值
- 连续超时达到阈值
- 最近 1 分钟成功率低于阈值
- 平均延迟明显劣化

## 8.2 熔断状态

### CLOSED

- 正常可用

### OPEN

- 暂停派发请求
- 冷却一段时间

### HALF_OPEN

- 少量放量探测
- 若恢复正常则回到 CLOSED
- 若仍异常则再次 OPEN

## 8.3 熔断后的恢复方式

- 冷却时间结束后，只放 1~3 个探测请求
- 探测成功再逐步放量
- 避免一下子恢复全部流量

---

## 9. 降级策略

你的系统必须有“模型降级”和“业务降级”两套方案。

## 9.1 模型降级

例如：

- 优先用 `gemini-3-pro-image-preview` 做高清
- 高峰期或异常时降级到 `gemini-2.5-flash-image` 做可接受版本
- 用户端提示“当前已为你优先生成标准清晰版，稍后可继续升级高清”

## 9.2 业务降级

- 暂停免费试拍
- 降低单次输出张数
- 暂停某些高成本高级模板
- 关闭批量生成功能

## 9.3 降级优先级

优先牺牲：

- 免费流量
- 内部测试流量
- 高成本非核心特效

优先保障：

- 已付费高清任务
- 会员优先队列
- 打印版生成任务

---

## 10. 并发控制建议

## 10.1 不要让单 Key 全速跑满

即使你手上有多个 Key，也建议给每个 Key 设定一个保守并发值。

比如：

- 每个 Key 同时只允许 2~5 个图像生成任务
- 当某 Key 延迟升高时，自动把上限往下调

原因是：

- 图像生成不是轻量接口
- 某个 Key 一旦排队过重，尾延迟会迅速变差
- 保守并发通常比激进打满更稳定

## 10.2 用“在途请求数”而不是只看 QPS

图像生成时延长、资源重，建议你调度时优先看：

- 当前 inflight
- 最近完成耗时
- 最近失败率

而不是只盯 QPS。

---

## 11. 成本与业务隔离建议

## 11.1 免费流量和付费流量隔离

建议：

- 免费试拍走单独 Key 组
- 付费高清走高优先级 Key 组

这样可以避免：

- 活动流量把付费用户挤爆
- 免费用户吞噬高清生成资源

## 11.2 不同模型不同预算池

建议按模型维度做日预算：

- 预览预算池
- 高清预算池
- 实验预算池

预算接近上限时自动降级或限流。

---

## 12. 观测指标建议

每个 Key 至少要监控：

- 每分钟请求数
- 当前 inflight
- 成功率
- 429 次数
- 5xx 次数
- 超时次数
- 平均延迟
- P95 / P99 延迟
- 熔断次数
- 近 1 小时成本估算

每个任务维度监控：

- 创建时间
- 入队时间
- 开始执行时间
- 完成时间
- 总耗时
- 重试次数
- 使用的 key_id
- 使用的模型名
- 最终状态

---

## 13. 推荐的数据表或缓存结构

建议最少有以下实体：

### `ai_keys`

- key_id
- provider
- key_alias
- status
- group_name
- model_allowlist
- priority_weight
- soft_concurrency_limit
- created_at
- updated_at

### `ai_key_runtime`

- key_id
- inflight
- recent_success
- recent_429
- recent_5xx
- avg_latency_ms
- cooldown_until
- updated_at

### `generation_jobs`

- job_id
- user_id
- job_type
- priority
- model_target
- status
- attempt_count
- current_key_id
- error_code
- error_message
- created_at
- started_at
- finished_at

### `generation_attempts`

- attempt_id
- job_id
- key_id
- model_name
- started_at
- finished_at
- status
- latency_ms
- http_status
- provider_error

### `ai_gateway_events`

- event_id
- key_id
- job_id
- event_type
- detail
- created_at

---

## 14. 最推荐的落地版本

如果你想先快速落地，我建议先实现一个“够用版”：

### 第一版必须有

- Key 池配置
- 每 Key 并发上限
- 简单健康检查
- 429 / 超时自动换 Key 重试
- 免费 / 付费任务分队列
- 失败自动返积分
- 关键指标监控

### 第二版再补

- 熔断与半开恢复
- 模型降级
- 成本预算池
- 智能评分调度
- 实时控制台

### 第三版再补

- 多地区路由
- 更复杂的实验流量切分
- 动态权重学习

---

## 15. 我对你当前项目的具体建议

如果你现在就是做婚照站点，最实用的方案是：

1. 预览图任务全部异步
2. 按任务价值分三层队列：免费、普通付费、高清付费
3. `gemini-2.5-flash-image` 负责大部分预览图
4. `gemini-3-pro-image-preview` 负责高清和打印版
5. 多个 Key 由 AI Gateway 统一调度，不让业务代码直接拿 Key 调接口
6. 先做“切 Key 重试 + 冷却熔断 + 优先级队列”，这三个已经能解决 80% 的问题

这套方案对你当前阶段最现实，既不会过度设计，也能明显提升稳定性。

---

## 16. 官方参考链接

- Gemini rate limits：https://ai.google.dev/gemini-api/docs/rate-limits
- Gemini API troubleshooting：https://ai.google.dev/gemini-api/docs/troubleshooting
- Gemini models：https://ai.google.dev/gemini-api/docs/models/gemini
- Gemini image generation：https://ai.google.dev/gemini-api/docs/image-generation
