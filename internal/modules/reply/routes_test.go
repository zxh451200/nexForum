package reply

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

	found := false
	for _, r := range e.Routes() {
		if r.Method == "GET" && r.Path == "/api/v1/replies/:id/revisions" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("未注册 GET /api/v1/replies/:id/revisions")
	}
}
