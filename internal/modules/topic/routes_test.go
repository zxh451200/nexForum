package topic

import (
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

// TestRegisterRoutes 在无数据库环境下注册全部路由，捕获 Gin 的 method+path 冲突（panic）。
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: e.Group("/api/v1")}
	module{}.Register(api, d)

	found := map[string]bool{}
	for _, r := range e.Routes() {
		found[r.Method+" "+r.Path] = true
	}
	for _, want := range []string{
		"GET /api/v1/topics/:id/revisions",
		"POST /api/v1/topics/:id/accept",
		"DELETE /api/v1/topics/:id/accept",
	} {
		if !found[want] {
			t.Errorf("未注册 %s", want)
		}
	}
}
