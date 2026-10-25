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
