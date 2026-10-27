# NexForum 运维手册（备份 / 恢复 / 升级演练）

> 本文件记录**实际执行过**的演练与结果；未经执行的步骤已明确标注。

## 1. 本次演练环境

- 日期：2026-10-20
- 数据库：隔离库 `nexforum_dev`（PostgreSQL 18.6，本机 127.0.0.1:5432）
- 应用：本仓库当前代码（`go run ./cmd/server`）
- 未触碰其它数据库（如 `nexadmin`、`nexhotel` 等）

## 2. 已验证：迁移完整性

```
go run ./cmd/server migrate --status
→ 已执行 45，待执行 0，checksum 异常 0
```

结论：所有业务迁移（001–026）与框架迁移均已执行且 checksum 一致，可安全升级。

## 3. 已验证：业务表逻辑备份 / 恢复演练

工具：`data/ops/dbdump`（Go + pgx，**不依赖 pg_dump/psql**，仅覆盖业务表）

```
# 1) 造数据（分类 + 主题）
SEEDED

# 2) 备份（18 张业务表）
NEXFORUM_DSN=... go run ./data/ops/dbdump -mode backup -file D:/tmp/nf_backup.json
BACKUP_OK tables=18 rows=4

# 3) 删除演练数据
WIPED

# 4) 恢复
NEXFORUM_DSN=... go run ./data/ops/dbdump -mode restore -file D:/tmp/nf_backup.json
RESTORE_OK tables=18 rows=4

# 5) 校验
VERIFY_OK category="备份演练标记" topic="备份演练主题"
```

结论：数据级备份 → 清空 → 恢复 → 内容一致，**恢复流程经过验证**。

范围与限制：
- 只覆盖 18 张业务表；`sys_*` 框架表与 schema 不在范围内（schema 由迁移保证）。
- 不是热备方案；生产请使用 `pg_dump`/物理备份（见第 5 节）。

## 4. 已验证：框架备份/恢复能力的边界

- 框架内置 `modules/system/backup` 与 `nexadmin-server restore/reinit/migrate`，
  其实现依赖本机 `pg_dump` / `psql`（PostgreSQL）或 `mysqldump`（MySQL）。
- **本机未找到这些工具**（不在 `PATH`，也未发现常见安装目录）→ 框架的网页备份与 `restore` 命令**无法在本机执行**，本次未演练。
- 框架侧已有的安全护栏（代码核实）：恢复前自动再做一份「恢复前备份」、sha256 校验、`--dry-run`、交互确认；
  找不到工具时会中止而不是继续。

**待办**：安装 PostgreSQL 客户端工具或把其 `bin` 加入 `PATH` 后，按第 5 节补一次物理备份/恢复演练。

## 5. 物理备份/恢复 SOP（工具就绪后执行）

```bash
# 备份（UTC 时间戳命名，保留 30 天）
pg_dump --format=custom --no-owner "$DATABASE_URL" > backups/nexforum_$(date -u +%Y%m%dT%H%M%SZ).dump

# 校验
pg_restore --list backups/<file>.dump | head

# 恢复（先停服务；恢复到隔离库验证，再切生产）
nexadmin-server restore backups/<file>.dump --dry-run
nexadmin-server restore backups/<file>.dump --yes
```

目标（建议值，需按实际规模压测确认）：
- **RPO ≤ 1 小时**（配合 WAL 归档/托管库 PITR）
- **RTO ≤ 4 小时**
- 每季度至少一次恢复演练，并记录实际恢复耗时

## 6. 升级演练要点

1. `go run ./cmd/server migrate --dry-run`：确认待执行迁移清单。
2. 升级包替换后先 `migrate --status`；有 checksum 异常立即停止（说明迁移文件被改过）。
3. 迁移只增不改；回滚不依赖旧二进制，必须走「向前修复」或「恢复备份」。
4. 升级前后各做一次备份（第 3/5 节任一方式）。

## 7. 日常检查清单

- [ ] `migrate --status`：待执行 0、checksum 异常 0
- [ ] 备份任务成功、保留策略生效
- [ ] Webhook 投递失败率（`/api/v1/webhooks/:id/deliveries`）
- [ ] AI 用量与错误率（`ai_usage_log`）
- [ ] 举报待处理量（`/api/v1/analytics/moderation`）

## 8. 公开门户 / SEO / 附件部署映射（2026-10-23）

公开页面由后端服务端渲染（前端 SPA 仍然全部要求登录），需要反向代理把公开 URL 映射到 `/api/v1/public/*`：

```nginx
# 站点域名（canonical / sitemap / hreflang 使用；也可用环境变量）
# set $public_base https://forum.example.com;

location /t/ {
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-Host $host;
    proxy_pass http://127.0.0.1:8080/api/v1/public/portal/topic/;
}
location /wiki/ {
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_pass http://127.0.0.1:8080/api/v1/public/portal/wiki/;
}
location = /topics { proxy_pass http://127.0.0.1:8080/api/v1/public/portal/topics$is_args$args; }
location = /sitemap.xml { proxy_pass http://127.0.0.1:8080/api/v1/public/portal/sitemap.xml; }
location = /robots.txt  { proxy_pass http://127.0.0.1:8080/api/v1/public/portal/robots.txt; }
location = /rss.xml     { proxy_pass http://127.0.0.1:8080/api/v1/public/portal/rss.xml; }
location /attachments/ {
    proxy_set_header Host $host;
    proxy_pass http://127.0.0.1:8080/api/v1/public/attachments/;
}
```

- 必须设置 `NEXFORUM_PUBLIC_BASE_URL=https://forum.example.com`，或由代理覆盖 `X-Forwarded-Host`；否则 canonical 会取请求 Host。
- 附件存储：默认 `<dataDir>/uploads/attachments`（本地）；配置 `storage.*` 后使用 S3 兼容对象存储，与框架 file 模块共用。上传限制 10MB，MIME 白名单 + 内容嗅探。
- 附件上传接口 `POST /api/v1/attachments`（登录 + 30 次/分钟）；下载走 `/api/v1/public/attachments/:id`，公开主题匿名可下，私有主题仅作者/组织成员/超管。
- 删除主题/回复会级联清理附件元数据、互动、投票与编辑历史；对象存储中的文件如因异常未删除，可定期用附件表对账清理（尚无自动 job）。
- 验证脚本：`python data/e2e/smoke_interactions.py`、`python data/e2e/smoke_attachments.py`、`python data/e2e/verify_pages.py`；清理：`NEXFORUM_DSN=... go run ./data/e2e/cleanup`。

## 9. 生产构建与发布（2026-10-23 实测）

框架自带 `scripts/build.sh` **未设置 `VITE_MOCK=false`**，直接使用会把前端 mock 打进产物。发布请用用户区脚本：

```bash
VERSION=1.0.0 ./build-release.sh
# 产物：bin/nexforum-server（Linux/Windows 当前平台，嵌入 web/dist）
```

Linux 发布可交叉编译：`GOOS=linux GOARCH=amd64 OUT=bin/nexforum-server-linux-amd64 ./build-release.sh`（静态链接）。

实测：`bin/nexforum-server` 33MB，启动后 `/`（SPA 200 text/html）、`/api/v1/public/portal/topics`（HTML 200）、
`sitemap.xml`（application/xml 200）、`robots.txt`（200）、`/api/v1/auth/login`（200）。

发布包不要包含 `config/config.yaml`、`data/`、`web/node_modules`；生产设置 `NEXADMIN_APP_ENV=production`、
数据库/缓存/存储/SMTP/AI 环境变量，并在首次启动前执行 `./bin/nexforum-server migrate`。

## 10. 物理备份 / 恢复演练（2026-10-23 实测通过）

本机 PostgreSQL 18.6 自带客户端位于 `D:/chengxu/pgsql/bin`（与服务器版本一致）：

```bash
export PGPASSWORD=***
D:/chengxu/pgsql/bin/pg_dump.exe -h 127.0.0.1 -U postgres -d nexforum_dev -Fc --no-owner -f physical.dump
D:/chengxu/pgsql/bin/createdb.exe -h 127.0.0.1 -U postgres nexforum_restore_check
D:/chengxu/pgsql/bin/pg_restore.exe -h 127.0.0.1 -U postgres -d nexforum_restore_check --no-owner physical.dump
D:/chengxu/pgsql/bin/psql.exe -d nexforum_restore_check -tAc "SELECT count(*) FROM sys_migration;"
# 实测：sys_migration=60、public 表 70、biz_subscription=0；验证后 DROP 隔离库并删除 dump
```

结论：物理备份链路可用；生产建议每日 `pg_dump -Fc` + 保留策略，并定期恢复到隔离库验证。
本机无 Docker，`deploy/docker-compose*.yml` 未实跑（仅语法/配置审阅）。

## 11. 框架区最小补丁（登录 2FA/邮箱验证）

为支持登录二次验证，以下框架文件被有意修改（原文件备份在 `data/backups/framework/`）：

- `core/auth/hooks.go`（新增）：`SetLoginGuard` / `runLoginGuard`
- `core/auth/auth.go`：`LoginRequest.OTP`
- `core/auth/handler.go`：登录成功后调用守卫
- `web/src/framework/auth/types.ts`：`LoginPayload.otp`
- `web/src/framework/pages/login/PasswordForm.tsx`：OTP 输入与 `TOTP_REQUIRED` / `EMAIL_UNVERIFIED` 处理

`nexadmin upgrade` 会用新版覆盖这些文件并生成 `.bak`。升级流程：
1. 对比 `.bak` 与新文件，确认上游是否已提供等价钩子；
2. 若没有，按上述 5 处重新应用补丁（或迁移到框架新扩展点）；
3. 运行 `go build ./... && go test ./internal/...` 与登录 2FA 冒烟；
4. 删除 `.bak` 前确认功能正常。

## 12. 真实 SMTP 验证

凭据只放环境变量（不要写入 `config/config.yaml` 或仓库）。在目标机器执行：

```bash
export NEXFORUM_SMTP_HOST=smtp.qq.com      # 或 smtp.163.com
export NEXFORUM_SMTP_PORT=465            # 465 已支持隐式 TLS
export NEXFORUM_SMTP_USER=you@qq.com       # 登录邮箱
export NEXFORUM_SMTP_FROM=you@qq.com       # 发件人（通常同登录邮箱）
export NEXFORUM_SMTP_PASS='***'            # 邮箱授权码，不落盘
go run ./data/ops/smtpcheck -to you@example.com
# 期望输出 SEND_OK；失败会输出 SEND_FAIL 与原因
```

通过后把同样的 `NEXFORUM_SMTP_*` 注入后端进程，重启服务，订阅/回复/摘要邮件即走真实 SMTP。

## 13. AI（GLM）配置

在后台「系统设置 → AI」或本机 `sys_setting(section=ai)` 写入（Key 不要进仓库）：

```json
{
  "enabled": true,
  "baseUrl": "https://open.bigmodel.cn/api/paas/v4",
  "apiKey": "***",
  "model": "glm-4.7-flash",
  "fallbackModel": "glm-4-flash",
  "timeoutSec": 60,
  "maxTokens": 2048
}
```

- 4.7 Flash 高峰期可能返回 1305，`fallbackModel` 会自动回退。
- 语义检索还需要显式 `embeddingModel`（如 `embedding-3`）且账号有可用资源包；未配置时接口返回 503，不影响关键词/FTS。

## 14. 第三方 OIDC 登录（本地 Dex 已全链路验证）

测试 IdP（仅本地联调，不用于生产）：
- 程序：`data/ops/bin/dex.exe`，配置：`data/ops/dex-config.yaml`
- issuer：`http://127.0.0.1:5556/dex`；client_id：`nexforum`
- 回调白名单：`http://127.0.0.1:28080/login/oauth/oidc`
- 测试账号：`oidc-e2e@nexforum.local` / `OidcTest2026!`
- 启动：`data/ops/bin/dex.exe serve data/ops/dex-config.yaml`
- 后端启动需注入：`OIDC_CLIENT_SECRET=$(cat data/ops/oidc-client.secret)`（`config/config.yaml` 里用 `${OIDC_CLIENT_SECRET}` 引用）

验收：
```bash
python data/e2e/verify_oidc.py
# PASS: 打开 Dex 登录 -> 授权回调 -> /dashboard，localStorage 有 access token
```

生产替换：
- 在 Google / GitHub / Keycloak / Casdoor 创建 OAuth/OIDC 应用；
- Redirect URI 固定为 `https://你的域名/login/oauth/oidc`（或对应 provider 键）；
- 把 `auth.providers.oidc` 的 issuer/client_id/client_secret 换成真实值；不要使用本测试账号与密钥。

### 无域名本地开发（GitHub / Google）

没有域名时，直接用 localhost 回调（两家都允许）：

- GitHub：Homepage `http://localhost:28080`，Authorization callback URL `http://localhost:28080/login/oauth/github`
- Google：Authorized JavaScript origin `http://localhost:28080`，Authorized redirect URI `http://localhost:28080/login/oauth/google`
- 本地 Dex OIDC 已可用（见第 14 节），可先用它验证登录流程；拿到 GitHub/Google 的 Client ID/Secret 后只需换 `auth.providers` 配置。

### GitHub OAuth 已全链路验证（2026-10-25）

- 应用：NexForum（OAuth App），callback `http://localhost:28080/login/oauth/github`
- 后端注入：`GITHUB_CLIENT_ID=$(cat data/ops/github-client.id)`、`GITHUB_CLIENT_SECRET=$(cat data/ops/github-client.secret)`（本机值只存 `data/ops/`，不进仓库）
- `auth.providers.github`：`match_by: email`，`redirect_uris` 与 GitHub 应用里的 callback 必须逐字一致
- 验收：浏览器已登录 GitHub → `/login` 点 GitHub → 授权（已授权会自动跳过）→ 回调落 `/dashboard`，`localStorage.nex-access-token` 非空，`/api/v1/auth/me` 返回匹配邮箱的本地账号
- state 有效期只有 **5 分钟**（`modules/internal/oauthflow/flow.go` 的 `StateTTL`），卡在授权页超过 5 分钟会得到「第三方登录失败」；重新点登录即可，不是配置错误

### 服务器访问不到 github.com 时（必须配代理）

`pkg/oauth` 的换取 token 请求走 Go 默认 transport，只认 `HTTPS_PROXY`，**不读 Windows 系统 PAC**。若服务器直连 github.com 超时（表现为回调 10s 后 `exchange failed: context deadline exceeded`）：

```bash
# 先从系统 PAC（HKCU\...\Internet Settings\AutoConfigURL）里解析出 https 代理，再注入
HTTPS_PROXY='https://<pac 给出的 host:port>' NO_PROXY='127.0.0.1,localhost,::1' ./bin/nexforum-server
```

- 代理证书需被系统信任（Go 在 Windows 上用系统根证书）。
- 只需为 GitHub/Google 这类境外域名配代理；本地回调仍是 localhost 直连，用 `NO_PROXY` 排除。
- **国内 AI 域名必须排除代理**：如 `NO_PROXY=...,.bigmodel.cn`。否则智谱等 OpenAI 兼容端点会被代理拦截（实测直连 200、走代理 000），表现为 `/assistant/*` 一律 502。

### Google OAuth 接入步骤（客户端待创建）

应用已经内置 `google` provider（OIDC 预设端点，不依赖 discovery），配置位已就绪：

```yaml
auth:
  providers:
    google:
      client_id: ${GOOGLE_CLIENT_ID}
      client_secret: ${GOOGLE_CLIENT_SECRET}
      scopes: [openid, email, profile]
      redirect_uris: ["http://localhost:28080/login/oauth/google"]
      match_by: email
```

控台前置条件（Google 强制，无法由脚本代劳）：

1. 账号必须开启**两步验证（2SV/MFA）**：2025-05-13 起未开启的账号访问 Cloud Console 会被拦到 `/enable-mfa`。
2. 首次在本机/本网络访问可能触发「我们无法验证您的身份」，需要在手机上确认或回到常用网络。

创建客户端（Google Cloud Console → Google Auth Platform）：

1. 新建项目（本次已建：`NexForum`，项目 ID `famous-athlete-506915-b2`）。
2. Branding / Audience：`External`；测试阶段把登录账号加入 **Test users**（否则报 Access blocked）。
3. Clients → Create client → `Web application`：
   - Authorized JavaScript origins：`http://localhost:28080`
   - Authorized redirect URIs：`http://localhost:28080/login/oauth/google`
4. 把 Client ID / Secret 放到 `data/ops/google-client.id`、`data/ops/google-client.secret`，启动时注入：

```bash
GOOGLE_CLIENT_ID=$(cat data/ops/google-client.id) \
GOOGLE_CLIENT_SECRET=$(cat data/ops/google-client.secret) \
HTTPS_PROXY='https://<pac 代理>' NO_PROXY='127.0.0.1,localhost,::1' ./bin/nexforum-server
```

5. 未提供凭据时 `google` 不会出现在 `/api/v1/auth/providers`，不影响其他登录方式。


## 15. 插件市场（目录配置与信任边界）

```
NEXFORUM_PLUGIN_MARKET_URL=https://market.example.com/catalog.json   # 必须是 HTTPS
NEXFORUM_PLUGIN_MARKET_INSECURE=1   # 仅本地联调：允许 http / 私网地址
NEXFORUM_PLUGIN_ROOT=.               # 可选：项目根（读取 plugins/*/plugin.yaml 判断已安装）
NEXFORUM_PLUGIN_INBOX=data/plugin-inbox  # 可选：下载落盘目录
```

目录 JSON（`version` 固定 1，`downloadUrl` 只给服务端用）：

```json
{
  "version": 1,
  "plugins": [
    {
      "id": "hello-market",
      "name": "Hello Market",
      "summary": "示例插件",
      "author": "NexForum",
      "license": "MIT",
      "versions": [
        {"version": "1.1.0", "downloadUrl": "https://cdn.example.com/hello-1.1.0.zip",
         "sha256": "<64 hex>", "size": 12345, "requiresNexadmin": ">=1.0.0", "changelog": "..."}
      ]
    }
  ]
}
```

流程与边界：
1. 超管打开 `/plugin-market` → 下载并校验 → 包落在 `data/plugin-inbox/<id>-<version>.zip`。
2. 在项目根执行 `go run ./cmd/nexadmin plugin install data/plugin-inbox/<file>`，然后重新编译并重启。
3. 服务端**不解压、不执行**下载的包；不存在“下载即生效”。插件与主程序同进程，只安装可信来源。
4. 目录被篡改的风险由 HTTPS + 目录内固定 sha256 承担；默认拒绝 http、回环与私网下载地址（SSRF 防护）。本地联调才开 `NEXFORUM_PLUGIN_MARKET_INSECURE=1`。
5. 主题资源当前同样编译进二进制，未提供运行时安装；如需主题市场要先设计资源加载路径。

## 16. 2FA 恢复码（自助找回）

- 页面：`/security` → 动态验证码启用后出现「恢复码」卡片；生成需输入当前 6 位动态码。
- 开启/关闭 2FA 需输入**当前登录密码**（纯 SSO 无密码账号跳过）；动态码连续输错 5 次锁定 15 分钟。
- 每次生成 10 个 `XXXXX-XXXXX`，明文只显示一次，可复制/下载；重新生成会让旧码全部失效。
- 登录时在「动态验证码」输入框里可直接填恢复码；关闭 2FA 也可用恢复码代替 TOTP。
- 存储：`biz_user_2fa_recovery(code_hash, used_at)`，只存 sha256；用过即 `used_at` 非空，不可复用。
- 运维处置：
  - 用户丢失认证器但还有恢复码：用恢复码登录后重新绑定 TOTP。
  - 恢复码也全部丢失：由管理员在用户管理中重置该账号，或直接删除该用户的 `biz_user_2fa` 行（等效关闭 2FA）。
  - 关闭 2FA 会自动清空该用户恢复码，无需手工清理。
- 日志：登录拒绝只记录 `oauth login refused`/`TOTP_REQUIRED`，不记录用户输入的码。

## 17. AI 翻译（主题）

- 入口：主题详情页「AI 翻译」，仅作者或超管可见（与后端校验一致）。
- 可选目标语言：zh-CN / en-US / ja-JP / ar-SA；默认避开原文语言；译文即时替换标题与正文，可「显示原文」。
- 结果通过 `POST /assistant/translate-topic` 生成，并写入主题译文表（provider=ai）。
- 依赖 `sys_setting(section=ai)` 的模型配置；失败返回 502/503，不影响原文浏览。
- 若后端为 GitHub/Google 配了 `HTTPS_PROXY`，务必把国内 AI 域名放进 `NO_PROXY`（如 `.bigmodel.cn`），否则 AI 请求会被代理拦截并报 502。


## 18. 邮件一键退订

- 通知/订阅/摘要邮件底部会带一条 `.../api/v1/public/email/unsubscribe?token=...`；有效期 180 天。
- 签名密钥优先 `NEXFORUM_UNSUBSCRIBE_SECRET`；未设置时首次使用会在 `data/unsubscribe.secret` 生成（0600）。多实例部署务必统一 env，否则各实例链接互不通用。
- 用户点链接后只关闭对应类别的邮件开关；站内通知不受影响。重新开启走「偏好设置」。
- 邮箱验证邮件不带退订链接（属于账号安全邮件）。


## 19. AI 每日配额

- 环境变量 `NEXFORUM_AI_DAILY_QUOTA`：每人每日 AI 调用次数，默认 200；`0` 表示不限。
- 计数只包含成功调用（`ai_usage_log.success=true`），回退/失败不占额度；按 UTC 自然日重置。
- 超限返回 429，错误码 `ai.daily_limit`；前端提示“今日 AI 调用已达上限”。
- 查询：`GET /api/v1/assistant/quota`（登录用户本人，不接受 query 指定用户）。
- 用量索引由迁移 050 提供；如按租户/模型分级限额，需扩展配置（当前为全局单值）。


## 20. AI 历史与操作审计

- 历史接口 `GET /assistant/history` 只返回调用元数据（kind/model/tokens/耗时/成功与否/时间），不存提示词与回答正文；反馈存 `biz_ai_feedback`（up/down + 可选备注）。
- 敏感操作已接入 `sys_oper_log`：2FA 启停、分类权限与删除、举报处置与删除、插件下载。日志含操作人、IP、参数（password/token/secret/code 打码）与结果。
- `sys_oper_log` 无自动清理；按需调用 `POST /oper-logs/clean` 或定期归档。2FA setup 与恢复码生成不写审计，避免密钥/明文码入库。


## 21. 发布打包

```bash
python pack-release.py
# 输出：dist/nexforum-v1.0.0-YYYY-MM-DD.zip
```

- 内容（272 个文件 / 约 39.7 MB）：Win/Linux 二进制 + `nexforum-dbadmin`、`migrations/`、`plugins/`、`config/default.yaml` 与 `config/locales/`、`scripts/`（Windows 双击脚本）、README/LICENSE、发布说明/检查单/运维手册/验收报告/ADR、OpenAPI、`.env.example`，以及包内 `SHA256SUMS`。
- 当前包：`dist/nexforum-v1.0.0-2026-10-27.zip`，sha256 `56384c18…`。
- 不含：`config/config.yaml`（本地凭据）、`data/`、源码与 node_modules。
- 校验：`unzip -l <zip>` 看清单；`sha256sum <zip>` 与发布记录比对；解包后在包内目录执行 `sha256sum -c SHA256SUMS`。


## 22. Windows 双击运维脚本（交付包内）

解压后进入 `scripts/`：

| 脚本 | 用途 |
|---|---|
| `initialize-nexforum.cmd` | 首次初始化：交互填写数据库/管理员 → 调 `init` 完成迁移、种子、建管理员 |
| `start-nexforum.cmd` | 一键启动：检查配置与端口占用 → 后台启动 → 等待 `/healthz` → 打开浏览器 |
| `stop-nexforum.cmd` | 停止服务（等价 `nexforum-server stop`） |
| `reset-nexforum.cmd` | 恢复出厂：列出将删除的数据库与本地数据 → Y 确认 → 停服/删库/删配置，之后需重新初始化 |

说明：
- 需要 `bin/nexforum-server.exe` 与 `bin/nexforum-dbadmin.exe`（交付包已带；源码构建由 `build-release.sh` 生成）。
- `reset` 默认只删 `config/config.yaml` 指向的库；同实例的其它 `nexforum*` 库只列出、不删除，需加 `-AllNexforum`。
- 端口取自 `config/config.yaml` 的 `server.port`（未设置时用 `default.yaml` 的 8080）；启动前会检测端口是否被其它程序占用。
- 脚本支持 `-DryRun`（只列清单/状态）与 `-NoPause`（自动化），例如：
  `powershell -ExecutionPolicy Bypass -File scriptseset-nexforum.ps1 -DryRun`
