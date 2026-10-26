# NexForum v1.0.0

基于 NexAdmin 框架的全球化、AI 原生、多租户社区平台。

> **发布说明**：[`RELEASE_NOTES_v1.0.0.md`](RELEASE_NOTES_v1.0.0.md)
>
> **发布清单**：[`RELEASE_CHECKLIST_v1.0.0.md`](RELEASE_CHECKLIST_v1.0.0.md)
>
> **验收与差距**：[`FINAL_ACCEPTANCE_REPORT.md`](FINAL_ACCEPTANCE_REPORT.md) / [`GAP_ANALYSIS.md`](GAP_ANALYSIS.md)
>
> **生产构建**：`VERSION=1.0.0 ./build-release.sh` → `bin/nexforum-server`（嵌入 SPA，强制关闭 mock）
>
> **升级/部署**：[`OPS_RUNBOOK.md`](OPS_RUNBOOK.md)（含反向代理映射、备份恢复、发布检查）

## 运行现有基线

```bash
cp .env.example .env
make install

# 数据库/缓存（可选，取决于 config 配置）
docker compose -f deploy/docker-compose.dev.yml up -d

make backend   # go run ./cmd/server
make web       # cd web && npm run dev
```

提交前检查：`make check`（= go build + go test + go vet + 前端 lint）。

## 已完成（可验证）

- [x] 框架基线可构建：`go build ./...`、`go vet ./...`
- [x] 业务数据库迁移设计（PostgreSQL / MySQL / MariaDB 三份，`migrations/business/`）
- [x] 架构与规范文档：`AGENTS.md`、`docs/architecture/`、`docs/api/`、`docs/i18n/`、`docs/ai/`
- [x] CI（真实脚本）：gofmt / vet / build / test / 前端 typecheck+lint+build
- [x] 业务模块：`category` / `topic` / `reply` / `tag` / `notification` / `search` / `report`（含作者归属、越权防护、标签上限、分类环校验、回复统计自动重算、通配符安全搜索、举报去重与处理状态机、举报处置 hide/delete 并同步检索与统计）
- [x] 真实库冒烟：PostgreSQL 18.6 隔离库 `nexforum_dev` 完成 init + 迁移 + 登录/发帖/回复/标签/通知/举报全链路验证
- [x] 游客只读 API：`/api/v1/public/category/tree`、`/public/topics`、`/public/topics/:id`、`/public/search`（仅公开分类 + 已发布内容）
- [x] 用户偏好：`GET/PUT /api/v1/preference`（BCP 47 语言、IANA 时区、内容语言权重、翻译开关；服务端持久化）
- [x] 通知闭环：回复自动通知主题作者、`@username` 提及通知（解析+租户内用户匹配+上限 10），删除回复同步清理；两类站内通知均受用户偏好开关控制
- [x] 我的数据：`GET /api/v1/me/export`（本人内容导出）、`POST /api/v1/me/delete`（确认口令 + 业务数据删除 + 注销请求记录）
- [x] 内容语言：topic/reply 记录 `contentLang`（BCP 47 校验+规范化），搜索支持 `lang=` 过滤
- [x] 人工译文：`/topics/:id/translations/:lang` 新增/更新/删除，原文更新自动标记 outdated，游客可读公开主题译文
- [x] 邮件通知：回复/提及邮件（本地化模板 + HTML 转义 + 异步队列）；配置 `NEXFORUM_SMTP_*` 后启用，未配置自动 noop；受偏好开关控制
- [x] 信任等级：`/users/:id/trust`（自动升级只升不降、人工设置需 `trust:set`、变更历史可查）
- [x] AI 助手（复用框架 `core/ai`）：`/api/v1/assistant/status|summarize|chat|ask`，含限流、用量日志、未配置时 503 降级
- [x] RAG 引用问答：检索仅公开已发布内容、答案必须带 `[n]` 引用并二次校验可访问；无命中不调用模型
- [x] AI 翻译：`POST /api/v1/assistant/translate-topic` 写入译文（provider=ai），人工译文可覆盖，原文更新自动 outdated
- [x] 相似主题检测：`POST /api/v1/assistant/similar`（检索召回 + 模型判定 + 候选可访问性复核；无候选不调用模型）
- [x] 搜索升级：分词 OR 匹配（多词查询可召回），通配符转义与租户/公开范围过滤不变
- [x] AI 审核建议：`POST /api/v1/reports/:id/ai-review`（低/中/高风险 + 理由，只建议不自动处置）
- [x] AI 评测集：`/api/v1/ai-eval/cases` 增删查 + `/ai-eval/run` 一键运行（RAG/审核用例，记录通过率与耗时）
- [x] Webhook：`/api/v1/webhooks` 管理端点，`reply.created`/`report.created` 事件异步投递（HMAC-SHA256 签名、重试、投递记录、基础 SSRF 防护）
- [x] 插件：核实框架源码插件机制并产出契约 `plugins/PLUGIN_CONTRACT.md` + 最小示例 `plugins/hello/`（注册/挂载/权限链路已验证）
- [x] Wiki：`/api/v1/wikis` 管理 + `/api/v1/public/wiki` 游客只读（slug 唯一、版本自增、草稿不可见）；已接入搜索与 RAG 引用（`type=wiki` + slug）
- [x] 运营分析：`/api/v1/analytics/{overview,trends,top,moderation}`（只读聚合，权限点 `analytics:view`）
- [x] 备份/恢复演练：`data/ops/dbdump` 逻辑备份工具，真实完成「备份→删除→恢复→校验」；运维手册见 `OPS_RUNBOOK.md`
- [x] 私信/群组：`/api/v1/dm/conversations`（direct 复用、群组、消息、未读、成员校验、站内通知与偏好开关）
- [x] SSO/OAuth：框架 OIDC Provider 已完成授权码+PKCE 全流程验证，契约见 `SSO_CONTRACT.md`；外部 IdP 登录按 `auth.providers` 配置启用
- [x] 组织级权限：`/api/v1/orgs`（owner/admin/member），主题可归属组织；组织内容对游客/搜索/RAG 均不可见
- [x] 前端页面（手写模块第一批）：私信 `/dm`（会话+消息+已读）与偏好设置 `/preferences`（语言/时区/通知开关）
  - 已完成浏览器级验证（登录、偏好保存+刷新持久化、私信收发）；本地连真实后端需 `VITE_MOCK=false npm run dev`
  - 修复 App 壳缺失 `QueryClientProvider`/`Toaster` 导致登录页空白的问题
- [x] 前端页面（第二批）：组织 `/orgs` 与运营分析 `/analytics` — **Playwright 复核 7/7 PASS**（截图见 `data/e2e/screenshots/`，脚本 `data/e2e/verify_pages.py`；最新全量 **37/37 PASS**）
- [x] 前端页面（第三批）：AI 助手 `/assistant`、我的数据 `/account`、Webhook `/webhooks` — **Playwright 全流程 13/13 PASS**（真实后端 + `VITE_MOCK=false`，0 console error）
- [x] 社区互动：点赞 `/reactions`、收藏 `/bookmarks`、关注 `/follows`（含关注动态）、主题投票 `/topics/:id/poll` + 投票/撤票；唯一索引幂等，租户隔离
- [x] 公开门户与 SEO：服务端渲染 `/public/portal/topics|topic/:id|wiki/:slug`（canonical、hreflang、JSON-LD、XSS 转义）、sitemap.xml、robots.txt、RSS；nginx 映射见 `OPS_RUNBOOK.md`
- [x] 附件：`POST /attachments`（10MB、MIME 白名单、真实内容嗅探）、公开下载/私有鉴权、主题附件列表、删除；portal 展示下载链接
- [x] 编辑历史：topic/reply 更新前写 `biz_revision` 快照，作者/超管可查；删除主题/回复级联清理关联数据
- [x] 账号安全：TOTP 2FA（登录守卫 + `/security`）+ 邮箱验证（验证邮件/链接/重发）；框架 auth 有最小补丁，升级需重应用
- [x] 社区激励：徽章 + 排行榜（主题/回复/获赞）；通知 SSE 实时未读；每日邮件摘要
- [x] 用户屏蔽：`/blocks`（幂等、不可屏蔽自己），论坛列表/详情/关注动态过滤，屏蔽后禁止私聊与发消息
- [x] 主题合并：`POST /topics/:id/merge`（仅超管；移动回复、清理源互动、目标统计重算、源主题 portal 301 跳转），管理页 `/moderation`
- [x] 邮件订阅：主题/分类订阅、站内通知 + 邮件（偏好开关）、断链清理；页面 `/subscriptions`
- [x] 举报申诉：被处置内容作者可申诉，管理员接受后恢复内容并重算统计；页面 `/appeals`
- [x] 2FA 恢复码：`/security` 生成 10 个一次性恢复码（只显示一次、sha256 存储、并发一次性消费），登录/关闭 2FA 均可用；关闭 2FA 自动清空
- [x] 通知中心：`/my-notifications` 聚合站内通知、未读计数、标记已读；举报结果四语本地化
- [x] 关注分类：feed 汇总被关注用户与分类；星标关注与铃铛订阅职责分离
- [x] 收藏备注：`/bookmarks/note`（≤500 字），收藏页可编辑
- [x] 处置结果通知：举报处置后通知举报人
- [x] AI 历史与反馈：历史只存元数据；回答后 👍/👎，历史可补评
- [x] 操作审计：2FA 开关、分类权限/删除、举报处置/删除、插件下载写入 `sys_oper_log`
- [x] 互动 5 类：👍😮🎉💡❤️，同目标互斥（切换自动清除），汇总返回 kinds/myKinds
- [x] 审核队列：`/review-queue`（状态/类型筛选、AI 建议、隐藏/删除/驳回），复用举报状态机
- [x] AI 配额：每日次数限额（默认 200，env 可调/置 0 不限）+ `/assistant/quota` 用量查询
- [x] 邮件退订：通知/订阅/摘要邮件带一键退订链接（HMAC token，180 天），偏好页可重新开启
- [x] AI 起稿：发帖页生成 3 个标题候选 + 正文草稿（`/assistant/write-suggestion`），一键填入表单
- [x] 时区：日期/时间按用户偏好时区格式化（`nex-timezone`），跨时区渲染已验证
- [x] AI 翻译入口：主题详情「AI 翻译」仅作者/超管，4 种目标语言，译文即时展示并可切回原文，同时写入译文表
- [x] 插件市场：`/plugin-market`（仅超管）读取可信 HTTPS 目录、sha256 校验下载、给出 CLI 安装命令；不解压不执行包内代码，默认拦截私网/回环（SSRF）
- [x] 管理端 i18n：框架 39 个模块与侧栏分组的 ja/ar 文案全量本地化（各 1636 键，占位符校验 + 页面验收 28/28）
- [x] 附件生命周期：定时清理目标已不存在的附件行与对象（`NEXFORUM_ATTACHMENT_CLEAN_INTERVAL`，默认 6h）
- [x] ADR：`adr/`（0001–0008；规范建议的 `docs/architecture/adr/` 属框架区不可写）
- [x] 发布产物：`build-release.sh` → `bin/nexforum-server` / `bin/nexforum-server-linux-amd64`（32–33MB，强制 `VITE_MOCK=false`，嵌入 SPA；启动/登录/门户/sitemap 实测 200）
- [x] 物理备份演练：`pg_dump -Fc` → 隔离库 `pg_restore` 验证（60 迁移 / 70 表），见 `OPS_RUNBOOK.md` 第 10 节
- [x] i18n：zh-CN / en-US / ja-JP / ar-SA 已接入并可切换（ar 为 RTL）；`i18n check --all` 前端 2178 key、后端 21 key，缺失 0；后端错误文案与邮件模板已本地化；语言切换/RTL 冒烟 8/8（页面级日/阿文案已翻译）
- [x] 前端论坛页 `/forum`（列表/详情/点赞/收藏/关注/投票/回复/附件/编辑历史/草稿自动保存）、`/bookmarks`、`/follows`；RTL 无横向溢出
- [x] Playwright 全流程 **37/37 PASS**（RTL 注入无横向溢出；语言包可切换；语义检索 API 冒烟通过）；API 冒烟 26/26 + 14/14 + 13/13 + 24/24（互动、附件、私有鉴权、RSS、XSS、屏蔽、合并、订阅邮件、申诉）
- [x] OpenAPI 3.0 契约 `api/openapi/openapi.yaml`：128 路径 / 180 操作，覆盖公开与鉴权接口、权限点与请求体；`data/ops/check_openapi.py` 可重复校验（YAML/路径参数/$ref）
- [x] 许可证扫描 `data/ops/licensecheck`：扫描实际被依赖的 Go 模块 + npm 依赖，0 强 copyleft；MPL-2.0 仅警告（保留声明）
- [x] 开发用 Docker Compose（PostgreSQL + Valkey）与后端 Dockerfile（本机无 Docker 时可用本地数据库）

## 未完成 / 已知风险（见 GAP_ANALYSIS.md 与 RELEASE_NOTES）

- 前端游客 SPA：框架 `AppRoutes` 全量 `RequireAuth`，游客通过服务端渲染门户浏览；框架提供公开路由后可迁移
- 真实外部服务凭据：SMTP、LLM、GitHub OAuth 已用真实凭据验证；Google OAuth 仍需在 Google Cloud 创建客户端；语义检索需配置 `NEXFORUM_EMBEDDING_*`（账号余额不足，当前 503 降级）
- 依赖安全：已升级 `pgx 5.9.2`、`x/net 0.60.0`、`x/text 0.42.0` 等并以 Go 1.27.3 构建，govulncheck 0 可达漏洞；合并区 go.mod 变更需在框架升级时核对保留
- 性能：2026-10-26 复测 200@10 零失败、QPS 511、P95 32ms（公开主题列表）；生产仍需按规模复测
- 语言：ja-JP / ar-SA 已接入并可切换（ar 为 RTL）；页面级、框架管理模块与侧栏分组均已本地化（机器翻译 + 占位符校验 + 页面验收），数据库字典项等业务数据仍为种子中文
- Docker：本机无 Docker，compose 未实跑
- pgvector：非必需（语义检索使用应用侧 embedding + Go cosine）；如需库内向量索引可另行启用
- 主题合并不可撤销、无 unmerge
- 竞品增强未做：插件/主题市场

## 目录约定

框架区与用户区划分见 `AGENTS.md`（框架区升级会覆盖，勿手改）。
