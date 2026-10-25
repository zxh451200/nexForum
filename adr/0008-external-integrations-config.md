# ADR-0008：外部服务经适配层与配置启用

- 状态：已采纳（2026-10-23）
- 背景：SMTP、LLM、第三方 OAuth/SSO 与对象存储不应成为论坛启动的硬依赖，也不应把密钥下发到浏览器。
- 决策：
  - 邮件：`internal/platform/mail` 抽象；`NEXFORUM_SMTP_*` 未配置时使用 noop；订阅/回复/提及邮件统一走异步队列。
  - AI：复用框架 `core/ai` 网关；配置存 `sys_setting(section=ai)`，未配置时 AI 接口返回 503，论坛核心功能不受影响；RAG 只检索当前用户可访问内容并二次校验引用。
  - SSO/OAuth：使用框架 OIDC Provider 与 `auth.providers` 配置；第三方 IdP 通过配置启用。
  - 对象存储：`core/storage` 支持本地与 S3 兼容；附件与框架文件模块共用 `storage.*` 配置。
- 后果：可离线开发、按需启用；真实凭据联调属于部署配置，不在仓库内保存。语义检索（向量）当前未实现，检索保持关键词分词，AI 不可用时不受影响。
