# API 设计规范与 OpenAPI 契约

## 基础约定

### 版本管理

- **API 前缀**: `/api/v1/`
- **未来版本**: `/api/v2/` (语义版本控制)
- **弃用策略**: 至少提前 6 个月通知，保留 2 个版本并行期

### 请求格式

**Content-Type**: `application/json`  
**Accept**: `application/json`

### 响应格式

#### 成功响应

```json
{
  "data": {
    "id": "uuid-here",
    "name": "Topic Title"
  }
}
```

#### 分页列表

```json
{
  "data": [
    { "id": "...", "title": "..." }
  ],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 156,
    "total_pages": 8
  }
}
```

#### 游标分页

```json
{
  "data": [...],
  "pagination": {
    "has_next_page": true,
    "end_cursor": "cursor_xyz"
  }
}
```

#### 错误响应

```json
{
  "error": {
    "code": "TOPIC_NOT_FOUND",
    "message": "主题不存在",
    "details": {
      "topic_id": "uuid-here"
    },
    "request_id": "req_abc123xyz"
  }
}
```

错误码清单见下文。

---

## HTTP 方法使用规范

### GET - 获取资源

```http
GET /api/v1/topics/:id HTTP/1.1
Host: forum.example.com
```

特点：
- ✅ 幂等（多次执行结果相同）
- ✅ 安全（不修改服务器状态）
- ✅ 可缓存（适当设置 Cache-Control）

### POST - 创建资源或执行操作

```http
POST /api/v1/topics HTTP/1.1
Host: forum.example.com
Content-Type: application/json

{
  "title": "New Topic",
  "category_id": "uuid",
  "content": "Content here..."
}
```

使用场景：
- 创建新资源：`POST /topics`, `POST /categories`
- 非标准操作：`POST /topics/:id/lock`, `POST /topics/:id/report`

### PUT - 全量更新

```http
PUT /api/v1/topics/:id HTTP/1.1
Host: forum.example.com
Content-Type: application/json

{
  "title": "Updated Title",
  "category_id": "uuid",
  "content": "Full content..."
}
```

特点：
- 替换整个资源
- 必须提供所有必填字段

### PATCH - 部分更新

```http
PATCH /api/v1/topics/:id HTTP/1.1
Host: forum.example.com
Content-Type: application/json

{
  "title": "Only Update This Field"
}
```

特点：
- 只更新提供的字段
- 其他字段保持不变

### DELETE - 删除资源

```http
DELETE /api/v1/topics/:id HTTP/1.1
Host: forum.example.com
```

返回：
- `204 No Content` (成功且无响应体)
- 或 `200 OK` with confirmation message

---

## 通用查询参数

### 分页参数

```
?page=1          # 页码，默认 1
&limit=20        # 每页数量，默认 20，最大 100
&sort=-created_at  # 排序，-表示降序
```

### 过滤参数

```
?category_id=uuid
&author_id=uuid
&status=published
&tag=ai,help
&before=2026-10-20
&after=2026-10-01
```

### 语言参数

```
?lang=zh-Hans    # 界面语言
&content_lang=en # 内容语言筛选
```

### 展开关联

```
?expand=author,category   # 展开关联数据
&fields=id,title,content  # 仅返回特定字段
```

---

## 权限模型

### 权限码格式

```
<module>:<action>
```

示例:
- `topic:create` - 创建主题
- `topic:edit` - 编辑主题
- `topic:delete` - 删除主题
- `moderation:flag` - 举报内容
- `admin:user:list` - 管理用户列表

### 权限检查时机

```go
func CreateTopic(c *gin.Context) {
    // 1. 验证身份
    userID := auth.GetUserID(c)
    
    // 2. 检查模块权限
    if err := auth.Check(c, "topic:create"); err != nil {
        c.JSON(403, error.PermissionDenied())
        return
    }
    
    // 3. 检查资源级权限（如适用）
    categoryID := c.PostForm("category_id")
    if err := checkCategoryWritePermission(c, categoryID, userID); err != nil {
        c.JSON(403, error.PermissionDeniedForResource())
        return
    }
    
    // ... 业务逻辑
}
```

### 中间件自动注入

```go
// 路由注册时指定所需权限
r.POST("/topics", 
    auth.Middleware(),              // 身份验证
    permission.Middleware("topic:create"),  // 权限检查
    rateLimit.Middleware("topic:create"),   // 限流
    handler.CreateTopic
)
```

---

## 认证与授权

### JWT Token 结构

```json
{
  "alg": "HS256",
  "typ": "JWT"
}
{
  "sub": "uuid-user-id",
  "tenant_id": "uuid-tenant-id",
  "email": "user@example.com",
  "roles": ["user", "moderator"],
  "permissions": ["topic:create", "post:reply"],
  "iat": 1697788800,
  "exp": 1697875200
}
```

### 请求头格式

```http
Authorization: Bearer <access_token>
X-Tenant-ID: uuid-tenant-id  # 可选，用于多租户场景
Accept-Language: zh-Hans     # 语言协商
```

### OAuth 流程

```typescript
// 1. 重定向到 OAuth 提供商
GET /api/v1/auth/oauth/github

// 2. 回调处理
GET /api/v1/auth/callback/github?code=...

// 3. 获取访问令牌并登录
POST /api/v1/auth/login-with-oauth
{
  "provider": "github",
  "code": "authorization_code"
}
```

---

## 错误码清单

### 认证相关

| Code | HTTP Status | 描述 |
|------|-------------|------|
| `AUTH_REQUIRED` | 401 | 需要登录 |
| `INVALID_TOKEN` | 401 | Token 无效或过期 |
| `TOKEN_EXPIRED` | 401 | Token 已过期，请刷新 |
| `INVALID_CREDENTIALS` | 401 | 邮箱或密码错误 |
| `ACCOUNT_SUSPENDED` | 403 | 账户已被封禁 |
| `MFA_REQUIRED` | 401 | 需要两步验证 |

### 授权相关

| Code | HTTP Status | 描述 |
|------|-------------|------|
| `PERMISSION_DENIED` | 403 | 无权执行此操作 |
| `RESOURCE_FORBIDDEN` | 403 | 无权访问此资源 |
| `TENANT_MISMATCH` | 403 | 租户不匹配 |

### 资源相关

| Code | HTTP Status | 描述 |
|------|-------------|------|
| `TOPIC_NOT_FOUND` | 404 | 主题不存在 |
| `POST_NOT_FOUND` | 404 | 回复不存在 |
| `CATEGORY_NOT_FOUND` | 404 | 分类不存在 |
| `USER_NOT_FOUND` | 404 | 用户不存在 |
| `TAG_NOT_FOUND` | 404 | 标签不存在 |

### 验证错误

| Code | HTTP Status | 描述 |
|------|-------------|------|
| `VALIDATION_ERROR` | 400 | 参数验证失败 |
| `EMAIL_INVALID` | 400 | 邮箱格式错误 |
| `PASSWORD_TOO_SHORT` | 400 | 密码长度不足 |
| `TITLE_REQUIRED` | 400 | 标题不能为空 |
| `CONTENT_TOO_LONG` | 400 | 内容超过限制 |
| `DUPLICATE_TAG` | 400 | 标签重复 |
| `INVALID_SLUG` | 400 | Slug 格式错误 |

### 业务逻辑错误

| Code | HTTP Status | 描述 |
|------|-------------|------|
| `RATE_LIMITED` | 429 | 请求过于频繁 |
| `TOPIC_LOCKED` | 403 | 主题已锁定，禁止回复 |
| `ALREADY_BOOKMARKED` | 409 | 已收藏 |
| `ALREADY_REACTED` | 409 | 已有反应 |
| `TOPIC_ALREADY_PINNED` | 409 | 已置顶 |
| `NOTIFICATION_DISABLED` | 400 | 该用户关闭通知 |

### AI 相关

| Code | HTTP Status | 描述 |
|------|-------------|------|
| `AI_SERVICE_UNAVAILABLE` | 503 | AI 服务暂时不可用 |
| `AI_QUOTA_EXCEEDED` | 403 | AI 用量超出配额 |
| `AI_DAILY_LIMIT_REACHED` | 429 | 今日 AI 次数用尽 |
| `AI_CONTENT_FILTERED` | 400 | AI 输出被内容过滤器拦截 |

### 系统错误

| Code | HTTP Status | 描述 |
|------|-------------|------|
| `INTERNAL_ERROR` | 500 | 内部服务器错误 |
| `DATABASE_ERROR` | 500 | 数据库错误 |
| `SEARCH_UNAVAILABLE` | 503 | 搜索服务暂不可用 |

---

## OpenAPI 规范定义

### 路径模板

```yaml
paths:
  /topics:
    get:
      summary: 列出主题
      parameters:
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/Limit'
        - in: query
          name: category_id
          schema:
            type: string
            format: uuid
    post:
      summary: 创建主题
      requestBody:
        $ref: '#/components/requestBodies/CreateTopic'
      responses:
        '201':
          $ref: '#/components/responses/CreateTopicSuccess'

  /topics/{id}:
    get:
      summary: 获取主题详情
      parameters:
        - $ref: '#/components/parameters/TopicID'
    patch:
      summary: 部分更新主题
      parameters:
        - $ref: '#/components/parameters/TopicID'
      requestBody:
        $ref: '#/components/requestBodies/PatchTopic'
    delete:
      summary: 删除主题
      parameters:
        - $ref: '#/components/parameters/TopicID'
```

### 组件定义

```yaml
components:
  schemas:
    Topic:
      type: object
      required:
        - id
        - title
        - category_id
        - author_id
      properties:
        id:
          type: string
          format: uuid
        title:
          type: object
          additionalProperties:
            type: string
          description: 翻译映射 {en: "...", zh-Hans: "..."}
        content:
          type: string
        content_lang:
          type: string
          pattern: '[a-z]{2}(-[A-Z]{2})?'
          description: BCP47 语言标签
        category_id:
          type: string
          format: uuid
        author_id:
          type: string
          format: uuid
        status:
          type: string
          enum: [draft, published, edited, hidden, deleted]
        is_pinned:
          type: boolean
        is_locked:
          type: boolean
        view_count:
          type: integer
          minimum: 0
        reply_count:
          type: integer
          minimum: 0
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
    
    TopicListResponse:
      type: object
      properties:
        data:
          type: array
          items:
            $ref: '#/components/schemas/Topic'
        pagination:
          $ref: '#/components/schemas/Pagination'
    
    Pagination:
      type: object
      properties:
        page:
          type: integer
          minimum: 1
        limit:
          type: integer
          minimum: 1
          maximum: 100
        total:
          type: integer
          minimum: 0
        total_pages:
          type: integer
          minimum: 0
    
    Error:
      type: object
      required:
        - code
        - message
      properties:
        code:
          type: string
        message:
          type: string
        details:
          type: object
        request_id:
          type: string

  parameters:
    Page:
      name: page
      in: query
      schema:
        type: integer
        default: 1
        minimum: 1
    
    Limit:
      name: limit
      in: query
      schema:
        type: integer
        default: 20
        minimum: 1
        maximum: 100
    
    TopicID:
      name: id
      in: path
      required: true
      schema:
        type: string
        format: uuid
  
  requestBodies:
    CreateTopic:
      required: true
      content:
        application/json:
          schema:
            type: object
            required:
              - title
              - category_id
              - content
            properties:
              title:
                type: object
                additionalProperties:
                  type: string
              category_id:
                type: string
                format: uuid
              content:
                type: string
              content_lang:
                type: string
              tags:
                type: array
                items:
                  type: string
                  format: uuid
              organization_id:
                type: string
                format: uuid
                nullable: true
              
    PatchTopic:
      content:
        application/json:
          schema:
            type: object
            properties:
              title:
                type: object
                additionalProperties:
                  type: string
              content:
                type: string
              pinned:
                type: boolean
              locked:
                type: boolean

  responses:
    CreateTopicSuccess:
      description: 主题创建成功
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Topic'
    
    NotFound:
      description: 资源不存在
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
          example:
            error:
              code: TOPIC_NOT_FOUND
              message: 主题不存在
              details:
                topic_id: uuid-here

  securitySchemes:
    bearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT
```

---

## API 端点完整清单

### 认证 (`/api/v1/auth/*`)

```
POST   /api/v1/auth/register               # 注册
POST   /api/v1/auth/login                  # 登录
POST   /api/v1/auth/logout                 # 登出
POST   /api/v1/auth/refresh                # 刷新 Token
POST   /api/v1/auth/forgot-password        # 忘记密码
POST   /api/v1/auth/reset-password         # 重置密码
POST   /api/v1/auth/verify-email           # 验证邮箱
GET    /api/v1/auth/me                     # 当前用户信息
POST   /api/v1/auth/oauth/github           # GitHub OAuth 跳转
GET    /api/v1/auth/callback/github        # GitHub OAuth 回调
```

### 用户 (`/api/v1/users/*`)

```
GET    /api/v1/users/:id                   # 用户资料
GET    /api/v1/users/:id/topics            # 用户的主题
GET    /api/v1/users/:id/posts             # 用户的帖子
GET    /api/v1/users/me                    # 当前用户完整信息
PATCH  /api/v1/users/me                    # 更新当前用户
PATCH  /api/v1/users/me/preferences        # 更新偏好设置
PUT    /api/v1/users/me/avatar             # 更换头像
DELETE /api/v1/users/me                    # 删除账号
GET    /api/v1/users/:id/followers         # 粉丝列表
GET    /api/v1/users/:id/following         # 关注列表
POST   /api/v1/users/:id/follow            # 关注用户
DELETE /api/v1/users/:id/follow            # 取消关注
```

### 组织 (`/api/v1/organizations/*`)

```
GET    /api/v1/organizations               # 组织列表
POST   /api/v1/organizations               # 创建组织
GET    /api/v1/organizations/:id           # 组织详情
PATCH  /api/v1/organizations/:id           # 更新组织
DELETE /api/v1/organizations/:id           # 删除组织
GET    /api/v1/organizations/:id/members   # 成员列表
POST   /api/v1/organizations/:id/members   # 添加成员
DELETE /api/v1/organizations/:id/members/:user_id  # 移除成员
```

### 分类 (`/api/v1/categories/*`)

```
GET    /api/v1/categories                  # 分类树
POST   /api/v1/categories                  # 创建分类
GET    /api/v1/categories/:id              # 分类详情
PATCH  /api/v1/categories/:id              # 更新分类
DELETE /api/v1/categories/:id              # 删除分类
GET    /api/v1/categories/:id/topics       # 分类下的主题
```

### 主题 (`/api/v1/topics/*`)

```
GET    /api/v1/topics                      # 主题列表
POST   /api/v1/topics                      # 创建主题
GET    /api/v1/topics/:id                  # 主题详情
PATCH  /api/v1/topics/:id                  # 编辑主题
DELETE /api/v1/topics/:id                  # 删除主题
POST   /api/v1/topics/:id/lock             # 锁定主题
POST   /api/v1/topics/:id/unlock           # 解锁主题
POST   /api/v1/topics/:id/pin              # 置顶
POST   /api/v1/topics/:id/unpin            # 取消置顶
POST   /api/v1/topics/:id/reactions        # 添加反应
DELETE /api/v1/topics/:id/reactions/:type  # 移除反应
POST   /api/v1/topics/:id/bookmark         # 收藏
DELETE /api/v1/topics/:id/bookmark         # 取消收藏
GET    /api/v1/topics/:id/subscribers      # 订阅者列表
```

### 帖子 (`/api/v1/posts/*`)

```
GET    /api/v1/topics/:id/posts            # 主题的回复列表
POST   /api/v1/topics/:id/posts            # 发布回复
GET    /api/v1/posts/:id                   # 单个回复详情
PATCH  /api/v1/posts/:id                   # 编辑回复
DELETE /api/v1/posts/:id                   # 删除回复
POST   /api/v1/posts/:id/reactions         # 添加反应
```

### 标签 (`/api/v1/tags/*`)

```
GET    /api/v1/tags                        # 标签列表
POST   /api/v1/tags                        # 创建标签
GET    /api/v1/tags/:id                    # 标签详情
PATCH  /api/v1/tags/:id                    # 更新标签
DELETE /api/v1/tags/:id                    # 删除标签
GET    /api/v1/tags/:id/topics             # 标签下的主题
```

### 搜索 (`/api/v1/search/*`)

```
GET    /api/v1/search                      # 全局搜索
GET    /api/v1/search/suggestions          # 搜索建议
GET    /api/v1/search/stats                # 搜索统计
POST   /api/v1/search/analyze              # 分析查询意图
```

### 通知 (`/api/v1/notifications/*`)

```
GET    /api/v1/notifications               # 通知列表
POST   /api/v1/notifications/read-all      # 全部已读
PATCH  /api/v1/notifications/:id/read      # 标记已读
DELETE /api/v1/notifications/:id           # 删除通知
GET    /api/v1/notification-preferences    # 获取通知偏好
PATCH  /api/v1/notification-preferences    # 更新通知偏好
```

### 报告 (`/api/v1/reports/*`)

```
POST   /api/v1/reports                     # 提交举报
GET    /api/v1/reports                     # 我的举报列表
GET    /api/v1/reports/:id/status          # 举报处理状态
```

###  moderation (`/api/v1/moderation/*`)

```
GET    /api/v1/moderation/queue            # 审核队列 (版主)
PATCH  /api/v1/moderation/review           # 审核决策
GET    /api/v1/moderation/actions          # 管理操作记录
POST   /api/v1/moderation/trust-levels/:id/promote  # 提升信任等级
POST   /api/v1/moderation/warn             # 警告用户
POST   /api/v1/moderation/ban              # 封禁用户
```

### AI (`/api/v1/ai/*`)

```
POST   /api/v1/ai/chat                     # AI 聊天
POST   /api/v1/ai/write-suggestion         # AI 写作建议
POST   /api/v1/ai/summarize                # AI 摘要生成
POST   /api/v1/ai/translate                # AI 翻译
POST   /api/v1/ai/check-similar            # 检测相似问题
POST   /api/v1/ai/questions-answer         # RAG 问答
GET    /api/v1/ai/quota                    # 查询用量配额
GET    /api/v1/ai/history                  # AI 历史任务
POST   /api/v1/ai/feedback                 # 提交 AI 反馈
```

### 插件 (`/api/v1/plugins/*`)

```
GET    /api/v1/plugins                     # 插件列表
POST   /api/v1/plugins                     # 安装插件
DELETE /api/v1/plugins/:id                 # 卸载插件
GET    /api/v1/plugins/:id/settings        # 插件设置
PATCH  /api/v1/plugins/:id/settings        # 更新插件设置
```

### 管理员 (`/api/v1/admin/*`)

```
GET    /api/v1/admin/dashboard             # 仪表盘
GET    /api/v1/admin/users                 # 用户管理
GET    /api/v1/admin/organizations         # 组织管理
GET    /api/v1/admin/categories            # 分类管理
GET    /api/v1/admin/content               # 内容管理
POST   /api/v1/admin/config                # 系统配置
GET    /api/v1/admin/analytics             # 统计分析
GET    /api/v1/admin/audit-logs            # 审计日志
GET    /api/v1/admin/events                # 事件日志
POST   /api/v1/admin/migrate               # 数据库迁移
POST   /api/v1/admin/backup                # 备份
POST   /api/v1/admin/restore               # 恢复
```

---

## Webhook 集成

### 注册 Webhook

```http
POST /api/v1/webhooks
Authorization: Bearer <token>
Content-Type: application/json

{
  "url": "https://your-server.com/webhook",
  "events": [
    "topic.created",
    "post.created",
    "report.submitted"
  ],
  "secret": "webhook-secret-key"
}
```

### Webhook 消息格式

```json
{
  "id": "evt_uuid",
  "type": "topic.created",
  "version": "1.0",
  "created_at": "2026-10-20T14:30:00Z",
  "tenant_id": "tenant_uuid",
  "data": {
    "topic_id": "topic_uuid",
    "author_id": "user_uuid",
    "title": "New Topic Title"
  }
}
```

### 签名验证

```go
// 在 webhook 接收端验证签名
func VerifyWebhook(payload []byte, signature string, secret string) bool {
    hmac := hmac.New(sha256.New, []byte(secret))
    hmac.Write(payload)
    expected := hex.EncodeToString(hmac.Sum(nil))
    return constanttime.Equal([]byte(signature), []byte(expected))
}
```

---

## 速率限制

### 默认限流规则

| 端点类别 | 限制 | 窗口 |
|---------|------|------|
| 认证接口 | 10 次/分钟 | 1 分钟 |
| 普通写入接口 | 60 次/分钟 | 1 分钟 |
| 普通读取接口 | 100 次/分钟 | 1 分钟 |
| 搜索接口 | 30 次/分钟 | 1 分钟 |
| AI 接口 | 根据配额 | 日/月 |

### 限流响应

```http
HTTP/1.1 429 Too Many Requests
Retry-After: 60
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1697788860

{
  "error": {
    "code": "RATE_LIMITED",
    "message": "请求过于频繁，请稍后再试"
  }
}
```

---

## 国际化支持

### Accept-Language 头部

```http
GET /api/v1/topics/123
Accept-Language: zh-Hans
```

响应:
```json
{
  "data": {
    "title": {
      "en": "How to use AI?",
      "zh-Hans": "如何使用 AI？"
    },
    "message": "主题创建成功"  // 消息按 Accept-Language 本地化
  }
}
```

### Vary 头

当响应随语言变化时，设置 Vary 头:

```http
Vary: Accept-Language
```

避免共享缓存将某个语言的私密响应返回给其他用户。

---

## 文档维护

### OpenAPI 文件位置

```
api/openapi/openapi.yaml
```

### 自动生成客户端

```bash
# Go 客户端
openapi-generator generate -i api/openapi/openapi.yaml -g go -o pkg/api-client

# TypeScript 客户端
openapi-generator generate -i api/openapi/openapi.yaml -g typescript-fetch -o web/src/api-client
```

### 同步验证

CI 中强制验证:
```yaml
- name: Validate OpenAPI spec
  run: npx @redocly/cli lint api/openapi/openapi.yaml
```

---

**最后更新**: 2026-10-20  
**版本**: v1.0.0  
**维护者**: API Team
