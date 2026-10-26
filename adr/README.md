# Architecture Decision Records (ADR)

规范建议位置 `docs/architecture/adr/` 属 NexAdmin 框架区（升级会覆盖），本项目不可写入。
因此 ADR 放在根目录 `adr/`（用户区），升级不受影响；框架若提供用户区扩展位可整体迁移。

| 编号 | 决策 |
|---|---|
| [0001](0001-modular-monolith.md) | 模块化单体 + 框架扩展点 |
| [0002](0002-multi-tenant-snowflake.md) | 多租户隔离与雪花 ID |
| [0003](0003-public-ssr-seo.md) | 公开页面服务端渲染与 SEO |
| [0004](0004-interactions.md) | 点赞/收藏/关注/投票的数据模型 |
| [0005](0005-attachments.md) | 附件存储与下载鉴权 |
| [0006](0006-revisions-delete-cascade.md) | 编辑历史与删除级联 |
| [0007](0007-governance-merge-appeals.md) | 主题合并与举报申诉 |
| [0008](0008-external-integrations-config.md) | 外部服务经适配层与配置启用 |
| [0009](0009-2fa-recovery-codes.md) | 2FA 恢复码与一次性消费 |
| [0010](0010-plugin-market-trust.md) | 插件市场信任边界（校验下载，不执行代码） |
| [0011](0011-user-timezone-formatting.md) | 按用户时区格式化绝对时间 |
| [0012](0012-gorm-instead-of-sqlc.md) | 数据访问沿用 GORM（sqlc/OTel/outbox 偏离说明） |
| [0013](0013-moderation-queue-aggregation.md) | 审核队列复用举报状态机 |
| [0014](0014-ai-daily-quota.md) | AI 每日配额与用量查询 |
| [0015](0015-ai-history-feedback.md) | AI 历史与反馈（仅元数据） |
| [0016](0016-follow-vs-subscribe.md) | 关注分类与订阅分类的边界 |
