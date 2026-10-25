package dm

import (
	"strconv"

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

func convID(c *gin.Context) (idgen.ID, bool) {
	id, err := idgen.Parse(c.Param("id"))
	if err != nil || id == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return 0, false
	}
	return id, true
}

// Create POST /dm/conversations
func (h *Handler) Create(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	var f CreateForm
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Create(c.Request.Context(), me, f)
	respond(c, v, err)
}

// List GET /dm/conversations
func (h *Handler) List(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	v, err := h.svc.List(c.Request.Context(), me)
	respond(c, v, err)
}

// Messages GET /dm/conversations/:id/messages?before=&limit=
func (h *Handler) Messages(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	cid, ok := convID(c)
	if !ok {
		return
	}
	var before idgen.ID
	if v := c.Query("before"); v != "" {
		if id, err := idgen.Parse(v); err == nil {
			before = id
		}
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	list, err := h.svc.Messages(c.Request.Context(), me, cid, before, limit)
	respond(c, list, err)
}

// Send POST /dm/conversations/:id/messages
func (h *Handler) Send(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	cid, ok := convID(c)
	if !ok {
		return
	}
	var f SendForm
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Send(c.Request.Context(), me, cid, f.Content)
	respond(c, v, err)
}

// Read POST /dm/conversations/:id/read
func (h *Handler) Read(c *gin.Context) {
	me, ok := claimsID(c)
	if !ok {
		return
	}
	cid, ok := convID(c)
	if !ok {
		return
	}
	respond(c, nil, h.svc.MarkRead(c.Request.Context(), me, cid))
}
