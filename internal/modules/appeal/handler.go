package appeal

import (
	"strings"

	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// Handler 只做参数解析与响应，业务规则在 Service。
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func respond(c *gin.Context, data any, err error) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func paramID(c *gin.Context) (idgen.ID, bool) {
	id, err := idgen.Parse(c.Param("id"))
	if err != nil || id == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return 0, false
	}
	return id, true
}

func claimsID(c *gin.Context) (idgen.ID, bool) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return 0, false
	}
	return cl.UserID, true
}

// Submit POST /reports/:id/appeal，请求体 {"reason":"..."}
func (h *Handler) Submit(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	userID, ok := claimsID(c)
	if !ok {
		return
	}
	var f Form
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Submit(c.Request.Context(), id, userID, f.Reason)
	respond(c, v, err)
}

// Candidates GET /report-appeals/candidates
func (h *Handler) Candidates(c *gin.Context) {
	userID, ok := claimsID(c)
	if !ok {
		return
	}
	list, err := h.svc.Candidates(c.Request.Context(), userID)
	respond(c, list, err)
}

// Mine GET /report-appeals/mine?page=&pageSize=
func (h *Handler) Mine(c *gin.Context) {
	userID, ok := claimsID(c)
	if !ok {
		return
	}
	page, size := response.ParsePage(c)
	list, total, err := h.svc.Mine(c.Request.Context(), userID, page, size)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, page, size)
}

// List GET /report-appeals?status=&page=&pageSize=（管理员，report:edit）
func (h *Handler) List(c *gin.Context) {
	page, size := response.ParsePage(c)
	list, total, err := h.svc.List(c.Request.Context(), strings.TrimSpace(c.Query("status")), page, size)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, page, size)
}

// Decide POST /report-appeals/:id/decide，请求体 {"decision":"accept|reject","resolution":"..."}
func (h *Handler) Decide(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	actor, ok := claimsID(c)
	if !ok {
		return
	}
	var f DecisionForm
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Decide(c.Request.Context(), id, f.Decision, f.Resolution, actor)
	respond(c, v, err)
}
