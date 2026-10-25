package topic

import (
	"context"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/internal/modules/category"
	"nexforum--git/pkg/idgen"
)

// publicBase 是游客可见的主题集合：已发布，且所属分类为公开分类。
func (s *Service) publicBase(ctx context.Context) *gorm.DB {
	cats := s.db.WithContext(ctx).Model(&category.Category{}).Select("id").Where("is_public = ?", true)
	return s.db.WithContext(ctx).Model(&Topic{}).
		Where("status = ?", "published").
		Where("organization_id = 0").
		Where("category_id IN (?)", cats)
}

// PublicList 是游客可用的主题列表（强制 published + 公开分类）。
func (s *Service) PublicList(ctx context.Context, q ListQuery) ([]View, int64, error) {
	base := s.publicBase(ctx)
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := likeArg(kw)
		base = base.Where("(title LIKE ? OR content LIKE ?)", like, like)
	}
	if v, ok := q.Filters["category_id"]; ok {
		base = base.Where("category_id = ?", v)
	}
	if v, ok := q.Filters["author_id"]; ok {
		base = base.Where("author_id = ?", v)
	}
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Topic
	if err := base.Order(orderClause(q.Order)).
		Offset((q.Page - 1) * q.PageSize).Limit(q.PageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]View, len(rows))
	for i := range rows {
		out[i] = toView(&rows[i])
	}
	return out, total, nil
}

// PublicGet 是游客可用的主题详情；非公开分类或未发布一律按不存在处理。
func (s *Service) PublicGet(ctx context.Context, id idgen.ID) (*View, error) {
	var m Topic
	err := s.publicBase(ctx).Where("id = ?", int64(id)).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.NotFound("error.not_found")
	}
	if err != nil {
		return nil, err
	}
	v := toView(&m)
	return &v, nil
}

// PublicList GET /public/topics?categoryId=&authorId=&keyword=&order=&page=&pageSize=
func (h *Handler) PublicList(c *gin.Context) {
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
	list, total, err := h.svc.PublicList(c.Request.Context(), ListQuery{
		Keyword:  strings.TrimSpace(c.Query("keyword")),
		Filters:  filters,
		Order:    c.Query("order"),
		Page:     page,
		PageSize: size,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, page, size)
}

// PublicGet GET /public/topics/:id
func (h *Handler) PublicGet(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	v, err := h.svc.PublicGet(c.Request.Context(), id)
	respond(c, v, err)
}
