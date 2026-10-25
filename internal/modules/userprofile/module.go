package userprofile

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "userprofile" }

// Register 注册公开主页与个人资料维护路由。
// 建表由 migrations/business/<引擎>/044_user_profile_sanction.sql 在启动时执行。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	// 匿名可读的公开主页；只返回白名单字段（无 email / phone）。
	d.Public.GET("/public/users/:id", h.GetPublic)
	// 登录用户维护自己的资料。
	r.PUT("/profile/public", h.UpdateMine)
}
