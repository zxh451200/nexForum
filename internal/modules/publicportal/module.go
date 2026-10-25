// Package publicportal 提供对搜索引擎与游客友好的服务端渲染页面：
// 公开主题 / wiki 的 HTML（含附件下载区）、sitemap.xml、rss.xml、robots.txt，以及论坛页面使用的公开回复 JSON。
// 前端路由整体包在 RequireAuth 里，因此公开页面由本模块输出并由反向代理映射公开 URL。
package publicportal

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

// 与 internal/modules/modules.go 里的空导入配合：init 注册，main.go 不用再改。
func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "publicportal" }

// Register 注册公开路由。r（要求登录的 /api/v1）不使用；全部挂在 d.Public 上，
// 匿名访问，租户由框架中间件回退到默认租户。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := newHandler(d)
	g := d.Public
	g.GET("/public/portal/topics", h.TopicsPage)
	g.GET("/public/portal/topic/:key", h.TopicPage)
	g.GET("/public/portal/category/:key", h.CategoryPage)
	g.GET("/public/portal/wiki/:slug", h.WikiPage)
	g.GET("/public/portal/sitemap.xml", h.Sitemap)
	g.GET("/public/portal/rss.xml", h.RSS)
	g.GET("/public/portal/robots.txt", h.Robots)
	g.GET("/public/topic/:id/replies", h.TopicReplies)
}
