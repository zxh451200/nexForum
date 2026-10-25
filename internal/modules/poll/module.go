package poll

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "poll" }

// Register 注册投票路由：登录态结果要求登录，游客结果走 d.Public；不新增权限码。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	r.POST("/topics/:id/poll", h.Create)
	r.GET("/topics/:id/poll", h.Get)
	d.Public.GET("/public/topics/:id/poll", h.PublicGet)
	r.POST("/polls/:id/vote", h.Vote)
	r.DELETE("/polls/:id/vote", h.Unvote)
}
