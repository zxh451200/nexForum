package sanction

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	logmod "nexforum--git/modules/log"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "sanction" }

// audit 在请求时再取 Default()（业务模块 init 早于内置 log 模块）；模块被停用时直接放行。
func audit(typ string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if s := logmod.Default(); s != nil {
			s.Middleware("sanction", typ)(c)
			return
		}
		c.Next()
	}
}

// Register 注册用户警告 / 禁言 / 封禁路由，全部复用 report:edit 权限码。
// 建表由 migrations/business/<引擎>/044_user_profile_sanction.sql 在启动时执行。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB, d.Log), d)

	// 警告：本人可看自己的，管理员可看任意用户。
	r.GET("/users/:id/warnings", h.ListWarnings)
	r.POST("/users/:id/warnings", core.Perm(permEdit), audit("warn"), h.AddWarning)

	// 处置：列表/创建/撤销都要求 report:edit。
	r.GET("/users/:id/sanctions", core.Perm(permEdit), h.ListSanctions)
	r.POST("/users/:id/sanctions", core.Perm(permEdit), audit("sanction"), h.AddSanction)
	r.DELETE("/users/:id/sanctions/:sid", core.Perm(permEdit), audit("revoke_sanction"), h.RevokeSanction)

	// 过期禁言自动恢复：进程内 ticker，服务停止时通过 OnClose 回收。
	stop := StartExpiryWorker(d)
	if d.OnClose != nil {
		d.OnClose(stop)
	}
}
