package attachment

import (
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"nexforum--git/core"
	"nexforum--git/core/config"
)

// TestRegisterRoutes 在无数据库环境下注册全部路由，并模拟 topic 模块已有的路径，
// 捕获 Gin 的 method+path 冲突（panic）。
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	noop := func(c *gin.Context) {}
	api.GET("/topics/:id", noop)
	api.GET("/topics/:id/translations", noop)
	api.GET("/public/topics/:id", noop)
	api.GET("/public/topics/:id/translations", noop)
	api.GET("/public/topics/:id/poll", noop)

	d := &core.Deps{
		Config: &config.Config{DataDir: t.TempDir()},
		Public: api,
		Log:    zap.NewNop(),
	}
	module{}.Register(api, d)

	got := map[string]bool{}
	for _, r := range e.Routes() {
		got[r.Method+" "+r.Path] = true
	}
	for _, want := range []string{
		"POST /api/v1/attachments",
		"GET /api/v1/topics/:id/attachments",
		"DELETE /api/v1/attachments/:id",
		"GET /api/v1/public/attachments/:id",
		"GET /api/v1/public/topics/:id/attachments",
	} {
		if !got[want] {
			t.Errorf("route %q not registered", want)
		}
	}
}

func TestModuleName(t *testing.T) {
	if got := (module{}).Name(); got != "attachment" {
		t.Fatalf("module name = %q", got)
	}
}
