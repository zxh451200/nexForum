# ADR-0012：数据访问沿用 GORM（不引入 sqlc / OTel / outbox）

- 状态：已采纳（2026-10-26）
- 背景：项目规范建议 sqlc、OpenTelemetry 与事务性 outbox；但 NexAdmin 框架自身以 GORM 为数据访问层，用户区模块必须复用 `core/database.TenantModel`、租户注入、软删除与迁移器。引入 sqlc 等于在框架内再造一套并行数据层。
- 决策：
  - 数据访问统一 GORM；查询显式带租户/可见性条件；复杂查询用子查询而非拼接字符串。
  - 可观测性沿用框架 zap 请求日志 + 业务告警日志；不接入 OTel（避免与框架中间件重复埋点）。
  - 事件采用进程内 `core/event` 总线；邮件走异步队列、Webhook 有签名/重试/投递记录，不实现数据库 outbox（当前规模无跨进程投递需求）。
- 后果：与规范中的 sqlc/OTel/outbox 存在已知偏离，已在 GAP_ANALYSIS 与本 ADR 记录；若未来拆服务或需要跨进程可靠投递，再评估 outbox 与 OTel。GORM 模型需继续通过迁移脚本演进，禁止 AutoMigrate 改线上表。
