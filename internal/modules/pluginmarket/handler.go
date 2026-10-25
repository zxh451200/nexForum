package pluginmarket

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func super(c *gin.Context) *auth.Claims {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return nil
	}
	if !cl.Super {
		response.Fail(c, response.Forbidden("error.forbidden").WithMsg("只有超级管理员可以管理插件市场"))
		return nil
	}
	return cl
}

func (h *Handler) Catalog(c *gin.Context) {
	if super(c) == nil {
		return
	}
	v, err := h.svc.Catalog(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, v)
}

// Download 只下载并校验插件包，不解压、不执行；安装仍需走 CLI 并重新编译。
func (h *Handler) Download(c *gin.Context) {
	cl := super(c)
	if cl == nil {
		return
	}
	var body struct {
		ID      string `json:"id" binding:"required,max=48"`
		Version string `json:"version" binding:"max=32"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	v, err := h.svc.Download(c.Request.Context(), fmt.Sprint(cl.UserID), body.ID, body.Version)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, v)
}
