# NexForum v1.0.0 Release Notes

- **发布日期**：2026-10-24
- **产品版本**：1.0.0（NexAdmin 框架版本 0.1.0）
- **定位**：全球化、AI 原生、多租户社区平台；模块化单体 + 前后端分离 + 服务端渲染公开页
- **AI 可关闭**：未配置 AI 时论坛核心功能不受影响（AI 接口返回 503 降级）

## 发布产物

| 平台 | 文件 | 大小 | SHA-256 |
|---|---|---|---|
| Windows amd64 | `bin/nexforum-server` | 33 MB | `5dd85fe23199c60632964e1ba7cfb3c5eead8277f3e8749b04a4180fd1444050` |
| Linux amd64（静态） | `bin/nexforum-server-linux-amd64` | 32 MB | `375b78d474470b68b40123d80e29c7ee50e699f258ea4d8279da9f91c4eadb2a` |

产物已嵌入前端 `web/dist`（`-tags embedweb`）并强制 `VITE_MOCK=false`，单进程即可提供 SPA + API。
构建脚本：`VERSION=1.0.0 ./build-release.sh`。

## 主要能力

### 论坛核心
- 分类（树形、公开/私有 + 角色权限矩阵：读/发/回/审）、标签、主题、回复、引用回复（parentId + 前端引用入口）
- 主题草稿状态 + 前端草稿自动保存（localStorage）
- 最佳答案：主题作者/超管采纳或取消，公开门户高亮展示
- 公开用户主页 `/u/{id}`：昵称/头像/简介/站点/统计/信任等级/最近主题（不暴露邮箱手机号）
- 用户治理：警告、禁言、封禁、撤销与到期自动恢复；`/user-admin` 管理页
- 账号安全：TOTP 2FA（登录守卫、`/security` 设置页）+ 邮箱验证（验证邮件/链接、状态与重发）
- 社区激励：徽章（首次发帖/多产作者/热心回复/广受认可/资深成员）+ 排行榜（主题/回复/获赞，全部/30天/7天）
- 实时与摘要：通知 SSE（`/notification/stream`）+ 每日订阅邮件摘要（`/admin/digest/run` 可手动触发）
- 编辑历史：主题/回复更新前写快照，作者/超管可查
- 附件：主题/回复附件，10MB 限制、MIME + 内容嗅探、公开/私有下载鉴权、定时孤儿清理
- 反垃圾：受限词、链接上限、10 分钟内重复内容（`NEXFORUM_SPAM_*`，可关/可调）
- 互动：点赞、收藏、关注用户/主题、关注动态
- 投票：单选/多选、截止时间、改票/撤票、作者/超管创建
- 订阅：主题/分类订阅，站内通知 + 邮件（偏好开关）
- 全量回归封板：12 个套件 + OIDC + AI 评测全部通过（188 项断言），报告见 `TEST_REPORT_2026-10-26.md`；修复插件市场移动端下拉触控高度
- 交付包：`python pack-release.py` 生成 `dist/nexforum-v1.0.0-2026-10-26.zip`（273 文件 / 39.7 MB，sha256 `1e132f3c…`，含 migrations/、Windows 双击脚本、dbadmin；不含本地密钥与 data/）
- MySQL/MariaDB：修复 047_digest 迁移缺空格的语法错误（`sent_onDATE`）；用真实 MySQL 8 完成「初始化→启动→登录→重置」全链路验证
- 侧栏菜单：「我的通知」与「审核队列」已种入数据库菜单（前者所有登录用户、后者需 report:list），不再只靠前端路由元数据
- 生产部署手册：`PRODUCTION_DEPLOYMENT.md`（Linux/systemd/nginx/多实例/备份/升级回滚/验收清单），随交付包发布
- 全新安装：空库 + `init --config` 非交互初始化 → 迁移/种子/管理员全部完成，登录后创建首个分类与主题、游客列表可见（验证后删库）
- 通知中心：回复、提及、私信、订阅、申诉结果；邮件按偏好异步发送
- 私信/群组、用户屏蔽（DM 双重拦截 + 前端内容过滤）
- Wiki 知识库（slug、版本自增、接入搜索与 RAG 引用）
- 搜索：关键词分词 OR 检索；PostgreSQL FTS（`/api/v1/search/fts`，tsvector + ts_rank_cd，启动自动回填；非 PostgreSQL 返回 400）；语义检索（应用侧 embeddings + cosine：`/api/v1/search/semantic`、`/api/v1/public/search/semantic`，未配置 503）
- RSS、账户数据导出、自助删除业务数据

### 治理与组织
- 举报：去重、审核处置（hide/delete）、举报处置后统计与索引同步
- 申诉：被处置内容作者提交，管理员接受后恢复内容并重算统计
- 信任等级（自动只升不降、人工设置）
- 主题合并（仅超管；移动回复/附件、清理源互动、目标统计重算、源主题 301；源含投票时拒绝）
- 组织：owner/admin/member 角色、成员管理、组织主题仅成员可见
- 运营分析：概览、趋势、Top 分类/标签、审核统计

### AI（可选，全部经服务端网关）
- 对话、摘要、基于公开内容的 RAG 引用问答（引用二次校验、无命中不调模型）
- AI 翻译（写入译文，人工译文优先，原文更新标记 outdated）
- 相似主题检测、AI 审核建议（只建议不处置）
- AI 评测集与一键运行（用例、通过率、耗时）

### 公开门户与 SEO
- 服务端渲染：公开列表、主题（含译文）、Wiki
- canonical、hreflang、JSON-LD、OpenGraph；用户内容全量转义
- `sitemap.xml`、`robots.txt`、RSS；私有/组织内容不进入公开入口
- 反向代理映射见 `OPS_RUNBOOK.md` 第 8 节

### 生态与运维
- 插件源码契约 + 最小示例 `plugins/hello/`
- Webhook：`reply.created` / `report.created`，HMAC-SHA256、重试、投递记录、SSRF 防护
- SSO/OIDC：复用框架 Provider（需配置启用）
- OpenAPI 3.0：103 路径 / 151 操作，`python data/ops/check_openapi.py` 可重复校验
- 许可证扫描：`go run ./data/ops/licensecheck`（0 强 copyleft）
- 公开门户 Slug/SEO：`/t/{id}-{slug}`、分类落地页 `/c/{id}-{slug}`、sitemap 分类条目
- 逻辑备份工具 `data/ops/dbdump` + 物理备份/恢复演练（`OPS_RUNBOOK.md` 第 10 节）
- 质量工具：`data/ops/loadtest`（QPS/P95/失败率）、`data/ops/sbom`（CycloneDX）、`data/ops/securitycheck.sh`（go vet + govulncheck）

### 国际化
- 已接入语言：**zh-CN / en-US / ja-JP / ar-SA**（ar-SA `dir=rtl`），前端 2178 key、后端 21 key，`nexadmin i18n check --all` 缺失 0
- BCP 47 语言标签、UTC 存储 + 用户时区、RTL 布局方向验证（无横向溢出）
- 后端错误文案与邮件模板已提供 zh/en/ja/ar；前端日/阿文案为初稿（机器辅助），正式对外发布前建议人工校对；zh-CN/en-US 为正式文案

## 安全要点
- 全部业务查询租户隔离；组织/私有内容不进入公开 API、搜索、sitemap、RAG
- 服务端 RBAC（`core.Perm`）；前端隐藏不作为授权
- 附件真实内容嗅探 + 扩展名白名单；私有附件匿名统一 404
- 用户内容转义渲染（门户 HTML、邮件 HTML），无原始 HTML 注入
- 登录/注册/AI/附件/Webhook 等限流；Webhook SSRF 防护
- 密码/令牌/密钥不写日志；生产凭据仅通过配置/环境变量注入

## 升级与兼容
- 业务迁移累计 **001–048**（三引擎 PostgreSQL/MySQL/MariaDB）；本次开发库已执行 **67** 个迁移，checksum 异常 0
- 安全升级涉及合并区 `go.mod/go.sum`（pgx/x-net/x-text 等）；下次框架升级需核对这些版本并被保留
- 迁移只增不改；升级前必须备份数据库，先 `migrate -status` 再启动新版本
- 旧二进制不保证兼容新 schema；回滚需恢复备份或向前修复
- 框架区补丁：为登录 2FA 在 `core/auth/{auth.go,handler.go,hooks.go}` 与登录页 `PasswordForm.tsx`、`auth/types.ts` 增加了最小登录守卫/OTP 字段；原文件备份在 `data/backups/framework/`，下次框架升级需重新应用（详见 `OPS_RUNBOOK.md` 第 11 节）

## 验证记录（本版本实测）
- Playwright 页面级 E2E：**37/37 PASS**，0 console error（含 RTL 注入检查）
- API 冒烟：互动 26/26、附件/编辑历史 14/14、屏蔽/合并 13/13、订阅/申诉 24/24（本地 SMTP 实际捕获邮件）
- 后端：`go build ./...`、`go vet ./...`、`go test ./internal/...` 通过
- 前端：`npm run typecheck`、生产构建通过
- 迁移：已执行 67 / 待执行 0 / checksum 异常 0
- 物理备份：`pg_dump -Fc` → 隔离库 `pg_restore`，67 迁移、79 表校验通过
- 新增能力：最佳答案 UI、公开用户主页、警告/禁言/封禁、分类权限矩阵、Slug/分类落地页；真实 PG 冒烟通过
- 语义检索：配置本地假 embeddings 上游，Go/Rust 查询各自命中且 score=1.0
- 2FA/邮箱：启用后无 OTP 登录返回 TOTP_REQUIRED，正确 OTP 登录成功；关闭后恢复；邮箱验证状态/重发/无效 token 失败页通过
- 插件市场：新增 `/plugin-market`（仅超管）。从可信 HTTPS 目录读取插件包，校验 sha256 后下载到 `data/plugin-inbox/`，给出 CLI 安装命令并明确「需重新编译重启」；不下发 downloadUrl、不解压、不执行包内代码，私网/回环地址默认拦截（本地联调需 `NEXFORUM_PLUGIN_MARKET_INSECURE=1`）。`verify_market_ui.py` 16/16
- AI 翻译：主题详情新增「AI 翻译」入口（作者/超管），可选 4 种目标语言，译文即时展示并可一键切回原文，同时写入译文列表；真实 GLM 验证 6/6
- 2FA 恢复码：启用后可生成 10 个一次性恢复码（XXXXX-XXXXX，只显示一次），支持复制/下载；登录与关闭 2FA 均可使用恢复码，用后即失效；关闭 2FA 会清空全部恢复码。API 全流程 + 页面 `verify_recovery_ui.py` 9/9 通过
- 真实 SMTP：QQ 邮箱 465 隐式 TLS，`smtpcheck` 返回 SEND_OK；后端验证邮件/订阅回复/摘要邮件实际发出且无失败日志
- 真实 LLM：GLM 4.7 Flash 对话 PONG、摘要 200、RAG 回答 `Nebula [1]`（1 条引用）；主模型 1305 繁忙时自动回退 `glm-4-flash`；embedding 账号余额不足，语义检索 503 降级
- 第三方 OIDC：本地 Dex issuer/client 完成授权码+PKCE，Dex 登录后进入 `/dashboard`，token 正常签发（`verify_oidc.py` PASS）
- GitHub OAuth：真实 OAuth App（callback `http://localhost:28080/login/oauth/github`）完成「授权 → code 换 token → 邮箱匹配本地账号 → 落 `/dashboard`」，`/auth/me` 返回 `github-e2e`；后端经 `HTTPS_PROXY` 访问 github.com
- 安全修复：公开搜索的**回复**结果原先只按 status 过滤，私有分类下主题的回复可被匿名搜到；现按「公开分类 + 已发布主题 + 非组织主题」过滤（与主题分支一致）。真实数据验证：私有回复 total=0、公开回复 total=1
- 全量回归封板：12 个套件 + OIDC + AI 评测全部通过（188 项断言），报告见 `TEST_REPORT_2026-10-26.md`；修复插件市场移动端下拉触控高度
- 交付包：`python pack-release.py` 生成 `dist/nexforum-v1.0.0-2026-10-26.zip`（273 文件 / 39.7 MB，sha256 `1e132f3c…`，含 migrations/、Windows 双击脚本、dbadmin；不含本地密钥与 data/）
- MySQL/MariaDB：修复 047_digest 迁移缺空格的语法错误（`sent_onDATE`）；用真实 MySQL 8 完成「初始化→启动→登录→重置」全链路验证
- 侧栏菜单：「我的通知」与「审核队列」已种入数据库菜单（前者所有登录用户、后者需 report:list），不再只靠前端路由元数据
- 生产部署手册：`PRODUCTION_DEPLOYMENT.md`（Linux/systemd/nginx/多实例/备份/升级回滚/验收清单），随交付包发布
- 全新安装：空库 + `init --config` 非交互初始化 → 迁移/种子/管理员全部完成，登录后创建首个分类与主题、游客列表可见（验证后删库）
- 通知中心：新增 `/my-notifications`（个人中心分组），展示回复/提及/私信/订阅/举报处理结果，支持未读计数、单条已读、全部已读与 SSE 实时刷新；举报结果按四语本地化
- 修复：收藏备注重复保存误报 404（MySQL RowsAffected）；删除分类级联清理关注；举报并发处置加行锁+状态条件更新；桌面分类树星标接线、游客不显示关注/订阅按钮
- 关注分类：`follow` 支持 category，关注后 `/follows/feed` 同时汇总被关注用户与分类下主题；分类树与移动端增加星标关注（与订阅铃铛区分）
- 收藏备注：`biz_bookmark.note`（迁移 052，最多 500 字），`PUT /bookmarks/note`，收藏页可编辑/展示备注
- 处置结果通知：举报被隐藏/删除/驳回后给举报人发站内通知（`moderation.decision`），不复述被举报原文
- AI 评测集：启动时幂等种入 6 条用例（中/英无答案、正常、垃圾广告、提示注入、多语言），真实 GLM 运行 **6/6** 通过
- 全新库迁移：在空库 `nexforum_fresh` 从零执行 **70 个迁移 / 81 张表**，rc=0（验证 049/050/051 等追加迁移自包含）
- AI 历史与反馈：`GET /assistant/history`（仅元数据，不含提示词/正文）+ `POST /assistant/feedback`（up/down，只能评价本人调用）；助手页回答后可直接评价，历史列表可补评；`verify_ai_history_audit.py` 8/8
- 操作审计：2FA 开关、分类权限矩阵/删除、举报处置/删除、插件下载接入 `sys_oper_log`（模块/操作人/IP/参数脱敏/结果）；setup 与恢复码接口刻意不接（响应含密钥/明文码）
- 互动 5 类：👍😮🎉💡❤️，同一用户对同一目标只保留一种（切换自动清除旧类型）；汇总接口返回 kinds/myKinds，旧 `mine/count` 兼容；`verify_reactions_queue_quota.py` 覆盖
- 审核队列：`/review-queue` 页面 + `GET /reports/queue`（状态/类型筛选、状态计数、pageSize 上限 100），支持 AI 建议与隐藏/删除/驳回；复用举报状态机，不新建队列表
- AI 配额：每人每日默认 200 次（`NEXFORUM_AI_DAILY_QUOTA`，0=不限），超限 429 `ai.daily_limit`；助手页显示今日用量/token；失败不计数
- 邮件退订：通知/订阅/摘要邮件附带 HMAC 一键退订链接（180 天有效），`/public/email/unsubscribe` 关闭对应邮件开关并返回本地化结果页；摘要邮件此前未按偏好拦截的问题一并修复；`verify_unsubscribe.py` 5/5
- AI 起稿：发帖页「AI 起稿」可给方向生成 3 个标题候选 + 正文草稿，一键填入表单（`/assistant/write-suggestion`，未配置 503）；`verify_ai_write_timezone.py` 7/7
- 时区：日期/时间统一按用户偏好时区（个人中心/偏好页 `nex-timezone`）格式化；跨时区渲染已用 Playwright 验证
- 安全加固：2FA 开启/关闭需当前密码复验、OTP 连续失败 5 次锁 15 分钟、敏感接口限流；邮箱验证状态不再被重发/用户更新重置；插件市场增加连接期 IP 复检（防 DNS rebinding）、安装命令路径转义
- 管理端 i18n：ja/ar 补齐 1433 条框架文案（GLM 批量翻译 + 占位符校验 + 人工核对高频词），`verify_admin_i18n.py` **28/28**（侧栏分组、/system/user、/system/role、/system/dict、RTL、无英文残留）
- 国际化：语言切换/RTL 冒烟 **8/8**；邮件退订 **5/5**；互动/队列/配额 **14/14**；AI 历史/审计 **8/8**；关注/备注/通知 **15/15**；移动端 **25/25**；管理端 i18n **28/28**；2FA 恢复码 **9/9**；AI 翻译 **6/6**；插件市场 **16/16**；AI 起稿+时区 **7/7**（页面级日/阿文案已翻译）（ar 为 rtl 且无横向溢出、ja 为 ltr、html lang 正确）；邮件模板 ja/ar 单测通过
- SBOM：710 个组件（Go 161、npm 549）
- 压测（2026-10-26 复测，公开主题列表；预热 100@5 再测 200@10）：**200/200 成功，QPS 511，P95 32ms，P99 317ms，失败率 0%**
- 安全扫描：govulncheck **0 个可达漏洞**（已升级 `pgx 5.9.2`、`x/net 0.60.0`、`x/text 0.42.0`、`x/crypto 0.57.0` 等；Go 1.27.3 构建）
- 工具链：Go 1.27.3（Windows amd64；go.mod `go 1.26.0`）、Node v26.11.1、PostgreSQL 18.6

## 已知限制
1. **pgvector 未启用**：语义检索使用应用侧 embedding + cosine（无需 pgvector）；数据量大时可再评估库内向量索引。
2. **日/阿文案范围**：页面级、框架 39 个管理模块与侧栏分组已全部本地化（ja/ar 各 1636 个键，占位符一致性校验通过）；数据库内的字典项名称属于内容数据，仍是种子时写入的中文。
3. **SMTP/LLM/OIDC/GitHub 已真实验证**：QQ SMTP 465 发出验证/订阅/摘要邮件；GLM 4.7 Flash 完成对话/摘要/RAG（引用 Nebula [1]），繁忙自动回退 `glm-4-flash`；本地 Dex OIDC 完成授权码+PKCE 全链路登录；GitHub OAuth App 完成真实授权登录。Embedding 因余额不足（1113）未启用，语义检索 503；Google OAuth 仍需 Google Cloud 侧创建客户端。
4. **Docker 未实跑**：本机无 Docker；`deploy/` 下 compose 配置未在本版本执行验证。
5. **主题合并不可撤销**：无 unmerge；源主题包含投票时拒绝合并。
6. **公开 SPA 需登录**：框架路由全量 `RequireAuth`，游客浏览由服务端渲染门户提供。
7. **竞品增强未做**：插件/主题市场；建议下一迭代。
8. **框架测试平台差异**：`go test ./...` 中 `core/ctl TestVerifySHA256` 在 Windows 文件权限下失败（框架区，未改动）；发布门禁使用 `go test ./internal/...`。

## 部署摘要
```bash
# 1) 备份数据库后执行迁移
./bin/nexforum-server migrate

# 2) 启动（生产配置通过 config/config.yaml 或 NEXADMIN_* / NEXFORUM_* 环境变量）
#    语义检索（可选）：NEXFORUM_EMBEDDING_BASE_URL/API_KEY/MODEL/TIMEOUT_SECONDS
#    反垃圾（可选）：NEXFORUM_SPAM_ENABLED/MAX_LINKS/BANNED_WORDS
NEXADMIN_APP_ENV=production ./bin/nexforum-server

# 3) 反向代理：/api、/t/*、/wiki/*、/sitemap.xml、/robots.txt、/rss.xml、/attachments/*（见 OPS_RUNBOOK.md 第 8 节）
```

发布包**不要包含** `config/config.yaml`、`data/`、`web/node_modules`、测试截图与本地 dump；首次上线请更换默认管理员密码。
