# ADR-0003：公开页面服务端渲染与 SEO

- 状态：已采纳（2026-10-23）
- 背景：前端框架 `AppRoutes` 将所有页面包在 `RequireAuth` 中（框架区不可改），游客无法访问 SPA 页面；规范要求公开内容可抓取、canonical/hreflang/sitemap。
- 决策：
  - 新增 `publicportal` 模块，由 Go `html/template` 服务端渲染公开列表、主题（含译文）、Wiki。
  - 输出 canonical、hreflang、JSON-LD、OpenGraph；提供 sitemap.xml、robots.txt、RSS。
  - 反向代理将 `/t/*`、`/wiki/*`、`/sitemap.xml`、`/robots.txt`、`/rss.xml` 映射到 `/api/v1/public/portal/*`（见 `OPS_RUNBOOK.md`）。
  - 用户内容只用模板自动转义渲染，不信任原始 Markdown HTML；私有/组织内容不进入公开查询与 sitemap。
- 后果：SEO 与游客浏览可用，但公开页与登录后 SPA 两套 UI；后续若框架提供公开路由，可迁移为 SSR/预渲染 SPA 并以本模块为数据源。
