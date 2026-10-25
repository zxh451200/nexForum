package preference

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

// Get GET /preference
func (h *Handler) Get(c *gin.Context) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.Get(c.Request.Context(), cl.UserID)
	respond(c, v, err)
}

// Update PUT /preference
func (h *Handler) Update(c *gin.Context) {
	var f UpdateForm
	if !response.BindJSON(c, &f) {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.Update(c.Request.Context(), cl.UserID, f)
	respond(c, v, err)
}
