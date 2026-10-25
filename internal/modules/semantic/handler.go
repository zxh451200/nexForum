package semantic

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/internal/platform/embedding"
	"nexforum--git/pkg/idgen"
)

// Handler 是语义检索的 HTTP 层，只做参数解析与错误映射。
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func paramID(c *gin.Context) (idgen.ID, bool) {
	id, err := idgen.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil || id == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return 0, false
	}
	return id, true
}

// IndexTopic PUT /semantic/topics/:id：作者或超管立即索引。
func (h *Handler) IndexTopic(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	res, err := h.svc.IndexTopic(c.Request.Context(), id, cl.UserID, cl.Super)
	if err != nil {
		failIndex(c, err)
		return
	}
	response.OK(c, res)
}

// Reindex POST /semantic/reindex：超管触发，最近 500 条公开主题入队。
func (h *Handler) Reindex(c *gin.Context) {
	n, err := h.svc.Reindex(c.Request.Context(), reindexLimit)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"queued": n})
}

// Search GET /search/semantic 与 /public/search/semantic。
func (h *Handler) Search(c *gin.Context) {
	limit := defaultLimit
	if v := strings.TrimSpace(c.Query("limit")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			response.Fail(c, response.BadRequest("error.bad_request").WithMsg("limit 必须是整数"))
			return
		}
		limit = normalizeLimit(n, defaultLimit, maxLimit)
	}
	list, total, err := h.svc.Search(c.Request.Context(), c.Query("q"), limit)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, 1, limit)
}

// failIndex 把 embedding 的分类错误映射为稳定状态码；数据库等内部错误走通用 500。
func failIndex(c *gin.Context, err error) {
	switch {
	case errors.Is(err, embedding.ErrDisabled):
		response.Fail(c, response.New(503, "ai.disabled").WithMsg("语义检索未启用或未配置").Wrap(err))
	case errors.Is(err, embedding.ErrTimeout), errors.Is(err, embedding.ErrUpstream), errors.Is(err, embedding.ErrBadInput):
		response.Fail(c, response.New(502, "ai.upstream").WithMsg("语义服务暂不可用，请稍后重试").Wrap(err))
	default:
		response.Fail(c, err)
	}
}
