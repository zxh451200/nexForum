package trust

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

func paramUserID(c *gin.Context) (idgen.ID, bool) {
	id, err := idgen.Parse(c.Param("id"))
	if err != nil || id == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return 0, false
	}
	return id, true
}

// Get GET /users/:id/trust
func (h *Handler) Get(c *gin.Context) {
	uid, ok := paramUserID(c)
	if !ok {
		return
	}
	v, err := h.svc.Get(c.Request.Context(), uid)
	respond(c, v, err)
}

// Recompute POST /users/:id/trust/recompute（本人或超管）
func (h *Handler) Recompute(c *gin.Context) {
	uid, ok := paramUserID(c)
	if !ok {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.Recompute(c.Request.Context(), uid, cl.UserID, cl.Super)
	respond(c, v, err)
}

// Set PUT /users/:id/trust（trust:set 权限）
func (h *Handler) Set(c *gin.Context) {
	uid, ok := paramUserID(c)
	if !ok {
		return
	}
	var f SetForm
	if !response.BindJSON(c, &f) {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.SetLevel(c.Request.Context(), uid, f.Level, f.Reason, cl.UserID)
	respond(c, v, err)
}

// History GET /users/:id/trust/history（本人或超管）
func (h *Handler) History(c *gin.Context) {
	uid, ok := paramUserID(c)
	if !ok {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	if !cl.Super && cl.UserID != uid {
		response.Fail(c, response.Forbidden("error.forbidden").WithMsg("只能查看自己的信任等级历史"))
		return
	}
	list, err := h.svc.History(c.Request.Context(), uid, 20)
	respond(c, list, err)
}
