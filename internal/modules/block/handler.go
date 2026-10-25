package block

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

func targetID(c *gin.Context) (idgen.ID, bool) {
	id, err := parseUserID(c.Param("userId"))
	if err != nil {
		response.Fail(c, err)
		return 0, false
	}
	return id, true
}

// Add PUT /blocks/:userId
func (h *Handler) Add(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	target, ok := targetID(c)
	if !ok {
		return
	}
	v, err := h.svc.Add(c.Request.Context(), me, target)
	respond(c, v, err)
}

// Remove DELETE /blocks/:userId
func (h *Handler) Remove(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	target, ok := targetID(c)
	if !ok {
		return
	}
	v, err := h.svc.Remove(c.Request.Context(), me, target)
	respond(c, v, err)
}

// Mine GET /blocks/mine
func (h *Handler) Mine(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	v, err := h.svc.Mine(c.Request.Context(), me)
	respond(c, v, err)
}

// Status GET /blocks/status/:userId
func (h *Handler) Status(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	target, ok := targetID(c)
	if !ok {
		return
	}
	v, err := h.svc.Status(c.Request.Context(), me, target)
	respond(c, v, err)
}
