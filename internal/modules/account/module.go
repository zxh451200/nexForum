package account

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "account" }

// Register 注册「我的数据」路由（登录即可，只能操作自己的数据）。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	r.GET("/me/export", h.Export)
	r.POST("/me/delete", h.Delete)
	r.GET("/me/deletion", h.Status)
}
