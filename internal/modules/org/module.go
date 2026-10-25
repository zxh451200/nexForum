package org

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "org" }

// Register 注册组织与成员路由（登录即可；角色校验在业务层）。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	r.POST("/orgs", h.Create)
	r.GET("/orgs", h.Mine)
	r.GET("/orgs/:id", h.Get)
	r.PUT("/orgs/:id", h.Update)
	r.DELETE("/orgs/:id", h.Delete)
	r.GET("/orgs/:id/members", h.Members)
	r.POST("/orgs/:id/members", h.AddMember)
	r.DELETE("/orgs/:id/members/:userId", h.RemoveMember)
}
