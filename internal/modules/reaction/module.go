package reaction

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "reaction" }

// Register 注册点赞路由：写操作与登录态汇总要求登录，游客汇总走 d.Public。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	r.PUT("/reactions", h.Add)
	r.DELETE("/reactions", h.Remove)
	r.GET("/reactions/summary", h.Summary)
	d.Public.GET("/public/reactions/summary", h.PublicSummary)
}
