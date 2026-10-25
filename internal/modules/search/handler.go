package search

import (
	"strings"

	"github.com/gin-gonic/gin"

	"nexforum--git/core/response"
	"nexforum--git/internal/modules/internal/langtag"
	"nexforum--git/pkg/idgen"
)

// Handler 是搜索的 HTTP 层。
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func parseIDParam(c *gin.Context, name string) (idgen.ID, bool, bool) {
	v := strings.TrimSpace(c.Query(name))
	if v == "" {
		return 0, false, true
	}
	id, err := idgen.Parse(v)
	if err != nil {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return 0, false, false
	}
	return id, true, true
}

// Search GET /search?q=&type=topics|replies&categoryId=&authorId=&page=&pageSize=
func (h *Handler) Search(c *gin.Context) {
	catID, _, ok := parseIDParam(c, "categoryId")
	if !ok {
		return
	}
	authorID, _, ok := parseIDParam(c, "authorId")
	if !ok {
		return
	}
	page, size := response.ParsePage(c)
	lang, err := langtag.Normalize(c.Query("lang"))
	if err != nil {
		response.Fail(c, response.BadRequest("error.bad_request").WithMsg("lang 必须是 BCP 47 语言标签"))
		return
	}
	list, total, err := h.svc.Search(c.Request.Context(), Params{
		Query:      strings.TrimSpace(c.Query("q")),
		Type:       normalizeType(c.Query("type")),
		Lang:       lang,
		CategoryID: catID,
		AuthorID:   authorID,
		Page:       page,
		PageSize:   size,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, page, size)
}

// FTS 全文检索（PostgreSQL only）
func (h *Handler) FTS(c *gin.Context) {
	catID, _, ok := parseIDParam(c, "categoryId")
	if !ok {
		return
	}
	authorID, _, ok := parseIDParam(c, "authorId")
	if !ok {
		return
	}
	page, size := response.ParsePage(c)
	lang, err := langtag.Normalize(c.Query("lang"))
	if err != nil {
		response.Fail(c, response.BadRequest("error.bad_request").WithMsg("lang 必须是 BCP 47 语言标签"))
		return
	}
	list, total, err := h.svc.SearchFTS(c.Request.Context(), Params{
		Query:      strings.TrimSpace(c.Query("q")),
		Type:       "topics",
		Lang:       lang,
		CategoryID: catID,
		AuthorID:   authorID,
		Page:       page,
		PageSize:   size,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, page, size)
}
