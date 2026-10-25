package userprofile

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
	d := &core.Deps{Public: api}
	module{}.Register(api, d)

	want := map[string]bool{
		"GET /api/v1/public/users/:id": true,
		"PUT /api/v1/profile/public":   true,
	}
	got := map[string]bool{}
	for _, r := range e.Routes() {
		got[r.Method+" "+r.Path] = true
	}
	for path := range want {
		if !got[path] {
			t.Errorf("route %q not registered", path)
		}
	}
}
