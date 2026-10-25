# ADR-0014：AI 每日配额

- 状态：已采纳（2026-10-26）
- 背景：AI 调用按 token 计费，缺少用户级日限额时单个账号可以耗尽预算；框架 `core/ai` 只有分钟级限流。
- 决策：
  - 每日配额以 `ai_usage_log` 的成功记录为准（失败/重试不计），按 `tenant_id + user_id + created_at` 聚合；新增索引迁移 050。
  - `NEXFORUM_AI_DAILY_QUOTA` 控制每人每日次数，默认 200，`0` 表示不限；超限返回 429 + 稳定错误码 `ai.daily_limit`。
  - 查询接口 `GET /assistant/quota` 返回 limit/used/remaining/tokensToday/resetAt，前端助手页显示。
  - 配额在模型调用前检查；并发下可能轻微超出（可接受，不做分布式锁）。
- 后果：成本可预测；错误信息明确可重试时间。若需按租户/模型分级配额，再扩展配置结构。
