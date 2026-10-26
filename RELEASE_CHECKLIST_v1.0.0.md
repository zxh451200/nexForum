# NexForum v1.0.0 发布清单

- **版本**：1.0.0
- **计划发布日期**：2026-10-23
- **发布负责人**：＿＿＿＿　**运维**：＿＿＿＿　**验收**：＿＿＿＿
- **变更窗口**：＿＿＿＿ 至 ＿＿＿＿（UTC+8）
- **发布说明**：`RELEASE_NOTES_v1.0.0.md`

## 0. 发布门禁（全部勾选才可发布）

- [ ] 代码冻结，工作区无未提交/未审阅改动
- [ ] `go build ./...`、`go vet ./...`、`go test ./internal/...` 通过
- [ ] `cd web && npm run typecheck`、`npm run build` 通过
- [ ] 迁移 `migrate -status`：待执行 0、checksum 异常 0
- [ ] Playwright 页面 E2E 通过（本版本基准 32/32）
- [ ] API 冒烟通过（互动/附件/屏蔽合并/订阅申诉）
- [ ] `python data/ops/check_openapi.py` 通过（103 路径 / 151 操作）
- [ ] `go run ./data/ops/licensecheck` 无 deny
- [ ] `go run ./cmd/nexadmin i18n check --all`：zh-CN / en-US 缺失 0
- [ ] 安全评审：权限、租户隔离、附件鉴权、XSS、SSRF、限流
- [x] 安全扫描：`data/ops/securitycheck.sh`；**govulncheck 0 可达漏洞**（依赖已升级）
- [ ] SBOM：`go run ./data/ops/sbom -out data/ops/sbom.json`（本版本 710 组件）
- [x] 压测：预热后 200@10 成功 200/200、QPS 145、P95 517ms（本版本实测）
- [ ] 发布说明与运维手册已更新

## 1. 构建与制品

- [ ] 在干净环境执行 `VERSION=1.0.0 ./build-release.sh`
- [ ] Linux：`GOOS=linux GOARCH=amd64 OUT=bin/nexforum-server-linux-amd64 ./build-release.sh`
- [ ] 校验二进制 SHA-256（与发布说明一致）
  ```bash
  python data/ops/check_routes_openapi.py
  sha256sum bin/nexforum-server-linux-amd64
  # 3dc0b3c7e95d6480aee7873cc45cf0542753df790a210d5b258d36a0159163e0
  ```
- [ ] 制品冒烟（本机或预发）：`/`、公开门户、sitemap、robots、登录接口均 200
- [ ] 记录构建工具链版本（本版本：Go 1.27.3 / Node v26.11.1 / PostgreSQL 18.6）

## 2. 配置与密钥（禁止把密钥写进仓库）

| 项 | 要求 | 验证 |
|---|---|---|
| `NEXADMIN_APP_ENV` | `production` | 启动日志与环境 |
| 数据库 | 生产独立库，账号最小权限 | `migrate -status` 可连 |
| `server.port` / `NEXADMIN_SERVER_PORT` | 与代理一致 | 监听端口 |
| 管理员密码 | **必须修改默认密码** | 登录成功 |
| `NEXFORUM_PUBLIC_BASE_URL` | `https://正式域名` | 门户 canonical/sitemap 域名正确 |
| `NEXFORUM_SMTP_*` | 真实 SMTP；未配置则邮件 noop | 触发订阅/回复邮件可收到 |
| AI 配置 | 后台 `sys_setting(section=ai)`；不配置则 503 降级 | `/api/v1/assistant/status` |
| `NEXFORUM_EMBEDDING_*` | 语义检索（可选）；未配置 503 | `/api/v1/public/search/semantic` |
| `NEXFORUM_SPAM_*` | 反垃圾开关/链接上限/受限词 | 发布超链接/重复内容被拦截 |
| `storage.*` | 本地目录或 S3 兼容；附件根目录可写 | 上传/下载成功 |
| `NEXFORUM_ATTACHMENT_CLEAN_INTERVAL` | 默认 `6h`；`0` 关闭 | 启动日志 |
| `NEXFORUM_WEBHOOK_ALLOW_PRIVATE` | 生产必须为 `false`（默认） | 内网 URL 被拒绝 |
| `NEXADMIN_SECRET_KEY` | 生产固定密钥；勿丢失 | 重启后令牌可解析 |
| TLS | 反向代理启用 HTTPS，HSTS | 浏览器/`curl -I` |
| CORS | 仅正式前端域名 | `server.cors_origins` |

- [ ] `config/config.yaml`、`data/`、`.env` 未进入发布包
- [ ] 备份系统已保存生产密钥/配置的受控副本

## 3. 数据库与备份

- [ ] 发布前执行物理备份并验证文件非空：
  ```bash
  pg_dump -Fc --no-owner "$DATABASE_URL" > backups/nexforum_$(date -u +%Y%m%dT%H%M%SZ).dump
  pg_restore --list backups/<file>.dump | head
  ```
- [ ] 在隔离库完成一次恢复演练（本版本已实测：67 迁移 / 79 表）
- [ ] 生产迁移前确认无长事务/大锁；必要时选低峰
- [ ] 执行迁移：
  ```bash
  ./bin/nexforum-server migrate -status
  ./bin/nexforum-server migrate
  ```
- [ ] 迁移后再次 `-status`：待执行 0、checksum 异常 0
- [ ] 记录备份文件路径、大小、校验和与保留期限

## 4. 发布包内容

- [ ] `bin/nexforum-server` 或 `bin/nexforum-server-linux-amd64`
- [ ] `config/default.yaml`（框架默认，不含密钥）
- [ ] `migrations/framework/` + `migrations/business/`
- [ ] `web/dist` 已嵌入二进制（无需单独分发）
- [ ] `OPS_RUNBOOK.md`、`RELEASE_NOTES_v1.0.0.md`、`RELEASE_CHECKLIST_v1.0.0.md`
- [ ] 不包含：`config/config.yaml`、`data/`、`web/node_modules`、`*.dump`、测试截图、日志
- [ ] 包内文件清单与校验和已归档

## 5. 部署步骤

- [ ] 停止旧版本（先摘流量，等待在途请求完成）
- [ ] 备份数据库与旧二进制/配置
- [ ] 执行迁移（第 3 节）
- [ ] 启动新版本：`NEXADMIN_APP_ENV=production ./bin/nexforum-server`
- [ ] 检查启动日志无 ERROR/WARN 级 schema/secret/storage 告警
- [ ] 健康检查通过后再放流量

## 6. 反向代理（详见 `OPS_RUNBOOK.md` 第 8 节）

- [ ] `/api/` → 后端
- [ ] `/t/*` → `/api/v1/public/portal/topic/`
- [ ] `/wiki/*` → `/api/v1/public/portal/wiki/`
- [ ] `/topics` → `/api/v1/public/portal/topics`
- [ ] `/sitemap.xml`、`/robots.txt`、`/rss.xml` → 对应门户接口
- [ ] `/attachments/*` → `/api/v1/public/attachments/`
- [ ] 代理覆盖 `Host` / `X-Forwarded-Proto` / `X-Forwarded-Host`
- [ ] 上传大小限制 ≥ 10MB，超时时间覆盖 AI/附件场景
- [ ] SPA 路由 fallback 到 `index.html`（登录后页面）
- [ ] 静态资源缓存策略（带 hash 的资源长缓存）

## 7. 上线后验证（建议 15 分钟内完成）

| 项 | 命令/操作 | 期望 |
|---|---|---|
| 健康 | `curl -f https://<域名>/api/v1/system/status` | HTTP 200 |
| SPA | 浏览器打开 `https://<域名>/login` | 登录页正常 |
| 登录 | 管理员登录 | 进入后台，权限菜单正常 |
| 公开页 | `/topics`、`/t/{id}`、`/wiki/{slug}` | HTML 200，canonical/hreflang 正确 |
| SEO | `/sitemap.xml`、`/robots.txt`、`/rss.xml` | 200，内容无私有数据 |
| 主题/回复 | 新建公开主题并回复；采纳最佳答案 | 列表/详情/统计/最佳答案正确 |
| 用户主页/治理 | `/u/{id}`、`/user-admin` 警告/禁言/撤销 | 数据正确、封禁后登录失败 |
| 分类权限 | 配置角色矩阵后普通用户发帖/回复 | 无权限 403，清空后恢复默认 |
| 徽章/排行榜 | `/leaderboard`、`/u/{id}` 徽章 | 排名与徽章正确 |
| SSE/摘要 | 通知页保持连接；`POST /admin/digest/run` | 收到 unread 事件；发送数正确 |
| 2FA/邮箱 | `/security` 启用 TOTP 后登录需动态码；邮箱验证/重发 | 无码登录 401 TOTP_REQUIRED，正确码登录成功 |
| 附件 | 上传 txt/png，公开主题匿名下载 | 200；私有主题匿名 404、作者 200 |
| 互动 | 点赞/收藏/关注/投票/订阅 | 刷新后状态保持 |
| 邮件 | 订阅主题后由他人回复 | 收到站内通知；SMTP 配置正确时收到邮件 |
| 通知 | `/notification/mine` | 新通知可见、未读数正确 |
| 搜索 | 关键词/多词/语言过滤；`/search/fts`；`/search/semantic`（配置后） | 命中公开内容，无私有泄漏 |
| 反垃圾 | >5 链接、重复内容 | 返回 400；关闭开关后放行 |
| AI | `/api/v1/assistant/status`；未配置时聊天接口 503 | 论坛功能不受影响 |
| 举报/申诉 | 举报→处置→作者申诉→接受恢复 | 状态与公开可见性正确 |
| 屏蔽/合并 | 屏蔽用户后 DM 拒绝；超管合并主题 | 行为符合预期 |
| Webhook | 创建端点并触发 reply.created | 收到 HMAC 签名投递，记录可见 |
| 组织隔离 | 组织主题游客/搜索不可见 | 404/不出现 |
| 限流 | 连续登录失败/AI/上传 | 触发限流，非 500 |

- [ ] 以上全部通过，记录验证人与时间
- [ ] 检查日志无 panic、500 激增、邮件/存储持续错误
- [ ] 监控面板（QPS、P95、错误率、DB 连接、任务队列）正常

## 8. 回滚预案

- [ ] 回滚触发条件：登录/核心读写出错、迁移异常、数据泄漏、持续 5xx
- [ ] 回滚步骤：
  1. 摘流量、停止新版本；
  2. 恢复发布前数据库备份（或按预案向前修复，禁止只回退二进制）；
  3. 启动旧版本二进制；
  4. 验证登录、主题、公开页、附件；
  5. 记录事故与数据影响。
- [ ] 回滚演练已在预发环境验证
- [ ] 明确数据回滚会丢失发布后写入的数据，需业务确认

## 9. 监控与告警（上线后 24h 重点）

- [ ] 5xx 比例、P95 延迟、登录失败率
- [ ] 数据库连接池、慢查询、迁移状态
- [ ] 邮件发送失败、队列积压
- [ ] 附件存储容量与清理任务日志
- [ ] Webhook 投递失败率
- [ ] AI 用量、超时、成本
- [ ] 备份任务成功与保留策略
- [ ] 告警接收人与升级路径已确认

## 10. 签收

- [ ] 发布负责人：＿＿＿＿　时间：＿＿＿＿
- [ ] 运维负责人：＿＿＿＿　时间：＿＿＿＿
- [ ] 验收负责人：＿＿＿＿　时间：＿＿＿＿
- [ ] 发布后问题跟踪链接/群：＿＿＿＿
- [ ] 下一版本待办：pgvector 语义检索、日语/阿语语言包、真实外部服务联调、Docker 部署验证
