# AI婚照馆API接口清单

## 1. 文档说明

这份文档用于给 AI 婚照馆首期 Go 后端提供一版可直接开发的 API 清单。目标是：

- 覆盖 MVP 核心闭环
- 便于前后端联调
- 便于后续补后台接口
- 保持接口命名和职责清晰

接口风格建议：

- 协议：HTTPS
- 风格：RESTful + 少量动作型接口
- 返回格式：统一 JSON
- 鉴权方式：JWT Bearer Token
- 当前原型兼容 `Authorization: Bearer <token>`，并保留 `X-Demo-User-Id` 作为演示模式回退

统一响应建议：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

---

## 2. 接口分组总览

建议按以下模块组织接口：

1. 健康检查与公共接口
2. 认证与用户接口
3. 素材上传接口
4. 模板广场接口
5. 生成任务接口
6. 作品管理接口
7. 套餐、积分、会员接口
8. 订单与支付接口
9. 打印接口
10. 邀请与活动接口
11. 消息通知接口
12. 后台管理接口

---

## 3. 健康检查与公共接口

## 3.1 健康检查

### `GET /api/v1/health`

用途：服务健康检查。

返回：

- 服务状态
- 版本号
- 当前时间

### `GET /api/v1/config/public`

用途：获取前端公开配置。

返回示例：

- 是否开启免费试拍
- 当前支持的支付方式
- 文件上传限制
- 会员文案配置

---

## 4. 认证与用户接口

## 4.1 认证接口

### `POST /api/v1/auth/send-code`

用途：发送登录验证码。

请求参数：

- `target`
- `scene`：login / bind / reset
- `type`：mobile / email

### `POST /api/v1/auth/login/code`

用途：验证码登录。

请求参数：

- `target`
- `code`

返回：

- `access_token`
- `refresh_token`
- `user`（包含 `role`）

### `POST /api/v1/auth/refresh`

用途：刷新登录态。

请求参数：

- `refresh_token`

返回：

- `access_token`
- `refresh_token`
- `user`

- 当前原型中的 `refresh_token` 为内存态会话，适合本地原型和联调，不适合直接生产。

### `POST /api/v1/auth/logout`


用途：退出登录。

请求参数：

- `refresh_token`

## 4.2 用户接口

### `GET /api/v1/users/me`

用途：获取当前用户信息。

- 返回用户 `role`，当前原型支持 `customer` / `admin`。

### `PUT /api/v1/users/me/profile`

用途：更新用户资料。

请求参数：

- `nickname`
- `avatar_url`
- `gender`

### `GET /api/v1/users/me/dashboard`

用途：获取用户中心首页聚合数据。

建议返回：

- 用户资料
- 积分余额
- 会员状态
- 最近任务
- 最近订单

### `POST /api/v1/users/me/cancel`

用途：提交账号注销申请。

---

## 5. 素材上传接口

## 5.1 上传准备

### `POST /api/v1/assets/upload-token`

用途：获取对象存储上传签名。

请求参数：

- `file_name`
- `content_type`
- `file_size`
- `asset_type`：groom / bride / common

返回：

- 上传 URL
- 上传表单字段 / 签名
- 回调所需 file_key

## 5.2 素材登记

### `POST /api/v1/assets`

用途：上传成功后登记素材元数据。

请求参数：

- `file_key`
- `asset_type`
- `width`
- `height`
- `file_size`

## 5.3 素材列表

### `GET /api/v1/assets`

用途：获取当前用户素材列表。

支持筛选：

- `asset_type`
- `status`

## 5.4 素材详情

### `GET /api/v1/assets/{id}`

## 5.5 删除素材

### `DELETE /api/v1/assets/{id}`

用途：删除素材。

注意：

- 建议做软删除
- 可配合异步删除对象存储文件

---

## 6. 模板广场接口

## 6.1 分类列表

### `GET /api/v1/template-categories`

用途：获取模板分类。

## 6.2 模板列表

### `GET /api/v1/templates`

用途：模板广场列表。

支持参数：

- `category_id`
- `level`
- `keyword`
- `page`
- `page_size`

## 6.3 模板详情

### `GET /api/v1/templates/{id}`

用途：获取模板详情。

返回建议：

- 模板基本信息
- 分类
- 适用说明
- 是否高级模板
- 是否会员专享
- 示例图

## 6.4 收藏模板

### `POST /api/v1/templates/{id}/favorite`

## 6.5 取消收藏模板

### `DELETE /api/v1/templates/{id}/favorite`

## 6.6 收藏列表

### `GET /api/v1/templates/favorites`

---

## 7. 生成任务接口

## 7.1 创建生成任务

### `POST /api/v1/generation-jobs`

用途：创建预览图生成任务。

请求参数：

- `template_id`
- `groom_asset_ids`
- `bride_asset_ids`
- `job_type`：preview / rerun
- `use_package_entitlement` bool
- `use_points` bool

返回：

- `job_id`
- `job_no`
- `status`

## 7.2 获取任务列表

### `GET /api/v1/generation-jobs`

支持参数：

- `status`
- `job_type`
- `page`
- `page_size`

## 7.3 获取任务详情

### `GET /api/v1/generation-jobs/{id}`

返回建议：

- 任务状态
- 进度
- 模板信息
- 输入素材
- 输出结果
- 错误信息

## 7.4 获取任务结果

### `GET /api/v1/generation-jobs/{id}/results`

## 7.5 重试任务

### `POST /api/v1/generation-jobs/{id}/retry`

用途：手动重试任务。

## 7.6 创建高清任务

### `POST /api/v1/generation-jobs/{id}/hd`

用途：基于预览结果创建高清图生成任务。

请求参数：

- `result_asset_id`
- `target_resolution`：2k / 4k
- `for_print` bool

## 7.7 取消任务

### `POST /api/v1/generation-jobs/{id}/cancel`

说明：

- 如果任务已进入模型执行阶段，不一定能真正取消
- 需要返回明确状态

---

## 8. 作品管理接口

## 8.1 作品列表

### `GET /api/v1/works`

用途：获取用户作品列表。

支持参数：

- `work_type`：preview / hd / print_hd
- `template_id`
- `page`
- `page_size`

## 8.2 作品详情

### `GET /api/v1/works/{id}`

## 8.3 删除作品

### `DELETE /api/v1/works/{id}`

## 8.4 收藏作品

### `POST /api/v1/works/{id}/favorite`

## 8.5 取消收藏作品

### `DELETE /api/v1/works/{id}/favorite`

## 8.6 下载记录

### `POST /api/v1/works/{id}/download`

用途：记录用户下载高清图或打印版行为。

---

## 9. 套餐、积分、会员接口

## 9.1 套餐接口

### `GET /api/v1/packages`

用途：获取套餐列表。

### `GET /api/v1/packages/{id}`

### `GET /api/v1/users/me/package-entitlements`

用途：查看当前用户套餐权益。

## 9.2 积分接口

### `GET /api/v1/points/wallet`

用途：获取积分钱包余额。

### `GET /api/v1/points/ledger`

用途：获取积分流水。

支持参数：

- `change_type`
- `source_type`
- `page`
- `page_size`

### `GET /api/v1/points/products`

用途：获取积分充值商品列表。

## 9.3 会员接口

### `GET /api/v1/memberships/plans`

用途：获取会员方案。

### `GET /api/v1/users/me/membership`

用途：获取当前会员状态。

### `POST /api/v1/users/me/membership/cancel-auto-renew`

用途：取消自动续费。

---

## 10. 订单与支付接口

## 10.1 订单接口

### `POST /api/v1/orders`

用途：创建订单。

请求参数：

- `order_type`：package / points / membership / print
- `product_id`
- `quantity`
- `coupon_code` 可空
- `address_id` 可空

### `GET /api/v1/orders`

用途：获取订单列表。

### `GET /api/v1/orders/{id}`

用途：获取订单详情。

## 10.2 支付接口

### `POST /api/v1/payments/create`

用途：创建支付单。

请求参数：

- `order_id`
- `channel`

返回：

- 支付跳转信息 / 支付参数

### `POST /api/v1/payments/callback/{channel}`

用途：支付平台回调。

说明：

- 必须幂等
- 不对前端开放

### `GET /api/v1/payments/{payment_no}`

用途：查询支付状态。

## 10.3 退款接口

### `POST /api/v1/orders/{id}/refund-apply`

用途：提交退款申请。

### `GET /api/v1/refunds`

用途：查看退款记录。

---

## 11. 打印接口

## 11.1 地址接口

### `GET /api/v1/addresses`

### `POST /api/v1/addresses`

### `PUT /api/v1/addresses/{id}`

### `DELETE /api/v1/addresses/{id}`

## 11.2 打印商品与订单接口

### `GET /api/v1/print-products`

### `POST /api/v1/print-orders`

用途：创建打印订单。

### `GET /api/v1/print-orders`

### `GET /api/v1/print-orders/{id}`

---

## 12. 邀请与活动接口

## 12.1 邀请信息

### `GET /api/v1/invites/me`

用途：获取我的邀请码和邀请统计。

## 12.2 邀请记录

### `GET /api/v1/invites/records`

## 12.3 活动列表

### `GET /api/v1/campaigns`

## 12.4 优惠券列表

### `GET /api/v1/coupons`

---

## 13. 消息通知接口

### `GET /api/v1/notifications`

### `POST /api/v1/notifications/{id}/read`

### `POST /api/v1/notifications/read-all`

---

## 14. 后台管理接口

后台接口建议统一前缀：`/api/v1/admin/*`

## 14.1 后台登录与权限

- `POST /api/v1/admin/auth/login`
- `GET /api/v1/admin/me`

## 14.2 用户管理

- `GET /api/v1/admin/users`
- `GET /api/v1/admin/users/{id}`
- `POST /api/v1/admin/users/{id}/freeze`
- `POST /api/v1/admin/users/{id}/unfreeze`
- `POST /api/v1/admin/users/{id}/points/adjust`

## 14.3 模板管理

- `GET /api/v1/admin/templates`
- `POST /api/v1/admin/templates`
- `PUT /api/v1/admin/templates/{id}`
- `POST /api/v1/admin/templates/{id}/online`
- `POST /api/v1/admin/templates/{id}/offline`

## 14.4 任务管理

- `GET /api/v1/admin/generation-jobs`
- `GET /api/v1/admin/generation-jobs/{id}`
- `POST /api/v1/admin/generation-jobs/{id}/retry`
- `POST /api/v1/admin/generation-jobs/{id}/refund-points`

## 14.5 订单与支付管理

- `GET /api/v1/admin/orders`
- `GET /api/v1/admin/payments`
- `GET /api/v1/admin/refunds`

## 14.6 会员与套餐管理

- `GET /api/v1/admin/packages`
- `POST /api/v1/admin/packages`
- `PUT /api/v1/admin/packages/{id}`
- `GET /api/v1/admin/memberships`
- `POST /api/v1/admin/memberships/{id}/grant`

## 14.7 AI Key 与运行态管理

- `GET /api/v1/admin/ai/keys`
- `POST /api/v1/admin/ai/keys`
- `PUT /api/v1/admin/ai/keys/{id}`
- `POST /api/v1/admin/ai/keys/{id}/disable`
- `POST /api/v1/admin/ai/keys/{id}/enable`
- `GET /api/v1/admin/ai/runtime`

---

## 15. MVP 首批必做接口

如果你要最快开工，建议第一批先做这些接口：

- `POST /api/v1/auth/login/code`
- `GET /api/v1/users/me`
- `POST /api/v1/assets/upload-token`
- `POST /api/v1/assets`
- `GET /api/v1/templates`
- `POST /api/v1/generation-jobs`
- `GET /api/v1/generation-jobs/{id}`
- `GET /api/v1/works`
- `GET /api/v1/packages`
- `POST /api/v1/orders`
- `POST /api/v1/payments/create`
- `POST /api/v1/payments/callback/{channel}`
- `GET /api/v1/points/wallet`
- `GET /api/v1/points/ledger`

这批接口已经足够支撑“登录 -> 上传 -> 选模板 -> 生成 -> 支付 -> 下载”的主流程。
---

## 本轮原型新增后台接口

### `GET /api/v1/fulfillments`

用途：拉取履约队列。

### `POST /api/v1/fulfillments/ensure`

用途：为指定订单生成或恢复履约记录。

### `PATCH /api/v1/fulfillments/{orderNo}`

用途：推进履约状态、写入地址、物流和备注。

### `GET /api/v1/ops/overview`

用途：后台运营聚合看板，返回支付、履约、工单、退款摘要。

### `GET /api/v1/ops/issues`

用途：拉取异常工单列表。

### `PATCH /api/v1/ops/issues/{ticketNo}`

用途：更新工单状态，例如 `open` / `investigating` / `resolved`。

### `GET /api/v1/refunds`

用途：拉取退款申请列表。

### `POST /api/v1/refunds`

用途：创建退款申请，适合人工审核流或客服介入流。
### `GET /api/v1/ops/reconciliation`

### `GET /api/v1/ops/ai-gateway`

### `POST /api/v1/ops/ai-gateway/simulate`

用途：模拟一次 AI Gateway 执行，用于联调重试、熔断、返积分演示。

- 仅 `admin` 角色可访问
- 支持 `success` / `rate_limited` / `timeout` / `auth_failed` 等场景

用途：查看 AI Gateway 多 Key 调度总览。

- 仅 `admin` 角色可访问
- 返回调度器总览、Key 运行时状态、最近任务分配情况
- 返回 attempts 与 compensations，便于查看失败重试和返积分记录

用途：获取支付 + 退款合并后的对账视图与流水列表。



## AI Gateway Simulate Response

- `POST /api/v1/ops/ai-gateway/simulate` now returns `attempts`, `attempt_keys`, `retry_count`, and `compensation` in addition to the final status.
- The admin console can render scheduler decisions, retry chains, failure classification, and credit-refund outcomes directly from this payload.
