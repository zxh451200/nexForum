package preference

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "preference" }

// Register 注册用户偏好路由（均要求登录，只能读写自己的偏好）。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	r.GET("/preference", h.Get)
	r.PUT("/preference", h.Update)
}
