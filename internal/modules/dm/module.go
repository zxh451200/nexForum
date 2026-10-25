package dm

import (
	"time"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/core/middleware"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "dm" }

// Register 注册私信路由（登录即可；发送限流）。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	sendLimit := middleware.RateLimit(d.Cache, d.Log, "dm:send", middleware.ByUser(), 60, time.Minute)
	r.POST("/dm/conversations", h.Create)
	r.GET("/dm/conversations", h.List)
	r.GET("/dm/conversations/:id/messages", h.Messages)
	r.POST("/dm/conversations/:id/messages", sendLimit, h.Send)
	r.POST("/dm/conversations/:id/read", h.Read)
}
