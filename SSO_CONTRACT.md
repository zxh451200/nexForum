# NexForum SSO / OAuth 契约（基于框架能力核实）

> 结论：框架同时提供**「作为 OIDC Provider」**与**「接入外部 IdP 登录」**两种能力，均无需自建。
> 本仓库不重复实现，只记录实际操作与验证边界。

## 1. 作为 OIDC Provider（已端到端验证 ✅）

框架模块 `modules/sso`：下游应用（client）接入、授权码 + **强制 PKCE(S256)**、JWKS、userinfo、logout、可选组织通讯录 scope。

### 已验证流程（2026-10-20，真实服务 + 真实数据库）

```
[PASS] GET  /api/v1/oauth/.well-known/openid-configuration   → issuer / token_endpoint
[PASS] GET  /api/v1/oauth/jwks                                → keys=1
[PASS] POST /api/v1/sso/apps（管理员）                        → clientId + 一次性 clientSecret
[PASS] GET  /api/v1/oauth/authorize/info?client_id&redirect_uri → 应用名
[PASS] POST /api/v1/oauth/authorize（管理端登录态 + PKCE S256）→ redirectTo 含 code 与 state
[PASS] POST /api/v1/oauth/token（code + code_verifier）        → access_token
[PASS] GET  /api/v1/oauth/userinfo（Bearer）                   → sub = 用户 ID
```

关键约束（代码核实）：
- `redirect_uri` 严格字符串匹配注册值；不允许通配/片段/用户信息。
- **PKCE 必填**：`code_challenge_method=S256`，challenge 必须是合法 base64url-sha256。
- scope 白名单：`openid profile email phone roles`，且必须包含 `openid`。
- 应用按租户隔离；超管可见全部；`roleIds` 控制可见范围；`allowOrgRead` 才允许 `client_credentials` 拉取 `/oauth/org/*`。
- 签名私钥存放 `data/sso-keys/`（**已加入 .gitignore**）；`POST /sso/keys/rotate` 轮换，旧 key 保留 7 天用于验证旧令牌。
- 协议端点挂在 `/api/v1/oauth/*`（框架说明：`/.well-known` 无法挂站点根路径）。

### 管理接口（`sso:list` / `sso:edit`）
`GET/POST /sso/apps`、`PUT/DELETE /sso/apps/:id`、`PUT /sso/apps/:id/enabled`、`POST /sso/apps/:id/reset-secret`、`GET /sso/portal`。

## 2. 接入外部 IdP 登录（能力存在，未联调外部凭据）

配置项位于 `config/config.yaml` 的 `auth.providers`（`config/default.yaml` 有完整示例）：
`wecom / dingtalk / feishu / google / github / oidc`；通用字段：

- `client_id` / `client_secret`（用 `${ENV}` 引用，不写明文）
- `redirect_uris`：前端回调页 `/login/oauth/<provider>` 的完整 URL（精确匹配）
- `match_by`：`phone | email | employee_no`（email 只认已验证邮箱）
- `auto_create` + `default_role`（默认 guest）
- `allowed_email_domains`

**未验证**：真实第三方授权往返（缺 client 凭据与外网可达性）。启用步骤：填 provider 配置 → 重启 → `GET /api/v1/auth/methods` 应出现该 provider → 前端登录页走 `/login/oauth/<provider>`。

## 3. 与规范 §7.1 的差距

| 能力 | 现状 |
|---|---|
| OAuth/OIDC 登录 | ✅ 框架提供（客户端） |
| 企业 SSO（OIDC） | ✅ 框架可作 Provider；接入企业 IdP 用 `auth.providers.oidc` |
| SAML 2.0 | ❌ 未提供 |
| SCIM 用户同步 | ❌ 未提供（有 org users/depts 只读接口） |
| 多因素认证（MFA） | ❌ 未提供 |
| IdP 发起登录（IdP-initiated） | ❌ 未验证/未提供 |

## 4. 运维注意

- `data/sso-keys/` 是**私钥**：不入库、不备份到公共位置；轮换用管理接口。
- client secret 仅创建/重置时返回一次；丢失只能重置。
- 令牌端点有失败限流；异常 429 属预期保护。
