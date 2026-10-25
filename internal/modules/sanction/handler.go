package sanction

import (
	"strings"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// permEdit 复用举报模块的处置权限码，不新增权限点。
const permEdit = "report:edit"

type Handler struct {
	svc  *Service
	deps *core.Deps
}

func NewHandler(svc *Service, deps *core.Deps) *Handler { return &Handler{svc: svc, deps: deps} }

func respond(c *gin.Context, data any, err error) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func idParam(c *gin.Context, name string) (idgen.ID, bool) {
	id, err := idgen.Parse(strings.TrimSpace(c.Param(name)))
	if err != nil || id <= 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return 0, false
	}
	return id, true
}

// allowSelfOrPerm 允许本人访问，或持有 report:edit 的管理员访问。
// 权限每次请求从 Provider.Profile 读取（与 middleware.Perm 一致）。
func (h *Handler) allowSelfOrPerm(c *gin.Context, target idgen.ID) bool {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return false
	}
	if cl.UserID == target || cl.Super {
		return true
	}
	if cl.Principal == auth.PrincipalApp && auth.HasPerm(cl.Perms, permEdit) {
		return true
	}
	if h.deps == nil || h.deps.Auth == nil {
		response.Fail(c, response.Unavailable("auth.provider_missing"))
		return false
	}
	u, err := h.deps.Auth.Profile(c.Request.Context(), cl)
	if err != nil {
		response.Fail(c, err)
		return false
	}
	if !auth.HasPerm(u.Perms, permEdit) {
		response.Fail(c, response.Forbidden("error.forbidden"))
		return false
	}
	return true
}

func claimsID(c *gin.Context) (idgen.ID, bool) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return 0, false
	}
	return cl.UserID, true
}

// ListWarnings GET /users/:id/warnings
func (h *Handler) ListWarnings(c *gin.Context) {
	target, ok := idParam(c, "id")
	if !ok {
		return
	}
	if !h.allowSelfOrPerm(c, target) {
		return
	}
	v, err := h.svc.ListWarnings(c.Request.Context(), target)
	respond(c, v, err)
}

// AddWarning POST /users/:id/warnings
func (h *Handler) AddWarning(c *gin.Context) {
	target, ok := idParam(c, "id")
	if !ok {
		return
	}
	actor, ok := claimsID(c)
	if !ok {
		return
	}
	var f CreateWarningForm
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.AddWarning(c.Request.Context(), actor, target, f)
	respond(c, v, err)
}

// ListSanctions GET /users/:id/sanctions
func (h *Handler) ListSanctions(c *gin.Context) {
	target, ok := idParam(c, "id")
	if !ok {
		return
	}
	v, err := h.svc.ListSanctions(c.Request.Context(), target)
	respond(c, v, err)
}

// AddSanction POST /users/:id/sanctions
func (h *Handler) AddSanction(c *gin.Context) {
	target, ok := idParam(c, "id")
	if !ok {
		return
	}
	actor, ok := claimsID(c)
	if !ok {
		return
	}
	var f CreateSanctionForm
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.AddSanction(c.Request.Context(), actor, target, f)
	respond(c, v, err)
}

// RevokeSanction DELETE /users/:id/sanctions/:sid
func (h *Handler) RevokeSanction(c *gin.Context) {
	target, ok := idParam(c, "id")
	if !ok {
		return
	}
	sid, ok := idParam(c, "sid")
	if !ok {
		return
	}
	v, err := h.svc.RevokeSanction(c.Request.Context(), target, sid)
	respond(c, v, err)
}
