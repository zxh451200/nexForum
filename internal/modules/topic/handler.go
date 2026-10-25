package topic

import (
	"strings"

	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// Handler 是 HTTP 层，只做参数解析和响应。
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func paramID(c *gin.Context) (idgen.ID, bool) {
	id, err := idgen.Parse(c.Param("id"))
	if err != nil || id == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return 0, false
	}
	return id, true
}

func respond(c *gin.Context, data any, err error) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// List GET /topics
func (h *Handler) List(c *gin.Context) {
	page, size := response.ParsePage(c)
	filters := map[string]any{}
	if v := c.Query("categoryId"); v != "" {
		id, err := idgen.Parse(v)
		if err != nil {
			response.Fail(c, response.BadRequest("error.bad_request"))
			return
		}
		filters["category_id"] = int64(id)
	}
	if v := c.Query("authorId"); v != "" {
		id, err := idgen.Parse(v)
		if err != nil {
			response.Fail(c, response.BadRequest("error.bad_request"))
			return
		}
		filters["author_id"] = int64(id)
	}
	switch c.Query("isPinned") {
	case "1", "true":
		filters["is_pinned"] = true
	case "0", "false":
		filters["is_pinned"] = false
	}
	switch c.Query("isLocked") {
	case "1", "true":
		filters["is_locked"] = true
	case "0", "false":
		filters["is_locked"] = false
	}
	if v := c.Query("status"); v != "" {
		switch v {
		case "draft", "published", "hidden", "deleted":
			filters["status"] = v
		default:
			response.Fail(c, response.BadRequest("error.bad_request"))
			return
		}
	}
	q := ListQuery{Keyword: strings.TrimSpace(c.Query("keyword")), Filters: filters, Order: c.Query("order"), Page: page, PageSize: size}
	list, total, err := h.svc.List(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, page, size)
}

// Get GET /topics/:id
func (h *Handler) Get(c *gin.Context) {
	if id, ok := paramID(c); ok {
		v, err := h.svc.Get(c.Request.Context(), id)
		respond(c, v, err)
	}
}

func (h *Handler) save(c *gin.Context, id idgen.ID) {
	var f Form
	if !response.BindJSON(c, &f) {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.SaveActor(c.Request.Context(), id, f, cl.UserID, cl.Super)
	respond(c, v, err)
}

// Create POST /topics
func (h *Handler) Create(c *gin.Context) { h.save(c, 0) }

// Update PUT /topics/:id
func (h *Handler) Update(c *gin.Context) {
	if id, ok := paramID(c); ok {
		h.save(c, id)
	}
}

// Delete DELETE /topics/:id
func (h *Handler) Delete(c *gin.Context) {
	if id, ok := paramID(c); ok {
		cl := auth.ClaimsFrom(c)
		if cl == nil {
			response.Fail(c, response.Unauthorized("error.unauthorized"))
			return
		}
		respond(c, nil, h.svc.DeleteActor(c.Request.Context(), []idgen.ID{id}, cl.UserID, cl.Super))
	}
}

// Accept POST /topics/:id/accept —— 采纳最佳答案。
func (h *Handler) Accept(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var f AcceptForm
	if !response.BindJSON(c, &f) {
		return
	}
	if f.ReplyID == 0 {
		response.Fail(c, response.BadRequest("error.bad_request").WithMsg("replyId 不能为空"))
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.AcceptAnswer(c.Request.Context(), id, f.ReplyID, cl.UserID, cl.Super)
	respond(c, v, err)
}

// Unaccept DELETE /topics/:id/accept —— 取消最佳答案。
func (h *Handler) Unaccept(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.ClearAcceptedAnswer(c.Request.Context(), id, cl.UserID, cl.Super)
	respond(c, v, err)
}

func parseIDs(list []string) ([]idgen.ID, bool) {
	var ids []idgen.ID
	for _, s := range list {
		if s = strings.TrimSpace(s); s == "" {
			continue
		}
		id, err := idgen.Parse(s)
		if err != nil {
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

// DeleteBatch DELETE /topics?ids=1,2,3
func (h *Handler) DeleteBatch(c *gin.Context) {
	ids, ok := parseIDs(strings.Split(c.Query("ids"), ","))
	if !ok || len(ids) == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	respond(c, nil, h.svc.DeleteActor(c.Request.Context(), ids, cl.UserID, cl.Super))
}
