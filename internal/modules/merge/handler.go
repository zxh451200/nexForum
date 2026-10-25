package merge

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// Handler 是 HTTP 层，只做参数解析、超管校验与响应。
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func paramID(c *gin.Context) (idgen.ID, bool) {
	id, err := idgen.Parse(c.Param("id"))
	if err != nil || id == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return 0, false
	}
	return id, true
}

// superOnly 合并是跨作者、不可逆的管理动作，只允许超级管理员执行。
func superOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		cl := auth.ClaimsFrom(c)
		if cl == nil {
			response.Fail(c, response.Unauthorized("error.unauthorized"))
			return
		}
		if !cl.Super {
			response.Fail(c, response.Forbidden("error.forbidden").WithMsg("仅超级管理员可以合并主题"))
			return
		}
		c.Next()
	}
}

// Merge POST /topics/:id/merge，请求体 {"targetId":"..."}。
func (h *Handler) Merge(c *gin.Context) {
	sourceID, ok := paramID(c)
	if !ok {
		return
	}
	var f MergeForm
	if !response.BindJSON(c, &f) {
		return
	}
	if f.TargetID == 0 {
		response.Fail(c, badReq("请选择目标主题"))
		return
	}
	out, err := h.svc.Merge(c.Request.Context(), sourceID, f.TargetID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, out)
}
