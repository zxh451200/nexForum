package hello

import (
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

// TestRegisterRoutes 验证插件路由与权限中间件注册不冲突（无数据库）。
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: e.Group("/api/v1")}
	(&module{}).Register(api, d)
}
