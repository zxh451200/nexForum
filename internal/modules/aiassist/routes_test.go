package aiassist

import (
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

// TestRegisterRoutes 在无数据库环境下注册全部路由；Cache 为 nil 时只验证不 panic
// （限流中间件在请求期才访问缓存）。
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: e.Group("/api/v1")}
	module{}.Register(api, d)
}
