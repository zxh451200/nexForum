package reaction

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

// Add PUT /reactions
func (h *Handler) Add(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	var f ToggleForm
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Add(c.Request.Context(), me, f)
	respond(c, v, err)
}

// Remove DELETE /reactions?targetType=&targetId=&kind=
func (h *Handler) Remove(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	v, err := h.svc.Remove(c.Request.Context(), me,
		c.Query("targetType"), c.Query("targetId"), c.Query("kind"))
	respond(c, v, err)
}

// Summary GET /reactions/summary?targetType=&targetId=
func (h *Handler) Summary(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	v, err := h.svc.Summary(c.Request.Context(), me, c.Query("targetType"), c.Query("targetId"))
	respond(c, v, err)
}

// PublicSummary GET /public/reactions/summary?targetType=&targetId=
func (h *Handler) PublicSummary(c *gin.Context) {
	v, err := h.svc.PublicSummary(c.Request.Context(), c.Query("targetType"), c.Query("targetId"))
	respond(c, v, err)
}
