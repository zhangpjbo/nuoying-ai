# AI婚照馆数据库表设计

## 1. 文档目标

这份文档用于给 AI 婚照馆提供一版首期可落地的数据库表设计，覆盖：

- 用户与认证
- 素材与模板
- 生成任务
- 订单与支付
- 积分与会员
- 打印与地址
- AI 多 Key 调度
- 审计与通知

建议数据库：PostgreSQL。

---

## 2. 设计原则

- 核心业务必须可追踪
- 资金与权益必须分离
- 余额与流水必须同时存在
- 状态流转必须有清晰字段
- 大文件不入库，只存元数据和 URL
- 前期字段宁可稳妥一些，不必过度追求极简

---

## 3. 用户相关表

## 3.1 `users`

用途：用户主表。

建议字段：

- `id` bigint / uuid，主键
- `user_no` varchar，用户编号
- `mobile` varchar，可空
- `email` varchar，可空
- `password_hash` varchar，可空
- `status` varchar，正常 / 冻结 / 注销中 / 已注销
- `register_source` varchar
- `last_login_at` timestamp
- `created_at` timestamp
- `updated_at` timestamp

索引建议：

- `uk_users_mobile`
- `uk_users_email`
- `idx_users_status`

## 3.2 `user_profiles`

用途：用户扩展信息。

建议字段：

- `id`
- `user_id`
- `nickname`
- `avatar_url`
- `gender`
- `birthday`
- `privacy_agreed_at`
- `marketing_opt_in`
- `created_at`
- `updated_at`

---

## 4. 素材与模板相关表

## 4.1 `assets`

用途：用户上传素材表。

建议字段：

- `id`
- `user_id`
- `asset_type`：groom / bride / common / result_preview / result_hd
- `file_key`
- `file_url`
- `content_type`
- `file_size`
- `width`
- `height`
- `sha256`
- `face_count`
- `quality_score`
- `status`：uploaded / available / deleted / expired
- `created_at`
- `updated_at`

索引建议：

- `idx_assets_user_id`
- `idx_assets_asset_type`
- `idx_assets_status`

## 4.2 `template_categories`

用途：模板分类。

建议字段：

- `id`
- `name`
- `code`
- `sort_order`
- `status`
- `created_at`
- `updated_at`

## 4.3 `templates`

用途：婚照模板表。

建议字段：

- `id`
- `category_id`
- `name`
- `code`
- `cover_url`
- `description`
- `template_level`：normal / premium / member_only
- `style_tags` jsonb
- `prompt_config` jsonb
- `sort_order`
- `status`：draft / online / offline
- `created_at`
- `updated_at`

---

## 5. 生成任务相关表

## 5.1 `generation_jobs`

用途：生成任务主表。

建议字段：

- `id`
- `job_no`
- `user_id`
- `template_id`
- `job_type`：preview / hd / print_hd / rerun
- `priority`：free / paid / hd / internal
- `status`：created / queued / running / succeeded / failed / refund_completed
- `model_target`
- `input_asset_ids` jsonb
- `result_asset_ids` jsonb
- `attempt_count`
- `max_attempts`
- `current_key_id` 可空
- `error_code` 可空
- `error_message` 可空
- `queued_at`
- `started_at`
- `finished_at`
- `created_at`
- `updated_at`

索引建议：

- `idx_generation_jobs_user_id`
- `idx_generation_jobs_status`
- `idx_generation_jobs_priority_status`
- `uk_generation_jobs_job_no`

## 5.2 `generation_attempts`

用途：记录每一次模型调用尝试。

建议字段：

- `id`
- `job_id`
- `attempt_no`
- `provider`：gemini / grok
- `key_id`
- `model_name`
- `request_payload` jsonb 可空
- `response_payload` jsonb 可空
- `status`：success / failed / timeout / rate_limited
- `http_status`
- `provider_error_code`
- `provider_error_message`
- `latency_ms`
- `started_at`
- `finished_at`
- `created_at`

## 5.3 `job_events`

用途：任务事件流水。

建议字段：

- `id`
- `job_id`
- `event_type`
- `event_detail` jsonb
- `operator_type`：system / admin / user
- `created_at`

---

## 6. 订单与支付相关表

## 6.1 `orders`

用途：订单主表。

建议字段：

- `id`
- `order_no`
- `user_id`
- `order_type`：package / points / membership / print
- `subject`
- `amount`
- `currency`
- `status`：created / paying / paid / delivering / completed / refunding / refunded / closed
- `biz_snapshot` jsonb
- `paid_at`
- `closed_at`
- `created_at`
- `updated_at`

索引建议：

- `uk_orders_order_no`
- `idx_orders_user_id`
- `idx_orders_status`

## 6.2 `payments`

用途：支付流水表。

建议字段：

- `id`
- `payment_no`
- `order_id`
- `user_id`
- `channel`：stripe / wechat / alipay / other
- `channel_trade_no`
- `amount`
- `currency`
- `status`：created / pending / success / failed / refunded
- `callback_payload` jsonb
- `paid_at`
- `created_at`
- `updated_at`

## 6.3 `refund_records`

用途：退款记录。

建议字段：

- `id`
- `refund_no`
- `order_id`
- `payment_id`
- `user_id`
- `refund_amount`
- `refund_reason`
- `status`
- `channel_refund_no`
- `created_at`
- `updated_at`

---

## 7. 套餐、积分、会员相关表

## 7.1 `packages`

用途：套餐配置表。

建议字段：

- `id`
- `name`
- `code`
- `price`
- `currency`
- `points_quota`
- `preview_quota`
- `hd_quota`
- `print_quota`
- `status`
- `created_at`
- `updated_at`

## 7.2 `user_package_entitlements`

用途：用户套餐权益表。

建议字段：

- `id`
- `user_id`
- `package_id`
- `source_order_id`
- `preview_quota_total`
- `preview_quota_used`
- `hd_quota_total`
- `hd_quota_used`
- `print_quota_total`
- `print_quota_used`
- `expired_at`
- `status`
- `created_at`
- `updated_at`

## 7.3 `credit_wallets`

用途：积分钱包快照表。

建议字段：

- `id`
- `user_id`
- `balance`
- `updated_at`

## 7.4 `credit_ledger`

用途：积分流水账本。

建议字段：

- `id`
- `user_id`
- `change_type`：grant / consume / refund / expire / adjust
- `amount`
- `balance_after`
- `source_type`：recharge / package / membership / job / activity / invite / manual
- `source_id`
- `biz_no`
- `expired_at` 可空
- `remark`
- `created_at`

索引建议：

- `idx_credit_ledger_user_id`
- `idx_credit_ledger_source_type_source_id`
- `idx_credit_ledger_expired_at`

## 7.5 `memberships`

用途：会员表。

建议字段：

- `id`
- `user_id`
- `plan_code`
- `status`：pending / active / past_due / canceled / expired
- `started_at`
- `expired_at`
- `auto_renew`
- `source_order_id`
- `created_at`
- `updated_at`

## 7.6 `membership_benefit_logs`

用途：会员权益发放记录。

建议字段：

- `id`
- `membership_id`
- `benefit_type`：points / discount / queue_priority
- `benefit_value`
- `grant_at`
- `remark`

---

## 8. 打印相关表

## 8.1 `addresses`

用途：用户收货地址。

建议字段：

- `id`
- `user_id`
- `receiver_name`
- `receiver_mobile`
- `country`
- `province`
- `city`
- `district`
- `detail_address`
- `postal_code`
- `is_default`
- `created_at`
- `updated_at`

## 8.2 `print_orders`

用途：打印订单表。

建议字段：

- `id`
- `order_id`
- `user_id`
- `address_id`
- `product_snapshot` jsonb
- `status`：created / paid / in_production / shipped / completed / after_sale
- `shipment_no`
- `shipment_company`
- `shipped_at`
- `completed_at`
- `created_at`
- `updated_at`

---

## 9. AI 多 Key 调度相关表

## 9.1 `ai_keys`

用途：AI Key 配置表。

建议字段：

- `id`
- `provider`
- `key_alias`
- `secret_ref`
- `group_name`
- `model_allowlist` jsonb
- `priority_weight`
- `soft_concurrency_limit`
- `status`：active / disabled / cooling / broken
- `created_at`
- `updated_at`

## 9.2 `ai_key_runtime`

用途：运行态指标快照。

建议字段：

- `id`
- `key_id`
- `inflight`
- `recent_success`
- `recent_429`
- `recent_5xx`
- `avg_latency_ms`
- `cooldown_until`
- `updated_at`

## 9.3 `ai_gateway_events`

用途：记录 Key 调度和异常事件。

建议字段：

- `id`
- `key_id`
- `job_id`
- `event_type`：selected / rate_limited / timeout / breaker_open / breaker_close / recovered
- `detail` jsonb
- `created_at`

---

## 10. 通知与审计相关表

## 10.1 `notifications`

用途：消息通知表。

建议字段：

- `id`
- `user_id`
- `channel`：in_app / sms / email
- `template_code`
- `biz_type`
- `biz_id`
- `content`
- `status`
- `sent_at`
- `created_at`

## 10.2 `audit_logs`

用途：审计日志表。

建议字段：

- `id`
- `operator_id`
- `operator_type`：admin / system / user
- `biz_type`
- `biz_id`
- `action`
- `detail` jsonb
- `ip`
- `created_at`

---

## 11. 表关系建议

核心关系可以理解为：

- `users` 1 对多 `assets`
- `users` 1 对多 `generation_jobs`
- `generation_jobs` 1 对多 `generation_attempts`
- `users` 1 对多 `orders`
- `orders` 1 对多 `payments`
- `users` 1 对 1 `credit_wallets`
- `users` 1 对多 `credit_ledger`
- `users` 1 对多 `memberships`
- `orders` 1 对 1 `print_orders`
- `ai_keys` 1 对多 `generation_attempts`

---

## 12. 首期最小必建表

如果你先做 MVP，建议第一批最少建这些表：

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
- `ai_keys`
- `ai_key_runtime`

这些表已经足以支撑：

- 登录
- 上传
- 模板选择
- 婚照生成
- 套餐购买
- 积分扣减与返还
- Gemini 多 Key 调度

---

## 13. 最终建议

前期不要为了“表少看起来简单”而把很多不同语义的数据揉进一张表。

对你这个产品，最不能混的三类数据是：

- 订单和支付
- 钱包余额和积分流水
- 任务主表和尝试记录

只要这三层拆清楚，后面你做支付、退款、返积分、失败重试、审计就会轻松很多。
---

## 6.3 `fulfillments`

用途：履约主表，记录打印 / 电子交付的当前状态和收件信息。

建议字段：

- `fulfillment_no`
- `order_id`
- `user_id`
- `delivery_type`
- `stage`
- `recipient_name`
- `recipient_phone`
- `region`
- `city`
- `address_line1`
- `postal_code`
- `carrier`
- `tracking_no`
- `note`
- `created_at`
- `updated_at`

## 6.4 `fulfillment_events`

用途：履约事件流水，记录排产、质检、发货、签收等节点。

## 6.5 `issue_tickets`

用途：异常工单主表，用于客服 / 运营 / 履约协作处理。

建议字段：

- `ticket_no`
- `order_id`
- `user_id`
- `source`
- `category`
- `priority`
- `status`
- `summary`
- `created_at`
- `updated_at`

## 6.6 `ticket_notes`

用途：工单备注与跟进记录。

## 6.7 `refund_requests`

用途：退款申请表，适合人工审核流与支付回退流。

建议字段：

- `refund_no`
- `order_id`
- `payment_id`
- `user_id`
- `currency`
- `amount`
- `status`
- `reason`
- `created_at`
- `updated_at`
