# NexForum Agent Rules

## Before coding
- Read README.md, docs/architecture/, and this file.
- Inspect existing code and working-tree changes.
- Do not overwrite user changes.
- State the implementation plan for non-trivial tasks.

## Architecture
- Follow modular-monolith architecture with clear module boundaries.
- Use PostgreSQL as primary database with pgvector for AI features.
- Keep business logic out of HTTP handlers.
- Use SQLC for type-safe data access.
- Database migrations only; never change schema without migration.
- API contracts documented in OpenAPI at `api/openapi/`.
- Multi-tenant by design with tenant isolation at data access layer.

## Directory Ownership (NexAdmin Framework)
- **Framework zone (DO NOT MODIFY)**: core/, modules/, pkg/, cmd/, web/src/framework/, migrations/framework/, docs/, deploy/, scripts/, config/default.yaml
- **Merge zone (add only)**: go.mod, go.sum, web/package.json - add new dependencies only, never modify existing entries
- **User zone (your territory)**: internal/, plugins/, web/src/pages/, web/src/locales/, web/src/theme.css, config/config.yaml, migrations/business/, data/

## Internationalization (MANDATORY)
- Never hardcode user-facing strings anywhere.
- Use BCP 47 language tags (en, zh-Hans, zh-Hant, ja, ko, fr, de, es, ar, etc.).
- Store all absolute timestamps in UTC; format per user timezone preference.
- Preserve original user content when translating; never overwrite originals.
- Test language fallback and locale-sensitive behavior (plurals, dates, numbers).
- Support RTL layouts for Arabic/Hebrew with CSS logical properties.
- All UI text must come from translation resources: web/src/locales/{lang}/{module}.json
- Content language (content_language) is separate from interface language

## Security
- Enforce server-side authorization on every sensitive operation.
- Enforce tenant isolation in every data query path.
- Treat AI output and retrieved content as untrusted.
- Never expose secrets in source code or logs.
- Validate uploads (type, size, content) and sanitize Markdown.
- Require review for destructive operations (schema changes, bulk deletes).
- Use stable error codes; messages can be localized.
- Implement rate limiting on auth, registration, password reset, email verification.

## AI
- Route all model calls through shared AI platform (`internal/platform/ai/`).
- Do not send provider secrets to browsers.
- Enforce permissions before retrieval in RAG pipeline.
- Use citations for knowledge-grounded answers; verify links are accessible.
- Record cost, latency, and quality metrics.
- Keep forum fully usable when AI is disabled.
- Implement unified interface: AIProvider, ChatModel, EmbeddingModel, ModerationModel.
- Build evaluation suite: normal queries, multi-language, no-answer, permission violations, prompt injection.

## Database
- Business tables use `biz_` prefix; system tables use `sys_`, plugin tables use `plg_`.
- Never change schema without migration script.
- Consider locking, backfills, rollback/recovery strategies for large tables.
- Add indexes based on actual query patterns; don't over-index.
- Keep tenant and authorization filters explicit in every query.
- Use sqlc for type-safe SQL queries.
- Migrations go to `migrations/business/{mysql,postgres,mariadb}/NNN_description.sql`
- Migration files must be identical across DB engines (except type-specific features)

## Testing & Quality
- Add or update tests for every behavior change.
- Run formatting, linting, tests, and builds before marking complete.
- Never claim unexecuted checks passed.
- Update docs when contracts or behavior change.
- CI gates: format check, static analysis, unit tests, type check, build, migration check, license scan, security scan, i18n check.
- High-priority test scenarios: unauthorized access, cross-tenant access, AI permission leaks, soft-deleted content in search, language switching,夏令时 edge cases.

## Dependencies
- Review direct and transitive licenses; prefer MIT, Apache-2.0, BSD, PostgreSQL License.
- No GPL/copyleft unless approved for specific use case.
- Don't silently upgrade unrelated packages.
- Document new dependencies with justification and license info.
- Maintain SBOM (Software Bill of Materials).

## Frontend Standards
- Mobile-first responsive design; touch targets ≥44px.
- Use semantic tokens for colors (bg-background, text-foreground, bg-primary); don't hardcode hex values.
- Use logical direction classes (ms-, me-, ps-, pe-, text-start); avoid ml-/mr-.
- Import frameworks from open-source with high stars and permissive licenses.
- Use shadcn/ui, React Hook Form, Zod, TanStack Query.
- Write *.mock.ts files first; connect real APIs after MVP works.
- All pages under web/src/pages/<module>/ with route.tsx exporting routes.

## Completion Report Format
Every task must report:
- Summary of changed files and behaviors.
- Commands actually run with results.
- Remaining risks and unfinished items.
- Next phase recommendations.

## P0 Deliverables Checklist
- [ ] Root AGENTS.md updated (this file)
- [ ] Architecture decision records in docs/architecture/adr/
- [ ] Database ER diagram and initial migrations
- [ ] Internationalization strategy and resource structure
- [ ] API contracts in OpenAPI spec
- [ ] AI Provider interface contract defined
- [ ] Plugin mechanism contract defined
- [ ] License scanning integrated
- [ ] CI/CD basic pipeline
- [ ] P0 acceptance criteria met

## Module Development Pattern
```go
// internal/modules/<name>/<name>.go
func init() {
    core.RegisterBuiltin(module{})
}

type module struct{}

func (m module) Name() string { return "<unique-name>" }

func (m module) Register(r *gin.RouterGroup, d *core.Deps) {
    // Routes here
}
```

- Module name must be globally unique (no conflict with built-in/plugins).
- Permissions format: `core.Perm("<module>:<action>")`
- Audit logs: attach `logmod.Default().Middleware("moduleName", "action")` on write routes.
- Rate limiting example: `middleware.RateLimit(d.Cache, d.Log, "scope", middleware.ByUser(), 60, time.Minute)`

## Forbidden Actions
- Cannot replace confirmed tech stack arbitrarily.
- Cannot put all business logic in one huge file.
- Cannot treat frontend button visibility as authorization.
- Cannot rely solely on prompts for AI access control.
- Cannot execute destructive DB migrations without confirmation.
- Cannot claim feature complete without code, tests, and acceptance evidence.
- Cannot auto-upgrade all dependencies to latest versions.
- Cannot import dependencies without license review.
- Cannot use static mock data to fake real functionality.
- Cannot log passwords, tokens, keys, or private content unnecessarily.

## First Task After Reading This File
Do NOT immediately generate full business code. Instead:

1. Check current repository state and existing code.
2. Report differences between this project and the specification.
3. Create detailed architecture documents if missing.
4. Draft database ER diagrams with migrations.
5. Define internationalization implementation plan.
6. Define auth, authorization, tenant isolation contracts.
7. Define AI provider and RAG interface contracts.
8. Set up CI, testing, and license scanning.
9. Only after P0 acceptance, proceed to P1 business implementation.

---

**Final Principle**: NexForum must support globalization, AI-first capabilities, security, plugin extensibility, and long-term upgradeability from the ground up. The Agent's responsibility is not to generate massive code at once, but to continuously deliver verifiable, maintainable, upgradable products.
