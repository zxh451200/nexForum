package block

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "block" }

// Register 注册用户屏蔽路由；全部要求登录，不新增权限码。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	r.PUT("/blocks/:userId", h.Add)
	r.DELETE("/blocks/:userId", h.Remove)
	r.GET("/blocks/mine", h.Mine)
	r.GET("/blocks/status/:userId", h.Status)
}
