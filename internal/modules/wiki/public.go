package wiki

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/internal/modules/category"
	"nexforum--git/pkg/idgen"
)

// publicBase 是游客可见的 Wiki 集合：已发布，且未挂分类或分类公开。
func (s *Service) publicBase(ctx context.Context) *gorm.DB {
	cats := s.db.WithContext(ctx).Model(&category.Category{}).Select("id").Where("is_public = ?", true)
	return s.db.WithContext(ctx).Model(&Wiki{}).
		Where("status = ?", "published").
		Where("(category_id = 0 OR category_id IN (?))", cats)
}

// PublicList 游客列表；categoryId 可选。
func (s *Service) PublicList(ctx context.Context, categoryID idgen.ID, page, size int) ([]View, int64, error) {
	base := s.publicBase(ctx)
	if categoryID != 0 {
		base = base.Where("category_id = ?", int64(categoryID))
	}
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Wiki
	if err := base.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]View, len(rows))
	for i := range rows {
		out[i] = toView(&rows[i])
	}
	return out, total, nil
}

// PublicGetBySlug 游客按 slug 读取；不可见一律 404。
func (s *Service) PublicGetBySlug(ctx context.Context, slug string) (*View, error) {
	slug = normalizeSlug(slug)
	if err := validateSlug(slug); err != nil {
		return nil, response.NotFound("error.not_found")
	}
	var m Wiki
	err := s.publicBase(ctx).Where("slug = ?", slug).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.NotFound("error.not_found")
	}
	if err != nil {
		return nil, err
	}
	v := toView(&m)
	return &v, nil
}

// PublicList GET /public/wiki?categoryId=&page=&pageSize=
func (h *Handler) PublicList(c *gin.Context) {
	page, size := response.ParsePage(c)
	var catID idgen.ID
	if v := c.Query("categoryId"); v != "" {
		id, err := idgen.Parse(v)
		if err != nil {
			response.Fail(c, response.BadRequest("error.bad_request"))
			return
		}
		catID = id
	}
	list, total, err := h.svc.PublicList(c.Request.Context(), catID, page, size)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, page, size)
}

// PublicGetBySlug GET /public/wiki/:slug
func (h *Handler) PublicGetBySlug(c *gin.Context) {
	v, err := h.svc.PublicGetBySlug(c.Request.Context(), c.Param("slug"))
	respond(c, v, err)
}
