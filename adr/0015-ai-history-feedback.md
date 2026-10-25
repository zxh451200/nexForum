# ADR-0015：AI 历史与反馈（只存元数据）

- 状态：已采纳（2026-10-26）
- 背景：规范要求 AI 历史与反馈；原文/提示词属于用户内容，按最小化原则不应进入分析表。
- 决策：
  - 历史直接读 `ai_usage_log`：kind/model/tokens/latency/success/error_code/created_at，不含提示词或回答正文；`GET /assistant/history` 只返回当前用户。
  - 反馈表 `biz_ai_feedback(usage_id, rating up/down, comment≤200)`，唯一键 `(tenant,user,usage_id)`，只能评价自己的调用；重复提交覆盖。
  - 每次 AI 响应带 `usageId`，前端可直接评价；历史列表也可补评。
- 后果：可做质量分析且不存敏感文本；若未来需要回放对话，需另行设计加密留存与保留期。
