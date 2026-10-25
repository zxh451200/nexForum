package userprofile

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func respond(c *gin.Context, data any, err error) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// GetPublic GET /public/users/:id（匿名）
func (h *Handler) GetPublic(c *gin.Context) {
	id, err := parseUserID(c.Param("id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	v, err := h.svc.Public(c.Request.Context(), id)
	respond(c, v, err)
}

// UpdateMine PUT /profile/public（登录，只能改自己的资料）
func (h *Handler) UpdateMine(c *gin.Context) {
	var f UpdateForm
	if !response.BindJSON(c, &f) {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.UpdateMine(c.Request.Context(), cl.UserID, f)
	respond(c, v, err)
}
