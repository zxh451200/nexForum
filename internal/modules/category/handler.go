package category

import (
	"strings"

	"github.com/gin-gonic/gin"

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

// List GET /categories
func (h *Handler) List(c *gin.Context) {
	page, size := response.ParsePage(c)
	filters := map[string]any{}
	if v := c.Query("parentId"); v != "" {
		id, err := idgen.Parse(v)
		if err != nil {
			response.Fail(c, response.BadRequest("error.bad_request"))
			return
		}
		filters["parent_id"] = int64(id)
	}
	switch c.Query("isPublic") {
	case "1", "true":
		filters["is_public"] = true
	case "0", "false":
		filters["is_public"] = false
	}
	q := ListQuery{Keyword: strings.TrimSpace(c.Query("keyword")), Filters: filters, Page: page, PageSize: size}
	list, total, err := h.svc.List(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, page, size)
}

// Get GET /categories/:id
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
	v, err := h.svc.Save(c.Request.Context(), id, f)
	respond(c, v, err)
}

// Create POST /categories
func (h *Handler) Create(c *gin.Context) { h.save(c, 0) }

// Update PUT /categories/:id
func (h *Handler) Update(c *gin.Context) {
	if id, ok := paramID(c); ok {
		h.save(c, id)
	}
}

// Delete DELETE /categories/:id
func (h *Handler) Delete(c *gin.Context) {
	if id, ok := paramID(c); ok {
		respond(c, nil, h.svc.Delete(c.Request.Context(), []idgen.ID{id}))
	}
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

// DeleteBatch DELETE /categories?ids=1,2,3
func (h *Handler) DeleteBatch(c *gin.Context) {
	ids, ok := parseIDs(strings.Split(c.Query("ids"), ","))
	if !ok || len(ids) == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return
	}
	respond(c, nil, h.svc.Delete(c.Request.Context(), ids))
}

// Permissions GET /categories/:id/permissions，返回该分类的角色权限矩阵。
func (h *Handler) Permissions(c *gin.Context) {
	if id, ok := paramID(c); ok {
		items, err := h.svc.Permissions(c.Request.Context(), id)
		respond(c, items, err)
	}
}

// SavePermissions PUT /categories/:id/permissions，请求体 {"items":[...]} 整组替换。
func (h *Handler) SavePermissions(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var f PermissionForm
	if !response.BindJSON(c, &f) {
		return
	}
	items, err := h.svc.SavePermissions(c.Request.Context(), id, f)
	respond(c, items, err)
}

// Tree GET /category/tree，返回当前租户的嵌套分类树。
func (h *Handler) Tree(c *gin.Context) {
	nodes, err := h.svc.Tree(c.Request.Context())
	respond(c, nodes, err)
}

// Sort PUT /categories/sort，请求体 {"ids": [...]} 是整组的新顺序。
func (h *Handler) Sort(c *gin.Context) {
	var body struct {
		IDs []string `json:"ids" binding:"required"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	ids, ok := parseIDs(body.IDs)
	if !ok {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return
	}
	respond(c, nil, h.svc.Sort(c.Request.Context(), ids))
}
