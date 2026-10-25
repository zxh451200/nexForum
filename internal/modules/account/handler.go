package account

import (
	"fmt"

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

// Export GET /me/export
func (h *Handler) Export(c *gin.Context) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	data, err := h.svc.Export(c.Request.Context(), cl.UserID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="nexforum-export-%s.json"`, cl.UserID.String()))
	response.OK(c, data)
}

// Delete POST /me/delete，请求体 {"confirm":"DELETE"}
func (h *Handler) Delete(c *gin.Context) {
	var body struct {
		Confirm string `json:"confirm" binding:"required"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	if err := validateConfirm(body.Confirm); err != nil {
		response.Fail(c, err)
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	res, err := h.svc.DeleteSelf(c.Request.Context(), cl.UserID)
	respond(c, res, err)
}

// Status GET /me/deletion
func (h *Handler) Status(c *gin.Context) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	st, err := h.svc.Status(c.Request.Context(), cl.UserID)
	respond(c, st, err)
}
