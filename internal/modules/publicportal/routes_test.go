package publicportal

import (
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

// TestRegisterRoutes 在无数据库环境下注册全部路由，并和 topic/wiki 模块已有的
// /public/* 路径共存，捕获 Gin 的 method+path 冲突（panic）。
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	noop := func(c *gin.Context) {}
	// 模拟已注册的 topic / wiki 公开路由。
	api.GET("/public/topics", noop)
	api.GET("/public/topics/:id", noop)
	api.GET("/public/topics/:id/attachments", noop)
	api.GET("/public/wiki", noop)
	api.GET("/public/wiki/:slug", noop)

	d := &core.Deps{Public: api}
	module{}.Register(api, d)

	got := map[string]bool{}
	for _, r := range e.Routes() {
		got[r.Method+" "+r.Path] = true
	}
	for _, want := range []string{
		"GET /api/v1/public/portal/topics",
		"GET /api/v1/public/portal/topic/:key",
		"GET /api/v1/public/portal/category/:key",
		"GET /api/v1/public/portal/wiki/:slug",
		"GET /api/v1/public/portal/sitemap.xml",
		"GET /api/v1/public/portal/rss.xml",
		"GET /api/v1/public/portal/robots.txt",
		"GET /api/v1/public/topic/:id/replies",
	} {
		if !got[want] {
			t.Errorf("route %q not registered", want)
		}
	}
}

func TestModuleName(t *testing.T) {
	if got := (module{}).Name(); got != "publicportal" {
		t.Fatalf("module name = %q", got)
	}
}
