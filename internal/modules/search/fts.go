package search

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/internal/modules/category"
	"nexforum--git/internal/modules/topic"
)

// SearchFTS 使用 PostgreSQL 全文检索（tsvector）按相关度返回主题。
// 非 PostgreSQL 部署返回 400；中文等无空格语言建议使用普通 /search。
func (s *Service) SearchFTS(ctx context.Context, p Params) ([]Result, int64, error) {
	if s.db.Dialector.Name() != "postgres" {
		return nil, 0, response.BadRequest("error.bad_request").WithMsg("当前数据库不支持全文检索，请使用普通搜索")
	}
	q := strings.TrimSpace(p.Query)
	if q == "" {
		return nil, 0, response.BadRequest("error.bad_request").WithMsg("请输入搜索关键字")
	}
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 10
	}
	if p.PageSize > maxPageSize {
		p.PageSize = maxPageSize
	}
	pubCats := s.db.WithContext(ctx).Model(&category.Category{}).Select("id").Where("is_public = ?", true)
	tq := s.db.WithContext(ctx).Model(&topic.Topic{}).
		Where("status = ?", "published").
		Where("organization_id = 0").
		Where("category_id IN (?)", pubCats).
		Where("search_vector @@ websearch_to_tsquery('simple', ?)", q)
	if p.Lang != "" {
		tq = tq.Where("content_lang = ?", p.Lang)
	}
	if p.CategoryID != 0 {
		tq = tq.Where("category_id = ?", int64(p.CategoryID))
	}
	if p.AuthorID != 0 {
		tq = tq.Where("author_id = ?", int64(p.AuthorID))
	}
	var total int64
	if err := tq.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []topic.Topic
	if err := tq.Order(gorm.Expr("ts_rank_cd(search_vector, websearch_to_tsquery('simple', ?)) DESC, id DESC", q)).
		Limit(p.Page * p.PageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]Result, 0, len(rows))
	for _, r := range rows {
		out = append(out, Result{
			Type:      "topic",
			ID:        r.ID,
			TopicID:   r.ID,
			Title:     r.Title,
			Snippet:   snippet(r.Content, maxSnippet),
			AuthorID:  r.AuthorID,
			CreatedAt: r.CreatedAt,
		})
	}
	return out, total, nil
}
