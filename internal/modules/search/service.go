package search

import (
	"context"
	"sort"
	"strings"

	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/internal/modules/category"
	"nexforum--git/internal/modules/reply"
	"nexforum--git/internal/modules/topic"
	wikiPkg "nexforum--git/internal/modules/wiki"
	"nexforum--git/pkg/idgen"
)

const (
	maxPageSize = 50
	maxSnippet  = 120
)

// Service 是搜索业务层；使用 topic/reply 的模型查询，租户隔离由 TenantModel 自动追加。
type Service struct{ db *gorm.DB }

// pubCatsFor 返回公开分类的子查询（供 wiki 等分支复用）。
func pubCatsFor(ctx context.Context, db *gorm.DB) *gorm.DB {
	return db.WithContext(ctx).Model(&category.Category{}).Select("id").Where("is_public = ?", true)
}

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func ids64(ids []idgen.ID) []int64 {
	out := make([]int64, len(ids))
	for i, v := range ids {
		out[i] = int64(v)
	}
	return out
}

// titleMap 批量取主题标题（用于给回复结果补标题）。
func (s *Service) titleMap(ctx context.Context, topicIDs []idgen.ID) (map[idgen.ID]string, error) {
	out := make(map[idgen.ID]string, len(topicIDs))
	if len(topicIDs) == 0 {
		return out, nil
	}
	var rows []topic.Topic
	if err := s.db.WithContext(ctx).Model(&topic.Topic{}).
		Select("id, title").Where("id IN ?", ids64(topicIDs)).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ID] = r.Title
	}
	return out, nil
}

// Search 执行搜索：主题与回复分别查询后合并，按创建时间倒序；总数为主子查询计数之和。
func (s *Service) Search(ctx context.Context, p Params) ([]Result, int64, error) {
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
	terms := splitTerms(q, 5)
	if len(terms) == 0 {
		terms = []string{q}
	}
	wantTopics := p.Type == "" || p.Type == "topics"
	wantReplies := p.Type == "" || p.Type == "replies"
	// Wiki 无内容语言字段：显式按语言筛选时不参与，避免误导。
	wantWiki := (p.Type == "" || p.Type == "wiki") && p.Lang == ""

	var (
		results []Result
		total   int64
	)

	if wantTopics {
		pubCats := s.db.WithContext(ctx).Model(&category.Category{}).Select("id").Where("is_public = ?", true)
		tq := s.db.WithContext(ctx).Model(&topic.Topic{}).
			Where("status = ?", "published").
			Where("organization_id = 0").
			Where("category_id IN (?)", pubCats)
		if clause, args := likeAny([]string{"title", "content"}, terms); clause != "" {
			tq = tq.Where("("+clause+")", args...)
		}
		if p.Lang != "" {
			tq = tq.Where("content_lang = ?", p.Lang)
		}
		if p.CategoryID != 0 {
			tq = tq.Where("category_id = ?", int64(p.CategoryID))
		}
		if p.AuthorID != 0 {
			tq = tq.Where("author_id = ?", int64(p.AuthorID))
		}
		var count int64
		if err := tq.Session(&gorm.Session{}).Count(&count).Error; err != nil {
			return nil, 0, err
		}
		total += count
		var rows []topic.Topic
		if err := tq.Order("id DESC").Limit(p.Page * p.PageSize).Find(&rows).Error; err != nil {
			return nil, 0, err
		}
		for _, r := range rows {
			results = append(results, Result{
				Type:      "topic",
				ID:        r.ID,
				TopicID:   r.ID,
				Title:     r.Title,
				Snippet:   snippet(r.Content, maxSnippet),
				AuthorID:  r.AuthorID,
				CreatedAt: r.CreatedAt,
			})
		}
	}

	if wantReplies {
		pubTopics := s.db.WithContext(ctx).Model(&topic.Topic{}).Select("id").
			Where("status = ?", "published").
			Where("organization_id = 0").
			Where("category_id IN (?)", pubCatsFor(ctx, s.db))
		if p.CategoryID != 0 {
			pubTopics = pubTopics.Where("category_id = ?", int64(p.CategoryID))
		}
		rq := s.db.WithContext(ctx).Model(&reply.Reply{}).
			Where("status = ?", "published").
			Where("topic_id IN (?)", pubTopics)
		if clause, args := likeAny([]string{"content"}, terms); clause != "" {
			rq = rq.Where("("+clause+")", args...)
		}
		if p.Lang != "" {
			rq = rq.Where("content_lang = ?", p.Lang)
		}
		if p.AuthorID != 0 {
			rq = rq.Where("author_id = ?", int64(p.AuthorID))
		}
		var count int64
		if err := rq.Session(&gorm.Session{}).Count(&count).Error; err != nil {
			return nil, 0, err
		}
		total += count
		var rows []reply.Reply
		if err := rq.Order("id DESC").Limit(p.Page * p.PageSize).Find(&rows).Error; err != nil {
			return nil, 0, err
		}
		ids := make([]idgen.ID, 0, len(rows))
		for _, r := range rows {
			ids = append(ids, r.TopicID)
		}
		titles, err := s.titleMap(ctx, ids)
		if err != nil {
			return nil, 0, err
		}
		for _, r := range rows {
			results = append(results, Result{
				Type:      "reply",
				ID:        r.ID,
				TopicID:   r.TopicID,
				Title:     titles[r.TopicID],
				Snippet:   snippet(r.Content, maxSnippet),
				AuthorID:  r.AuthorID,
				CreatedAt: r.CreatedAt,
			})
		}
	}

	if wantWiki {
		wq := s.db.WithContext(ctx).Model(&wikiPkg.Wiki{}).
			Where("status = ?", "published").
			Where("(category_id = 0 OR category_id IN (?))", pubCatsFor(ctx, s.db))
		if clause, args := likeAny([]string{"title", "content"}, terms); clause != "" {
			wq = wq.Where("("+clause+")", args...)
		}
		var count int64
		if err := wq.Session(&gorm.Session{}).Count(&count).Error; err != nil {
			return nil, 0, err
		}
		total += count
		var rows []wikiPkg.Wiki
		if err := wq.Order("id DESC").Limit(p.Page * p.PageSize).Find(&rows).Error; err != nil {
			return nil, 0, err
		}
		for _, r := range rows {
			results = append(results, Result{
				Type:      "wiki",
				ID:        r.ID,
				TopicID:   r.ID,
				Title:     r.Title,
				Slug:      r.Slug,
				Snippet:   snippet(r.Content, maxSnippet),
				CreatedAt: r.CreatedAt,
			})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].CreatedAt.Equal(results[j].CreatedAt) {
			return results[i].ID > results[j].ID
		}
		return results[i].CreatedAt.After(results[j].CreatedAt)
	})
	start := (p.Page - 1) * p.PageSize
	if start >= len(results) {
		return []Result{}, total, nil
	}
	end := start + p.PageSize
	if end > len(results) {
		end = len(results)
	}
	return results[start:end], total, nil
}
