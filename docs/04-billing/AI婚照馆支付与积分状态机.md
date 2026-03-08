# AI婚照馆支付与积分状态机

## 1. 文档目标

这份文档用于把 AI 婚照馆最关键的状态流转梳理清楚，重点覆盖：

- 订单状态机
- 支付状态机
- 生成任务状态机
- 积分扣减与返还状态
- 会员状态机
- 打印订单状态机

这个文档的价值在于：

- 避免支付重复发权益
- 避免任务失败后忘记返积分
- 避免订单、支付、权益三者状态不一致

---

## 2. 状态机设计原则

- 金流和权益分开建模
- 任一状态变化必须可追踪
- 任何回调必须幂等
- 任何失败都要有补偿路径
- 先定义状态，再写代码

---

## 3. 订单状态机

订单主表建议状态：

- `CREATED`
- `PAYING`
- `PAID`
- `DELIVERING`
- `COMPLETED`
- `REFUNDING`
- `REFUNDED`
- `CLOSED`

## 3.1 状态说明

### `CREATED`

- 订单已创建
- 尚未拉起支付

### `PAYING`

- 已发起支付
- 等待支付渠道结果

### `PAID`

- 支付成功
- 尚未完成权益发放或履约

### `DELIVERING`

- 已进入履约阶段
- 对套餐、积分、会员而言，等同于权益发放中或已发放
- 对打印订单而言，表示进入生产/发货链路

### `COMPLETED`

- 履约完成
- 订单闭环完成

### `REFUNDING`

- 用户已发起退款或系统触发退款流程

### `REFUNDED`

- 退款完成

### `CLOSED`

- 超时未支付关闭
- 或支付失败后关闭

## 3.2 订单流转建议

正常支付链路：

`CREATED -> PAYING -> PAID -> DELIVERING -> COMPLETED`

超时关闭：

`CREATED -> PAYING -> CLOSED`

退款链路：

`PAID / DELIVERING / COMPLETED -> REFUNDING -> REFUNDED`

---

## 4. 支付状态机

支付表建议状态：

- `CREATED`
- `PENDING`
- `SUCCESS`
- `FAILED`
- `REFUNDED`

## 4.1 状态说明

### `CREATED`

- 后端已创建支付记录
- 尚未调用支付网关

### `PENDING`

- 已拉起支付
- 等待支付平台异步通知

### `SUCCESS`

- 支付成功

### `FAILED`

- 支付失败
- 或支付超时

### `REFUNDED`

- 支付已退款

## 4.2 支付流转建议

正常：

`CREATED -> PENDING -> SUCCESS`

失败：

`CREATED -> PENDING -> FAILED`

退款：

`SUCCESS -> REFUNDED`

## 4.3 支付幂等规则

必须遵守：

- 同一 `payment_no` 只能成功一次
- 同一回调通知重复到达时，不可重复发权益
- 先落支付流水，再做权益发放
- 发放权益成功后再更新订单进入下一状态

---

## 5. 生成任务状态机

生成任务建议状态：

- `CREATED`
- `QUEUED`
- `RUNNING`
- `SUCCEEDED`
- `FAILED`
- `REFUND_COMPLETED`
- `CANCELED`

## 5.1 状态说明

### `CREATED`

- 任务已创建
- 权益校验完成
- 还未正式入队

### `QUEUED`

- 已进入任务队列
- 等待 Worker 抢占

### `RUNNING`

- Worker 已领取任务
- 正在调用 AI 模型

### `SUCCEEDED`

- 已成功生成图片
- 结果已写入对象存储与数据库

### `FAILED`

- 已超过最大重试次数
- 或遇到不可恢复错误

### `REFUND_COMPLETED`

- 任务失败后，积分或次数已补偿完成

### `CANCELED`

- 用户主动取消，或系统取消

## 5.2 任务流转建议

正常：

`CREATED -> QUEUED -> RUNNING -> SUCCEEDED`

失败重试：

`CREATED -> QUEUED -> RUNNING -> QUEUED -> RUNNING -> FAILED`

失败补偿：

`FAILED -> REFUND_COMPLETED`

取消：

`CREATED / QUEUED -> CANCELED`

---

## 6. 积分状态与扣减逻辑

积分本身不建议只设计状态，而是设计账本动作。

建议动作类型：

- `GRANT`
- `CONSUME`
- `REFUND`
- `EXPIRE`
- `ADJUST`

## 6.1 常见积分来源

- 套餐赠送
- 充值购买
- 会员赠送
- 邀请奖励
- 活动奖励
- 人工补偿

## 6.2 扣减时机

建议：

- 创建生成任务并确认可执行后，立即扣减
- 如果任务最终失败，则返还

原因：

- 可以防止高并发下同一余额被重复消费
- 更利于幂等控制

## 6.3 返还时机

建议在以下场景自动返还：

- 模型调用最终失败
- 系统内部异常导致任务终止
- 高级任务未真正进入执行就被系统取消

## 6.4 积分账本动作示例

### 创建任务成功

- 账本写入：`CONSUME`
- 备注：创建预览图生成任务

### 任务失败补偿

- 账本写入：`REFUND`
- 备注：任务失败自动返还

### 会员月度发放

- 账本写入：`GRANT`
- 备注：会员月度权益发放

---

## 7. 套餐权益状态

用户套餐权益建议不是复杂状态机，而是配额模型：

- 总额度
- 已使用额度
- 剩余额度
- 过期时间
- 状态：`ACTIVE / EXPIRED / CONSUMED`

## 7.1 套餐权益流转建议

购买套餐：

- 创建一条权益记录
- 状态：`ACTIVE`

额度用尽：

- 状态：`CONSUMED`

超过有效期：

- 状态：`EXPIRED`

---

## 8. 会员状态机

会员建议状态：

- `PENDING`
- `ACTIVE`
- `PAST_DUE`
- `CANCELED`
- `EXPIRED`

## 8.1 状态说明

### `PENDING`

- 会员订单已创建但尚未完成支付

### `ACTIVE`

- 会员已生效
- 可享受权益

### `PAST_DUE`

- 自动续费失败或待补款

### `CANCELED`

- 用户关闭自动续费
- 但当前周期内仍然有效

### `EXPIRED`

- 会员周期结束
- 权益失效

## 8.2 会员流转建议

首次开通：

`PENDING -> ACTIVE`

关闭续费：

`ACTIVE -> CANCELED -> EXPIRED`

续费失败：

`ACTIVE -> PAST_DUE -> ACTIVE / EXPIRED`

---

## 9. 打印订单状态机

打印订单建议状态：

- `CREATED`
- `PAID`
- `IN_PRODUCTION`
- `SHIPPED`
- `COMPLETED`
- `AFTER_SALE`
- `CANCELED`

## 9.1 状态说明

### `CREATED`

- 打印订单已创建
- 尚未支付

### `PAID`

- 支付成功

### `IN_PRODUCTION`

- 已进入打印生产

### `SHIPPED`

- 已发货

### `COMPLETED`

- 用户确认收货或系统自动完成

### `AFTER_SALE`

- 进入售后流程

### `CANCELED`

- 未生产前取消订单

---

## 10. 状态机之间的关系

核心要注意：

- `orders` 管业务订单状态
- `payments` 管金流状态
- `generation_jobs` 管任务执行状态
- `credit_ledger` 管积分变化
- `memberships` 管会员有效性
- `print_orders` 管打印履约状态

这几个状态不能混为一谈。

### 典型例子

支付成功不代表任务完成：

- `order = PAID`
- `payment = SUCCESS`
- `job = QUEUED`

任务失败补偿完成后：

- `job = REFUND_COMPLETED`
- `credit_ledger = REFUND`
- 但订单未必需要退款现金

---

## 11. 最容易出问题的地方

### 11.1 重复支付回调

解决方式：

- 以 `payment_no` 或渠道交易号做幂等锁

### 11.2 任务失败但忘记返积分

解决方式：

- 任务失败逻辑必须统一走补偿函数
- 补偿结果落账本

### 11.3 支付成功但权益没发放

解决方式：

- 做“支付成功待履约”状态
- 发放失败可重试

### 11.4 用户取消任务后仍然被扣费

解决方式：

- 明确可取消时间点
- 若取消时任务尚未真正执行，应返还权益

---

## 12. 最推荐的落地规则

如果你想减少状态混乱，建议严格遵守这几条：

1. 支付成功与权益发放分两步
2. 积分扣减先记账，再执行任务
3. 任务失败统一补偿，不允许散落在各处处理
4. 所有状态变化都写事件日志
5. Worker 只认任务状态，不直接改订单业务状态

---

## 13. 一句话总结

对你这个产品，最关键的不是状态定义得多漂亮，而是保证这三件事永远正确：

- 支付不能重复发权益
- 任务失败不能漏返积分
- 订单、支付、任务三条状态线不能打架
