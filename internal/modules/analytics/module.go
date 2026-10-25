package analytics

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "analytics" }

// Register 注册运营分析路由（权限点 analytics:view，只读聚合）。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	r.GET("/analytics/overview", core.Perm("analytics:view"), h.Overview)
	r.GET("/analytics/trends", core.Perm("analytics:view"), h.Trends)
	r.GET("/analytics/top", core.Perm("analytics:view"), h.Top)
	r.GET("/analytics/moderation", core.Perm("analytics:view"), h.Moderation)
}
