package follow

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

// Add PUT /follows
func (h *Handler) Add(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	var f Form
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Add(c.Request.Context(), me, f)
	respond(c, v, err)
}

// Remove DELETE /follows?targetType=&targetId=
func (h *Handler) Remove(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	v, err := h.svc.Remove(c.Request.Context(), me, c.Query("targetType"), c.Query("targetId"))
	respond(c, v, err)
}

// Mine GET /follows/mine?targetType=
func (h *Handler) Mine(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	v, err := h.svc.Mine(c.Request.Context(), me, c.Query("targetType"))
	respond(c, v, err)
}

// Feed GET /follows/feed?page=&pageSize=
func (h *Handler) Feed(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	page, size := response.ParsePage(c)
	list, total, err := h.svc.Feed(c.Request.Context(), me, page, size)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, page, size)
}
