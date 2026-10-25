# ADR-0013：审核队列复用举报状态机（不新建队列表）

- 状态：已采纳（2026-10-26）
- 背景：文档提到 `biz_moderation_queue`；项目已有举报（pending/resolved/rejected + hide/delete）、AI 建议、申诉与合并处置。再建一张队列表会与举报状态机双写，容易出现“队列已处理但举报仍待审”的分裂状态。
- 决策：
  - 队列是举报的**视图**：`GET /reports/queue` 按 status/targetType 过滤并按 id 倒序返回，附带各状态计数；`pageSize` 上限 100。
  - 处置仍走 `POST /reports/:id/decide`（decision=resolve/reject，action=hide/delete/none），保留审计字段 resolved_by/resolution。
  - 前端新增独立页面 `/review-queue`（待处理/已处理/已驳回/全部 + 类型筛选 + AI 建议），不把主题合并页改造成多 tab。
- 后果：单一事实来源，无迁移成本；若未来需要多来源（自动风控命中、用户申诉升级）再引入队列表并迁移状态机。
