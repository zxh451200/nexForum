# NexForum 最终验收报告

> **日期**：2026-10-26（无人值守收口）
> **环境**：Windows 11 (10.0.26200) / Go 1.27.2（发布脚本固定 1.27.3）/ Node v26.11.1 / PostgreSQL 18.6（本地库 `nexforum_dev`）
> **原则**：只写本轮真实执行过的命令与结果；受阻项与未做项如实标注。

---

## 一、门禁（本轮实测）

| 检查 | 命令 | 结果 |
|---|---|---|
| Go 格式 | `gofmt -l core modules internal pkg cmd` | ✅ 无输出 |
| 构建 | `go build ./...` | ✅ 通过 |
| 静态分析 | `go vet ./...` | ✅ 通过 |
| 后端测试 | `go test ./internal/... ./core/... ./pkg/...` | ✅ 业务/公共包通过；框架 `core/ctl` 的 `TestVerifySHA256` 在 Windows 断言 `0600` 权限失败（环境限制，与业务无关） |
| 前端类型 | `npx tsc --noEmit` | ✅ 通过 |
| 前端 Lint | `npx eslint src/pages/... src/lib` | ✅ 0 error / 0 warning（改动范围） |
| 前端构建 | `VITE_MOCK=false npm run build` | ✅ 通过 |
| OpenAPI | `python data/ops/check_openapi.py` | ✅ 141 路径 / 194 操作 |
| 路由覆盖 | `python data/ops/check_routes_openapi.py` | ✅ 132/132 internal 路由有契约 |
| 迁移 | 启动日志 + 数据库计数 | ✅ 71 个已执行；81 张表（含 `biz_user_2fa_recovery`、`biz_ai_feedback`） |
| 全新库迁移 | 空库 `nexforum_fresh` + `migrate` | ✅ 71 迁移 / 81 表，rc=0（库已删除） |
| 全新安装闭环 | 空库 + `init --config` → 登录发帖 | ✅ 迁移/种子/管理员完成，首帖游客可见（库已删除） |
| AI 评测 | `POST /ai-eval/run`（真实 GLM） | ✅ 6/6（中英无答案、正常、广告、注入、多语言） |
| 漏洞扫描 | `govulncheck ./...` | ✅ 0 个可达漏洞（1 个依赖漏洞未被调用） |
| 许可证 | `go run ./data/ops/licensecheck` | ✅ 127 项，deny=0（2 项 MPL-2.0 warn） |
| SBOM | `go run ./data/ops/sbom ...` | ✅ 710 组件（Go 161 / npm 549） |
| 压测 | `go run ./data/ops/loadtest ... 200@10` | ✅ 200/200、QPS 511、P95 32ms（预热 100@5） |

## 二、浏览器级验收（Playwright，真实后端 + 嵌入 SPA）

| 套件 | 脚本 | 结果 |
|---|---|---|
| 全站页面 | `data/e2e/verify_pages.py` | **37/37** |
| 语言切换 / RTL | `data/e2e/verify_i18n.py` | **8/8** |
| 管理端 ja/ar | `data/e2e/verify_admin_i18n.py` | **28/28** |
| 2FA 恢复码 | `data/e2e/verify_recovery_ui.py` | **9/9** |
| AI 翻译 | `data/e2e/verify_translate_ui.py` | **6/6** |
| 插件市场 | `data/e2e/verify_market_ui.py` | **16/16**（本地目录服务 + http 白名单模式） |
| AI 起稿 + 时区 | `data/e2e/verify_ai_write_timezone.py` | **7/7** |
| 邮件退订 | `data/e2e/verify_unsubscribe.py` | **5/5** |
| 互动/队列/配额 | `data/e2e/verify_reactions_queue_quota.py` | **14/14** |
| AI 历史/审计 | `data/e2e/verify_ai_history_audit.py` | **8/8** |
| 关注/备注/通知 | `data/e2e/verify_follow_note_notify.py` | **15/15** |
| 移动端 375×812（zh+ar RTL） | `data/e2e/verify_mobile.py` | **35/35** |
| OIDC 登录 | `data/e2e/verify_oidc.py` | PASS（本地 Dex） |

合计 **188 项断言通过**（退订为 API/HTML 断言，配额另有低额度账号实测 429），截图在 `data/e2e/screenshots/`。

## 三、真实外部联调（凭证只在环境变量 / 本地 `data/`）

- **SMTP**：QQ 邮箱 465 隐式 TLS，验证邮件 / 订阅回复 / 摘要邮件实发成功。
- **LLM**：智谱 GLM 4.7 Flash（繁忙回退 `glm-4-flash`），对话 / 摘要 / RAG（引用 `Nebula [1]`）/ 翻译 / 起稿均返回 200。
- **GitHub OAuth**：真实 OAuth App 完成授权码换 token、邮箱匹配、落 `/dashboard`。
- **OIDC**：本地 Dex 完成授权码 + PKCE 全链路。
- **插件市场**：本地 HTTPS/白名单目录完成目录加载、sha256 校验下载、坏包拒绝（400 且不落盘）。

## 四、本轮新增/修复

- 公开搜索：回复结果按所属主题的公开分类过滤（修复私有分类内容泄漏）。
- 2FA 恢复码：10 个一次性码、sha256 存储、并发原子消费；开启/关闭需当前密码；OTP 连错 5 次锁 15 分钟。
- 邮箱验证：重发/用户更新不再清空已验证状态；只订阅 `user.created`；软删除用户不再发信。
- 插件市场：目录浏览 + 校验下载 + 安装命令；服务端不解压不执行；连接期 IP 复检 + 重定向复检；命令路径转义。
- AI 翻译 UI（4 语言）与 AI 起稿（3 标题 + 正文草稿）。
- 用户时区生效：统一 `nex-timezone` 格式化；跨时区渲染已断言。
- 管理端 ja/ar：1433 条框架文案全量本地化，补齐 3 个全语言缺失键，统一术语；ar 复数补 `_zero/_two/_few/_many`。
- OpenAPI 补 8 条新端点并新增“路由 ↔ 契约”检查脚本；ADR 0009–0014 记录恢复码、插件市场、时区、GORM 偏离、审核队列、AI 配额。
- 互动 5 类（互斥切换）、审核队列页面、AI 日配额、AI 历史/反馈（仅元数据）、敏感操作审计、关注分类（feed 合并）、收藏备注、举报处置结果通知、通知中心 `/my-notifications`。

## 五、已知限制（如实）

1. **Google OAuth**：Google 账号强制 2SV + 身份验证挑战，需账号持有人手机侧操作。
2. **语义检索**：智谱 embedding 余额不足（1113），未启用；关键词 + PG FTS 正常。
3. **AI 原文留存**：历史只存元数据，不保存提示词/回答正文（隐私取舍，ADR-0015）。
3. **Docker**：本机无 Docker，`deploy/` compose 未实跑。
4. **主题市场**：主题资源编译进二进制，未提供运行时安装（未在代码中承诺）。
5. **数据本地化**：`sys_dict` 等种子数据仍是中文（属于内容，不是 UI 文案）。
6. **框架差异**：未使用 sqlc / OTel / outbox，沿用框架 GORM 架构；`biz_` 前缀在历史迁移中未完全统一。
7. **AI 链路偶发超时**：智谱高峰期 20s 超时/1305 时自动回退一次，仍可能返回 502/504；E2E 有重试，属上游波动。
8. **SBOM 已按 2026-10-26 依赖重生成**（710 组件，无新增）；压测同日复测（QPS 511、P95 32ms）。

## 六、发布产物

- `bin/nexforum-server`（Windows amd64，嵌入 SPA）
- `bin/nexforum-server-linux-amd64`（Linux 静态）
- 哈希见 `RELEASE_NOTES_v1.0.0.md` 与 `RELEASE_CHECKLIST_v1.0.0.md`。
- 全量回归报告：`TEST_REPORT_2026-10-26.md`（188 断言 + OIDC + AI 评测 6/6）
- 交付包：`dist/nexforum-v1.0.0-2026-10-27.zip`（273 文件 / 39.7 MB / sha256 `1e132f3c…`），含 `migrations/`、`docs/PRODUCTION_DEPLOYMENT.md`、Windows 一键脚本（初始化/启动/停止/重置）、`nexforum-dbadmin`、`SHA256SUMS`，不含本地密钥与 `data/`；已实测“解压→初始化→启动→健康检查→停止”；MySQL 8 另行验证 init→start→login→reset 全链路。
