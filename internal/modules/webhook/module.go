package webhook

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "webhook" }

// Register 注册 Webhook 管理与投递记录；投递器随模块启动。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	stop := StartWorker(d.DB, d.Log)
	if d.OnClose != nil {
		d.OnClose(stop)
	}
	h := NewHandler(NewService(d.DB))
	r.GET("/webhooks", core.Perm("webhook:manage"), h.List)
	r.POST("/webhooks", core.Perm("webhook:manage"), h.Create)
	r.PUT("/webhooks/:id", core.Perm("webhook:manage"), h.Update)
	r.DELETE("/webhooks/:id", core.Perm("webhook:manage"), h.Delete)
	r.GET("/webhooks/:id/deliveries", core.Perm("webhook:manage"), h.Deliveries)
}
