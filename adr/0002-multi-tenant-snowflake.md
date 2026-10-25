# ADR-0002：多租户隔离与雪花 ID

- 状态：已采纳（2026-10-23）
- 背景：平台支持多社区/组织部署，需要避免跨租户读写；ID 需在分布式下稳定且不可预测。
- 决策：
  - 所有业务模型嵌入 `database.TenantModel`：应用侧生成雪花 ID，创建时自动写入当前租户，查询/更新/删除自动追加 `tenant_id`。
  - 平台级数据（菜单、字典、设置）使用 `database.PlatformModel`；跨租户操作必须显式 `tenant.Skip` 且限制在框架/超管路径。
  - 公开 API 的匿名请求使用默认租户；公开内容额外限制 `published + 公开分类 + organization_id=0`。
  - 业务表迁移只增不改，三引擎（PostgreSQL/MySQL/MariaDB）保持同编号与同语义。
- 后果：所有查询默认安全；原生 SQL 必须显式带 `tenant_id`（评审/测试覆盖）。
