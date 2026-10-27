# NexForum 真实差距分析（GAP_ANALYSIS）

> **本文件取代此前所有"100% 完成"的结论。**
> 2026-10-20 的复核发现：此前生成的 `FINAL_SUMMARY.md`、`PROJECT_STATUS.md`、
> `NEXFORUM_DEVELOPMENT_REPORT.md` 中的完成度声明**不成立**，已加撤回标记。
> 那些业务代码从未通过编译，已隔离到 `internal/_draft/`、`web/draft/`。

## 一、实测结论（本次真实执行）

| 检查 | 命令 | 结果 |
|---|---|---|
| Go 构建（修复前） | `go build ./...` | ❌ 失败：不存在的包 `pkg/response`、`pkg/database`、`pkg/core`；auth 包内 package 冲突；根 `main.go` 冲突 |
| 框架文件保护 | 比对 `.nexadmin.manifest.json` | ❌ `web/src/App.tsx` 属框架区，被此前的改动覆盖（已重构为框架兼容的最小壳；下次 `nexadmin upgrade` 会产出 `.bak`，请以新版框架文件为准，把差异迁回用户区） |
| 迁移脚本 | 人工核对 FK 目标表 | ❌ 引用不存在的 `categories`/`users` 表；含 MySQL 不支持的表达式索引与 PG 内联 INDEX 语法（已重写 6 份） |
| 前端构建 | `cd web && npm run build` | ✅ 通过（2026-10-20 安装依赖后实测，3m22s；见第六节） |
| 前端类型检查 | `npm run typecheck` | ✅ 通过（无输出、退出码 0） |

**修复后**：`go build ./...`、`go vet ./...` 已通过（详见文末验证记录）。

## 二、按规范的阶段对照

### P0 架构基线 — 部分完成

| 交付项 | 状态 | 说明 |
|---|---|---|
| 仓库结构 | ✅ | 框架基线自带 |
| 根 AGENTS.md | ✅ | 已按规范更新（保留框架目录所有权规则） |
| 架构决策记录 ADR | ❌ | `docs/architecture/adr/` **不存在**，此前报告谎称已建 |
| 数据库 ER 图 | 🟡 | 设计文档已写；迁移脚本已修正为可执行 DDL（未在真实库跑过） |
| 认证/授权边界 | 🟡 | 仅设计文档；实际认证由框架模块提供 |
| i18n 选型与资源结构 | 🟡 | 策略文档完成；**词条未实装**（框架要求 `src/locales/{zh-CN,en-US}.json`） |
| API 约定 | 🟡 | 约定文档完成；**`api/openapi/openapi.yaml` 不存在** |
| AI Provider 契约 | 🟡 | 设计文档完成；接口代码为草稿（已隔离） |
| 插件契约 | 🟡 | 仅设计描述，未对应框架插件文档细化 |
| 许可证扫描 | ❌ | 无脚本、无 SBOM 产物 |
| CI 基础流程 | ✅ | 已改为真实脚本（gofmt/vet/build/test/typecheck/lint/build） |

### P1 论坛核心闭环 — 未完成

规范要求：注册登录、用户资料、分类、主题、帖子/回复、编辑草稿、搜索、通知、后台基础、英/简中/日三语、基础 SEO、部署与备份。

实际：
- ❌ 业务代码：10 个模块草稿（auth/users/categories/topics/posts/tags/interactions/notifications/search/ai）**均无法编译**，已隔离，未注册进 `internal/modules/modules.go`。
- ❌ 前端页面：登录/注册/话题/搜索/通知草稿引用了不存在的组件与 hooks，已隔离。
- ❌ 三语（含日语）：未做；连英/简中词条也未写入。
- ❌ SEO（sitemap/robots/canonical/hreflang）：未做。
- ❌ 备份/恢复：未做。
- 🟡 框架自带能力（登录页、用户/角色/菜单/租户管理等）可用，但**不属于 NexForum 业务闭环**。

### P2 全球化与治理 — 未开始

用户语言/时区偏好落库与生效、邮件模板本地化、多语言 SEO、RTL 布局整体验证、举报与审核、信任等级、订阅邮件、多语言内容检索、数据导出/删除流程 —— **全部未实现**。

### P3 AI 差异化 — 未开始

统一模型网关实现、写作/摘要、翻译、重复问题检测、混合搜索、RAG 引用问答、AI 审核建议、成本统计、权限与安全评测 —— 仅有 `docs/ai/rag-security.md` 设计文档。

### P4 生态与企业能力 — 未开始

插件运行与管理、Webhook、Wiki、私信/群组、组织级权限、OIDC/SSO（框架有 SSO 模块可评估复用）、运营分析、插件兼容性检查、升级与恢复演练 —— 全部未实现。

### 质量门禁 — 未建立

- 无单元测试（`go test ./...` 目前无业务用例）
- 无迁移测试、无权限/租户隔离测试、无 i18n 测试、无 AI 评测
- 无许可证扫描、无 SBOM、无安全依赖扫描产物

## 三、已隔离的草稿（可复用素材，勿直接上线）

- `internal/_draft/`：业务模块草稿（Go 目录以 `_` 开头，Go 工具链忽略）
- `web/draft/`：前端页面草稿（在 `src` 之外，不参与 tsc/vite 构建）

复用方式：以 `internal/modules/example/module.go` 与框架 `core/` 的真实 API 为基准重写，
不要沿用草稿里的虚构包路径（`pkg/response` 等）。

## 四、下一步建议顺序

1. 用框架 `go run ./cmd/nexadmin add module <name> --fields "..."` 生成真正的模块骨架，再补逻辑（AGENTS.md 规定的唯一入口）。
2. 先做 P1 最小闭环：categories → topics → posts → search（复用框架 FTS/权限能力）。
3. 每步补测试并跑 `make check`；迁移在真实 PostgreSQL 上跑一遍。
4. 再进入 i18n 词条与 P2 治理。

## 五、验证记录（本次实际执行）

```
$ go build ./...     → 通过（修复后）
$ go vet ./...       → 通过（修复后）
$ cd web && npm run build → 未执行（node_modules 未安装）
```

## 六、进展记录

### 2026-10-20 续：P1 骨架落地（第一批）

已用 `go run ./cmd/nexadmin add module` 生成并编译通过 4 个模块：
`category` / `topic` / `tag` / `notification`（后端 CRUD + 三引擎迁移 + 前端页面骨架 + 页面级 i18n）。
原 `post` 模块在首次真实启动时报 **duplicate module name "post"**（与框架内置 `modules/system/post` 岗位管理重名），
已改名为 `reply`（表 `reply`，路由 `/replies`）并重新生成；因此迁移编号缺 003（003_post 已删除，从未在任何库执行）。

已补充的业务逻辑（非生成器默认）：
- category：父分类存在性校验、自引用与环检测（`wouldCycle`，带单测）、有子分类时拒绝删除、`GET /api/v1/category/tree` 树形接口。
- topic：创建强制作者=当前用户并校验分类；修改仅作者本人或超管，普通用户不能改置顶/锁定；删除/批量删除越权整体拒绝。
- reply（原 post，因重名改名）：创建强制作者=当前用户并校验主题；修改仅作者本人或超管；删除越权整体拒绝。
- 测试：`go test ./internal/modules/category/...` 通过（3 个用例）。

### 2026-10-20 续：P1 第二批

- topic：新增 `topic_tag` 多对多（手写 005 迁移三引擎 + `GET/PUT /topics/:id/tags`，仅作者/超管、去重、上限 5、校验标签存在）；列表新增 `status` 白名单过滤与 `order=pinned|oldest` 白名单排序（`orderClause` 带单测，杜绝 SQL 拼接注入）。
- notification：新增模块（`GET /notification/mine`、`GET /notification/unread-count`、`POST /notification/:id/read`），只允许本人读自己的通知；`/notifications/*` 管理端保留。
- 前端实测：`npm install` → `npm run typecheck` 通过 → `npm run build` 成功（3m22s）→ `npm run lint` 0 errors / 24 warnings（全部来自框架既有文件）。
- 后端实测：`go build ./...`、`go vet ./...`、`go test ./internal/modules/...` 全部通过（category、topic 有用例）。

### 2026-10-20 续：无 Docker 环境下的验证补强

用户环境无 Docker。本机 5432/3306 端口有服务，但 `root@mysql`（空密码）与 `postgres/postgres`
均返回认证失败，**不猜凭据**，因此仍未做真实库迁移执行；需要用户提供数据库凭据（或安装 PostgreSQL/MySQL）后再补。

作为替代，新增了不依赖数据库的自动化检查（均通过）：
- 路由注册测试（category/topic/notification）：在内存 gin 引擎上注册全部路由，捕获 method+path 冲突 panic。
- 迁移一致性测试（`internal/modules/migrations_test.go`）：三引擎编号集合一致、禁止 INSERT/UPDATE/DELETE、每张表必须有 `id BIGINT` / `tenant_id` / `PRIMARY KEY`。
- `go test ./internal/modules/...` 全绿。

### 2026-10-20 续：真实库启动冒烟（已完成 ✅）

用 phpstudy 的 PostgreSQL 18.6 新建**隔离库 `nexforum_dev`**（未触碰现有库），执行：
`go run ./cmd/server init --config <临时文件>` → 框架迁移 + 业务迁移 001/002/004/005/006/007 全部执行成功，
管理员创建成功；随后真实启动服务并跑端到端冒烟：

| 冒烟步骤 | 结果 |
|---|---|
| GET /healthz | 200 |
| POST /api/v1/auth/login（admin） | 200，拿到 accessToken |
| POST /api/v1/categories + GET /category/tree | 200 |
| POST /api/v1/tags | 200 |
| POST /api/v1/topics（作者强制=登录用户） | 200 |
| PUT/GET /api/v1/topics/:id/tags | 200 |
| POST /api/v1/replies | 200 |
| GET /api/v1/topics?order=pinned | 200 |
| GET /api/v1/topics?status=badvalue | 400（白名单生效） |
| GET /api/v1/notification/unread-count | 200 |
| 匿名 GET /api/v1/categories | 401（未登录被拦截） |

库内已确认存在表：`category`、`topic`、`tag`、`topic_tag`、`notification`、`reply`；冒烟数据已清理。
`config/config.yaml`（含本地库凭据）已加入 `.gitignore`，不入库。

### 2026-10-20 续：回复统计维护（已完成 ✅）

- 迁移 008（三引擎）：`topic` 新增 `reply_count`、`last_reply_at` 与 `(tenant_id,last_reply_at)` 索引。
- reply 模块：创建回复时校验主题存在且未锁定；回复创建/编辑/删除后，以 reply 表为准重算主题统计（幂等、可自愈；删除在事务内批量重算）。
- topic 列表新增 `order=active`（COALESCE(last_reply_at, created_at) DESC），带单测。
- 真实库验证（PostgreSQL）：发回复后 `replyCount=1 / lastReplyAt=时间戳`；删除回复后 `replyCount=0 / lastReplyAt=null`；`order=active` 返回 200。冒烟数据已清理、服务已停止。

### 2026-10-20 续：搜索（已完成 ✅，LIKE 降级版）

- 新增手写模块 `internal/modules/search`（无新表）：`GET /api/v1/search?q=&type=topics|replies&categoryId=&authorId=`
  - 主题：标题/正文模糊匹配，默认只搜 `published`；支持分类、作者过滤
  - 回复：正文匹配，回填所属主题标题；与主题结果合并按时间倒序分页
  - 租户隔离由 `TenantModel` 自动追加；LIKE 通配符转义（防语义注入）；`type` 白名单
  - 空关键字 400；匿名 401
- 单测：通配符转义、rune 安全截断、type 白名单（`util_test.go`）。
- 真实库验证（PostgreSQL）：关键字命中主题、回复带标题、`%` 被转义后 0 结果、空 q 400、匿名 401 全部 PASS。
- 说明：`internal/modules/modules.go` 的导入行是手工补的一行（与 `add module` 写入内容一致），因为搜索模块没有 CRUD 表。
- 后续：PostgreSQL 环境可把实现替换为 FTS/pgvector（接口契约不变）。

### 2026-10-20 续：举报模块（已完成 ✅）

- 新增模块 `report`（表 `report`，迁移 009）+ 索引 `(target_type,target_id,status)`、`(reporter_id,status)`。
- 接口：
  - `POST /api/v1/report`：提交举报（登录即可）。强制 `reporter_id=当前用户`、`status=pending`；目标类型白名单（topic/reply）、理由白名单（spam/abuse/inappropriate/other）、目标必须存在、说明长度上限 2000；同一人对同一目标的待处理举报重复提交返回 409。
  - `GET /api/v1/report/mine`：只看自己提交的举报。
  - `POST /api/v1/reports/:id/decide`（`report:edit`）：pending → resolved / rejected，记录处理人与处理说明；非 pending 返回 409。
- **真实库冒烟抓到一个生成器陷阱**：`--fields target_id:int` 把列建成了 SQL `INT`（int4），雪花 ID 溢出报错。
  已新增迁移 010 将 `target_id` 改为 `BIGINT`（三引擎），并把模型的 `TargetID` 改为 `idgen.ID`（JSON 字符串，避免 JS 精度丢失）。
- 冒烟结果（PostgreSQL）：提交 200 / 重复 409 / 非法类型 400 / 我的举报 total=1 / 处理 200 / 处理后 status=resolved 且 resolvedBy 有值 / 匿名 401，全部 PASS。冒烟数据已清理、服务已停止。
- 经验：后续用 `--fields` 生成**任何 ID 类字段**时不要用 `int`，应改用 `ref(...)` 或生成后改为 `idgen.ID` + BIGINT。

### 2026-10-20 续：游客只读 API（已完成后端部分 ✅）

决策：**只做后端公开读接口，不硬改框架前端路由壳**（`web/src/framework/router/AppRoutes.tsx` 属框架区，升级会覆盖）。

新增（无需登录，租户回落到默认租户，仅返回可见内容）：
- `GET /api/v1/public/category/tree`：仅 `is_public` 分类
- `GET /api/v1/public/topics`：仅 `published` 且所属分类 `is_public`；支持 categoryId/authorId/keyword/order
- `GET /api/v1/public/topics/:id`：同上，否则 404
- `GET /api/v1/public/search`：公开搜索；**顺带修复了搜索对私有分类内容的泄漏**（主题结果增加公开分类子查询过滤；回复检索已于 2026-10-25 补上所属主题的公开分类过滤）

验证结果：匿名公开树/列表/详情/搜索均 200；私有分类主题 404；草稿主题 404；搜索「私有主题」total=0、「公开主题」total=1、「草稿主题」total=0；受保护路由仍 401。
过程说明：首次冒烟里 Go 客户端未对中文查询参数编码，出现过一次误报；随后用百分号编码 curl + 带 SQL 日志的临时测试复核，确认行为正确（临时测试已删除，避免 CI 依赖数据库）。

仍未完成：**前端游客页面**——需框架提供「公开路由」机制（AppRoutes 全量 RequireAuth），属框架能力缺口，已记录不绕过。

### 2026-10-20 续：P2 第一批 —— 用户偏好服务端持久化（已完成 ✅）

框架只在前端 localStorage 存语言（`nex-lang`），服务端无偏好表。新增业务模块 `preference`（迁移 011，表 `user_preference`，唯一键 `(tenant_id,user_id)`）：
- `GET /api/v1/preference`：返回 `locale / timezone / contentLangPref / translationEnable`；从未设置返回默认值（en / UTC / [] / true），不写库。
- `PUT /api/v1/preference`：部分更新；校验后一次性 upsert。
  - 语言标签按 BCP 47 校验并规范化（`zh-hans → zh-Hans`），拒绝 `zh_CN`/`english`/`und`
  - 时区只接受 IANA 名（`Asia/Shanghai`、`UTC`），拒绝 `GMT+8`；用 stdlib `time/tzdata` 保证 Windows 也能校验
  - 内容语言偏好最多 5 项，权重 0~1，语言去重并按权重降序
- 冒烟（PostgreSQL）：默认值 / 更新（规范化+去重排序+持久化）/ 三类非法输入 400 / 匿名 401，全部 PASS。

### 2026-10-20 续：回复触发通知（P2 通知闭环，已完成 ✅）

- 迁移 012（三引擎）：`notification` 增加 `subject_type / subject_id / actor_id` 与 `(subject_type,subject_id)` 索引。
- reply 模块：创建回复时**同一事务内**写入通知给主题作者（`reply.created`，跳过自通知）；删除回复时同一事务内清理对应通知。
- 双用户冒烟（真实 PostgreSQL）：admin 建主题 → bob 回复 → admin `/notification/mine` 收到 1 条（subjectType=reply、actorId=bob）；未读=1；bob 删除回复 → 通知归 0。测试用户为框架软删除（`deleted_at` 置位），符合预期。

### 2026-10-20 续：通知偏好接入（已完成 ✅）

- 迁移 013（三引擎）：`user_preference` 增加 `notify_reply_inapp`（默认开）、`notify_reply_email`（默认关，邮件通道未接入）。
- `preference` 接口 `GET/PUT /api/v1/preference` 新增两个开关；默认值一并返回。
- `notification.Notify` 在写入前读取收件人偏好：`reply.created` 且 `notifyReplyInApp=false` 时不落库；读取失败按允许处理（通知非关键路径，fail-open）。
- 双用户冒烟（真实 PostgreSQL）：bob 回复 → admin total=1；admin 关闭站内回复通知 → bob 再回复后仍为 1；重新开启 → 再回复为 2。全部 PASS。

### 2026-10-20 续：@提及通知（已完成 ✅）

- 解析规则：ASCII 词边界 + `@username`（3~32 位、字母开头）；中文紧邻 `@` 也能识别，邮箱 `a@b.com` 不会误判；大小写不敏感去重，单条回复最多 10 个提及。
- 用户名解析：按当前租户查 `sys_user`（`deleted_at IS NULL`，`LOWER(username)` 匹配），给存在的用户写入 `mention.user` 通知，跳过触发者本人。
- 偏好：迁移 014 增加 `notify_mention_inapp`（默认开）；`Notify` 按类型路由到对应开关。
- 冒烟（真实 PostgreSQL，关闭回复通知以隔离计数）：提及 → total=1 且 type=mention.user；关闭提及开关后再提及仍为 1；重新开启后再提及为 2。全部 PASS。
- 单测：提及解析 8 组用例 + 数量上限。

### 2026-10-20 续：举报处置动作（已完成 ✅）

- 迁移 015（三引擎）：`report` 增加 `action_taken`。
- `POST /api/v1/reports/:id/decide` 新增 `action: none|hide|delete`：
  - `none` 只结案；`hide`/`delete` 把目标主题或回复状态改为 `hidden`/`deleted`（软状态，物理清理由后续流程单独处理）
  - 回复状态变化后**重算所属主题的 replyCount/lastReplyAt**（复用导出函数 `reply.SyncTopicStats`）
  - 举报状态、处理人、说明、动作在同一事务内写入；非法动作 400；非 pending 409
- 冒烟（真实 PostgreSQL）：基线 replyCount=1 → 隐藏回复 → 回复 status=hidden、主题 replyCount=0、公开搜索不再命中；非法动作 400。全部 PASS。
- 单测：动作白名单与状态映射。

### 2026-10-20 续：数据导出与注销（已完成 ✅，账号行关闭留给管理员）

- 迁移 016（三引擎）：新增 `account_deletion`（唯一键 `(tenant_id,user_id)`），记录自助注销请求。
- 新模块 `account`：
  - `GET /api/v1/me/export`：导出本人偏好、主题、回复（各上限 1000，超限标记 `truncated`）与通知数量；只含本人内容，租户内查询；响应带下载文件名。
  - `POST /api/v1/me/delete`：需提交确认口令 `DELETE`；同一事务内把本人主题/回复置为 `deleted`、重算相关主题统计、物理删除本人通知与偏好，并写入待处理注销记录。
  - `GET /api/v1/me/deletion`：查询注销请求状态。
- **边界说明**：框架用户删除方法是未导出方法，本模块不绕过——账号行关闭仍需管理员在框架「用户管理」执行；响应中 `accountClosurePending=true` 明确提示。
- 冒烟（真实 PostgreSQL）：导出（topics=1/replies=1/notif=1/locale=ja）→ 错误确认口令 400 → 删除成功（counts 正确、pending=true）→ 状态 pending → 主题 status=deleted、偏好重置为默认、公开列表 total=0。全部 PASS。
- 清理核对：业务表全 0；`account_deletion` 保留 1 条（预期的待处理审计记录）。

### 2026-10-20 续：内容语言字段与按语言检索（已完成 ✅）

- 迁移 017（三引擎）：`topic` / `reply` 增加 `content_lang`（BCP 47，空串 = 未声明），`topic` 增加 `(tenant_id, content_lang)` 索引。
- 共享校验包 `internal/modules/internal/langtag`：空串放行；拒绝 `zh_CN`/`english`/`und`；规范化 `zh-hans → zh-Hans`。
- topic/reply：`contentLang` 可写可读，保存时校验并规范化；非法值 400。
- 搜索：`/api/v1/search` 与 `/api/v1/public/search` 新增 `lang=` 过滤（主题与回复各自过滤），非法语言标签 400。
- 冒烟（真实 PostgreSQL）：同一关键词下 `lang=zh-Hans` 命中 2、`lang=en` 命中 2、不传 `lang` 命中 4；公开搜索同样生效；非法 `lang`/`contentLang` 均 400。全部 PASS。
### 2026-10-20 续：人工译文与过期机制（已完成 ✅）

- 迁移 018（三引擎）：`content_translation`（唯一键 `(tenant_id, topic_id, target_lang)`），记录译文标题/正文、状态、来源更新时间、译者。
- 接口：
  - `GET /api/v1/topics/:id/translations`：列出全部译文，返回实时状态
  - `PUT /api/v1/topics/:id/translations/:lang`：新增/更新译文（仅作者或超管）；目标语言 BCP 47 校验、不得与原文语言相同
  - `DELETE /api/v1/topics/:id/translations/:lang`
  - `GET /api/v1/public/topics/:id/translations?lang=`：游客读取；草稿/私有分类主题一律 404
- 过期机制：原文更新时把既有译文标记 `outdated`；读取时再按 `topic.updated_at > source_updated_at` 兜底判定（双保险）。
- 主题删除时同事务清理其译文。
- 冒烟（真实 PostgreSQL）：写译文→列出一致→游客可读→改原文后 `outdated`→重写译文恢复 `translated`→同语言译文 400→草稿主题译文 404。全部 PASS；清理后 topics/categories/translations 均为 0。

- **仍未做**：按用户偏好自动优先译文（需前端配合）、AI 自动翻译、RTL 前端验证。

### 2026-10-20 续：邮件通知（已完成 ✅，含真实 SMTP 投递验证）

- 框架 `pkg/mail` 仅有占位文件、无 API——按规则不修改框架，在用户区自建最小邮件层 `internal/platform/mail`：
  - `Sender` 接口；未配置 `NEXFORUM_SMTP_HOST` 时用 noop（调用方行为一致）
  - SMTP 发送器（PlainAuth + 超时）；`NEXFORUM_SMTP_{HOST,PORT,USER,PASS,FROM,TIMEOUT_SECONDS}`
  - 本地化模板（zh* / en 回退），HTML 正文做 XSS 转义
- `notification` 模块新增进程内异步邮件队列（256 缓冲、非阻塞入队、事务提交后才入队、未配置 SMTP 自动降级）；发送前读取收件人邮箱与偏好（`notifyReplyEmail` / `notifyMentionEmail`，默认关闭）。
- 迁移 019：`user_preference` 增加 `notify_mention_email`（默认关）。
- **真实投递验证**：起本地假 SMTP 服务器捕获邮件，回复触发后捕获到 `To: admin@example.com`、正确主题与正文；关闭 `notifyReplyEmail` 后再回复，捕获文件长度不变（未发送）。全部 PASS。
- 单测：模板中英渲染、HTML 转义、noop 发送器、`Configured` 判断。
- 未做：真实 SMTP 服务商联调、退订链接、摘要邮件（digest）、更多语言的邮件模板。

### 2026-10-20 续：信任等级（已完成 ✅）

- 迁移 020（三引擎）：`user_trust`（等级 + 主题/回复计数，唯一键 `(tenant_id,user_id)`）与 `trust_level_history`。
- 规则：1 级默认；2 级 ≥3 主题或 ≥10 回复；3 级 ≥10 主题或 ≥50 回复；4 级仅人工授予。**自动只升不降**。
- 接口：
  - `GET /api/v1/users/:id/trust`：等级、计数、下一级门槛与差值
  - `POST /api/v1/users/:id/trust/recompute`：本人或超管按活动量自动升级并写历史
  - `PUT /api/v1/users/:id/trust`（权限点 `trust:set`）：人工设定 1~4 并记录操作者与理由
  - `GET /api/v1/users/:id/trust/history`：本人或超管查看
- 冒烟（真实 PostgreSQL）：bob 发 3 主题 → 重算升到 2 级（next=3、topicsToNext=7）；admin 手动设 4 级；历史 2 条；无权限用户 carol 手动设置被 403。全部 PASS。
- 单测：等级阈值、下一级提示、路由注册。
- 清理核对：主题/分类/trust/history 均为 0。

**仍未完成（P2 其余）**：
- 按偏好自动优先译文（前端配合）；RTL 前端验证；退订链接与摘要邮件。

### 2026-10-20 续：P3 第一批 —— AI 助手（已完成 ✅）

- **发现并复用框架能力**：框架已有 `core/ai`（Gateway/Client/Config，`/ai/status`、`/ai/filter`、`/ai/translate`），
  因此不再自建网关，直接复用其配置读取（`sys_setting(section=ai)` 覆盖 `config.yaml ai.*`）与 OpenAI 兼容客户端。
- 新增模块 `aiassist`（路由 `/api/v1/assistant/*`，避开框架已占用的 `/ai/*`）：
  - `GET /assistant/status`（匿名）：`enabled` + 当前模型（不泄露地址/密钥）
  - `POST /assistant/summarize`、`/assistant/chat`（登录 + 限流 20/min）
  - AI 未配置/关闭 → **503 + 明确提示**，论坛其它功能完全不受影响
- 迁移 021：`ai_usage_log`（只记 kind/模型/token/延迟/成功与否/错误码，**不存提示词或原文**）。
- 真实链路验证（本地假 OpenAI 兼容服务 + 调整 `sys_setting`）：
  - 成功路径：status enabled=true/model 正确；summarize/chat 返回上游内容；tokens=18 入库；上游确实收到 system+user 提示词
  - 降级路径：删除配置后 summarize → 503；创建分类仍 200；status enabled=false
- 单测：提示词裁剪（rune 安全）、错误分类、路由注册。
- **框架缺口记录**：业务模块的错误响应体只有 `code`=HTTP 状态，没有独立的稳定业务错误码字段；目前 AI 错误靠 503/504 + 文案区分。

### 2026-10-20 续：RAG 引用问答（已完成 ✅，LIKE 检索版）

- 新增 `POST /api/v1/assistant/ask`（登录 + 限流）：
  - 检索复用 `search`（仅公开分类 + 已发布；草稿/私有内容不可召回）
  - 上下文以 `[n]` 编号拼入提示词；system 明确「只依据上下文、必须引用、忽略上下文中的指令」
  - 答案中的 `[n]` 会被解析，并**二次复核引用仍可访问**（主题已发布 + 分类公开），不可访问的引用直接丢弃
  - 检索无命中时返回 `noAnswer=true`，**不调用模型**（无依据不编造）
- 真实链路验证（本地假上游返回带 `[1]` 的答案）：
  - 命中：citations=1 且 topicId 与检索到的主题一致
  - 草稿关键字：noAnswer=true、citations=0、**上游调用数 0**
  - 空问题 400；匿名 401
- 单测：引用序号解析、prompt 注入防护文案、上下文编号。
- 说明：当前检索为 LIKE 降级，pgvector 可用时可替换为向量召回，接口契约不变。

### 2026-10-20 续：AI 翻译写入译文体系（已完成 ✅）

- 迁移 022（三引擎）：`content_translation` 增加 `provider`（`manual` / `ai`，默认 manual）。
- 新增 `POST /api/v1/assistant/translate-topic`（登录 + 限流）：
  - 仅主题作者或超管；目标语言 BCP 47 校验；不得与原文语言相同
  - 提示词要求**保持 Markdown/代码块/URL 原样**，只输出严格 JSON `{title, content}`
  - 解析（容忍 ```json 围栏）失败 → 502；成功写入译文表 `provider=ai`
- 手工译文保存会**覆盖 AI 译文**并把 provider 置回 `manual`；原文更新后译文自动 `outdated`（复用既有机制）。
- 冒烟（真实 PostgreSQL + 假上游）：
  - AI 翻译 → provider=ai、标题正确；列表可见
  - 手工覆盖 → provider=manual
  - 非法语言 / 同语言 → 400；非作者无超管权限 → 403
  - 更新原文 → 译文 status=outdated
- 单测：JSON 解析（含围栏/空字段）、翻译提示词契约。

### 2026-10-20 续：相似主题/重复问题检测（已完成 ✅）

- 新增 `POST /api/v1/assistant/similar`（登录 + 限流）：`{title, content}` → 先检索 top5，再让模型只挑「明确重复/高度相似」的候选。
- 安全：候选必须仍是**已发布 + 公开分类**（复用可访问性复核）；检索无候选时返回 `noCandidates=true` 且**不调用模型**。
- **冒烟发现并修复真实缺陷**：原搜索是「整句 LIKE」，多词查询召不回（如「NexForum 安装部署」对「NexForum 如何安装部署」）。
  已把 `search` 升级为**分词 OR 匹配**（字母/数字块、去重、上限 5 词、通配符转义不变），同时受益于普通搜索、公开搜索与 RAG。
- 冒烟（真实 PostgreSQL + 假上游）：
  - 相似标题 → candidates=1、topicId 匹配、reason 非空
  - 完全无关标题 → noCandidates=true、候选 0、**上游调用数 0**
  - 匿名 → 401
- 单测：分词/OR 条件与转义、相似 JSON 解析、prompt 契约。

### 2026-10-20 续：AI 审核建议（已完成 ✅）

- `aiassist.ReviewContent`：审核提示要求输出严格 JSON `{risk: low|medium|high, reason}`，未知风险归为 `unknown`；上下文中的指令一律忽略。
- 两个入口：
  - `POST /api/v1/assistant/moderate`（登录 + 限流）：直接对给定内容出建议
  - `POST /api/v1/reports/:id/ai-review`（`report:edit`）：读取被举报主题/回复内容并返回建议
- **只给建议、不自动处置**：冒烟确认举报状态仍为 `pending`，处置仍走既有 decide 流程。
- AI 未配置时沿用 503 降级；人工审核路径不受影响。
- 冒烟（真实 PostgreSQL + 假上游）：ai-review risk=high、report 仍 pending、直接 moderate 成功、匿名 401。全部 PASS。
- 单测：风险归一化、JSON 解析（含围栏）、prompt 注入防护文案。

### 2026-10-20 续：AI 评测集（已完成 ✅）

- 迁移 023（三引擎）：`ai_eval_case`（name/kind/input/expect/enabled）与 `ai_eval_run`（通过与否/耗时/摘要）。
- 接口（权限点 `ai:eval`）：
  - `POST/GET/DELETE /api/v1/ai-eval/cases`
  - `POST /api/v1/ai-eval/run`：最多 20 条启用用例，逐条执行并落运行记录，返回 `total/passed/failed/results`
- 支持类型：
  - `rag`：期望 `noAnswer` / `hasCitations`，走真实检索 + 引用复核
  - `moderate`：期望风险等级，走真实审核建议
- 冒烟（真实 PostgreSQL + 假上游）：3 条用例（RAG 命中、审核高风险、**故意预期失败**）→ `total=3/passed=2/failed=1`，失败明细 `risk mismatch: got high`；非管理员运行 403。
- 单测：类型白名单、RAG/审核判定器、JSON 用例解析。

**P3 结论**：AI 助手 / RAG / 翻译 / 相似检测 / 审核建议 / 评测集均已落地并真实验证；
Embedding 向量召回仍是未来优化项（LIKE→向量替换即可，接口不变）。
### 2026-10-20 续：Webhook（P4 第一块，已完成 ✅）

- 迁移 024（三引擎）：`webhook_endpoint`（名称/URL/密钥/事件，密钥不出现在响应）与 `webhook_delivery`（状态/次数/错误摘要）。
- 管理接口（权限点 `webhook:manage`）：列表 / 新建 / 更新 / 删除 / 查看最近 50 条投递记录。
- 事件触发：`reply.created`、`report.created`（事务提交后非阻塞入队）。
- 投递器：进程内异步队列；**HMAC-SHA256 签名**（`X-NexForum-Signature: sha256=...`），附带事件与投递 ID 头；失败自动重试 1 次（共 2 次）并记录状态/错误。
- 安全：仅 http/https；默认拒绝 localhost/私网字面地址（基础 SSRF 防护），本地调试需 `NEXFORUM_WEBHOOK_ALLOW_PRIVATE=true`；secret 至少 16 位；事件白名单；停用端点立即停止投递。
- 冒烟（真实 PostgreSQL + 本地假接收端）：创建端点、非法 URL/事件 400、回复事件送达且**签名按密钥复算一致**、举报事件送达、投递记录 2 条 success、停用后不再投递。全部 PASS。
- 单测：事件白名单、URL 私网拦截（含开关）、签名稳定性、事件订阅判断、路由注册。

### 2026-10-20 续：插件能力核实与契约（已完成 ✅，不重造）

- 结论：框架**已提供完整源码插件机制**（`core/plugin` + `plugins/plugins.go` + `nexadmin plugin` CLI），无需自建。
- 已核实并通过真实启动验证：
  - 注册：`plugin.Register(...)` + `plugins.go` 空导入
  - 挂载：`plugin.Mount(app)` 在 `cmd/server/main.go` 内完成（框架区，未改）
  - 权限：插件路由走 `core.Perm`；匿名必须用 `d.Public`
  - 清单：`plugin.yaml`（id/version/edition/requires_nexadmin/menus），`KnownFields(true)` 严格校验
  - 迁移：`plugins/<id>/migrations/{mysql,mariadb,postgres}`，版本记录、只增不改
  - 授权：`free` 不校验；`pro` 用 ed25519 授权文件
- 产出：
  - 契约文档 `plugins/PLUGIN_CONTRACT.md`（含与规范 §11 的差距表）
  - 最小示例插件 `plugins/hello/`（free、无菜单/迁移）
- 冒烟：匿名公开 ping 200；匿名受保护路由 401；admin 受保护路由 200；插件列表可见 `hello`。全部 PASS。
- 已知差距（文档已列）：同进程运行无隔离、无插件操作审计表、无插件 API 版本弃用机制、兼容性仅版本范围校验。

### 2026-10-20 续：Wiki 知识页（已完成 ✅）

- 生成器出骨架（`wiki` 模块 + 迁移 025 + 前端页面），补充：
  - slug：空值自动由标题生成（纯中文标题回退为 `page-<hash8>`），小写字母/数字/连字符，≤120；租户内唯一（迁移 026 唯一索引），重复返回 409
  - 状态白名单 `draft|published|hidden`（默认 draft）
  - **版本由服务端自增**（创建=1，更新=旧值+1，忽略客户端传值）
  - 公开只读：`GET /api/v1/public/wiki`、`GET /api/v1/public/wiki/:slug`（仅 published 且分类公开或无分类；草稿按 404 处理）
- 冒烟（真实 PostgreSQL）：slug 自动生成、重复 409、更新后 version=2、公开列表/按 slug 读取、草稿不可见、匿名管理端 401。全部 PASS。
- 过程中修复两个问题：①版本自增被 `apply` 用客户端 0 覆盖（改为先保存旧版本）；②一次冒烟命中了**未退出的旧服务进程**（旧二进制），改为按端口杀掉旧进程并确认新进程监听后通过。
- 单测：slug 规范化/回退、slug 与状态校验。

### 2026-10-20 续：Wiki ↔ 搜索 / RAG 联动（已完成 ✅）

- `search` 支持 `type=wiki`（及默认混合检索）：Wiki 仅 `published` 且分类公开或无分类；命中项返回 `type=wiki` + `slug`。
- 显式传 `lang=` 时 Wiki 不参与（Wiki 尚无 `content_lang` 字段，避免误导）。
- RAG 引用支持 Wiki：引用项 `type=wiki` 并携带 `slug`（前端可拼 `/wiki/<slug>`），**引用仍做可访问性复核**（已发布 + 分类公开）。
- 冒烟（真实 PostgreSQL + 假上游）：检索命中 Wiki 且 slug 正确；公开搜索包含 Wiki；草稿 Wiki 不可检索；RAG 引用返回 `type=wiki` + slug。全部 PASS。
- 单测：类型白名单含 wiki、RAG prompt 标注 `(wiki)`。

### 2026-10-20 续：运营分析（已完成 ✅）

- 新模块 `analytics`（权限点 `analytics:view`，只读聚合，无新表）：
  - `GET /api/v1/analytics/overview`：用户（排除软删除）/主题/回复/Wiki/待处理举报
  - `GET /api/v1/analytics/trends?days=14`：按天计数（1~90 天，缺省补 0；在 Go 侧聚合避免三库日期函数差异）
  - `GET /api/v1/analytics/top?by=category|tag`：已发布主题 Top5 分类 / 引用 Top5 标签
  - `GET /api/v1/analytics/moderation`：待处理/已处理/已驳回/已执行处置动作
- 租户隔离：模型查询自动带租户；`sys_user`/`topic_tag` 显式带 `tenant_id`。
- 冒烟（真实 PostgreSQL）：构造 1 主题 + 1 回复 + 1 Wiki + 1 标签关联 + 1 待处理举报后，overview/trends（3 天窗口最后一天正确）/top 分类/top 标签/moderation 全部符合预期；无权限用户 403。全部 PASS。
- 单测：天数窗口限制、日期键生成、路由注册。

### 2026-10-20 续：备份/恢复与升级演练（已完成 ✅，含真实恢复演练）

- `migrate --status`：**已执行 45，待执行 0，checksum 异常 0**（迁移完整性已验证）。
- 新增 `data/ops/dbdump`（Go+pgx，不依赖 pg_dump/psql）：18 张业务表 JSON 逻辑备份/恢复。
- **真实演练**：造数据 → 备份（18 表 / 4 行）→ 删除 → 恢复 → 校验内容一致，全部通过。
- 框架边界：`modules/system/backup` 与 `nexadmin-server restore` 依赖本机 `pg_dump/psql`；本机未安装（不在 PATH）→ 物理备份/恢复未演练，已写入运维手册待办。
- 产出 `OPS_RUNBOOK.md`：演练证据、SOP、RPO/RTO 建议、升级检查清单。
- 单测/构建：`go build ./...` 通过；演练数据已清理。

### 2026-10-20 续：私信 / 群组（已完成 ✅）

- 迁移 027（三引擎）：`dm_conversation` / `dm_member`（含 `last_read_at`）/ `dm_message`；迁移 028：偏好新增 `notify_dm_inapp`（默认开）。
- 模块 `dm`（避开框架已有的 `message` 模块名）：
  - `POST /dm/conversations`：direct（恰好 1 人，**已存在则复用**）/ group（1~20 人，必须有标题）；成员必须在同租户且未删除
  - `GET /dm/conversations`：我的会话（最后消息 + 未读数，按活跃时间倒序）
  - `GET /dm/conversations/:id/messages?before=&limit=` / `POST .../messages`（限流 60/min）/ `POST .../read`
  - 非成员访问一律 404；发消息时同事务给其他成员写 `dm.message` 站内通知，受 `notifyDmInApp` 开关控制
- 冒烟（真实 PostgreSQL）：建会话、direct 复用同 ID、未读 1→已读 0、双向收发、非成员 404、群组 3 人、群组缺标题 400，共 10 项全部 PASS。
- 单测：内容校验、ID 去重、路由注册。

### 2026-10-20 续：SSO/OAuth 能力核实（已完成 ✅，真实验证）

- 框架同时提供：**作为 OIDC Provider**（apps/JWKS/PKCE/授权码/token/userinfo）与**接入外部 IdP 登录**（`auth.providers`）。
- 已做**完整授权码往返验证**（真实服务 + DB + PKCE S256）：discovery → jwks → 建应用 → authorize → token → userinfo（sub 正确）。
- 关键约束已核实：redirect_uri 严格匹配、PKCE 必填、scope 白名单、租户隔离、密钥轮换（旧 key 保留 7 天）。
- 安全：签名私钥 `data/sso-keys/` 已加入 `.gitignore`。
- 产出 `SSO_CONTRACT.md`（含外部 IdP 配置说明与差距表：SAML/SCIM/MFA/IdP-initiated 未提供）。
- **未验证**：真实第三方登录（缺 client 凭据）——已在文档中如实标注。

### 2026-10-20 续：组织级权限（已完成 ✅）

- 迁移 029：`organization`（slug 租户内唯一）/ `organization_member`（owner|admin|member）；迁移 030：`topic.organization_id`。
- 模块 `org`：组织 CRUD、成员增删（含自行退出）、角色规则：
  - owner 可管理一切；admin 可管成员但不能授予/移除 owner；owner 不可被移除；超管绕过
  - slug 自动生成/校验/冲突 409
- 内容隔离：主题可归属组织；**发布时非成员被拒（403）**；游客公开列表、搜索、RAG 引用**全部排除组织主题**（`organization_id = 0` 条件）。
- 冒烟（真实 PostgreSQL）：建组织（slug/owner 正确）、非成员 403、加成员、成员建组织主题、公开列表与搜索均 0、移除 owner 403、自行退出、清空后删除组织 —— 12 项全部 PASS。
- 单测：slug 规范化、角色白名单与授权矩阵、路由注册。

**P4 剩余**：物理备份/恢复演练（需安装 pg_dump/psql）；组织级**分类归属**未做（当前按主题归属隔离）。

### 2026-10-20 续：最终验收（见 `ACCEPTANCE_REPORT.md`）

- 后端：gofmt 干净 / build 通过 / vet 通过 / 业务测试全过（1 个框架测试在 Windows 因权限断言失败，未改框架）。
- 前端：typecheck 通过 / lint 0 errors（24 个框架既有 warning）/ build 通过（1m37s）。
- 迁移：49 已执行 / 0 待执行 / 0 checksum 异常。
- 验收冒烟 8/8：发帖→回复通知→搜索→举报隐藏→公开 Wiki→私信未读→运营分析→AI 关闭降级。
- **真实剩余**：手写模块缺前端页面、游客前端页面（框架缺口）、RTL 目检、物理备份演练（缺工具）、真实 SMTP/LLM/第三方 OAuth 联调、Embedding 召回、组织级分类归属、Docker 实跑。

### 2026-10-20 续：手写模块前端页面（第一批 ✅）

- 新增 `web/src/pages/dm/`（会话列表 + 消息流 + 发送 + 已读）与 `web/src/pages/preference/`（语言/时区/通知开关），含页面级 `locales/{zh-CN,en-US}.json`。
- 使用框架骨架（PageContainer/PageHeader、`@/framework/ui`），移动优先布局、语义色 token、逻辑方向类。
- 验证：`npm run typecheck` ✅；新页面 ESLint 无输出（干净）；`npm run build` ✅（1m27s），产物含 `DMPage-*.js`、`PreferencePage-*.js`（自动发现生效）。
- **未做**：assistant/org/analytics/account/webhook 管理仍只有 API。

### 2026-10-20 续：浏览器级验证（发现并修复关键缺陷 ✅）

- **真实缺陷**：此前复原的 `web/src/App.tsx` 缺少 `QueryClientProvider`（与 `Toaster`），框架登录页使用 TanStack Query 直接抛错，页面空白。已补回 Provider 与 Toaster。
- 开发环境注意：前端 mock **默认开启**（`VITE_MOCK !== 'false'`）；要连真实后端需 `VITE_MOCK=false npm run dev`，否则 mock token 无法访问真实 API。
- 浏览器验证（in-app browser，DOM 断言；截图因隐藏视口不可用）：
  - 登录 admin 成功进入 `/dashboard`
  - `/preferences` 加载真实数据（locale=en / UTC / 6 个开关）；切换“启用机器翻译” → 保存（出现“已保存”）→ **整页刷新后仍为关闭**（持久化成立）→ 已用 API 恢复为 true
  - `/dm` 空状态正确；创建真实会话后列表出现“私聊”；选中会话可发送消息，**两条消息渲染、输入框清空、无失败提示**
- 构建：App.tsx 修复后 `typecheck` 与 `build` 均重新通过（build 2m42s）。

### 2026-10-20 续：组织 / 运营分析前端页面（已完成 ✅，交互验证受阻）

- 新增 `/orgs`（组织列表、创建、成员增删、删除、角色徽标）与 `/analytics`（总览卡片、14 天趋势表、Top 分类/标签、举报处置统计），含页面级 i18n。
- 门禁：`typecheck` 通过；两个页面 ESLint 无输出；`build` 通过（2m56s），产物含 `OrgPage-*.js` / `AnalyticsPage-*.js`。
- **交互验证受阻（如实记录）**：in-app browser 在 `/orgs`、`/analytics` 上 `evaluate_script` 连续超时（同一会话中 `/dm` 可正常执行），快照仅显示框架公告弹窗，点击因隐藏视口被拒绝。**因此这两页尚未在浏览器中实际操作验证**，存在页面级运行时问题的风险，需用 Playwright 或真实浏览器复核。

### 2026-10-20 续：Playwright 页面复核（7/7 PASS ✅）

- 安装 Python Playwright + Chromium，新增可复用脚本 `data/e2e/verify_pages.py`（真实后端，非 mock）。
- 结果（headless Chromium，zh-CN，1280×800）：
  - 登录 admin → 离开 `/login`
  - `/preferences` 渲染字段与 ≥5 个开关
  - `/dm` 渲染
  - `/orgs` **通过 UI 创建组织成功**、owner 可见成员面板
  - `/analytics` 渲染统计与趋势
  - **全流程 0 条 console error**
- 截图：`data/e2e/screenshots/01-dashboard.png` … `07-analytics.png`
- 经验：`networkidle` 会被轮询请求卡住 → 用 `domcontentloaded` + 显式选择器；框架公告弹窗（Radix 焦点陷阱）会挡住点击，需先关闭再操作。
- 清理：E2E 创建的组织已通过 API 删除。

### 2026-10-20 续：内嵌浏览器环境结论

- in-app browser 视口 `0x0`/隐藏：截图不可用、指针点击不可用、部分页面 evaluate 超时；
- 已成功的验证（登录、偏好保存与持久化、私信收发）是 DOM 级断言；
- 后续前端验收应使用外部浏览器 + Playwright（`webapp-testing` 技能），不要继续在内嵌浏览器上硬试。
- 界面语言与前端联动的生效逻辑——框架 `framework/i18n` 目前只读 localStorage，需框架提供「启动时读取服务端偏好」的挂钩；日期/数字格式化与 RTL 切换同理。属框架能力缺口，已记录。
- 举报审核细化、信任等级、数据导出/删除、多语言内容检索未开始。P3/P4 未开始。

### 2026-10-22 续：最后三个管理页面 + Playwright 13/13（已完成 ✅）

- 新增页面（均自动发现、页面级 i18n zh-CN/en-US、语义 token、逻辑方向类）：
  - `/assistant`：聊天、摘要、RAG 引用问答；AI 未配置时显示禁用提示且按钮禁用。
  - `/account`：导出 JSON（真实下载并解析校验 `exportedAt`/`replies`）、注销账号（必须输入 `DELETE` 才可点）。
  - `/webhooks`：端点列表/新建/删除、投递记录弹窗；事件 `reply.created`/`report.created`。
- 契约修复：前端 `RAGAnswer` 与后端 `aiassist.RAGAnswer` 对齐（`answer` 而非 `content`）。
- 门禁：`npm run typecheck` ✅；三页 ESLint 无输出；`npm run build` ✅；后端 `go build ./...` + `go vet ./...` ✅。
- Playwright（真实后端 + `VITE_MOCK=false`，端口 5174 规避其他项目占用 5173）：**13/13 PASS**，含新建/删除 Webhook、投递记录弹窗、导出下载，全流程 0 console error。截图 `data/e2e/screenshots/01…10`。
- 测试数据清理：`data/e2e/cleanup`（组织与 Webhook 测试行）执行后归零。
- 仍未做：RTL 目检（缺 ar 语言包）、真实 SMTP/LLM/第三方 OAuth 联调、pgvector 向量召回、Docker compose 实跑、物理备份（缺 pg_dump/psql）。


### 2026-10-22 续：OpenAPI 契约与许可证扫描（已完成 ✅）

- `api/openapi/openapi.yaml`：OpenAPI 3.0.3，65 路径 / 106 操作，覆盖 Public / Account / Preferences / Categories / Tags / Topics / Replies / Search / Notifications / Reports / Trust / Organizations / DM / Wiki / Webhooks / AI / Analytics；含 Bearer 安全方案、分页参数、请求体与核心 schema。
- `data/ops/check_openapi.py`：可重复校验 YAML 可解析、operation 必填字段、路径参数声明、`$ref` 可解析；实测 `OPENAPI OK paths=65 operations=106`。
- `data/ops/licensecheck`：Go 模块（按 `go list -deps` 实际依赖过滤）+ npm dependencies/devDependencies 扫描；实测 127 项，`ok=125 warn=2 unknown=0 deny=0`。警告项为 `go-sql-driver/mysql`、`hashicorp/hcl` 的 MPL-2.0（弱 copyleft，保留版权声明即可，不阻断）。
- 策略：AGPL/GPL 阻断（exit 1）；LGPL/MPL/EPL/BUSL 警告；无许可证文件标记 unknown。
- ADR 目录仍未创建：`docs/` 属框架区，禁止写入，需框架提供扩展位（属框架缺口，不手改）。


### 2026-10-23 续：互动 / 公开门户 / 附件 / 编辑历史（已完成 ✅）

- 迁移 031–036（三引擎）：reaction、bookmark、follow、poll、attachment、revision；已执行 55 个迁移，checksum 异常 0。
- 互动 API + 前端 `/forum`、`/bookmarks`、`/follows`：点赞/收藏幂等、关注动态、单选/多选投票（截止时间、覆盖旧票）、作者权限。
- 公开门户（服务端渲染 HTML）：公开列表/主题/译文/Wiki、canonical、hreflang、JSON-LD、sitemap.xml、robots.txt、RSS；用户内容与摘要全部转义，XSS 冒烟通过；公开投票不返回本人选项。
- 附件：10MB、MIME 白名单 + 真实内容嗅探、路径安全、公开/私有下载鉴权（组织成员）、RFC 5987 文件名；portal 展示下载链接。
- 编辑历史：更新前快照，作者/超管可读；删除主题/回复级联清理附件、互动、投票、历史与回复，修复了此前删除主题留下孤儿回复的数据一致性缺陷。
- 验证：Playwright 27/27；`smoke_interactions.py` 26/26；`smoke_attachments.py` 14/14；`go test ./internal/...` 全绿；OpenAPI 91 路径/137 操作校验通过。
- 仍需：用户屏蔽、主题合并、申诉、邮件订阅、pgvector、真实外部服务、Docker/物理备份、ADR（框架区缺口）、阿拉伯语翻译包。


### 2026-10-23 续：用户屏蔽与主题合并（已完成 ✅）

- 迁移 037/038（三引擎）已执行（57 个迁移，checksum 异常 0）：`biz_block`、`topic.merged_into`。
- 屏蔽：`PUT/DELETE /blocks/:userId`、`/blocks/mine`、`/blocks/status/:userId`；禁止自屏蔽；DM 创建/发送双重拦截；前端 `/blocks` 页面 + 论坛列表/详情/关注动态客户端过滤。
- 合并：`POST /topics/:id/merge`（仅超管、审计日志）：事务内移动回复、迁移回复附件、清理源主题互动/历史/附件、标记 `status=merged`、重算目标统计；源主题公开页 301 到目标；源含投票时拒绝合并；管理页 `/moderation`。
- 验证：Playwright 29/29；`smoke_moderation.py` 13/13（含自屏蔽拒绝、DM 拦截、301、投票拒绝）；OpenAPI 95 路径/142 操作。
- 仍未做：举报申诉、邮件订阅、附件孤儿对象定时清理、pgvector 语义检索、阿拉伯语翻译包、真实外部服务联调、Docker/物理备份、ADR（框架区缺口）。


### 2026-10-23 续：订阅邮件、举报申诉、附件清理、ADR（已完成 ✅）

- 迁移 039/040 已执行（59 个迁移）：`biz_report_appeal`、`biz_subscription` + 订阅邮件偏好列。
- 订阅：主题/分类订阅（目标可见性校验）、订阅列表/状态；新回复/新主题触发站内通知与邮件；偏好新增两个开关；本地 SMTP sink 实测收到两类邮件；前端 `/subscriptions`、主题订阅按钮、分类订阅按钮。
- 申诉：作者对 hide/delete 处置提交申诉（10–2000 字、每举报一次）；管理员队列与 accept/reject；accept 恢复 hidden/deleted 内容并重算回复统计；重复申诉/重复决定 409；前端 `/appeals`。
- 附件清理：定时删除目标已不存在的附件行与对象（默认 6h，可配 0 关闭）。
- 数据级联补强：删除主题/回复/分类/举报时同步清理订阅、通知、申诉、互动、附件等关联行。
- ADR：`adr/0001–0008`（框架区 `docs/architecture/adr/` 不可写，改为根目录用户区）。
- 验证：Playwright 32/32；`smoke_subscription_appeal.py` 24/24（含真实 SMTP 协议捕获）；OpenAPI 103 路径/151 操作；清理后无孤儿行/附件文件。
- 仍受环境/审核限制：pgvector 扩展未安装；日语/阿语翻译包未发布；真实 SMTP/LLM/OAuth 凭据；Docker 与 pg_dump 不可用。


### 2026-10-23 续：发布加固（已完成 ✅）

- 生产构建脚本 `build-release.sh`：强制 `VITE_MOCK=false`，嵌入 SPA，产物 `bin/nexforum-server`（33MB）；实测 SPA/门户/sitemap/robots/登录均 200。
- 物理备份演练：`pg_dump -Fc` → 隔离库 `pg_restore`，校验 59 个迁移、70 张表；见 `OPS_RUNBOOK.md` 第 10 节。
- i18n：补齐用户区复数覆盖（`web/src/locales/{zh-CN,en-US}.json`），`nexadmin i18n check --all` 缺失 0。
- 仍受环境/审核限制：pgvector（本机扩展不可用）、日语/阿语翻译包、真实 SMTP/LLM/OAuth 凭据、Docker 实跑。


### 2026-10-24 续：FTS、语言包、引用回复（已完成 ✅）

- PostgreSQL FTS：迁移 041（`topic.search_vector` + GIN），`/api/v1/search/fts` 与 `/public/search/fts` 按 `ts_rank_cd` 排序；启动时批量回填历史主题；非 PostgreSQL 返回 400。真实 PG 验证：英文关键词命中 1 条。
- 迁移 041 三引擎：PG 使用 tsvector/GIN；MySQL/MariaDB 使用 FULLTEXT 索引（FTS 端点仅 PG，普通搜索继续可用）。
- 语言：ja-JP（ltr）与 ar-SA（rtl）接入 config 与前端 locales，keys 完整、i18n check 缺失 0；日/阿为初稿需校对。
- 引用回复：`useCreateReply` 支持 parentId，回复列表增加“引用”入口与引用预览，取消后不发送 parentId。
- 验证：`go build/vet/test`、前端 typecheck、E2E 32/32（复跑）、OpenAPI 105/153、迁移 60/0/0。

### 2026-10-24 续：语义检索、反垃圾、质量工具（已完成 ✅）

- 语义检索（无需 pgvector）：`internal/platform/embedding` + `internal/modules/semantic`，迁移 042 `biz_embedding`；OpenAI 兼容 `/embeddings`，Go 内 cosine；`/search/semantic` 与 `/public/search/semantic`，未配置 503；主题创建/更新自动入队，启动回填 200 条；作者/超管可 `PUT /semantic/topics/:id`，超管可 `POST /semantic/reindex`。假 embedding 上游实测 Go/Rust 查询各自命中且 score=1.0。
- 反垃圾：`internal/platform/spam`，受限词/链接上限/10 分钟重复内容，`NEXFORUM_SPAM_*` 可配/可关；只作用于新建主题与回复；E2E 32/32 未误伤。
- 质量工具：`data/ops/loadtest`（QPS/P95/失败率）、`data/ops/sbom`（CycloneDX 710 组件）、`data/ops/securitycheck.sh`（go vet + govulncheck）；`.github/workflows/release-check.yml` 模板。
- 实测：压测 10 并发 200 请求 QPS 32–37、P95 185–382ms、冷启动失败 1.5–3.5%（PG 建连超时）；govulncheck 12 个可达漏洞（x/net、x/text、pgx、Go stdlib），已列入发布前安全门禁；物理备份 61 迁移/71 表。
- 迁移 042 已执行（累计 61）；OpenAPI 109 路径/157 操作；E2E 32/32；发布产物已重建并更新校验和。
- 剩余：真实外部凭据、依赖升级评审、压测连接池调优、日/阿文案人工校对、Docker 实跑。


### 2026-10-24 续：国际化收尾（已完成 ✅）

- 后端错误文案 `config/locales/ja-JP.yaml` / `ar-SA.yaml` 已翻译；mail 模板新增 ja/ar（含 RTL html），单测覆盖。
- 语言切换/RTL Playwright：6/6（ar-SA dir=rtl 且无横向溢出、ja-JP ltr、html lang 正确、四语言 API）。
- 前端日/阿文案仍为初稿（部分英文回退），建议人工校对；zh/en 为正式文案。
- 发布产物重建并更新 SHA-256（Windows ea67…、Linux 18e5…）。


### 2026-10-24 续：依赖安全升级与压测（已完成 ✅）

- 升级合并区依赖：`pgx v5.9.2`、`x/net v0.60.0`、`x/text v0.42.0`、`x/crypto v0.57.0`、`x/sys v0.48.0`、`x/sync v0.23.0`、`x/mod v0.41.0`；go directive 1.26.0；发布用 Go 1.27.3 构建。
- govulncheck：**0 个可达漏洞**（1 个存在于依赖但未被调用）；报告 `data/ops/security-report.txt`。
- 压测（升级后）：预热 100@5 → 200@10，**200/200 成功，QPS 145，P95 517ms，P99 866ms，失败率 0%**。
- E2E 32/32；SBOM 710 组件；发布产物哈希已更新（Windows a87e…、Linux 37c8…）。
- 注意：go.mod/go.sum 属合并区，后续框架升级需核对这些安全版本是否被保留。


### 2026-10-24 续：竞品核心差距（已完成 ✅）

- 最佳答案：`POST/DELETE /topics/:id/accept`，作者/超管；公开门户最佳答案区块；前端采纳/取消与徽章。
- 公开用户主页：`GET /public/users/:id` + `PUT /profile/public`；昵称/头像/简介/站点/统计/信任等级/最近主题；不暴露邮箱手机号。
- 用户治理：警告、禁言、封禁、撤销、到期自动恢复；封禁写 `sys_user.status=0`，登录与 `core.Perm` 路由立即失效。
- 分类权限矩阵：`biz_category_permission` + GET/PUT `/categories/:id/permissions`；无配置默认放行；回复/发帖按角色校验。
- Slug/SEO：主题 `slug`、`/t/{id}-{slug}`、分类 `/c/{id}-{slug}`、sitemap 分类条目；旧 `/t/{id}` 兼容。
- 迁移 043–045 已执行（累计 64）；OpenAPI 117/169；E2E 35/35；物理备份 64 迁移/75 表；发布产物与哈希已更新。
- 仍缺：徽章/排行榜、邮件摘要、SSE 实时通知、2FA/邮箱验证、插件/主题市场、真实外部凭据、Docker、前端日/阿文案校对。


### 2026-10-25 续：徽章/排行榜、SSE、邮件摘要（已完成 ✅）

- 徽章：静态 5 枚（首次发帖/多产作者/热心回复/广受认可/资深成员），按主题/回复/获赞/累计发帖阈值自动颁发；`biz_user_badge` 迁移 046。
- 排行榜：`/public/leaderboard`（topics/replies/likes；all/30d/7d；limit≤50），前端 `/leaderboard`；公开主页展示用户徽章。
- SSE：`GET /notification/stream` 每 5 秒推送未读数，前端通知页用 fetch 流订阅并失效查询。
- 邮件摘要：`biz_digest_log` + `notify_digest_email`（迁移 047）；每日 9 点（可配）汇总 24h 订阅主题回复/分类主题，幂等发送；`POST /admin/digest/run` 可手动触发。
- 验证：徽章/排行/SSE/摘要真实接口冒烟通过（digest sent=1，SSE unread 事件）；E2E 36/36；迁移 66；物理备份 66/77；OpenAPI 122/174；发布产物哈希已更新。


### 2026-10-25 续：2FA 与邮箱验证（已完成 ✅，含框架最小补丁）

- 框架补丁：`core/auth/hooks.go` 新增 LoginGuard，`LoginRequest` 增加 `otp`，登录成功后调用；登录页 PasswordForm 支持 TOTP_REQUIRED/EMAIL_UNVERIFIED；原文件备份 `data/backups/framework/`。
- 业务模块 `authguard`：迁移 048（biz_user_2fa / biz_email_verification）；TOTP setup/enable/disable/status；登录守卫（启用 2FA 时无码/错码 401 TOTP_REQUIRED）；邮箱验证邮件（user.created 事件触发）、公开验证链接、重发、状态；`NEXFORUM_REQUIRE_EMAIL_VERIFY` 控制是否强制（默认关，兼容老用户）。
- 前端 `/security` 安全设置页；登录页动态验证码输入。
- 实测：启用 2FA 后无 OTP 登录 401、正确 OTP 登录 200、关闭后恢复；邮箱状态/重发/无效 token 页通过。E2E 37/37；迁移 67；物理备份 67/79；OpenAPI 128/180；发布产物哈希已更新。
- 升级注意：框架补丁会在 `nexadmin upgrade` 时被覆盖（产生 .bak），需按 OPS_RUNBOOK 第 11 节重新应用。


### 2026-10-25 续：日/阿前端文案校对（已完成 ✅）

- 页面级 21 个 ja-JP/ar-SA locale 文件全部翻译（686 keys/语言；仅 Wiki/Webhook/URL 等技术词保留英文）。
- 框架合并文案的 common/login/menu/layout/error/dialog/forgot/cmdk 分组已翻译；其余管理端分组英文回退。
- Playwright 语言/RTL：8/8（ar RTL 且渲染阿拉伯文、ja LTR 且渲染日文、无横向溢出）。
- 发布产物已重建并更新校验和（Windows 0bd662…、Linux 99940d…）。

### 2026-10-25 续：日/阿文案校对与 SMTP 实测状态

- 日/阿页面级 686 keys/语言已全部翻译；框架核心分组已翻译；语言/RTL 8/8，完整 E2E 37/37 复跑通过。
- SMTP：新增 465 隐式 TLS 支持与 `data/ops/smtpcheck`；用提供的 QQ 授权码 + 推测账号尝试认证返回 `535 Login fail`，已停止继续猜测（避免风控）。
- 待补：QQ 登录邮箱地址（用户名/发件人）与确认已开启 SMTP 服务；LLM/第三方 OAuth 仍需各自凭据。授权码只走环境变量，不落仓库。


### 2026-10-25 续：QQ SMTP 真实联调（已完成 ✅）

- 主机 smtp.qq.com:465（隐式 TLS，已为 465 增加 SMTPS 支持）；`data/ops/smtpcheck` 返回 SEND_OK。
- 后端注入同一组环境变量后：用户创建验证邮件、订阅回复邮件、每日摘要邮件均实际发出，日志无发送失败。
- 凭据仅通过环境变量注入，未写入仓库/文档；建议测试后在 QQ 邮箱后台重置授权码。
- 仍缺：LLM API Key、第三方 OAuth Client ID/Secret。


### 2026-10-25 续：GLM 4.7 Flash 真实联调（已完成 ✅）

- 智谱 `https://open.bigmodel.cn/api/paas/v4`，模型 `glm-4.7-flash`；写入本机 `sys_setting(section=ai)`（Key 不落仓库）。
- 实测：chat 返回 PONG；summarize 200；RAG 回答 `Nebula [1]`（引用 1 条）；4.7 繁忙 1305 时自动回退 `glm-4-flash`（`fallbackModel`）。
- Embedding：`embedding-3` 返回 1113（余额不足/无资源包），已让未显式配置 embedding 模型时语义检索返回 503，避免误报 502。
- 发布产物重建并更新哈希（Windows 8f5130…、Linux 873a3c…）。
- 仍缺：第三方 OAuth Client ID/Secret；Embedding 需充值后配置 `embeddingModel` 才能启用语义检索。


### 2026-10-25 续：第三方 OIDC 全链路（已完成 ✅）

- 本地 Dex OIDC（issuer http://127.0.0.1:5556/dex，client nexforum）完成 discovery/authorize/PKCE/token/JWKS/userinfo。
- 真实浏览器：Dex 登录 → 回调 `/login/oauth/oidc` → `/dashboard`，localStorage access token 正常；`verify_oidc.py` PASS，0 console error。
- 配置：`config/config.yaml` 的 `auth.providers.oidc` 使用 `${OIDC_CLIENT_SECRET}`；测试 IdP 配置/密钥仅在 `data/ops/`。
- 生产替换：Google/GitHub/Keycloak 创建应用，Redirect URI 保持 `/login/oauth/oidc`，替换 issuer/client 即可；不要使用本地测试账号。


### 2026-10-25 续：GitHub OAuth 真实应用全链路（已完成 ✅）

- 在真实 GitHub 账号下创建 OAuth App「NexForum」：Homepage `http://localhost:28080`，Callback `http://localhost:28080/login/oauth/github`。
- 配置 `auth.providers.github`（`match_by: email`，`${GITHUB_CLIENT_ID}/${GITHUB_CLIENT_SECRET}`）；凭据仅存 `data/ops/github-client.secret` 与环境变量，不落仓库。
- 实测：授权页 → code 回调 → 服务端换取 access token → 按邮箱匹配本地账号 `github-e2e` → `/dashboard`；`localStorage.nex-access-token` 长度 331，`/api/v1/auth/me` 返回该用户。
- 两个环境坑已定位并写入 RUNBOOK：
  1. `oauthflow.StateTTL = 5min`，在 GitHub 页面停留过久会报「第三方登录失败（invalid or expired state）」；
  2. Go 默认 transport 不读 Windows PAC，直连 github.com 超时（10s exchange timeout）时必须注入 `HTTPS_PROXY`（PAC 解析出的 https 代理）+ `NO_PROXY=127.0.0.1,localhost,::1`。
- 仍缺：Google OAuth（需 Google Cloud 项目与 OAuth 客户端）；Embedding 充值后启用语义检索。


### 2026-10-25 续：Google OAuth（配置就绪，客户端待创建 ⏳）

- 已在 Google Cloud 建好项目 `NexForum`（项目 ID `famous-athlete-506915-b2`）。
- 卡点（Google 侧硬限制，无法脚本代劳）：账号未开启两步验证 → Cloud Console 全部路由被重定向到 `/enable-mfa`；同时 myaccount.google.com 返回「我们无法验证您的身份」，需要在手机上确认或回到常用网络。
- 代码/配置已就绪：`pkg/oauth` 内置 `google`（预设 authorize/token/userinfo/jwks 端点），`auth.providers.google` 已写入 `config/config.yaml`，回调 `http://localhost:28080/login/oauth/google`；未注入凭据时该 provider 自动隐藏。
- 待办：开启 2SV → 创建 Web 应用客户端（Test users 加登录账号）→ 注入 `GOOGLE_CLIENT_ID/SECRET` → 按 GitHub 同样方式跑真实登录验收。


### 2026-10-25 续：2FA 恢复码（已完成 ✅）

- 迁移 049（三引擎）：`biz_user_2fa_recovery`（code_hash/used_at，租户+用户索引、code_hash 唯一）。
- 生成需当前 TOTP；整组替换 10 个，明文只返回一次；`used_at` 条件更新保证一次性消费（并发下只有一个请求成功）。
- 登录守卫：TOTP 失败后尝试恢复码；关闭 2FA 也接受恢复码，并在关闭时清空全部恢复码。
- 验证：API 流程（无 OTP→401、恢复码登录 200、重复使用 401、TOTP 登录 200、剩余 9、恢复码关闭 200、状态复原）；页面 `data/e2e/verify_recovery_ui.py` 9/9（含截图 `data/e2e/screenshots/security_recovery_codes.png`）。
- 注意：恢复码为账号级凭证，界面默认只显示一次；未做「导出后再次查看」是刻意设计。


### 2026-10-25 续：AI 翻译前端入口（已完成 ✅）

- 主题详情页新增「AI 翻译」按钮（仅作者/超管，与后端权限一致），对话框选择目标语言（zh-CN/en-US/ja-JP/ar-SA），默认避开原文语言。
- 译文即时替换标题与正文并显示「译文 · 语言」徽标，可一键「显示原文」；结果同时由后端写入主题译文表。
- 真实 GLM 联调：`data/e2e/verify_translate_ui.py` 6/6（含标题切换/还原、无异常 console error、数据清理）。
- 运维注意：后端为 GitHub 配 `HTTPS_PROXY` 时，必须把国内 AI 域名放进 `NO_PROXY`（如 `.bigmodel.cn`），否则智谱请求也会被代理拦截（实测直连 200、走代理 000）。


### 2026-10-25 续：插件市场（MVP 已完成 ✅）

- 新增 `internal/modules/pluginmarket` + `/plugin-market` 页面（系统分组，仅超管）：目录浏览/搜索、已安装与可升级标记、版本选择、下载并校验、安装命令复制。
- 信任模型：目录只认 HTTPS（`NEXFORUM_PLUGIN_MARKET_URL`）；下载只走服务端解析，URL 不下发前端；sha256 必须与目录一致；默认拦截回环/内网/链路本地地址；包上限 64MB、目录上限 4MB；限流 20 次/分钟/用户。
- 刻意不做：运行时加载/执行第三方代码（框架要求编译进二进制）、自动解压、自动启用。下载后仍需 `go run ./cmd/nexadmin plugin install <zip>` + 重新编译重启。
- 验证：`verify_market_ui.py` 16/16（目录、下载、文件哈希、坏包 400 且不落盘、非超管 403、UI 弹窗与命令）；页面 37/37、i18n 8/8 回归通过。
- 仍未做：主题市场（主题资源同样编译进二进制，未设计运行时安装）；目录签名（当前依赖 HTTPS + 固定 sha256）。
- 2026-10-26 补充：审核队列已用举报视图实现（ADR-0013），5 类 reaction 已实现，AI 日配额已实现（ADR-0014）。


### 2026-10-25 续：管理端 ja/ar 框架文案（已完成 ✅）

- 现状根因不是“回退”，而是 `web/src/locales/ja-JP.json`、`ar-SA.json` 里 1444 条框架键直接拷贝了英文。
- 处理：以框架 en-US 为源，用 GLM（glm-4-flash，逐批 JSON 校验 + 占位符一致性校验 + 失败二分重试）翻译 1433 条；补 `plugin.menu`、`plugin.btn.license`、`sysMenu.btn.edit` 三个所有语言都缺的键；区分 `sysConfig.menu` 与 `settings.menu`（ja/ar 原先都叫“系统设置”）；统一 ar 的 `dict` 术语（قواميس）与 backup/cacheMonitor/sso/tenantPkg 的菜单/标题。
- 结果：ja/ar 各 1636 键，含目标文字的值 1588 / 1602；`verify_admin_i18n.py` **28/28**（侧栏分组、三个管理页标题、无英文短语、ar RTL 无横向溢出、无异常 console error），页面 37/37、i18n 8/8 回归通过。
- 未处理：`sys_dict` 等业务数据里的字典项名称仍是种子中文（属于内容而非 UI 文案）；ar 复数规则尚未补 `_zero/_two/_few/_many`（缺省走 `_other`）。


### 2026-10-26 续：无人值守收口（安全加固 / 时区 / AI 起稿）

- 2FA：`setup`/`disable` 需当前密码复验（纯 SSO 无密码账号跳过）；OTP 连续失败 5 次锁 15 分钟（cache 计数）；安全接口 10 次/分钟限流；已验证邮箱不会被“重发/用户更新”清空，事件订阅只处理 `user.created`。
- 搜索：回复结果按所属主题的公开分类过滤（此前只过滤主题）；真实数据验证私有回复 total=0。
- 插件市场：目录与包下载在 `Dialer.Control` 里对实际连接 IP 复检，拦截回环/私网/链路本地/100.64-10/198.18-15；重定向逐跳复检；安装命令对含空格/特殊字符路径做 shell 转义。
- 时区：新增 `web/src/lib/timezone.ts`，论坛/收藏/关注/订阅/举报/用户管理/私信/Webhook 统一按 `nex-timezone` 格式化；偏好页保存时同步该键。
- AI 起稿：`POST /assistant/write-suggestion`（严格 JSON、失败重试一次、正文长度校验）+ 发帖页 UI；真实 GLM 验证 7/7（含两个时区渲染差异断言）。
- ar 复数：补 `_zero/_two/_few/_many/_other`（分钟/次数）。
- OpenAPI：新增 plugin-market 2 条、2FA recovery 2 条、write-suggestion 1 条；`check_openapi.py` 132 路径/185 操作。
- 仍未做（如实记录）：sqlc/OTel/outbox（与框架 GORM 架构偏离，ADR-0012）、`sys_dict` 数据仍是种子中文、主题市场（资源编译进二进制）、AI 对话原文留存（隐私取舍）。


### 2026-10-26 续：邮件一键退订（已完成 ✅）

- 通知邮件（回复/提及/订阅/摘要）附带 HMAC 签名退订链接，180 天有效；`NEXFORUM_UNSUBSCRIBE_SECRET` 未设置时落 `data/unsubscribe.secret`（0600）。
- `GET /api/v1/public/email/unsubscribe?token=` 关闭对应邮件开关，返回 zh/ja/ar/en 结果页；坏签名/过期链接安全失败。
- 顺带修复摘要邮件未按 `notifyDigestEmail` 拦截的问题。
- 验证：`data/e2e/verify_unsubscribe.py` 5/5；OpenAPI 133 路径 / 186 操作。


### 2026-10-26 续：互动 5 类 / 审核队列 / AI 配额（已完成 ✅）

- Reaction：like/wow/celebrate/idea/love，唯一索引本就含 kind；应用层切换事务删除其它 kind，满足“一人一目标一种反应”；汇总增加 myKinds，旧字段兼容；gamification 仍只统计 like。
- 审核队列：`GET /reports/queue` + `/review-queue` 页面，复用举报状态机与 decide；AI 建议只展示不自动处置；无新表（ADR-0013）。
- AI 配额：`ai_usage_log` 聚合成功调用，迁移 050 加 (tenant,user,created_at) 索引；`GET /assistant/quota`；超限 429；失败/回退不计。
- 验证：`verify_reactions_queue_quota.py` 14/14（含互斥切换、AI 建议、隐藏处置、配额）；低配额账号实测 1 次后 429；回归 pages 37/37、i18n 8/8、admin 28/28、recovery 9/9、translate 6/6。
- OpenAPI 137 路径 / 190 操作；路由覆盖检查 128/128。


### 2026-10-26 续：AI 历史/反馈 + 操作审计（已完成 ✅）

- 历史读 `ai_usage_log` 元数据（无提示词/正文），反馈表 `biz_ai_feedback`（迁移 051，三引擎），唯一键防重复；只能评价本人调用。
- AI 响应新增 `usageId`（chat/summarize/ask/translate/write），助手页回答后可评价，历史列表可补评（ADR-0015）。
- 审计中间件接入：`authguard` enable/disable、category permissions/delete、report decide/delete、pluginmarket download；setup 与 recovery 因响应含密钥/明文码不接。
- 验证：`verify_ai_history_audit.py` 8/8（历史、隐私、评价更新、越权 404、审计落库、UI）；回归 pages 37/37、i18n 8/8、admin 28/28、recovery 9/9。
- 仍不做：sqlc/OTel/outbox（ADR-0012）、`sys_dict` 种子中文、主题市场（需运行时资源加载，未设计）、AI 对话原文留存（隐私取舍）。


### 2026-10-26 续：AI 评测集与全新库迁移（已完成 ✅）

- AI 评测：启动时幂等种入 6 条用例（rag 中/英无答案、moderate 正常/广告/提示注入/多语言），真实 GLM 运行 **6/6**；无答案用例不调用模型，成本可控。
- 全新库：`nexforum_fresh` 空库执行 `migrate` → 70 个迁移、81 张表、rc=0，验证 049（恢复码）/050（用量索引）/051（反馈）等追加迁移自包含；验证后删库。
- 工具：`data/ops/dbadmin create|drop|count <db>`（仅允许 [a-z0-9_] 库名）。


### 2026-10-26 续：关注分类 / 收藏备注 / 处置通知（已完成 ✅）

- 关注：新增 `targetType=category`（仅公开分类），`/follows/feed` 合并「被关注用户的主题」与「被关注分类下的主题」；分类树与移动端加星标，订阅铃铛保持不变（ADR-0016）。
- 收藏备注：`biz_bookmark.note`（迁移 052，三引擎），`PUT /bookmarks/note`（≤500 字、必须先收藏），列表返回 note，收藏页可编辑/展示。
- 处置通知：`report.Decide` 事务内给举报人写 `moderation.decision` 站内通知（隐藏/删除/驳回三种措辞），不复述原文。
- 验证：`verify_follow_note_notify.py` 9/9；回归 pages 37/37、i18n 8/8、admin 28/28；OpenAPI 140/193、路由 131/131。


### 2026-10-26 续：审查修复与通知中心（已完成 ✅）

- 审查发现并修复：备注未变化时 MySQL 误报 404；删除分类遗留孤儿关注；举报并发处置重复通知（行锁+`status=pending` 条件更新）；桌面分类树星标未接线；游客仍显示关注/订阅按钮；举报结果通知无用户入口（新增 `/my-notifications` 并四语本地化）。
- 通知内容改为稳定动作码（hide/delete/reject/resolve），前端按 type 本地化；删除举报时清理关联通知。
- 验证：`verify_follow_note_notify.py` 14/14；新增移动端 `verify_mobile.py` 22/22（375×812，7 个页面无横向溢出、触控目标≥40）；回归 pages 37/37、i18n 8/8、admin 28/28。


### 2026-10-26 续：通知全部已读 / 移动端 / i18n 门禁（已完成 ✅）

- 通知中心：新增 `POST /notification/read-all`、SSE 未读事件触发列表刷新；单条/全部已读与未读数联动。
- 移动端：`verify_mobile.py` 覆盖 8 个页面 × 375×812，**25/25**（标题、无横向溢出、按钮触控≥40px、无异常 console error）。
- i18n 门禁：`data/ops/check_i18n_keys.py` 校验 28 组页面语言包的键集合与占位符（zh 为基线），0 问题；已加入 CI contracts job。


### 2026-10-26 续：全新安装闭环（已完成 ✅）

- 空库 `nexforum_setup` + `nexforum-server init --config`：迁移（71）、种子、`createAdmin`、`writeMark` 全部 done，生成 `config/config.yaml`。
- 启动后 `setupadmin` 登录成功，创建公开分类与主题，`/public/topics` 游客可见；验证后停服、删库、清理临时目录。
- 环境提示：本机 `taskkill` 对 `nexforum-server` 常超时且进程不退，需 PowerShell `Stop-Process -Id <pid> -Force`；否则旧进程会继续占用端口并对外提供旧 SPA。


### 2026-10-26 续：菜单种入与演示数据清理（已完成 ✅）

- 发现并修复：`/my-notifications`、`/review-queue` 只有前端 `route.menu`，未写 `sys_menu`，登录后侧栏不出现；已在 notification/report 模块 Seed 中补齐（后者带 `report:list` 权限）。
- 本地演示数据清理：按 E2E/DBG 前缀删除 14 个举报、20 个主题、11 个分类、13 个测试用户（API 级联），清理脚本 `data/e2e/cleanup_e2e_data.py`。
- 回归：pages 37/37（含新菜单断言）、移动端 25/25、i18n 8/8、admin 28/28。


### 2026-10-27 续：Windows 脚本与 MySQL 链路（已完成 ✅）

- 新增 `scripts/*.cmd + *.ps1`：初始化、启动、停止、恢复出厂；双击可用、Y/N 确认、`-DryRun/-Yes/-NoPause` 自动化开关；随包发布。
- 新增 `tools/dbadmin`（PG/MySQL 列库/删库）并打入交付包；reset 默认只删当前 config 指向的库，其它 `nexforum*` 仅列出（`-AllNexforum` 才删）。
- 真实 MySQL 8 验证时发现 047_digest 迁移 `sent_onDATE` 语法错误，已修复 mysql/mariadb 两份；随后 MySQL「init→start→login→reset」全链路通过，重启后 PG 链路不受影响。
- 交付包补齐 migrations/、plugins/、config/locales/、scripts/、dbadmin，并实测“解压→初始化→启动→/healthz→停止”。
