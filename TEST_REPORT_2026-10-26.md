# NexForum 全量回归封板报告

> 日期：2026-10-26
> 二进制：`bin/nexforum-server` 1.0.0（Win `sha256` 见 RELEASE_NOTES；Linux 同步重建）
> 环境：Windows 11 / Go 1.27.2 / Node v26.11.1 / PostgreSQL 18.6 / 本地 Dex（:5556）/ 本地插件目录（:8791）

## 一、结果总览

| 套件 | 命令 | 结果 |
|---|---|---|
| 全站页面 | `python data/e2e/verify_pages.py` | **37/37** |
| 语言切换 / RTL | `python data/e2e/verify_i18n.py` | **8/8** |
| 管理端 ja/ar | `python data/e2e/verify_admin_i18n.py` | **28/28** |
| 2FA 恢复码 | `python data/e2e/verify_recovery_ui.py` | **9/9** |
| AI 翻译 | `python data/e2e/verify_translate_ui.py` | **6/6** |
| 插件市场 | `python data/e2e/verify_market_ui.py` | **16/16** |
| AI 起稿 + 时区 | `python data/e2e/verify_ai_write_timezone.py` | **7/7** |
| AI 历史/审计 | `python data/e2e/verify_ai_history_audit.py` | **8/8** |
| 互动/队列/配额 | `python data/e2e/verify_reactions_queue_quota.py` | **14/14** |
| 关注/备注/通知 | `python data/e2e/verify_follow_note_notify.py` | **15/15** |
| 邮件退订 | `python data/e2e/verify_unsubscribe.py` | **5/5** |
| 移动端 zh+ar | `python data/e2e/verify_mobile.py` | **35/35** |
| OIDC 登录 | `python data/e2e/verify_oidc.py` | **PASS**（token 328） |
| AI 评测集 | `POST /ai-eval/run`（真实 GLM） | **6/6** |

**合计 188 项浏览器/接口断言 + 1 项 OIDC + 6 项 AI 评测，全部通过。**

## 二、契约与静态门禁

| 检查 | 结果 |
|---|---|
| `gofmt -l core modules internal pkg cmd` | 无输出 |
| `go vet ./...` | 通过 |
| `go test ./internal/... ./core/... ./pkg/...` | 业务/公共包通过；`core/ctl` 的 Windows 0600 权限断言失败（环境限制） |
| `npx tsc --noEmit` / `npx eslint` | 通过 |
| `VITE_MOCK=false npm run build` | 通过 |
| `check_openapi.py` | 141 路径 / 194 操作 |
| `check_routes_openapi.py` | 132/132 internal 路由有契约 |
| `check_i18n_keys.py` | 28 组页面语言包，0 缺键/占位符问题 |

## 三、本轮修复

- 插件市场移动端版本下拉高度 36px（<40 触控标准）→ 改为 `h-11 md:h-9`。
- 清理脚本误删 `oidc-e2e` 联调账号：用户清理正则收紧为明确的临时前缀；OIDC 联调账号重建并清理失效 `sys_user_identity` 后恢复 PASS。
- 本地环境：旧服务进程可能被回收，回归前确认 `/healthz` 与 `/api/v1/auth/providers`；配置了插件市场/退订密钥等 E2E 必需环境变量。

## 四、说明

- AI 相关套件在智谱高峰期可能 502/504，脚本内已带重试；本报告结果为实际通过轮次。
- 插件市场套件依赖本地目录服务 `127.0.0.1:8791` 与 `NEXFORUM_PLUGIN_MARKET_INSECURE=1`；退订套件依赖 `NEXFORUM_UNSUBSCRIBE_SECRET`。
- 未覆盖/不做的项见 `FINAL_ACCEPTANCE_REPORT.md` 第五节与 `GAP_ANALYSIS.md`。
