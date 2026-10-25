# 数据库 ER 设计与迁移计划

## 设计原则

### 命名规范

1. **表名**: `biz_` + 小写复数（业务表）, `sys_` (系统表), `plg_` (插件表)
2. **主键**: `id` - UUID 类型
3. **外键**: `<表名>_id` - UUID 类型
4. **时间戳**: `created_at`, `updated_at`, `deleted_at` (软删除)
5. **租户标识**: `tenant_id` - VARCHAR(50)
6. **索引**: `idx_<表>_<字段>`

### 数据类型

- UUID: `UUID`
- 字符串：`VARCHAR(n)` 或 `TEXT`
- 整数：`BIGINT`
- 布尔值：`BOOLEAN`
- 日期时间：`TIMESTAMPTZ` (统一 UTC)
- JSON 配置：`JSONB`
- 向量：`VECTOR(768)` (用于 pgvector)
- 翻译映射：`JSONB`

### 租户隔离

所有业务表嵌入 `database.TenantModel`:
```go
type TenantModel interface {
    GetTenantID() string
}

type Base struct {
    ID        string         `gorm:"primaryKey;type:UUID"`
    TenantID  string         `gorm:"index;not null"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt `gorm:"index"`
}
```

---

## 核心数据表

### 身份认证模块

#### `biz_users` (用户表)
```sql
CREATE TABLE biz_users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     VARCHAR(50) NOT NULL,
    email         VARCHAR(255) NOT NULL,
    email_verified BOOLEAN DEFAULT false,
    password_hash TEXT,
    nickname      VARCHAR(32) NOT NULL,
    avatar_url    TEXT,
    status        VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT uk_tenant_email UNIQUE (tenant_id, LOWER(email)),
    CONSTRAINT chk_status CHECK (status IN ('active', 'suspended', 'deleted'))
);

CREATE INDEX idx_users_tenant ON biz_users(tenant_id);
CREATE INDEX idx_users_status ON biz_users(status) WHERE status != 'deleted';
```

**字段说明**:
- `email`: 唯一登录账号，存储小写
- `password_hash`: bcrypt 或 argon2 哈希，OAuth 用户可为空
- `status`: active(正常), suspended(封禁), deleted(已删除)

#### `biz_user_profiles` (用户个人资料)
```sql
CREATE TABLE biz_user_profiles (
    user_id       UUID PRIMARY KEY REFERENCES biz_users(id) ON DELETE CASCADE,
    bio           TEXT,
    location      VARCHAR(100),
    website       VARCHAR(255),
    social_links  JSONB,  -- {"twitter": "...", "github": "..."}
    pronouns      VARCHAR(20),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

#### `biz_user_preferences` (用户偏好设置)
```sql
CREATE TABLE biz_user_preferences (
    user_id           UUID PRIMARY KEY REFERENCES biz_users(id) ON DELETE CASCADE,
    locale            VARCHAR(10) NOT NULL DEFAULT 'en',  -- BCP47 标签
    timezone          VARCHAR(50) NOT NULL DEFAULT 'UTC', -- IANA timezone
    theme             VARCHAR(20) NOT NULL DEFAULT 'auto', -- light, dark, auto
    content_lang_pref JSONB,  -- [{"lang":"en","weight":1},{"lang":"ja","weight":0.5}]
    translation_enable BOOLEAN DEFAULT true,
    notification_prefs JSONB, -- 各类通知开关
    reading_mode      VARCHAR(20) DEFAULT 'default', -- default, compact, wide
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

**内容语言偏好示例**:
```json
[
  {"lang": "zh-Hans", "weight": 1.0},
  {"lang": "en", "weight": 0.8},
  {"lang": "ja", "weight": 0.5}
]
```

#### `biz_user_sessions` (用户会话)
```sql
CREATE TABLE biz_user_sessions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL REFERENCES biz_users(id) ON DELETE CASCADE,
    device_info   VARCHAR(255),
    ip_address    INET,
    user_agent    TEXT,
    expires_at    TIMESTAMPTZ NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    INDEX idx_sessions_user (user_id, expires_at)
);
```

---

### 组织与多租户

#### `biz_organizations` (组织表)
```sql
CREATE TABLE biz_organizations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(50) NOT NULL,
    owner_id        UUID NOT NULL REFERENCES biz_users(id),
    name            JSONB NOT NULL,  -- {"en": "...", "zh-Hans": "..."}
    slug            VARCHAR(100) NOT NULL,
    description     JSONB,
    type            VARCHAR(20) NOT NULL DEFAULT 'open', -- personal, open, enterprise
    avatar_url      TEXT,
    settings        JSONB,  -- 组织级配置
    is_deleted      BOOLEAN DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT uk_tenant_slug UNIQUE (tenant_id, slug),
    CONSTRAINT chk_org_type CHECK (type IN ('personal', 'open', 'enterprise'))
);

CREATE INDEX idx_org_tenant ON biz_organizations(tenant_id);
```

#### `biz_org_members` (组织成员)
```sql
CREATE TABLE biz_org_members (
    organization_id UUID NOT NULL REFERENCES biz_organizations(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES biz_users(id) ON DELETE CASCADE,
    role            VARCHAR(20) NOT NULL DEFAULT 'member', -- owner, admin, member, guest
    joined_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    left_at         TIMESTAMPTZ,
    
    PRIMARY KEY (organization_id, user_id),
    CONSTRAINT chk_role CHECK (role IN ('owner', 'admin', 'member', 'guest'))
);

CREATE INDEX idx_member_user ON biz_org_members(user_id);
```

---

### 分类管理

#### `biz_categories` (分类表)
```sql
CREATE TABLE biz_categories (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id         VARCHAR(50) NOT NULL,
    parent_id         UUID REFERENCES biz_categories(id) ON DELETE SET NULL,
    sort_order        INT NOT NULL DEFAULT 0,
    name              JSONB NOT NULL,
    description       JSONB,
    icon              VARCHAR(50),
    color             VARCHAR(7),  -- Tailwind color token
    post_count        BIGINT NOT NULL DEFAULT 0,
    topic_count       BIGINT NOT NULL DEFAULT 0,
    is_public         BOOLEAN NOT NULL DEFAULT true,
    allow_anonymous   BOOLEAN NOT NULL DEFAULT false,
    perm_config       JSONB,  -- {"read":["public","auth"],"write":["auth"],"moderate":["admin"]}
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_deleted        BOOLEAN DEFAULT false,
    
    CONSTRAINT chk_depth CHECK ((parent_id IS NULL AND sort_order < 100) OR (parent_id IS NOT NULL AND sort_order < 1000))
);

CREATE INDEX idx_cat_tenant ON biz_categories(tenant_id);
CREATE INDEX idx_cat_parent ON biz_categories(parent_id);
CREATE INDEX idx_cat_sort ON biz_categories(tenant_id, sort_order) WHERE is_deleted = false;
```

**权限配置示例**:
```json
{
  "read": ["public", "auth"],
  "write": ["auth"],
  "moderate": ["admin"]
}
```

---

### 主题与帖子核心

#### `biz_topics` (主题表)
```sql
CREATE TABLE biz_topics (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(50) NOT NULL,
    category_id     UUID NOT NULL REFERENCES biz_categories(id),
    author_id       UUID NOT NULL REFERENCES biz_users(id),
    organization_id UUID REFERENCES biz_organizations(id),
    
    title           JSONB NOT NULL,
    slug            VARCHAR(255),
    
    content         TEXT NOT NULL,
    content_html    TEXT,  -- 渲染后的 HTML
    content_lang    VARCHAR(10) NOT NULL,  -- BCP47
    
    view_count      BIGINT NOT NULL DEFAULT 0,
    reply_count     INT NOT NULL DEFAULT 0,
    last_reply_at   TIMESTAMPTZ,
    
    status          VARCHAR(20) NOT NULL DEFAULT 'published',
    is_pinned       BOOLEAN NOT NULL DEFAULT false,
    is_locked       BOOLEAN NOT NULL DEFAULT false,
    
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at    TIMESTAMPTZ,
    deleted_at      TIMESTAMPTZ,
    
    CONSTRAINT fk_category FOREIGN KEY (category_id) REFERENCES biz_categories(id),
    CONSTRAINT chk_status CHECK (status IN ('draft', 'published', 'edited', 'hidden', 'deleted')),
    CONSTRAINT chk_slug_format CHECK (slug ~ '^[a-zA-Z0-9_-]+$')
);

-- 核心索引
CREATE INDEX idx_topic_tenant ON biz_topics(tenant_id);
CREATE INDEX idx_topic_category ON biz_topics(category_id);
CREATE INDEX idx_topic_author ON biz_topics(author_id);
CREATE INDEX idx_topic_status ON biz_topics(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_topic_pinned ON biz_topics(is_pinned DESC, published_at DESC) WHERE status = 'published';
CREATE INDEX idx_topic_latest ON biz_topics(last_reply_at DESC) WHERE status = 'published';

-- 全文检索索引
CREATE INDEX idx_topic_search_title ON biz_topics USING gin(to_tsvector('simple', title::text));
CREATE INDEX idx_topic_search_content ON biz_topics USING gin(to_tsvector('simple', content));

-- 向量索引 (pgvector)
CREATE TABLE biz_topics_embeddings (
    topic_id      UUID PRIMARY KEY REFERENCES biz_topics(id) ON DELETE CASCADE,
    embedding     VECTOR(768),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_topic_embedding ON biz_topics_embeddings USING ivf (embedding vector_cosine_ops);
```

**标题翻译映射示例**:
```json
{
  "en": "How to use AI assistant?",
  "zh-Hans": "如何使用 AI 助手？",
  "ja": "AI アシスタントの使い方"
}
```

#### `biz_posts` (回复表)
```sql
CREATE TABLE biz_posts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(50) NOT NULL,
    topic_id        UUID NOT NULL REFERENCES biz_topics(id) ON DELETE CASCADE,
    author_id       UUID NOT NULL REFERENCES biz_users(id),
    parent_post_id  UUID REFERENCES biz_posts(id) ON DELETE CASCADE,
    
    content         TEXT NOT NULL,
    content_html    TEXT,
    content_lang    VARCHAR(10) NOT NULL,
    
    edit_count      INT NOT NULL DEFAULT 0,
    last_edited_at  TIMESTAMPTZ,
    
    reaction_count  JSONB NOT NULL DEFAULT '{}', -- {"👍": 5, "💡": 2}
    
    status          VARCHAR(20) NOT NULL DEFAULT 'published',
    is_deleted      BOOLEAN NOT NULL DEFAULT false,
    
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ,
    
    CONSTRAINT fk_topic FOREIGN KEY (topic_id) REFERENCES biz_topics(id),
    CONSTRAINT chk_status CHECK (status IN ('draft', 'published', 'hidden', 'deleted'))
);

-- 核心索引
CREATE INDEX idx_post_tenant ON biz_posts(tenant_id);
CREATE INDEX idx_post_topic ON biz_posts(topic_id);
CREATE INDEX idx_post_author ON biz_posts(author_id);
CREATE INDEX idx_post_parent ON biz_posts(parent_post_id);
CREATE INDEX idx_post_latest ON biz_posts(topic_id, created_at ASC) WHERE status = 'published';

-- 向量索引
CREATE TABLE biz_posts_embeddings (
    post_id       UUID PRIMARY KEY REFERENCES biz_posts(id) ON DELETE CASCADE,
    embedding     VECTOR(768),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_post_embedding ON biz_posts_embeddings USING ivf (embedding vector_cosine_ops);
```

#### `biz_post_revisions` (修订历史)
```sql
CREATE TABLE biz_post_revisions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id     UUID NOT NULL REFERENCES biz_posts(id) ON DELETE CASCADE,
    content     TEXT NOT NULL,
    summary     VARCHAR(500),
    author_id   UUID NOT NULL REFERENCES biz_users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    INDEX idx_revision_post (post_id, created_at DESC)
);
```

---

### 标签系统

#### `biz_tags` (标签定义表)
```sql
CREATE TABLE biz_tags (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(50) NOT NULL,
    name            JSONB NOT NULL,
    slug            VARCHAR(100) NOT NULL,
    description     JSONB,
    topic_count     INT NOT NULL DEFAULT 0,
    color           VARCHAR(7),
    icon            VARCHAR(50),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT uk_tenant_slug UNIQUE (tenant_id, slug)
);

CREATE INDEX idx_tag_tenant ON biz_tags(tenant_id);
```

#### `biz_topic_tags` (主题标签关联)
```sql
CREATE TABLE biz_topic_tags (
    topic_id  UUID NOT NULL REFERENCES biz_topics(id) ON DELETE CASCADE,
    tag_id    UUID NOT NULL REFERENCES biz_tags(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    PRIMARY KEY (topic_id, tag_id),
    CONSTRAINT max_tags CHECK (
        topic_id IN (
            SELECT topic_id FROM biz_topic_tags 
            GROUP BY topic_id HAVING COUNT(*) <= 5
        )
    )
);

CREATE INDEX idx_tag_topic ON biz_topic_tags(tag_id);
```

---

### 互动功能

#### `biz_reactions` (互动反应)
```sql
CREATE TABLE biz_reactions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   VARCHAR(50) NOT NULL,
    user_id     UUID NOT NULL REFERENCES biz_users(id),
    target_type VARCHAR(20) NOT NULL, -- topic, post
    target_id   UUID NOT NULL,
    reaction    VARCHAR(20) NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT uk_target_reaction UNIQUE (target_type, target_id, user_id, reaction),
    CONSTRAINT fk_topic_reaction FOREIGN KEY (target_type, target_id) 
        REFERENCES biz_topics(id, id) MATCH SIMPLE ON DELETE CASCADE,
    CONSTRAINT fk_post_reaction FOREIGN KEY (target_type, target_id) 
        REFERENCES biz_posts(id, id) MATCH SIMPLE ON DELETE CASCADE,
    CONSTRAINT chk_reaction CHECK (reaction IN ('👍', '😮', '🎉', '💡', '❤️'))
);

CREATE INDEX idx_reaction_target ON biz_reactions(target_type, target_id);
CREATE INDEX idx_reaction_user ON biz_reactions(user_id);
```

#### `biz_bookmarks` (收藏)
```sql
CREATE TABLE biz_bookmarks (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES biz_users(id) ON DELETE CASCADE,
    topic_id    UUID NOT NULL REFERENCES biz_topics(id) ON DELETE CASCADE,
    note        VARCHAR(500),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT uk_user_topic UNIQUE (user_id, topic_id)
);

CREATE INDEX idx_bookmark_user ON biz_bookmarks(user_id);
```

#### `biz_follows` (关注)
```sql
CREATE TABLE biz_follows (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    follower_id     UUID NOT NULL REFERENCES biz_users(id) ON DELETE CASCADE,
    followee_id     UUID NOT NULL REFERENCES biz_users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT uk_follower_followee UNIQUE (follower_id, followee_id)
);

CREATE INDEX idx_follow_followee ON biz_follows(followee_id);
```

---

### 通知与订阅

#### `biz_notifications` (通知表)
```sql
CREATE TABLE biz_notifications (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     VARCHAR(50) NOT NULL,
    user_id       UUID NOT NULL REFERENCES biz_users(id),
    type          VARCHAR(50) NOT NULL,
    actor_id      UUID REFERENCES biz_users(id),
    subject_type  VARCHAR(50),
    subject_id    UUID,
    data          JSONB,
    is_read       BOOLEAN NOT NULL DEFAULT false,
    read_at       TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    INDEX idx_notif_user_read (user_id, is_read, created_at DESC),
    INDEX idx_notif_type (type)
);
```

**通知类型**:
- `reply.created` - 收到回复
- `mention.user` - @被提及
- `reaction.added` - 收到互动
- `topic.approved` - 审核通过
- `topic.rejected` - 审核拒绝
- `system.announcement` - 系统公告

#### `biz_notification_preferences` (通知偏好)
```sql
CREATE TABLE biz_notification_preferences (
    user_id           UUID PRIMARY KEY REFERENCES biz_users(id) ON DELETE CASCADE,
    reply_email       BOOLEAN DEFAULT true,
    reply_in_app      BOOLEAN DEFAULT true,
    mention_email     BOOLEAN DEFAULT true,
    mention_in_app    BOOLEAN DEFAULT true,
    reaction_in_app   BOOLEAN DEFAULT true,
    system_in_app     BOOLEAN DEFAULT true,
    digest_daily      BOOLEAN DEFAULT false,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

#### `biz_email_subscriptions` (邮件订阅)
```sql
CREATE TABLE biz_email_subscriptions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL REFERENCES biz_users(id) ON DELETE CASCADE,
    topic_id      UUID NOT NULL REFERENCES biz_topics(id) ON DELETE CASCADE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    UNIQUE (user_id, topic_id)
);
```

---

### 社区治理

#### `biz_reports` (举报表)
```sql
CREATE TABLE biz_reports (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(50) NOT NULL,
    reporter_id     UUID NOT NULL REFERENCES biz_users(id),
    report_type     VARCHAR(20) NOT NULL, -- post, topic, user
    report_id       UUID NOT NULL,
    reason_code     VARCHAR(50) NOT NULL,
    reason_text     TEXT,
    referenced_post_id UUID REFERENCES biz_posts(id),
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    resolved_by     UUID REFERENCES biz_users(id),
    resolved_at     TIMESTAMPTZ,
    action_taken    VARCHAR(50),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT chk_report_type CHECK (report_type IN ('post', 'topic', 'user')),
    CONSTRAINT chk_status CHECK (status IN ('pending', 'reviewing', 'resolved', 'dismissed'))
);

CREATE INDEX idx_report_status ON biz_reports(status, created_at ASC) WHERE status = 'pending';
CREATE INDEX idx_report_type ON biz_reports(report_type, report_id);
```

#### `biz_moderation_actions` (版主操作记录)
```sql
CREATE TABLE biz_moderation_actions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(50) NOT NULL,
    moderator_id    UUID NOT NULL REFERENCES biz_users(id),
    target_type     VARCHAR(20) NOT NULL,
    target_id       UUID NOT NULL,
    action_type     VARCHAR(30) NOT NULL, -- warn, hide, delete, ban_user, ban_ip
    reason          TEXT,
    duration_days   INT,  -- 临时处罚的持续时间
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    INDEX idx_mod_target (target_type, target_id),
    INDEX idx_mod_moderator (moderator_id, created_at DESC)
);
```

#### `biz_trust_levels` (信任等级)
```sql
CREATE TABLE biz_trust_levels (
    level           INT PRIMARY KEY CHECK (level BETWEEN 1 AND 4),
    name            JSONB NOT NULL,
    description     JSONB,
    icon            VARCHAR(50),
    can_create_topic BOOLEAN DEFAULT true,
    can_comment     BOOLEAN DEFAULT true,
    can_flag        BOOLEAN DEFAULT false,
    can_edit_tags   BOOLEAN DEFAULT false,
    auto_promote    BOOLEAN DEFAULT false,
    criteria        JSONB,  -- {"min_replies": 10, "positive_reactions": 5, "account_age_days": 7}
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 默认级别
INSERT INTO biz_trust_levels VALUES 
    (1, '{"en": "New User", "zh-Hans": "新用户"}', '{"en": "Initial trust level", "zh-Hans": "初始信任等级"}', '🌱', true, true, false, false, false, '{"min_replies": 0, "positive_reactions": 0, "account_age_days": 0}'),
    (2, '{"en": "Basic User", "zh-Hans": "基础用户"}', '{"en": "Can engage more actively", "zh-Hans": "可以更积极参与"}', '🌿', true, true, false, false, true, '{"min_replies": 10, "positive_reactions": 5, "account_age_days": 7}');
```

#### `biz_user_trust_history` (信任等级历史)
```sql
CREATE TABLE biz_user_trust_history (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES biz_users(id) ON DELETE CASCADE,
    from_level  INT NOT NULL,
    to_level    INT NOT NULL,
    reason      VARCHAR(100),
    triggered_by UUID REFERENCES biz_users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    INDEX idx_trust_user (user_id, created_at DESC)
);
```

---

### AI 能力相关

#### `biz_ai_providers` (AI 提供商配置)
```sql
CREATE TABLE biz_ai_providers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(50) NOT NULL,
    name            VARCHAR(100) NOT NULL,
    provider_type   VARCHAR(50) NOT NULL, -- openai, azure, local, anthropic
    base_url        TEXT,
    api_key_name    VARCHAR(50),
    is_default      BOOLEAN DEFAULT false,
    is_enabled      BOOLEAN DEFAULT true,
    rate_limit      JSONB,  -- {"requests_per_minute": 60, "tokens_per_day": 10000}
    config          JSONB,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT uk_tenant_name UNIQUE (tenant_id, name)
);
```

#### `biz_ai_tasks` (AI 任务记录)
```sql
CREATE TABLE biz_ai_tasks (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(50) NOT NULL,
    user_id         UUID NOT NULL REFERENCES biz_users(id),
    task_type       VARCHAR(50) NOT NULL, -- ai_write, ai_translate, ai_summarize, ai_similar_check, rag_qa
    input_content   TEXT NOT NULL,
    input_lang      VARCHAR(10),
    output_content  TEXT,
    status          VARCHAR(20) NOT NULL DEFAULT 'running',
    provider_id     UUID REFERENCES biz_ai_providers(id),
    error_message   TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ,
    
    INDEX idx_task_user (user_id, created_at DESC),
    INDEX idx_task_type (task_type)
);
```

#### `biz_ai_usage_logs` (AI 用量日志)
```sql
CREATE TABLE biz_ai_usage_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(50) NOT NULL,
    user_id         UUID NOT NULL REFERENCES biz_users(id),
    task_id         UUID REFERENCES biz_ai_tasks(id),
    model_name      VARCHAR(100),
    tokens_input    INT NOT NULL DEFAULT 0,
    tokens_output   INT NOT NULL DEFAULT 0,
    cost_usd        NUMERIC(10, 6) NOT NULL DEFAULT 0,
    latency_ms      INT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_usage_user ON biz_ai_usage_logs(user_id, created_at DESC);
CREATE INDEX idx_usage_tenant ON biz_ai_usage_logs(tenant_id, created_at DESC);
```

#### `biz_ai_feedback` (AI 反馈)
```sql
CREATE TABLE biz_ai_feedback (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id     UUID NOT NULL REFERENCES biz_ai_tasks(id) ON DELETE CASCADE,
    rating      INT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment     TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    INDEX idx_feedback_task (task_id)
);
```

---

### 搜索与知识库

#### `biz_wiki_pages` (Wiki 页面)
```sql
CREATE TABLE biz_wiki_pages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(50) NOT NULL,
    category_id     UUID REFERENCES biz_categories(id),
    parent_id       UUID REFERENCES biz_wiki_pages(id) ON DELETE CASCADE,
    title           JSONB NOT NULL,
    slug            VARCHAR(255) NOT NULL,
    content         TEXT NOT NULL,
    content_html    TEXT,
    version         INT NOT NULL DEFAULT 1,
    author_id       UUID NOT NULL REFERENCES biz_users(id),
    is_published    BOOLEAN DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at    TIMESTAMPTZ,
    
    CONSTRAINT uk_tenant_slug UNIQUE (tenant_id, slug),
    CONSTRAINT chk_version CHECK (version > 0)
);

CREATE INDEX idx_wiki_tenant ON biz_wiki_pages(tenant_id);
CREATE INDEX idx_wiki_slugs ON biz_wiki_pages(slug);
```

---

### 审计与扩展

#### `biz_audit_logs` (审计日志)
```sql
CREATE TABLE biz_audit_logs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   VARCHAR(50) NOT NULL,
    user_id     UUID REFERENCES biz_users(id),
    action      VARCHAR(50) NOT NULL,
    resource_type VARCHAR(50),
    resource_id UUID,
    old_value   JSONB,
    new_value   JSONB,
    ip_address  INET,
    user_agent  TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    INDEX idx_audit_user (user_id, created_at DESC),
    INDEX idx_audit_resource (resource_type, resource_id)
);
```

---

## 迁移文件结构

迁移文件必须按顺序编号并支持三种数据库引擎：

```
migrations/business/
├── mysql/
│   ├── 001_create_biz_users_table.sql
│   ├── 002_create_biz_organizations_tables.sql
│   └── ...
├── postgres/
│   ├── 001_create_biz_users_table.sql
│   ├── 002_create_biz_organizations_tables.sql
│   └── ...
└── mariadb/
    ├── 001_create_biz_users_table.sql
    ├── 002_create_biz_organizations_tables.sql
    └── ...
```

### 迁移文件模板

```sql
-- Migration: 001_create_biz_users_table
-- Description: 创建用户表及相关索引
-- Engine: postgres | mysql | mariadb

-- PostgreSQL / MariaDB / MySQL

CREATE TABLE IF NOT EXISTS biz_users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     VARCHAR(50) NOT NULL,
    email         VARCHAR(255) NOT NULL,
    email_verified BOOLEAN DEFAULT false,
    password_hash TEXT,
    nickname      VARCHAR(32) NOT NULL,
    avatar_url    TEXT,
    status        VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT uk_tenant_email UNIQUE (tenant_id, LOWER(email)),
    CONSTRAINT chk_status CHECK (status IN ('active', 'suspended', 'deleted'))
);

-- PostgreSQL / MariaDB / MySQL

CREATE INDEX idx_users_tenant ON biz_users(tenant_id);
CREATE INDEX idx_users_status ON biz_users(status) WHERE status != 'deleted';
```

---

## 未决事项

1. **PostgreSQL ROW-Level Security (RLS)** - 评估是否启用以增强租户隔离
2. **部分索引性能** - 大量数据时测试性能影响
3. **分区表策略** - posts 表在百万行级别考虑按时间分区
4. **归档策略** - 超过 1 年旧数据的归档流程
5. **备份恢复演练** - 制定详细演练计划和脚本

---

**维护说明**: 本文档需随数据库变更同步更新。每次迁移前必须验证 DDL 在三种数据库引擎下均能执行。
