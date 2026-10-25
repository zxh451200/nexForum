# 模块边界与交互规则

## 模块职责定义

### 平台层模块 (Platform Layer)

#### `internal/platform/auth/` - 认证服务
**职责**:
- 用户登录、注册、登出
- JWT Token 生成和验证
- Refresh Token 轮换
- OAuth/OIDC 集成
- 密码哈希和验证
- 会话管理

**不职责**:
- 业务逻辑处理
- 用户资料管理（只验证身份）
- 权限决策（只提供身份信息）

**导出接口**:
```go
type AuthManager interface {
    Register(ctx, email, password, nickname string) (*User, error)
    Login(ctx, email, password string) (string, string, error)
    Logout(ctx, token string) error
    VerifyToken(ctx, token string) (*Claims, error)
}
```

#### `internal/platform/authorization/` - 授权管理
**职责**:
- RBAC 模型实现
- 权限检查中间件
- 角色管理
- 资源级权限校验

**不职责**:
- 身份验证
- 业务权限规则

**核心类型**:
```go
type Permission string // "user:read", "topic:create"
type Role struct {
    ID   string
    Name string
    Perms []Permission
}

type Authorizer interface {
    Check(ctx, permission Permission) error
    CheckResource(ctx, permission Permission, resourceID string) error
}
```

#### `internal/platform/i18n/` - 国际化
**职责**:
- 语言资源加载
- 消息翻译
- 复数处理
- 本地化格式（日期、数字）

**配置结构**:
```yaml
i18n:
  default_locale: en
  supported_locales: [en, zh-Hans, zh-Hant, ja]
  fallback_locale: en
  require_translations: true
```

#### `internal/platform/events/` - 事件总线
**职责**:
- 事件发布订阅
- Outbox 模式实现
- 事件版本控制
- 重试机制

#### `internal/platform/jobs/` - 任务队列
**职责**:
- 异步任务调度
- 定时任务执行
- 失败重试策略
- 任务优先级

---

### 业务模块 (Business Modules)

## 核心论坛模块关系图

```
┌──────────────────────────────────────────────────────────┐
│                   External Requests                      │
└───────────────────────────┬──────────────────────────────┘
                            │
        ┌───────────────────┼───────────────────┐
        │                   │                   │
        ▼                   ▼                   ▼
┌───────────────┐   ┌───────────────┐   ┌───────────────┐
│    Users      │   │ Organizations │   │  Categories   │
│   Module      │   │    Module     │   │   Module      │
└───────┬───────┘   └───────┬───────┘   └───────┬───────┘
        │                   │                   │
        └───────────────────┼───────────────────┘
                            │
                          ┌▼┐
                          │T│
                          │o│
                          │p│
                          │i│
                          │c│
                          │s│
                          └┬┘
                           │
              ┌────────────┴────────────┐
              │                         │
              ▼                         ▼
       ┌──────────────┐          ┌──────────────┐
       │    Posts     │          │    Tags      │
       │    Module    │          │   Module     │
       └──────┬───────┘          └──────┬───────┘
              │                         │
              └────────────┬────────────┘
                           │
              ┌────────────┴────────────┐
              │                         │
              ▼                         ▼
       ┌──────────────┐          ┌──────────────┐
       │ Reactions &  │          │  Bookmarks   │
       │   Follows    │          │   Module     │
       └──────┬───────┘          └──────┬───────┘
              │                         │
              └────────────┬────────────┘
                           │
              ┌────────────┴────────────┐
              │                         │
              ▼                         ▼
       ┌──────────────┐          ┌──────────────┐
       │   Search &   │          │Notifications │
       │  Discovery   │          │   Module     │
       └──────────────┘          └──────────────┘
```

## 各模块详细设计

### 1. Users Module (`internal/modules/users/`)

**表**: `biz_users`, `biz_user_profiles`, `biz_user_preferences`, `biz_user_sessions`

**核心 API**:
- `POST /api/v1/auth/register` - 注册
- `POST /api/v1/auth/login` - 登录
- `GET /api/v1/users/:id` - 查看用户资料
- `PUT /api/v1/users/:id/preferences` - 更新偏好
- `GET /api/v1/users/:id/topics` - 用户主题列表

**依赖关系**:
- 使用 `platform/auth` 进行身份验证
- 使用 `platform/authorization` 进行权限检查
- 使用 `platform/i18n` 进行国际化
- 向 `platform/events` 发布 `user.registered`

**领域约束**:
```go
type User struct {
    ID        string         // UUID
    Email     string         // 唯一，小写
    Nickname  string         // 1-32 字符
    TenantID  string         // 租户标识
    Status    UserStatus     // active, suspended, deleted
    LangPref  string         // BCP47 标签
    Timezone  string         // IANA timezone
}
```

### 2. Organizations Module (`internal/modules/organizations/`)

**表**: `biz_organizations`, `biz_org_members`, `biz_org_settings`

**核心功能**:
- 组织 CRUD
- 成员管理（加入、退出、移除）
- 组织级权限配置
- 多租户支持

**核心类型**:
```go
type Organization struct {
    ID          string
    Name        string
    Slug        string  // URL 友好标识
    TenantID    string
    OwnerID     string  // 外键->biz_users
    Type        OrgType // personal, open, enterprise
    Settings    JSONB   // 组织级配置
}
```

**边界规则**:
- 一个用户可以属于多个组织
- 组织必须属于某个租户
- 成员可以有不同角色：owner, admin, member, guest

### 3. Categories Module (`internal/modules/categories/`)

**表**: `biz_categories`, `biz_category_permissions`

**核心功能**:
- 分类树形结构
- 分类权限控制
- 分类设置（是否允许发帖、是否公开等）

**数据模型**:
```go
type Category struct {
    ID           string
    Name         TranslationMap  // map[lang]string
    Description  TranslationMap
    ParentID     *string         // 自关联
    SortOrder    int
    IsPublic     bool
    TenantID     string
    PermConfig   JSONB           // 权限配置
}
```

**限制**:
- 最大深度：3 层（根 - 子分类 - 子分类）
- 每个分类必须属于一个租户
- 删除前需检查是否有子分类和内容

### 4. Topics Module (`internal/modules/topics/`)

**表**: `biz_topics`, `biz_topic_views`, `biz_topic_subscriptions`

**状态机**:
```
草稿 → 已发布 → 已编辑
          ↓       ↓
       已锁定   已隐藏
          ↓
       已删除
```

**核心字段**:
```go
type Topic struct {
    ID            string
    Title         TranslationMap
    CategoryID    string
    AuthorID      string
    TenantID      string
    OrganizationID *string
    Status        TopicStatus
    ContentLang   string    // BCP47
    ViewCount     int64
    ReplyCount    int
    IsPinned      bool
    IsLocked      bool
    CreatedAt     time.Time
    UpdatedAt     time.Time
    DeletedAt     *time.Time
}
```

**业务规则**:
- 只有作者或版主可以编辑
- 管理员或版主可以删除
- 可以锁定（禁止新回复）
- 可以置顶（按置顶 + 时间排序）
- 可以转移到其他分类

### 5. Posts Module (`internal/modules/posts/`)

**表**: `biz_posts`, `biz_post_revisions`

**状态管理**:
- 草稿自动保存（每 30 秒）
- 历史记录追踪
- 软删除（进入回收站）

**修订历史**:
```go
type PostRevision struct {
    ID          string
    PostID      string
    Content     string
    MarkdownAST JSONB    // 用于对比差异
    AuthorID    string
    CreatedAt   time.Time
    Summary     string   // 修订说明
}
```

**内容安全**:
- Markdown 转义 XSS
- 图片上传大小限制
- 外部链接白名单检查
- 敏感词过滤（可配置）

### 6. Tags Module (`internal/modules/tags/`)

**表**: `biz_tags`, `biz_topic_tags`

**规则**:
- 标签名称唯一性按租户范围
- 单个主题最多 5 个标签
- 标签名称规范化（去空格、统一大小写）
- 合并相似标签的功能

### 7. Reactions & Interactions Modules

**Reactions (`internal/modules/reactions/`)**
表：`biz_reactions`
- 支持的 reaction 类型：👍, 😮, 🎉, 💡, ❤️
- 每个用户对同一主题只能有一种 reaction
- 实时计数

**Bookmarks (`internal/modules/bookmarks/`)**
表：`biz_bookmarks`
- 收藏主题
- 添加备注

**Follows (`internal/modules/follows/`)**
表：`biz_follows`, `biz_follow_rules`
- 关注用户
- 关注话题
- 关注分类
- 通知偏好设置

### 8. Search & Discovery (`internal/modules/search/`)

**能力**:
- 全文搜索
- 向量相似度搜索
- 混合排序 (BM25 + Vector)
- 权限过滤

**索引结构**:
```sql
-- PostgreSQL full-text search
CREATE INDEX idx_topics_search ON biz_topics
USING gin(to_tsvector('simple', title || ' ' || content));

-- pgvector for embeddings
CREATE EXTENSION vector;
CREATE INDEX idx_topics_embeddings ON biz_topics_embeddings
USING ivf (embedding vector_cosine_ops);
```

**查询流程**:
1. 解析查询参数
2. 提取实体（用户、标签、分类）
3. 关键词检索
4. 向量检索
5. 结果合并重排
6. 应用权限过滤
7. 分页返回

### 9. Notifications (`internal/modules/notifications/`)

**表**: `biz_notifications`, `biz_notification_preferences`, `biz_email_subscriptions`

**通知类型**:
- 回复通知
- @提及通知
- 点赞通知
- 审核结果通知
- 系统公告

**交付渠道**:
- 站内信
- 邮件
- Webhook（可选）

**偏好设置**:
```go
type NotificationPreferences struct {
    UserID        string
    ReplyEmail    bool
    ReplyInApp    bool
    MentionEmail  bool
    SystemEmail   bool
    DigestDaily   bool  // 每日汇总
}
```

### 10. Moderation (`internal/modules/moderation/`)

**表**: `biz_moderation_actions`, `biz_trust_levels`, `biz_moderation_queue`

**信任等级系统**:
```go
type TrustLevel struct {
    Level       int    // 1-4
    Name        string
    CanPost     bool
    CanComment  bool
    CanFlag     bool
    AutoPromote bool
    Criteria    JSONB  // 升级条件
}
```

**审核功能**:
- 内容审核队列
- 自动审核规则（基于 AI 和建议）
- 人工审核操作记录
- 申诉流程

### 11. Reports (`internal/modules/reports/`)

**表**: `biz_reports`, `biz_report_reasons`

**举报流程**:
1. 用户提交举报（附带理由和引用）
2. 进入审核队列
3. 版主处理（忽略、警告、删除、封禁）
4. 反馈给举报者（仅可见性）

**防滥用**:
- 同一内容不能重复举报
- 恶意举报记录
- 冷却时间控制

### 12. AI Module (`internal/modules/ai/`)

**表**: `biz_ai_providers`, `biz_ai_tasks`, `biz_ai_usage_logs`, `biz_ai_feedback`

**核心能力**:
- AI 写作助手
- 标题建议
- 摘要生成
- 内容翻译
- 相似问题检测
- RAG 问答

**安全控制**:
- 所有 AI 调用走网关
- 输入输出长度限制
- 敏感词二次检查
- 权限前置校验
- 成本预算控制

---

## 跨模块调用规则

### ✅ 允许的调用方向

```
Users ← Organizations      (组织需要用户信息)
Topics ← Users, Categories (主题属于用户和分类)
Posts ← Topics             (回复属于主题)
Reactions ← Users, Topics  (互动涉及用户和主题)
Search ← All Read Access   (搜索读取所有公开数据)
Notifications ← All Events (通知响应所有事件)
```

### ❌ 禁止的循环依赖

```
Topics → Posts → Topics  ❌ (应反向：Posts 知道 Topics，反之通过事件)
AI → Business Write      ❌ (AI 只读，通过事件触发写)
Plugins → Platform Core  ❌ (插件不能改平台核心)
```

### 事件驱动通信模式

```go
// 发布事件
bus.Publish(ctx, event.Event{
    Type:      "topic.created",
    TenantID:  topic.TenantID,
    Payload:   topic,
})

// 订阅事件
bus.Subscribe("topic.created", func(e event.Event) {
    topic := e.Payload.(Topic)
    // 更新搜索索引
    search.Index(topic)
    // 发送通知
    notify.NewReply(topic.AuthorID, topic)
})
```

---

## 数据访问原则

### Repository 模式

```go
type TopicRepository interface {
    Create(ctx, *Topic) error
    GetByID(ctx, id string) (*Topic, error)
    List(ctx, filter Filter, pagination Pagination) ([]Topic, error)
    Update(ctx, *Topic) error
    SoftDelete(ctx, id string) error
}

// 实现时自动附加租户过滤
type postgresTopicRepo struct {
    tenantID string
}

func (r *postgresTopicRepo) GetByID(ctx, id string) (*Topic, error) {
    return db.QueryRow(`
        SELECT * FROM biz_topics 
        WHERE id = $1 AND tenant_id = $2
    `, id, r.tenantID).ScanTopic()
}
```

### 事务边界

```go
func (s *topicService) CreateWithNotification(ctx, topic *Topic) error {
    return db.Transaction(func(tx) error {
        // 1. 创建主题
        if err := s.repo.Create(ctx, topic, tx); err != nil {
            return err
        }
        
        // 2. 初始化统计
        if err := s.stats.Init(ctx, topic.ID, tx); err != nil {
            return err
        }
        
        // 3. 发布到 outbox（不在事务内，避免锁表）
        // 在事务提交后由后台任务处理
        
        return nil
    })
}
```

---

## 接口契约

### RESTful API 规范

```
GET    /api/v1/categories        # 列表
POST   /api/v1/categories        # 创建
GET    /api/v1/categories/:id    # 详情
PATCH  /api/v1/categories/:id    # 部分更新
DELETE /api/v1/categories/:id    # 删除

GET    /api/v1/topics            # 列表（带过滤）
POST   /api/v1/topics            # 创建
GET    /api/v1/topics/:id        # 详情
PATCH  /api/v1/topics/:id        # 编辑
DELETE /api/v1/topics/:id        # 删除
POST   /api/v1/topics/:id/lock   # 锁定
POST   /api/v1/topics/:id/unlock # 解锁
POST   /api/v1/topics/:id/pin    # 置顶
POST   /api/v1/topics/:id/unpin  # 取消置顶

GET    /api/v1/topics/:id/posts  # 获取主题下的回复
POST   /api/v1/topics/:id/posts  # 发布回复
```

### 错误响应规范

```json
{
  "error": {
    "code": "TOPIC_NOT_FOUND",
    "message": "主题不存在",
    "details": {
      "topic_id": "123"
    },
    "request_id": "req_abc123"
  }
}
```

错误码清单:
- `AUTH_REQUIRED`: 需要登录
- `PERMISSION_DENIED`: 权限不足
- `TENANT_MISMATCH`: 租户不匹配
- `TOPIC_NOT_FOUND`: 主题不存在
- `POST_NOT_FOUND`: 回复不存在
- `CATEGORY_NOT_FOUND`: 分类不存在
- `VALIDATION_ERROR`: 参数验证失败
- `RATE_LIMITED`: 请求过于频繁
- `CONTENT_TOO_LONG`: 内容过长
- `DUPLICATE_TAG`: 标签重复
- `AI_SERVICE_UNAVAILABLE`: AI 服务不可用

---

## 扩展点设计

### 插件可扩展的点

1. **认证提供商** - 实现 `auth.Provider` 接口
2. **存储后端** - 实现 `storage.Adapter` 接口
3. **邮件服务** - 实现 `mail.Sender` 接口
4. **AI 模型** - 实现 `ai.Provider` 接口
5. **事件处理器** - 订阅特定事件
6. **内容处理器** - 修改 Markdown AST
7. **Webhook 目标** - 注册 HTTP 回调

### 未预留的扩展点

以下暂时不支持扩展：
- 数据库引擎切换（仅 PostgreSQL）
- 前端框架替换（固定 React）
- 搜索引擎替换（暂定 Elasticsearch/PostgreSQL FTS）

如需这些扩展，需评估架构影响并在 ADR 中记录。

---

**维护责任**: 模块负责人应在模块变更时更新此文档。任何破坏性变更需提前通知所有使用者。
