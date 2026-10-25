# Development Guide for NexForum Contributors

## Quick Setup

```bash
# Clone repository
git clone https://github.com/nexforum/nexforum.git
cd nexForum

# Run initialization script
./scripts/init-project.sh

# Start development
make dev
```

## Module Architecture

### Backend Modules Structure

Each module should follow this pattern:

```
internal/modules/<name>/
├── <name>.go           # Module registration
├── handlers.go         # HTTP handlers  
├── service.go          # Business logic
├── repositories.go     # Data access
└── models.go           # Data models
```

**Registration Pattern:**

```go
package auth

func init() {
    core.RegisterBuiltin(module{})
}

type module struct{}

func (m module) Name() string { return "auth" }

func (m module) Register(r *core.RouterGroup, d *core.Deps) {
    // Routes here
}
```

### Database Schema

All business tables use `biz_` prefix:
- `biz_users`, `biz_auth_tokens` - Authentication
- `biz_categories`, `biz_topics`, `biz_posts` - Content
- `biz_tags`, `biz_topic_tags` - Tagging
- `biz_reactions`, `biz_bookmarks`, `biz_follows` - Interactions
- `biz_notifications` - Notification system

### Multi-Tenant Isolation

Every query must include tenant filter:

```go
// ❌ Wrong
db.Where("category_id = ?", id).Find(&categories)

// ✅ Correct
db.Where("tenant_id = ? AND category_id = ?", 
    tenantID, id).Find(&categories)
```

## Frontend Development

### Page Organization

```
web/src/pages/<module>/
├── Component.tsx       # React components
├── routes.tsx          # Route configuration
└── *.mock.ts           # Mock data (optional)
```

**Route Example:**

```tsx
export const routes: ModuleRoute[] = [
  {
    path: "topics",
    component: () => import("./TopicsListPage"),
    meta: { title: "Topics", menu: true }
  }
];
```

### Form Handling Pattern

```tsx
const { register, handleSubmit } = useForm({
  resolver: zodResolver(schema)
});

<form onSubmit={handleSubmit(onSubmit)}>
  <Input {...register("title")} />
  <Button type="submit">Submit</Button>
</form>
```

## Testing Strategy

### Unit Tests

```go
func TestAuthService_Login(t *testing.T) {
    authService := NewAuthService(...)
    
    token, _, err := authService.Login(ctx, "test@example.com", "password")
    
    assert.NoError(t, err)
    assert.NotEmpty(t, token)
}
```

### E2E Tests (Pending)

Use Playwright or Cypress for browser automation.

## Common Workflows

### Adding a New Feature

1. **Backend**: Create module under `internal/modules/<feature>/`
2. **Database**: Add migration to `migrations/business/postgres/NNN_<feature>.sql`
3. **Frontend**: Create page in `web/src/pages/<feature>/`
4. **Translations**: Add keys to `web/src/locales/{en,zh-Hans}/common.json`
5. **Tests**: Write unit tests for new functionality

### Running Commands

```bash
# Development mode
make dev

# Backend only
go run ./cmd/server

# Frontend only
cd web && npm run dev

# Full test suite
make ci-check

# Build production
make backend
cd web && npm run build
```

## Git Workflow

```bash
# Always work from latest main
git checkout main
git pull origin main

# Create feature branch
git checkout -b feature/add-new-feature

# Commit with conventional format
git commit -m "feat(auth): add password reset functionality"

# Push and create PR
git push origin feature/add-new-feature
```

## Code Review Checklist

- [ ] Follows Go/TypeScript style guides
- [ ] Proper error handling
- [ ] Input validation on all endpoints
- [ ] Authorization checks included
- [ ] Tenant isolation verified
- [ ] Translations added for UI text
- [ ] Database migrations compatible (PostgreSQL/MySQL/MariaDB)
- [ ] Tests written and passing

## Troubleshooting

### Common Issues

**Issue: Database connection fails**
```bash
# Check DATABASE_URL in .env
# Ensure PostgreSQL is running
docker-compose ps postgres
```

**Issue: npm install fails**
```bash
# Clear node modules
rm -rf web/node_modules
rm web/package-lock.json
cd web && npm install
```

**Issue: Migration errors**
```bash
# Check migration file format
head -20 migrations/business/postgres/NNN_*.sql

# Force re-run if needed
go run ./cmd/nexadmin migrate --force
```

## Deployment Checklist

Before deploying to production:

1. ✅ Update `.env` with production values
2. ✅ Set strong JWT_SECRET and database passwords
3. ✅ Enable HTTPS/SSL
4. ✅ Run full test suite: `make ci-check`
5. ✅ Review security headers
6. ✅ Configure backup strategy
7. ✅ Set up monitoring/logs

## Resources

- 📚 [Architecture Overview](docs/architecture/overview.md)
- 🔐 [Security Guidelines](docs/ai/rag-security.md)
- 🌍 [Internationalization Guide](docs/i18n/strategy.md)
- 🤖 [API Conventions](docs/api/conventions.md)

---

*Last updated: 2026-10-20*
