package trust

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "trust" }

// Register 注册信任等级路由。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	r.GET("/users/:id/trust", h.Get)
	r.POST("/users/:id/trust/recompute", h.Recompute)
	r.PUT("/users/:id/trust", core.Perm("trust:set"), h.Set)
	r.GET("/users/:id/trust/history", h.History)
}
