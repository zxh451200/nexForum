package follow

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "follow" }

// Register 注册关注路由；全部要求登录，不新增权限码。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	r.PUT("/follows", h.Add)
	r.DELETE("/follows", h.Remove)
	r.GET("/follows/mine", h.Mine)
	r.GET("/follows/feed", h.Feed)
}
