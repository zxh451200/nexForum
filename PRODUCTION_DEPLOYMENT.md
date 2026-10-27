# NexForum 生产环境部署手册

> 版本：v1.0.0（2026-10-27）
> 适用：Linux 单机/多实例生产部署；Windows 内网部署见第 17 节。
> 说明：文中所有命令、配置键、环境变量均按当前代码核对；nginx / systemd 示例未在本机实跑（本机无 Linux/nginx），其余“已验证”条目为实际执行结果。

---

## 1. 交付物与拓扑

生产只需要以下内容（交付 zip 已包含）：

```
nexforum/
├── bin/nexforum-server                # Linux 主程序（Windows 为 nexforum-server.exe）
├── bin/nexforum-dbadmin-linux-amd64   # 列库/删库工具（一键重置用）
├── config/default.yaml                # 框架默认配置（不要改，升级会覆盖）
├── config/locales/                    # 后端错误文案语言包
├── migrations/                        # 框架 + 业务迁移（运行时从磁盘读取，不能少）
├── plugins/                           # 已编译插件的 plugin.yaml 清单
└── scripts/                           # Windows 双击脚本（Linux 不使用）
```

运行时还会生成：

```
config/config.yaml     # 本实例配置（0600，含数据库密码等，不入库）
data/                  # jwt.secret、上传文件、SSO 私钥、run/nexadmin.pid 等（0700）
backup/                # 内置备份输出（建议放独立磁盘）
logs/                  # 仅 `nexforum-server start` 后台模式使用；systemd 下看 journald
```

推荐拓扑：

```
Internet → nginx(443/TLS) → 127.0.0.1:8080 nexforum-server → PostgreSQL/MySQL
                                        ├── Redis（多实例必需）
                                        └── 本地磁盘或 S3（附件）
```

**铁律**：应用端口只监听回环，不直接暴露公网。

---

## 2. 前置条件

| 项目 | 要求 |
|---|---|
| OS | Linux x86_64（内核 ≥ 4.x）；Windows 见第 17 节 |
| 数据库 | PostgreSQL ≥ 14（实测 18.6）或 MySQL ≥ 8.0（实测 8，phpstudy）或 MariaDB |
| 缓存 | 单实例可 `memory`；多实例必须 Redis/Valkey（OAuth state、OTP 锁定、限流计数都在缓存） |
| 反向代理 | nginx ≥ 1.20（TLS 终止、SSE 关闭缓冲、上传大小限制） |
| 备份工具 | `pg_dump`/`psql` 或 `mysqldump`/`mysql` 在 PATH（内置备份与 restore 依赖） |
| 端口 | 8080（应用，仅回环）、443（nginx）；数据库/Redis 按实际 |
| 时间 | 服务器与数据库 NTP 同步；业务时间统一存 UTC |
| 账号 | 专用系统用户（示例 `nexforum`），不要用 root 运行 |

---

## 3. 目录与权限

```bash
sudo useradd --system --home /opt/nexforum --shell /usr/sbin/nologin nexforum
sudo mkdir -p /opt/nexforum /var/lib/nexforum/data /var/backups/nexforum
sudo unzip nexforum-v1.0.0-*.zip -d /opt/nexforum
sudo chown -R nexforum:nexforum /opt/nexforum /var/lib/nexforum /var/backups/nexforum
sudo chmod 700 /var/lib/nexforum/data /var/backups/nexforum
```

- `config/config.yaml` 必须 `0600`（含数据库密码/OAuth secret）。
- `data/` 必须 `0700`（jwt 密钥、SSO 私钥、上传文件）。
- `migrations/`、`plugins/`、`config/default.yaml` 保持只读（运行用户不需要写）。
- 如果上传走本地磁盘，把 `data/uploads` 放到单独数据盘或挂载点；多实例必须改用 S3（见第 9 节）。

> `migrations/` 是运行时依赖：程序不会把迁移嵌入二进制。漏拷贝会在 `init`/`migrate` 时报
> `找不到框架迁移目录 migrations/framework`。

---

## 4. 配置

### 4.1 首次生成 config.yaml

不要手写全量配置。先执行初始化（第 6 节），它会生成：

```yaml
# config/config.yaml（由 init 生成，已含 database/cache/admin）
app:
  name: NexForum
  timezone: Asia/Shanghai
database:
  type: postgres
  host: 127.0.0.1
  port: 5432
  user: nexforum
  password: "***"
  name: nexforum
cache:
  driver: memory
  addr: ""
  password: ""
```

初始化完成后，按需**追加**生产段（不要覆盖 database/cache）：

```yaml
app:
  env: production          # 关闭开发 CORS 放行；生产必须
  auto_migrate: false      # 生产建议 false：启动时若有待迁移会拒绝启动
server:
  port: 8080               # 只监听由 nginx 转发；不要 0.0.0.0 暴露
  cors_origins: []         # 前后端同域时留空
auth:
  jwt_secret: ""           # 留空=首次启动生成 data/jwt.secret；多实例必须显式统一
  access_ttl: 30m
  refresh_ttl: 168h
storage:
  driver: local            # 多实例改为 s3
metrics:
  enabled: true
  token: ""                # 建议设置；见第 14 节访问控制
backup:
  dir: /var/backups/nexforum
  keep_days: 30
  keep_count: 10
  schedule: "02:30"        # 每天备份；多实例只在一台开启
setup:
  allow_remote: false      # 已初始化后向导不可远程访问
```

完整可选项（缓存、SMS、存储、限流、任务、导出、AI、代理等）见 `config/default.yaml` 注释，只把需要改的键写进 `config/config.yaml`。

### 4.2 密钥怎么给

| 密钥 | 推荐方式 |
|---|---|
| 数据库密码 | 环境变量 `NEXADMIN_DATABASE_PASSWORD`（config 里留空） |
| JWT 签名密钥 | `NEXADMIN_AUTH_JWT_SECRET`（多实例必须完全一致） |
| 指标 token | `NEXADMIN_METRICS_TOKEN` |
| OAuth client secret | `config.yaml` 写 `${GITHUB_CLIENT_SECRET}`，由环境变量注入（只有 `auth.providers` 与 `storage.s3` 会展开 `${ENV}`） |
| S3 密钥 | `storage.s3.access_key: ${S3_ACCESS_KEY}` 等 |
| SMTP | 只走环境变量（见 4.3） |
| 取消订阅签名密钥 | `NEXFORUM_UNSUBSCRIBE_SECRET`（多实例统一；未设置会落 `data/unsubscribe.secret`） |

把环境变量写进 `/etc/nexforum.env`（`0600`，`root:nexforum`）：

```ini
NEXADMIN_APP_ENV=production
NEXADMIN_SERVER_PORT=8080
NEXADMIN_DATABASE_HOST=127.0.0.1
NEXADMIN_DATABASE_PORT=5432
NEXADMIN_DATABASE_USER=nexforum
NEXADMIN_DATABASE_PASSWORD=change-me
NEXADMIN_DATABASE_NAME=nexforum
NEXADMIN_DATABASE_NODE_ID=1
NEXADMIN_CACHE_DRIVER=redis
NEXADMIN_CACHE_ADDR=127.0.0.1:6379
NEXADMIN_CACHE_PASSWORD=
NEXADMIN_AUTH_JWT_SECRET=at-least-32-random-chars-shared-by-all-instances
NEXADMIN_METRICS_TOKEN=random-scrape-token
```

> 注意：`${ENV}` 展开只发生在 OAuth provider 与 `storage.s3` 配置；数据库/SMTP 等请用 `NEXADMIN_*` / `NEXFORUM_*` 环境变量或 0600 配置文件。

### 4.3 运行时环境变量（NEXFORUM_*）

| 变量 | 作用 |
|---|---|
| `NEXFORUM_SMTP_HOST/PORT/USER/PASS/FROM` | 邮件发送；未配置=noop（邮件静默不发）。QQ 邮箱用 465 + 授权码 |
| `NEXFORUM_SMTP_TIMEOUT_SECONDS` | 发信超时 |
| `NEXFORUM_PUBLIC_BASE_URL` | 邮件验证/退订链接、canonical 使用；必须公网 https |
| `NEXFORUM_REQUIRE_EMAIL_VERIFY=1` | 强制邮箱验证后才能登录（默认关闭） |
| `NEXFORUM_UNSUBSCRIBE_SECRET` | 退订链接 HMAC 密钥（多实例统一） |
| `NEXFORUM_AI_DAILY_QUOTA` | 每人每日 AI 次数，默认 200，0=不限 |
| `NEXFORUM_EMBEDDING_BASE_URL/API_KEY/MODEL/TIMEOUT_SECONDS` | 语义检索（OpenAI 兼容 embeddings）；未配置=503 降级 |
| `NEXFORUM_DIGEST_ENABLED` / `NEXFORUM_DIGEST_HOUR` | 每日摘要开关/小时；多实例靠数据库去重 |
| `NEXFORUM_ATTACHMENT_CLEAN_INTERVAL` | 孤儿附件清理间隔，默认 6h；`0` 关闭 |
| `NEXFORUM_SPAM_ENABLED/BANNED_WORDS/MAX_LINKS` | 反垃圾规则 |
| `NEXFORUM_WEBHOOK_ALLOW_PRIVATE=1` | 允许 Webhook 指向私网（默认禁止） |
| `NEXFORUM_PLUGIN_MARKET_URL` / `..._INSECURE` | 插件市场目录；`INSECURE` 仅本地联调 |
| `NEXFORUM_PLUGIN_ROOT` / `NEXFORUM_PLUGIN_INBOX` | 插件根目录与下载目录 |

### 4.4 第三方登录与网络出口

- 在 `config.yaml` 的 `auth.providers.<name>` 配置 `client_id/client_secret/redirect_uris`；
  `redirect_uris` 必须是公网 HTTPS 的 `/login/oauth/<provider>`，且与厂商控制台逐字一致。
- 服务器访问不到 GitHub/Google 时，用 `auth.proxy` 指定代理（**不要**用全局 `HTTPS_PROXY`，
  否则国内 AI 端点也会被代理；必须用时把 `.bigmodel.cn` 等放进 `NO_PROXY`）。
- `match_by: email` 只匹配“已验证”邮箱；首次登录匹配不上会提示绑定已有账号。
- 本机 Dex 只是联调 IdP，生产不要使用。

### 4.5 AI 配置

AI 配置存 `sys_setting(section=ai)`（后台“系统设置”页）或 `config.yaml` 的 `ai.*`。
未配置时所有 `/assistant/*` 返回 503，论坛其它功能不受影响。
语义检索还需显式配置 embedding 模型，否则接口 503。

---

## 5. 数据库准备

### 5.1 PostgreSQL

```sql
CREATE ROLE nexforum LOGIN PASSWORD '...';
CREATE DATABASE nexforum OWNER nexforum ENCODING 'UTF8';
```

### 5.2 MySQL 8 / MariaDB

```sql
CREATE DATABASE nexforum CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;  -- MySQL 8
-- MariaDB 用：CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci
CREATE USER 'nexforum'@'127.0.0.1' IDENTIFIED BY '...';
GRANT ALL PRIVILEGES ON nexforum.* TO 'nexforum'@'127.0.0.1';
```

- 迁移需要 DDL 权限；如果要求最小权限，可先用临时 DDL 账号执行 `migrate`，再把运行账号降为 DML。
- MySQL DDL 不支持事务回滚：迁移中途失败会留下半成品表，按提示手工修复后用
  `nexforum-server migrate --mark-applied <scope>/<文件>` 标记，不要直接改 `sys_migration`。
- 本机验证过 MySQL 8 全新库初始化；MariaDB 共用同一份 SQL（047 语法已修）但本地无实例未实跑。

### 5.3 迁移策略

- 生产建议 `app.auto_migrate: false`：启动时若有待执行迁移**拒绝启动**，强制走发布流程。
- 发布前固定执行：

```bash
./bin/nexforum-server migrate --status   # 应显示 0 待执行、0 checksum 异常
./bin/nexforum-server migrate            # 执行待迁移
```

- 不要手工改已执行迁移文件（checksum 会变）；需要变更就新增迁移。

---

## 6. 首次部署

### 6.1 推荐：非交互 init（Linux/自动化）

1. 准备 `init.yaml`（与向导请求同构，**含密码，执行完立即删除**）：

```yaml
db:
  type: postgres
  host: 127.0.0.1
  port: 5432
  username: nexforum
  password: "change-me"
  database: nexforum
  autoCreate: true
cache:
  type: redis
  addr: 127.0.0.1:6379
  password: ""
admin:
  username: admin
  password: "StrongPassw0rd!"
  siteName: NexForum
  language: zh-CN
  timezone: Asia/Shanghai
```

2. 在**包根目录**执行（必须能读到 `config/default.yaml` 与 `migrations/`）：

```bash
cd /opt/nexforum
./bin/nexforum-server init --config init.yaml
rm -f init.yaml
```

成功标志：`writeConfig / migrate / seed / createAdmin / writeMark` 全部 done，且生成
`config/config.yaml`。

3. 按第 4.1 节追加生产配置，确认 `config/config.yaml` 权限 0600。

4. 启动并验收（第 7、16 节）。

### 6.2 Windows：双击脚本

解压交付包，进入 `scripts/`：

1. `initialize-nexforum.cmd`：按提示填数据库（postgres/mysql/mariadb）、管理员；
2. `start-nexforum.cmd`：后台启动并打开浏览器；
3. `stop-nexforum.cmd` 停止；`reset-nexforum.cmd` 恢复出厂（列库/列文件 + Y 确认）。

Web 初始化向导默认只允许本机（`setup.allow_remote: false`），生产请用上面的 CLI/脚本方式。

---

## 7. 以 systemd 运行（Linux）

`/etc/systemd/system/nexforum.service`：

```ini
[Unit]
Description=NexForum
After=network-online.target postgresql.service redis-server.service
Wants=network-online.target

[Service]
Type=simple
User=nexforum
Group=nexforum
WorkingDirectory=/opt/nexforum
EnvironmentFile=/etc/nexforum.env
ExecStart=/opt/nexforum/bin/nexforum-server
Restart=on-failure
RestartSec=3
TimeoutStopSec=30
LimitNOFILE=65535
# 安全加固（按需调整；本地存储需放开 data 的读写）
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/nexforum/data /var/backups/nexforum

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now nexforum
curl -fsS http://127.0.0.1:8080/healthz
```

- **不要**在 systemd 下使用 `nexforum-server start`（它是自带守护模式，会再 fork 一个进程）。
- `/healthz` 会 ping 数据库：DB 不可用时返回 503，适合做存活+就绪探针。
- 停止：`systemctl stop nexforum`；不要在 systemd 下用内置 `stop`。

---

## 8. nginx + HTTPS

```nginx
upstream nexforum_app {
    server 127.0.0.1:8080;
    keepalive 32;
}

server {
    listen 443 ssl http2;
    server_name forum.example.com;

    ssl_certificate     /etc/letsencrypt/live/forum.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/forum.example.com/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;

    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
    add_header X-Content-Type-Options nosniff always;
    add_header Referrer-Policy strict-origin-when-cross-origin always;

    client_max_body_size 12m;          # 附件接口上限 10MB，留余量

    # 指标默认不对外；需要抓取时改为 allow <监控机IP>; deny all;
    location = /metrics { deny all; }

    # SSE：关闭缓冲与缓存，读超时拉长
    location /api/v1/notification/stream {
        proxy_pass http://nexforum_app;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Connection "";
        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 1h;
    }

    # 公开门户 / SEO（详见 OPS_RUNBOOK 第 8 节）
    location /t/        { proxy_pass http://nexforum_app/api/v1/public/portal/topic/; }
    location /wiki/     { proxy_pass http://nexforum_app/api/v1/public/portal/wiki/; }
    location = /topics  { proxy_pass http://nexforum_app/api/v1/public/portal/topics$is_args$args; }
    location = /sitemap.xml { proxy_pass http://nexforum_app/api/v1/public/portal/sitemap.xml; }
    location = /robots.txt  { proxy_pass http://nexforum_app/api/v1/public/portal/robots.txt; }
    location = /rss.xml     { proxy_pass http://nexforum_app/api/v1/public/portal/rss.xml; }
    location /attachments/   { proxy_pass http://nexforum_app/api/v1/public/attachments/; }

    # SPA + API 全部交给后端（SPA 已嵌入二进制）
    location / {
        proxy_pass http://nexforum_app;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 60s;
        proxy_send_timeout 120s;
    }
}

server {
    listen 80;
    server_name forum.example.com;
    return 301 https://$host$request_uri;
}
```

**代理头与限流的重要限制**：应用设置了 `SetTrustedProxies(nil)`，不信任 `X-Forwarded-For`，
所以登录日志/按 IP 的限流看到的是 **nginx 的地址**。影响与对策：

- 按用户限流（AI、上传、反馈等）不受影响；
- 登录/验证码/SMS/初始化等“按 IP”的限流会变成全站共享额度：生产必须在 nginx 上做
  `limit_req`，或只暴露给可信入口；
- 需要真实客户端 IP 时，只能改框架 `core/router.go` 的代理信任配置（属框架区修改，需评估升级成本）。

---

## 9. 多实例部署

必须一致/共享：

| 项 | 要求 |
|---|---|
| 数据库 | 同一个库；所有实例迁移版本一致 |
| `auth.jwt_secret` | 所有实例完全一致（否则互相不认 token） |
| `database.node_id` | 每个实例唯一（0–1023），否则雪花 ID 冲突 |
| 缓存 | 必须 Redis/Valkey（OAuth state、OTP 失败计数、限流共享）；`memory` 多实例会各自计数、OAuth 回调跨实例失败 |
| 附件 | 必须 S3 或共享文件系统；本地 `data/uploads` 各实例互不可见 |
| `NEXFORUM_UNSUBSCRIBE_SECRET` | 所有实例一致，否则退订链接跨实例无效 |
| 备份 | `backup.schedule` 只在一台开启 |
| 孤儿附件清理 | 建议其它实例 `NEXFORUM_ATTACHMENT_CLEAN_INTERVAL=0`，只留一台执行 |
| 每日摘要 | 可全开（`biz_digest_log` 唯一键去重），也可只在一台开 |

负载均衡：普通 HTTP 轮询即可；SSE 是长连接，客户端固定到某实例，不需要会话粘滞。
Webhook/邮件是进程内异步队列：实例宕机会丢未投递事件（无 outbox，见 ADR-0012），
生产需接受或自行在外部做补偿。

---

## 10. 邮件 / AI / OAuth / 插件市场

- **SMTP**：`NEXFORUM_SMTP_*`，QQ 465 用授权码；上线前发一封真实验证邮件。
- **AI**：后台系统设置填 baseUrl/apiKey/model（存 `sys_setting`）；建议设 `fallbackModel`。
  出口走 `auth.proxy` 而不是全局 `HTTPS_PROXY`；必须用全局代理时把 `.bigmodel.cn` 加入 `NO_PROXY`。
- **OAuth**：厂商控制台回调填 `https://域名/login/oauth/<provider>`；`auth.providers` 的
  `redirect_uris` 必须逐字一致；密钥用 `${ENV}`。
- **插件市场**：`NEXFORUM_PLUGIN_MARKET_URL` 必须 HTTPS；下载只校验 sha256，不执行包内代码，
  安装仍需 `go run ./cmd/nexadmin plugin install <zip>` + 重新编译。
- **Webhook**：默认禁止私网目标；需要内网回调时显式 `NEXFORUM_WEBHOOK_ALLOW_PRIVATE=1`。

---

## 11. 安全基线

1. 应用端口只绑回环；防火墙只开 443（和运维入口）。
2. `app.env=production`；`setup.allow_remote=false`；初始化完成后不要保留 `init.yaml`。
3. 管理员强密码 + 2FA；删除/替换所有联调账号（`oidc-e2e`、`github-e2e`、`scriptadmin` 等）。
4. 轮换所有在开发期用过的密钥：SMTP 授权码、LLM Key、GitHub/Google/OIDC secret、
   `NEXFORUM_UNSUBSCRIBE_SECRET`、JWT secret。
5. `/metrics` 设置 token 或 nginx deny；不要把 8080 直接暴露。
6. `config/config.yaml` 0600、`data/` 0700；备份目录 0700、备份文件 0600；备份加密后异地存放。
7. 数据库账号最小权限；禁止公网访问 5432/3306/6379。
8. 上传：nginx 12m + 应用 10MB/MIME 白名单/内容嗅探；不要把上传目录配置成可执行。
9. 审计日志（`sys_oper_log`）按合规要求定期归档/清理（后台提供清理接口）。
10. 插件只装可信来源；市场只能超管使用。

---

## 12. 备份与恢复

### 12.1 自动备份（内置）

```yaml
backup:
  dir: /var/backups/nexforum
  keep_days: 30
  keep_count: 10
  schedule: "02:30"
```

- 依赖系统 `pg_dump` / `mysqldump`；备份文件权限 0600。
- 多实例只在一台开启 `schedule`。
- 除数据库外，另需备份：`config/config.yaml`、`data/jwt.secret`、`data/sso-keys/`、
  `data/unsubscribe.secret`、本地存储的 `data/uploads/`。

### 12.2 恢复

```bash
sudo systemctl stop nexforum
./bin/nexforum-server restore /var/backups/nexforum/xxx.sql --yes
sudo systemctl start nexforum
curl -fsS http://127.0.0.1:8080/healthz
```

- `restore` 会校验 sha256、列出将覆盖的库、自动再做一份“恢复前备份”。
- 恢复演练至少每季度一次，记录实际 RTO；没有演练不要对外承诺恢复能力。

---

## 13. 升级与回滚

```bash
# 1) 备份
#    用后台「数据备份」页触发，或依赖 backup.schedule 的计划任务产物；
#    也可直接使用 pg_dump / mysqldump。二进制没有 backup 子命令。
sudo systemctl stop nexforum

# 2) 替换程序与迁移（保留 config/config.yaml 与 data/）
unzip -o nexforum-vX.Y.Z.zip -d /tmp/new
sudo rsync -a --delete /tmp/new/bin/ /opt/nexforum/bin/
sudo rsync -a /tmp/new/migrations/ /opt/nexforum/migrations/
sudo rsync -a /tmp/new/config/default.yaml /tmp/new/config/locales/ /opt/nexforum/config/  # 注意不要覆盖 config.yaml
sudo rsync -a /tmp/new/plugins/ /opt/nexforum/plugins/

# 3) 迁移
cd /opt/nexforum
./bin/nexforum-server migrate --status
./bin/nexforum-server migrate

# 4) 启动与验收
sudo systemctl start nexforum
curl -fsS http://127.0.0.1:8080/healthz
```

- 回滚：换回旧二进制 + 用升级前备份恢复数据库。**迁移不回滚**，只回退二进制不够。
- MySQL 迁移失败且已部分执行：按错误提示手工修复，再用 `migrate --mark-applied` 标记；
  不要删除 `sys_migration` 记录来“强行重跑”。

---

## 14. 监控与日志

| 项 | 说明 |
|---|---|
| `/healthz` | 进程 + 数据库 ping；DB 故障返回 503，可做存活/就绪探针 |
| `/metrics` | Prometheus 文本；配置 `metrics.token` 后必须 `Authorization: Bearer <token>`；token 为空时只允许回环且拒绝带 `X-Forwarded-For` 的请求——仍需 nginx 层 deny/限源 |
| 日志 | systemd 下 `journalctl -u nexforum`；内置后台模式写 `logs/`；建议 logrotate/保留 30 天 |
| 审计 | `sys_oper_log`：2FA、分类权限/删除、举报处置/删除、插件下载等已接入 |
| 建议告警 | `/healthz` 失败、5xx 比例、DB 连接池耗尽、邮件发送失败、AI 502/504、备份过期、磁盘/上传目录容量 |

---

## 15. 常见问题

| 现象 | 原因/处理 |
|---|---|
| 启动报“有待执行迁移” | `app.auto_migrate=false` 且未迁移：先 `migrate` |
| `init` 报找不到 `migrations/framework` | 没在包根目录执行，或交付包漏 `migrations/` |
| 登录后所有人共享限流额度 | 应用不信任 `X-Forwarded-For`；在 nginx 做 `limit_req`（见第 8 节） |
| OAuth 回调 400/invalid state | 回调地址不一致，或 state 超过 5 分钟，或缓存不是共享 Redis |
| 邮件“发送成功”但没收到 | SMTP 未配置走 noop；检查 `NEXFORUM_SMTP_*` 与发件人域名限制 |
| AI 全部 502 | 全局 `HTTPS_PROXY` 误伤国内 AI 端点；把 `.bigmodel.cn` 放 `NO_PROXY` |
| 附件 413 | nginx `client_max_body_size` 太小（应用限制 10MB） |
| SSE 不推送 | nginx 缓冲未关、读超时太短 |
| `/metrics` 403 | 正常：未配置 token 且请求带代理头；设置 token 或 nginx 限源 |
| MySQL 初始化失败 | 确认迁移目录完整；047 已在 v1.0.0 修复 |

---

## 16. 上线验收清单（Go / No-Go）

- [ ] `./bin/nexforum-server migrate --status`：0 待执行、0 checksum 异常
- [ ] `systemctl status nexforum` active；`curl -fsS http://127.0.0.1:8080/healthz` 200
- [ ] 公网 `https://域名/` 返回 SPA；`/dashboard` 可登录
- [ ] 管理员已改强密码并启用 2FA；测试账号已删除
- [ ] 发一封真实邮件（验证/回复通知）成功
- [ ] 上传一个附件并下载成功；`/attachments/...` 正常
- [ ] OAuth 登录（如启用）公网回调成功
- [ ] `/metrics` 从非授权来源返回 403/401
- [ ] 备份任务已产出文件，`restore --dry-run` 可读
- [ ] nginx 已限制 `/metrics`、`client_max_body_size`、SSE 关闭缓冲
- [ ] 日志/审计可查；磁盘与备份空间充足
- [ ] 回滚包与数据库备份可用

---

## 17. Windows 内网部署（可选）

交付包自带双击脚本，适合内网/单机：

1. `scripts/initialize-nexforum.cmd` 初始化；
2. `scripts/start-nexforum.cmd` 启动（后台，自动探测端口占用）；
3. `scripts/stop-nexforum.cmd` 停止；
4. `scripts/reset-nexforum.cmd` 恢复出厂（先列清单，Y 确认）。

注意：

- 端口取自 `config/config.yaml` 的 `server.port`（未设置用默认 8080）；被占用会拒绝启动。
- 生产仍建议前面挂 IIS/nginx 做 HTTPS，应用只监听回环。
- 本机 `taskkill` 对 `nexforum-server` 常超时，脚本使用 PowerShell `Stop-Process -Force`。
- 作为 Windows 服务运行未在本项目验证（可用 NSSM/WinSW 包装 `nexforum-server.exe` 前台模式）。

---

## 18. 已知边界（部署前需知）

- **MariaDB**：SQL 与 MySQL 共用并已修复 047 语法，但本机无实例未实跑。
- **Docker/compose**：交付物不含经实跑验证的容器镜像；本机无 Docker。
- **语义检索**：需显式配置 embedding；未配置时 `/search/semantic` 503，关键词/FTS 正常。
- **主题市场 / 字典数据翻译**：未实现（见 GAP_ANALYSIS）。
- **Webhook/邮件队列**：进程内异步，无 outbox；实例宕机可能丢未投递事件。
- **AI 上游**：智谱高峰期可能 504/502（已有一次模型回退），建议监控并在必要时提高超时。
- **客户端 IP**：不信任转发头（框架约束），IP 维度限流需在 nginx 做。

---

## 19. 相关文档

- `OPS_RUNBOOK.md`：备份/恢复、nginx 门户映射、SMTP、AI、OIDC、插件市场、2FA 等专题
- `RELEASE_NOTES_v1.0.0.md` / `RELEASE_CHECKLIST_v1.0.0.md`：发布与产物哈希
- `TEST_REPORT_2026-10-26.md`：全量回归结果
- `GAP_ANALYSIS.md`：已知差距与不做项
- `adr/`：架构决策记录（恢复码、插件市场、时区、GORM、审核队列、AI 配额等）
