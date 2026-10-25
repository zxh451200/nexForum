package analytics

import (
	"strconv"

	"github.com/gin-gonic/gin"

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

// Overview GET /analytics/overview
func (h *Handler) Overview(c *gin.Context) {
	v, err := h.svc.Overview(c.Request.Context())
	respond(c, v, err)
}

// Trends GET /analytics/trends?days=14
func (h *Handler) Trends(c *gin.Context) {
	days, _ := strconv.Atoi(c.Query("days"))
	v, err := h.svc.Trends(c.Request.Context(), days)
	respond(c, v, err)
}

// Top GET /analytics/top?by=category|tag
func (h *Handler) Top(c *gin.Context) {
	switch c.Query("by") {
	case "tag", "tags":
		v, err := h.svc.TopTags(c.Request.Context())
		respond(c, v, err)
	default:
		v, err := h.svc.TopCategories(c.Request.Context())
		respond(c, v, err)
	}
}

// Moderation GET /analytics/moderation
func (h *Handler) Moderation(c *gin.Context) {
	v, err := h.svc.Moderation(c.Request.Context())
	respond(c, v, err)
}
