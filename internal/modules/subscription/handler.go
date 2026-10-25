package subscription

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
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

func claimsID(c *gin.Context) (idgen.ID, bool) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return 0, false
	}
	return cl.UserID, true
}

// Add PUT /subscriptions
func (h *Handler) Add(c *gin.Context) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	var f Form
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Add(c.Request.Context(), cl.UserID, f, cl.Super)
	respond(c, v, err)
}

// Remove DELETE /subscriptions?targetType=&targetId=
func (h *Handler) Remove(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	v, err := h.svc.Remove(c.Request.Context(), me, c.Query("targetType"), c.Query("targetId"))
	respond(c, v, err)
}

// Status GET /subscriptions/status?targetType=&targetId=
func (h *Handler) Status(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	v, err := h.svc.Status(c.Request.Context(), me, c.Query("targetType"), c.Query("targetId"))
	respond(c, v, err)
}

// Mine GET /subscriptions/mine?targetType=
func (h *Handler) Mine(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	v, err := h.svc.Mine(c.Request.Context(), me, c.Query("targetType"))
	respond(c, v, err)
}
