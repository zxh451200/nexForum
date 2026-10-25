# 国际化与本地化实施策略

## 核心概念区分

### 1. 界面语言 (Interface Language)
- **用途**: 应用 UI 文本的显示语言
- **存储**: `user_preferences.locale`
- **范围**: 菜单、按钮、标签、提示、错误消息
- **优先级**: 用户设置 > Cookie/Session > Accept-Language > 默认语言

### 2. 内容语言 (Content Language)
- **用途**: 用户发布内容的原始语言标识
- **存储**: `topics.content_language`, `posts.content_lang`
- **范围**: 帖子标题、正文、评论
- **特点**: 可与界面语言不同，独立存在

### 3. 机器翻译 (Machine Translation)
- **用途**: 为用户提供另一种语言的阅读版本
- **存储**: 独立的翻译表，关联原文 ID
- **原则**: 
  - 不覆盖原文
  - 标记翻译来源和版本
  - 翻译失效时回退到原文

---

## 技术选型

### 前端 i18n 框架：**i18next** + **react-i18next**

**理由**:
- ⭐ 社区活跃，Star 数超过 20k
- ✅ MIT 许可证（宽松）
- ✅ 成熟的复数和插值支持
- ✅ ICU MessageFormat 兼容性
- ✅ 完整的后端 i18next-http-middleware
- ✅ TypeScript 支持完善

### 后端 i18n: **go-i18n/v3**

**理由**:
- Go 官方推荐的国际化方案
- ✅ MIT 许可证
- ✅ JSON 资源文件支持
- ✅ 复数和变量插值
- ✅ 自动检测 Accept-Language

---

## 资源文件结构

```
web/src/locales/
├── en/                    # English (default fallback)
│   ├── common.json        # 通用文本
│   ├── auth.json          # 认证相关
│   ├── forum.json         # 论坛核心功能
│   ├── moderation.json    # 社区治理
│   └── settings.json      # 系统设置
├── zh-Hans/               # 简体中文
│   ├── common.json
│   ├── auth.json
│   ├── forum.json
│   └── settings.json
├── zh-Hant/               # 繁体中文
│   ├── common.json
│   ├── auth.json
│   └── forum.json
├── ja/                    # 日语
│   ├── common.json
│   ├── auth.json
│   └── forum.json
├── ko/                    # 韩语
│   ├── common.json
│   └── forum.json
├── ar/                    # 阿拉伯语 (RTL)
│   ├── common.json
│   └── forum.json
└── de/                    # 德语
    ├── common.json
    └── forum.json
```

### 文件组织原则

**按模块拆分**:
- `common.json`: 跨模块通用文本
- `auth.json`: 登录注册、密码重置
- `forum.json`: 主题、回复、分类、标签
- `moderation.json`: 举报、审核、信任等级
- `settings.json`: 个人设置、系统配置

**好处**:
1. 多人协作无冲突
2. 按需加载减少首屏体积
3. 清晰的责任划分

---

## 翻译格式规范

### 基础格式

```json
{
  "app": {
    "name": "NexForum",
    "tagline": "A next-gen community platform"
  },
  
  "auth": {
    "login": "Login",
    "logout": "Logout",
    "register": "Create account",
    
    "errors": {
      "invalid_email": "Please enter a valid email address",
      "password_too_short": "Password must be at least {{minLength}} characters"
    }
  },
  
  "forum": {
    "topic": {
      "title": "Topic title",
      "create": "Create topic",
      "edit": "Edit topic",
      "delete": "Delete topic",
      
      "actions": {
        "pin": "Pin",
        "unpin": "Unpin",
        "lock": "Lock",
        "unlock": "Unlock",
        "markSolution": "Mark as solution"
      }
    },
    
    "post": {
      "placeholder": "What do you want to ask?",
      "reply": "Reply",
      "preview": "Preview",
      "submit": "Post reply"
    }
  }
}
```

### 命名规则

1. **使用小写蛇形命名**: `forum.topic.create` 而非 `forum.topic.Create`
2. **语义化 key**: `forum.topic.delete` 而非 `delete_this_topic`
3. **嵌套层次**: 不超过 4 层
4. **避免重复**: 不在 key 中包含完整句子

### 变量插值

使用 `{{variable}}` 语法：

```json
{
  "welcome": "Welcome, {{name}}!",
  "itemsCount": "{{count}} item(s)",
  "lastActive": "Last active {{timeAgo}}"
}
```

调用:
```tsx
<i18n t="welcome" name={userName} />
<i18n t="itemsCount" count={items.length} />
<i18n t="lastActive" timeAgo={formatRelativeTime(lastActive)} />
```

### 复数处理

使用 ICU MessageFormat:

```json
{
  "notificationCount": "{count, plural, zero {No notifications} one {# notification} other {# notifications}}",
  "replyCount": "{count, plural, =0 {No replies} one {# reply} other {# replies}}"
}
```

---

## 后端国际化实践

### 配置文件结构

```
config/locales/
├── en.yaml
├── zh-CN.yaml
├── zh-TW.yaml
├── ja.yaml
├── ko.yaml
├── ar.yaml
└── de.yaml
```

### YAML 格式示例 (`config/locales/en.yaml`)

```yaml
auth:
  login_success: "Login successful"
  login_failed: "Invalid email or password"
  
forum:
  topic_not_found: "Topic not found"
  post_deleted: "This post has been deleted"
  
errors:
  validation:
    email_invalid: "Invalid email format"
    password_min_length: "Password must be at least {minLength} characters"
```

### Go 代码中的使用

```go
// 定义译本包
var _ = i18n.NewLocalizer(func(l *locale.Locale) string {
    return l.T("auth.login_success")
})

// 在 handler 中使用
func Login(c *gin.Context) {
    t := c.MustGet("translator").(i18n.Translator)
    
    if err != nil {
        // 错误码用于程序判断
        c.JSON(400, gin.H{
            "error": map[string]interface{}{
                "code": "LOGIN_FAILED",
                "message": t.T("auth.login_failed"),
            },
        })
        return
    }
    
    c.JSON(200, gin.H{
        "message": t.T("auth.login_success"),
    })
}
```

---

## 时间与时区处理

### 存储策略

**数据库**: 统一使用 `TIMESTAMPTZ` (UTC)
```sql
created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
```

**API 响应**: RFC 3339 格式 (ISO 8601)
```json
{
  "created_at": "2026-10-20T14:30:00+00:00"
}
```

**前端展示**: 根据用户时区偏好格式化
```typescript
// user_preferences.timezone = 'Asia/Tokyo'
import { format } from 'date-fns';
import { ja } from 'date-fns/locale';

const displayTime = format(new Date(timestamp), 'yyyy 年 LLL d', {
  locale: ja,
  timeZone: 'Asia/Tokyo'
});
// 显示："2026 年 10 月 20 日"
```

### 时区列表 (IANA)

```typescript
const TIMEZONES = [
  'UTC',
  'Asia/Tokyo',
  'Asia/Shanghai',
  'Asia/Seoul',
  'America/New_York',
  'Europe/London',
  'Europe/Paris',
  'Australia/Sydney'
  // 完整列表参考 https://en.wikipedia.org/wiki/List_of_tz_database_time_zones
];
```

---

## RTL (从右到左) 支持

### CSS 逻辑属性

使用现代 CSS 逻辑属性替代方向硬编码:

```css
/* ❌ 不推荐 */
.left-margin {
  margin-left: 1rem;
}

.right-text {
  text-align: right;
}

/* ✅ 推荐 - 使用逻辑属性 */
.start-margin {
  margin-inline-start: 1rem;
}

.text-start {
  text-align: start;
}
```

Tailwind 类名对应:
- `ml-`, `mr-` → `ms-`, `me-` (margin start/end)
- `pl-`, `pr-` → `ps-`, `pe-` (padding start/end)
- `text-left`, `text-right` → `text-start`, `text-end`

### RTL 类切换

```tsx
import { useTranslation } from 'react-i18next';

function AppLayout() {
  const { i18n } = useTranslation();
  
  useEffect(() => {
    // 检测阿拉伯语等 RTL 语言
    const isRTL = ['ar', 'he', 'fa'].includes(i18n.language);
    document.documentElement.dir = isRTL ? 'rtl' : 'ltr';
    document.documentElement.lang = i18n.language;
  }, [i18n.language]);
  
  return <Layout />;
}
```

### Tailwind RTL 支持

确保 Tailwind 配置启用 RTL:

```js
// tailwind.config.js
module.exports = {
  future: {
    hoverOnlyWhenSupported: true,
  },
  corePlugins: {
    direction: true,  // 启用 direction 插件
    textAlign: true,
  }
}
```

---

## 多语言 URL 策略

### 推荐方案：显式语言前缀

```
https://forum.example.com/
/en/topic/123-how-to-use-ai

https://forum.example.com/zh-Hans/topic/123-how-to-use-ai

https://forum.example.com/ja/topic/123-how-to-use-ai
```

### 路由配置

```tsx
// React Router
<Route path="/:lang(topic|categories)" element={<Forum />} />
<Route path="/:lang(t)/:id" element={<TopicDetail />} />

// 语言选择器组件
function LocaleSelector() {
  const { i18n } = useTranslation();
  const { pathname, replace } = useLocation();
  
  const handleChange = (newLocale) => {
    const parts = pathname.split('/').filter(Boolean);
    if (parts[0] in supportedLocales) {
      parts[0] = newLocale;
    } else {
      parts.unshift(newLocale);
    }
    replace('/' + parts.join('/'));
  };
}
```

### SEO 优化

**hreflang 标签**:
```html
<link rel="alternate" hreflang="en" href="https://example.com/en/topic/123" />
<link rel="alternate" hreflang="zh-hans" href="https://example.com/zh-Hans/topic/123" />
<link rel="alternate" hreflang="ja" href="https://example.com/ja/topic/123" />
<link rel="alternate" hreflang="x-default" href="https://example.com/topic/123" />
```

**Sitemap 支持多语言**:
```xml
<url>
  <loc>https://example.com/en/topic/123</loc>
  <xhtml:link rel="alternate" hreflang="zh-hans" href="https://example.com/zh-Hans/topic/123"/>
  <xhtml:link rel="alternate" hreflang="ja" href="https://example.com/ja/topic/123"/>
</url>
```

---

## 翻译工作流

### 开发流程

1. **添加新 key**:
   ```json
   // web/src/locales/en/forum.json
   {
     "ai": {
       "assistant": "AI Assistant",
       "generateTitle": "Generate title suggestion"
     }
   }
   ```

2. **填充所有语言文件**:
   ```bash
   # CI 会自动检查缺失的翻译
   npm run i18n:check
   ```

3. **运行 i18n 检查**:
   ```json
   // package.json
   {
     "scripts": {
       "i18n:check": "i18next --silent",
       "i18n:extract": "i18next -c i18n.config.js"
     }
   }
   ```

### CI 验证

```yaml
# .github/workflows/i18n-check.yml
name: i18n Check
on: [pull_request]

jobs:
  check-translations:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
      - run: npm ci
      - run: npm run i18n:check
      
      # 检查未使用的 key
      - run: npm run i18n:unused
      
      # 检查缺失的翻译
      - run: |
          for file in src/locales/*/common.json; do
            missing=$(grep -oP '(?<=\{\{)(.*?)(?=\\}\})' $file | sort -u)
            echo "Variables found: $missing"
          done
```

---

## 内容翻译机制

### 翻译数据存储

```sql
-- 内容本身语言标识已在 topics/posts 表
content_language VARCHAR(10) NOT NULL  -- BCP47

-- 独立翻译表
CREATE TABLE biz_content_translations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    original_id     UUID NOT NULL REFERENCES biz_topics(id) ON DELETE CASCADE,
    target_lang     VARCHAR(10) NOT NULL,
    content         TEXT NOT NULL,
    title           JSONB NOT NULL,
    provider        VARCHAR(50),  -- ai, manual, auto
    version         INT NOT NULL DEFAULT 1,
    is_pending      BOOLEAN DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT uk_original_lang UNIQUE (original_id, target_lang)
);
```

### 翻译状态管理

```typescript
type TranslationStatus = 'none' | 'pending' | 'translating' | 'translated' | 'outdated';

interface ContentWithLang {
  originalLang: string;
  translations: Map<string, {
    content: string;
    status: TranslationStatus;
    lastUpdated: Date;
  }>;
}
```

### AI 翻译流程

```go
// 异步任务队列
func TranslateTopic(ctx context.Context, topicID string, targetLang string) error {
    task := &AITask{
        Type:      "translate",
        InputID:   topicID,
        TargetLang: targetLang,
        Status:    "queued",
    }
    
    jobs.Enqueue(task)
    return nil
}

// 消费者处理
jobs.Register("translate", func(job *Job) error {
    content := fetchContent(job.InputID)
    translated := ai.Translate(content, job.TargetLang)
    
    saveTranslation(job.InputID, job.TargetLang, translated)
    job.UpdateStatus("completed")
    
    // 通知订阅者
    events.Publish("translation.completed", ...)
    
    return nil
})
```

---

## 测试与验证

### 语言切换测试清单

- [ ] 英语 → 简体中文 → 日语可以无缝切换
- [ ] 长英文按钮翻译后不会溢出
- [ ] 复数形式正确 (one/other)
- [ ] RTL 布局方向反转正常
- [ ] 时区转换正确（夏令时边缘案例）
- [ ] 数字和货币格式符合地区习惯
- [ ] 邮件模板使用用户偏好语言
- [ ] SEO 元数据语言匹配
- [ ] 移动端和桌面端显示一致

### 自动化测试用例

```typescript
describe('i18n', () => {
  beforeEach(() => {
    i18n.changeLanguage('en');
  });
  
  test('should translate common keys', () => {
    expect(i18n.t('auth.login')).toBe('Login');
    expect(i18n.t('forum.topic.create')).toBe('Create topic');
  });
  
  test('should handle pluralization', () => {
    expect(i18n.t('notificationCount', { count: 0 })).toBe('No notifications');
    expect(i18n.t('notificationCount', { count: 1 })).toBe('1 notification');
    expect(i18n.t('notificationCount', { count: 5 })).toBe('5 notifications');
  });
  
  test('should interpolate variables', () => {
    expect(i18n.t('welcome', { name: 'Alice' })).toBe('Welcome, Alice!');
  });
  
  test('should fallback to default language', () => {
    i18n.changeLanguage('xx-invalid');
    expect(i18n.t('auth.login')).toBe('Login'); // falls back to en
  });
});
```

---

## 性能优化

### 懒加载策略

```typescript
// 按页面懒加载翻译资源
const ForumPage = lazy(() => import('./pages/ForumPage'));

useEffect(() => {
  i18n.loadNamespace('forum', async () => {});
}, []);
```

### 缓存策略

```javascript
// Service Worker 缓存翻译资源
const CACHE_NAME = 'nexforum-i18n-v1';

self.addEventListener('fetch', event => {
  if (event.request.url.includes('/locales/')) {
    event.respondWith(
      caches.open(CACHE_NAME).then(cache => {
        return cache.match(event.request).then(response => {
          return response || cache.fetch(event.request).then(response => {
            cache.put(event.request, response.clone());
            return response;
          });
        });
      })
    );
  }
});
```

---

## 度量与监控

### 关键指标

```go
// 记录翻译缺失
prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "i18n_missing_translations_total",
        Help: "Total number of missing translations",
    },
    []string{"locale", "key"},
)

// 记录翻译质量反馈
prometheus.NewHistogram(
    prometheus.HistogramOpts{
        Name: "ai_translation_quality_score",
        Help: "Quality score of AI translations (1-5)",
    },
)
```

### 日志输出

```typescript
// 开发环境显示未翻译 key
if (process.env.NODE_ENV === 'development') {
  const originalT = i18n.t;
  i18n.t = (key, options) => {
    const result = originalT(key, options);
    if (result.startsWith(key)) {
      console.warn(`Missing translation: ${key}`, options);
    }
    return result;
  };
}
```

---

## 维护责任

### 翻译审查

- **必须经过人工审查**: 任何 AI 生成的正式翻译不能直接覆盖原有翻译
- **变更需代码审查**: 翻译资源文件修改必须经过 Review
- **定期更新**: 每季度检查一次翻译质量

### 新增语言

当需要添加新语言时:
1. 创建语言目录 `/locales/{lang}/`
2. 复制英语作为基准
3. 填充所有翻译
4. 运行 `i18n:check` 验证完整性
5. 更新支持的 locales 列表

---

**最后更新**: 2026-10-20  
**维护者**: 架构团队  
**版本**: v1.0.0
