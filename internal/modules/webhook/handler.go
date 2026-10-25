package webhook

import (
	"github.com/gin-gonic/gin"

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

func paramID(c *gin.Context) (int64, bool) {
	id, err := idgen.Parse(c.Param("id"))
	if err != nil || id == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return 0, false
	}
	return int64(id), true
}

// List GET /webhooks
func (h *Handler) List(c *gin.Context) {
	list, err := h.svc.List(c.Request.Context())
	respond(c, list, err)
}

// Create POST /webhooks
func (h *Handler) Create(c *gin.Context) {
	var f CreateForm
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Create(c.Request.Context(), f)
	respond(c, v, err)
}

// Update PUT /webhooks/:id
func (h *Handler) Update(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var f UpdateForm
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Update(c.Request.Context(), id, f)
	respond(c, v, err)
}

// Delete DELETE /webhooks/:id
func (h *Handler) Delete(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	respond(c, nil, h.svc.Delete(c.Request.Context(), id))
}

// Deliveries GET /webhooks/:id/deliveries
func (h *Handler) Deliveries(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	list, err := h.svc.Deliveries(c.Request.Context(), id)
	respond(c, list, err)
}
