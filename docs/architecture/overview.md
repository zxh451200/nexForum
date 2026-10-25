# NexForum 架构概览

## 系统定位

NexForum 是一个全球化、AI 原生、可扩展的社区知识平台，具有以下特征：

1. **完整的传统论坛功能** - 发帖、回帖、分类、标签等
2. **AI 原生能力** - 智能搜索、内容创作辅助、自动翻译、知识检索
3. **全球化支持** - 多语言界面、多时区、多地区格式、RTL 支持
4. **多租户架构** - 支持个人社区、开源社区、企业社区
5. **插件生态** - Webhook、开放 API、可扩展功能
6. **数据自主** - 独立部署、数据备份恢复、可迁移

## 技术栈

### 后端
- **Go 1.25+** - 核心编程语言
- **Gin** - HTTP 路由框架
- **PostgreSQL** - 主数据库（带 pgvector 用于 AI）
- **pgx** - PostgreSQL 驱动
- **SQLC** - 类型安全的数据访问层
- **GORM** - 快速开发时的 ORM 选项
- **OpenAPI** - API 契约文档
- **Goldmark** - Markdown 解析器
- **Zap** - 结构化日志
- **OpenTelemetry** - 观测性标准

### 前端
- **React 18+** - UI 框架
- **TypeScript** - 严格模式
- **Vite** - 构建工具
- **React Router** - 路由管理
- **TanStack Query** - 数据获取
- **React Hook Form** - 表单处理
- **Zod** - 类型验证
- **Tailwind CSS** - 样式框架
- **shadcn/ui** - 组件库
- **i18next** - 国际化

### 基础设施
- **PostgreSQL 15+** - 主数据库
- **Docker Compose** - 开发环境
- **Valkey/Redis** - 缓存（可选）
- **Nginx/Caddy** - 反向代理
- **SMTP** - 邮件服务适配

## 架构模式

### 模块化单体 (Modular Monolith)

```
┌─────────────────────────────────────────────┐
│              Transport Layer                │
│        (HTTP, GraphQL, WebSocket)           │
├─────────────────────────────────────────────┤
│            Application Layer                │
│        (Use Cases, Transactions)            │
├──────────────┬──────────────┬───────────────┤
│   Domain     │   Domain     │    Domain     │
│   Users      │  Forum       │    AI         │
│              │   Topics     │               │
├──────────────┴──────────────┴───────────────┤
│         Infrastructure Layer                │
│ (DB, Cache, Mail, Storage, AI Providers)    │
├─────────────────────────────────────────────┤
│                Platform                     │
│ (Auth, Authorization, Config, I18n, Events) │
└─────────────────────────────────────────────┘
```

### 分层架构

1. **Transport 层** - HTTP 请求处理、参数校验、响应序列化
2. **Application 层** - 业务用例编排、事务管理
3. **Domain 层** - 业务规则、实体对象、状态转换
4. **Infrastructure 层** - 数据库、缓存、外部服务
5. **Jobs 层** - 异步任务、定时任务、重试机制
6. **Platform 层** - 跨领域能力（认证、权限、国际化等）

## 模块边界

### 平台模块 (`internal/platform/`)
- `auth/` - 身份认证
- `authorization/` - 授权管理
- `config/` - 配置管理
- `database/` - 数据访问抽象
- `events/` - 事件发布订阅
- `i18n/` - 国际化框架
- `logging/` - 日志系统
- `observability/` - 可观测性
- `ratelimit/` - 限流控制
- `storage/` - 对象存储适配
- `mail/` - 邮件发送
- `jobs/` - 异步任务队列
- `ai/` - AI 能力网关

### 业务模块 (`internal/modules/`)
- `users/` - 用户管理
- `organizations/` - 组织与多租户
- `categories/` - 分类管理
- `topics/` - 主题管理
- `posts/` - 帖子管理
- `tags/` - 标签系统
- `reactions/` - 互动反馈
- `bookmarks/` - 收藏功能
- `follows/` - 关注系统
- `search/` - 搜索服务
- `notifications/` - 通知中心
- `moderation/` - 社区治理
- `reports/` - 举报系统
- `polls/` - 投票功能
- `wiki/` - 知识库
- `messages/` - 私信聊天
- `analytics/` - 运营统计
- `settings/` - 系统设置
- `plugins/` - 插件管理
- `ai/` - AI 业务逻辑

## 数据隔离策略

### 多租户实现

1. **全局资源 vs 租户资源**
   - 全局：系统配置、插件注册、AI 提供商
   - 租户：用户、组织、分类、内容

2. **租户标识传递**
   - 从请求头 `X-Tenant-ID` 或 JWT claim 中提取
   - 中间件注入到上下文 `ctx.Value("tenant")`
   - 所有查询自动附加租户过滤条件

3. **数据访问层统一处理**
   ```go
   type TenantModel interface {
       GetTenantID() string
   }
   
   // 所有业务表嵌入此接口
   type Topic struct {
       database.TenantModel
       // ... other fields
   }
   ```

4. **缓存键包含租户维度**
   ```
   topic:{tenant_id}:{topic_id}
   search:{tenant_id}:{query_hash}
   ```

5. **搜索和 AI 检索继承租户隔离**
   - 向量索引按租户分片
   - 搜索结果自动过滤无权限数据
   - AI 问答仅能访问用户有权查看的内容

## 国际化架构

### 三层分离

1. **界面语言 (Interface Language)**
   - 用户偏好设置
   - 菜单、按钮、提示信息
   - 存储在 `user_preferences.locale`

2. **内容语言 (Content Language)**
   - 帖子发布的原始语言
   - 存储在 `topics.content_language`
   - 可与界面语言不同

3. **机器翻译 (Machine Translation)**
   - 关联原文的翻译副本
   - 标记翻译来源和版本
   - 不覆盖原文

### 语言资源配置

```
web/src/locales/
├── en/
│   ├── common.json
│   ├── auth.json
│   └── forum.json
├── zh-Hans/
│   ├── common.json
│   ├── auth.json
│   └── forum.json
└── ja/
    ├── common.json
    ├── auth.json
    └── forum.json
```

## API 版本管理

- **前缀**: `/api/v1/`
- **格式**: JSON (application/json)
- **错误码**: 稳定字符串代码，消息可本地化
- **分页**: 统一 limit/offset 或 cursor 分页
- **国际化**: 接受 `Accept-Language` 头

## AI 集成架构

### 统一模型接口

```go
type AIProvider interface {
    Name() string
    Chat(ctx, messages) (*ChatResponse, error)
    Embeddings(ctx, texts) ([][]float32, error)
    Moderation(ctx, content) (*ModerationResult, error)
}
```

### RAG 检索链路

1. 识别用户意图和问题
2. 提取租户和权限范围
3. 关键词搜索候选集
4. 向量相似度搜索候选集
5. 合并并去重
6. 重排序 (Rerank)
7. 应用权限过滤
8. 生成带引用回答
9. 验证来源链接有效性
10. 记录质量指标

## 事件驱动架构

### Outbox Pattern

```sql
CREATE TABLE outbox_events (
    id UUID PRIMARY KEY,
    tenant_id VARCHAR(50),
    event_type VARCHAR(100),
    version INT,
    payload JSONB,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ
);
```

流程：
1. 业务事务同时写入业务表和 outbox
2. 后台任务轮询 pending 事件
3. 投递到消息队列或 HTTP webhook
4. 更新状态为 delivered
5. 消费者保证幂等性

### 核心事件

- `user.registered`
- `topic.created`
- `post.created`
- `post.updated`
- `post.deleted`
- `report.submitted`
- `moderation.actioned`
- `ai.task.completed`

## 安全策略

### 认证
- 密码使用 bcrypt/argon2 哈希
- JWT + Refresh Token 双重令牌
- Cookie: HttpOnly, Secure, SameSite=Strict
- CSRF 保护

### 授权
- RBAC 模型：用户 - 角色 - 权限
- 资源级权限检查
- 租户范围校验
- 每个敏感操作服务端二次验证

### 输入安全
- 所有 API 参数校验
- Markdown  sanitization
- 文件上传安全检查
- SQL 注入防护（参数化查询）
- XSS 防护（内容转义）
- SSRF 防护（URL 白名单）

## 性能优化

### 数据库
- 高频查询建立索引
- 避免 N+1 查询（预加载关联）
- 大表分页使用游标
- 读写分离（可选）

### 缓存策略
- 热点数据缓存（分类列表、配置）
- 缓存失效策略明确
- 租户隔离的缓存键

### CDN
- 静态资源走 CDN
- 头像、附件等媒体文件
- 国际化资源静态化

## 可观测性

### 日志
- 结构化日志（JSON 格式）
- 请求 ID 追踪
- 敏感信息脱敏

### 指标
- 请求延迟（P50/P95/P99）
- 错误率
- 数据库连接池使用情况
- AI 调用成本和成功率

### 追踪
- OpenTelemetry 集成
- 分布式追踪 ID
- 关键路径采样

## 部署架构

### 开发环境
```yaml
services:
  - postgres
  - valkey
  - nexforum-backend
  - nexforum-frontend
  - minio (local S3)
```

### 生产环境
```yaml
services:
  - managed-postgresql
  - managed-kv-cache
  - load-balancer
  - backend-nodes (multiple)
  - frontend-cdn
  - monitoring-stack
```

## 数据备份与恢复

### 备份策略
- 每日全量备份
- 每小时增量备份
- 保留 30 天历史
- 加密存储

### 恢复目标
- **RPO** (恢复点目标): ≤1 小时
- **RTO** (恢复时间目标): ≤4 小时

### 演练要求
- 每季度至少一次完整恢复演练
- 记录恢复时间和问题
- 更新恢复手册

---

**维护说明**: 本文档需随架构变更同步更新。任何重大架构决策应先在 ADR 目录中记录决策背景、选项和最终决定。
