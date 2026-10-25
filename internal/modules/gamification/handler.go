package gamification

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Badges(c *gin.Context) {
	response.OK(c, h.svc.Badges())
}

func (h *Handler) UserBadges(c *gin.Context) {
	id, err := idgen.Parse(c.Param("id"))
	if err != nil || id == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return
	}
	list, err := h.svc.UserBadges(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, list)
}

func (h *Handler) Leaderboard(c *gin.Context) {
	list, err := h.svc.Leaderboard(c.Request.Context(), c.Query("metric"), c.Query("period"), parseLimit(c.Query("limit"), 20))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, list)
}
