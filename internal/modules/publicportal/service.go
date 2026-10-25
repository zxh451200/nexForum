package publicportal

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"nexforum--git/internal/modules/attachment"
	"nexforum--git/internal/modules/category"
	"nexforum--git/internal/modules/reply"
	"nexforum--git/internal/modules/topic"
	"nexforum--git/internal/modules/wiki"
	"nexforum--git/pkg/idgen"
)

const (
	defaultPageSize  = 20
	maxPageSize      = 50
	maxPublicReplies = 200
	sitemapMaxURLs   = 5000
)

const (
	sitemapKindTopic    = "topic"
	sitemapKindCategory = "category"
	sitemapKindWiki     = "wiki"

	// statusMerged 是主题合并后的状态：源主题保留行，公开详情页 301 到 merged_into。
	statusMerged = "merged"
)

// errNotFound 表示内容不存在或不可公开，handler 据此输出 404。
var errNotFound = errors.New("publicportal: not found")

// service 是公开门户的只读数据访问层。租户隔离由模型内嵌的 TenantModel 自动追加，
// 查询条件与 topic.PublicList / wiki 公开规则保持一致。
type service struct{ db *gorm.DB }

// publicTopics 与 topic.PublicList 的公开集合完全一致：
// status=published AND organization_id=0 AND category.is_public=true。
// 子查询同样走 TenantModel，租户范围由 GORM 自动追加。
func (s *service) publicTopics(ctx context.Context) *gorm.DB {
	cats := s.db.WithContext(ctx).Model(&category.Category{}).Select("id").Where("is_public = ?", true)
	return s.db.WithContext(ctx).Model(&topic.Topic{}).
		Where("status = ?", "published").
		Where("organization_id = ?", 0).
		Where("category_id IN (?)", cats)
}

// publicWikis 是 wiki 模块既有的公开集合：已发布，且未挂分类或分类公开。
// 比“仅 status=published”更严格，避免私有分类内容从这里泄露。
func (s *service) publicWikis(ctx context.Context) *gorm.DB {
	cats := s.db.WithContext(ctx).Model(&category.Category{}).Select("id").Where("is_public = ?", true)
	return s.db.WithContext(ctx).Model(&wiki.Wiki{}).
		Where("status = ?", "published").
		Where("(category_id = 0 OR category_id IN (?))", cats)
}

func (s *service) listTopics(ctx context.Context, page, size int, keyword string, categoryID idgen.ID) ([]topic.Topic, int64, error) {
	base := s.publicTopics(ctx)
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := likeArg(kw)
		base = base.Where("(title LIKE ? OR content LIKE ?)", like, like)
	}
	if categoryID != 0 {
		base = base.Where("category_id = ?", int64(categoryID))
	}
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []topic.Topic
	if err := base.Order("id DESC").
		Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// publicCategories 返回公开分类（列表页筛选器、分类落地页与 sitemap）。
func (s *service) publicCategories(ctx context.Context) ([]category.Category, error) {
	var rows []category.Category
	err := s.db.WithContext(ctx).Model(&category.Category{}).
		Select("id, name, created_at, updated_at").
		Where("is_public = ?", true).
		Order("sort ASC, id ASC").
		Find(&rows).Error
	return rows, err
}

// getPublicCategory 按 ID 读取公开分类；不存在或已转私有返回 errNotFound。
func (s *service) getPublicCategory(ctx context.Context, id idgen.ID) (*category.Category, error) {
	var row category.Category
	err := s.db.WithContext(ctx).Model(&category.Category{}).
		Select("id, name, created_at, updated_at").
		Where("id = ? AND is_public = ?", int64(id), true).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// categoryName 读取公开分类名；不存在或已转私有返回空串。
func (s *service) categoryName(ctx context.Context, id idgen.ID) (string, error) {
	if id == 0 {
		return "", nil
	}
	var row category.Category
	err := s.db.WithContext(ctx).Model(&category.Category{}).
		Select("id, name").
		Where("id = ? AND is_public = ?", int64(id), true).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return row.Name, nil
}

func (s *service) getTopic(ctx context.Context, id idgen.ID) (*topic.Topic, error) {
	var m topic.Topic
	err := s.publicTopics(ctx).Where("id = ?", int64(id)).Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// mergedRedirect 判断公开详情页是否需要 301 到目标主题。
func mergedRedirect(status string, mergedInto int64) (idgen.ID, bool) {
	if status == statusMerged && mergedInto > 0 {
		return idgen.ID(mergedInto), true
	}
	return 0, false
}

// mergedInto 读取主题的合并状态；不存在、未合并或目标非法时返回 false。
// 仅用于公开详情页的跳转判断，不用于内容展示：非合并主题仍必须通过 publicTopics 的可见性检查。
func (s *service) mergedInto(ctx context.Context, id idgen.ID) (idgen.ID, bool, error) {
	var row struct {
		Status     string
		MergedInto int64
	}
	err := s.db.WithContext(ctx).Model(&topic.Topic{}).
		Select("status, merged_into").
		Where("id = ?", int64(id)).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	target, ok := mergedRedirect(row.Status, row.MergedInto)
	return target, ok, nil
}

// topicVisible 只判断主题是否在公开集合内，不加载正文。
func (s *service) topicVisible(ctx context.Context, id idgen.ID) (bool, error) {
	var ids []int64
	err := s.publicTopics(ctx).Where("id = ?", int64(id)).Limit(1).Pluck("id", &ids).Error
	if err != nil {
		return false, err
	}
	return len(ids) > 0, nil
}

func (s *service) listTranslations(ctx context.Context, topicID idgen.ID) ([]topic.Translation, error) {
	var rows []topic.Translation
	err := s.db.WithContext(ctx).Where("topic_id = ?", int64(topicID)).
		Order("target_lang ASC").Find(&rows).Error
	return rows, err
}

// listReplies 只取已发布回复，按 id 升序，最多 maxPublicReplies 条。
func (s *service) listReplies(ctx context.Context, topicID idgen.ID, limit int) ([]reply.Reply, error) {
	var rows []reply.Reply
	err := s.db.WithContext(ctx).
		Select("id, topic_id, author_id, content, content_lang, parent_id, status, created_at, updated_at").
		Where("topic_id = ? AND status = ?", int64(topicID), "published").
		Order("id ASC").
		Limit(limit).Find(&rows).Error
	return rows, err
}

// getPublishedReply 读取主题下的已发布回复，用于校验最佳答案是否仍然有效。
// 不存在、已删除或状态不是 published 时返回 (nil, nil)，由调用方忽略。
func (s *service) getPublishedReply(ctx context.Context, topicID, replyID idgen.ID) (*reply.Reply, error) {
	if replyID == 0 {
		return nil, nil
	}
	var m reply.Reply
	err := s.db.WithContext(ctx).
		Select("id, topic_id, author_id, content, content_lang, parent_id, status, created_at, updated_at").
		Where("id = ? AND topic_id = ? AND status = ?", int64(replyID), int64(topicID), "published").
		Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *service) countReplies(ctx context.Context, topicID idgen.ID) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&reply.Reply{}).
		Where("topic_id = ? AND status = ?", int64(topicID), "published").
		Count(&n).Error
	return n, err
}

// listAttachments 读取主题（含回复）附件。调用方已确认主题公开，因此这里不再做可见性判断；
// 附件行本身也受 TenantModel 的租户范围保护。
func (s *service) listAttachments(ctx context.Context, topicID idgen.ID) ([]attachment.Attachment, error) {
	return attachment.ListByTopic(ctx, s.db, topicID)
}

// rssTopicsQuery 是 RSS 的公开主题查询：与 publicTopics 相同的过滤条件，
// 按发布时间倒序取最近 rssMaxItems 条。
func (s *service) rssTopicsQuery(ctx context.Context) *gorm.DB {
	return s.publicTopics(ctx).
		Select("id, slug, title, content, created_at, updated_at").
		Order("created_at DESC, id DESC").
		Limit(rssMaxItems)
}

// rssTopics 返回最近 rssMaxItems 条公开主题。
func (s *service) rssTopics(ctx context.Context) ([]topic.Topic, error) {
	var rows []topic.Topic
	err := s.rssTopicsQuery(ctx).Find(&rows).Error
	return rows, err
}

func (s *service) getWiki(ctx context.Context, rawSlug string) (*wiki.Wiki, error) {
	slug := normalizeSlug(rawSlug)
	if !validSlug(slug) {
		return nil, errNotFound
	}
	var m wiki.Wiki
	err := s.publicWikis(ctx).Where("slug = ?", slug).Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// sitemapItem 是 sitemap 的中间表示（尚未拼成绝对 URL）。
type sitemapItem struct {
	Kind         string
	ID           idgen.ID
	Slug         string
	OriginalLang string
	Langs        []string
	LastMod      time.Time
}

// sitemapItems 返回公开主题、公开分类与公开 wiki，按 id DESC 合并，合计最多 sitemapMaxURLs 条。
func (s *service) sitemapItems(ctx context.Context) ([]sitemapItem, error) {
	var topics []topic.Topic
	if err := s.publicTopics(ctx).
		Select("id, slug, content_lang, created_at, updated_at").
		Order("id DESC").Limit(sitemapMaxURLs).Find(&topics).Error; err != nil {
		return nil, err
	}
	var wikis []wiki.Wiki
	if err := s.publicWikis(ctx).
		Select("id, slug, created_at, updated_at").
		Order("id DESC").Limit(sitemapMaxURLs).Find(&wikis).Error; err != nil {
		return nil, err
	}
	cats, err := s.publicCategories(ctx)
	if err != nil {
		return nil, err
	}

	langs := map[int64][]string{}
	if len(topics) > 0 {
		ids := make([]int64, len(topics))
		for i := range topics {
			ids[i] = int64(topics[i].ID)
		}
		var rows []topic.Translation
		if err := s.db.WithContext(ctx).
			Select("topic_id, target_lang").
			Where("topic_id IN ?", ids).
			Order("target_lang ASC").Find(&rows).Error; err != nil {
			return nil, err
		}
		for i := range rows {
			langs[int64(rows[i].TopicID)] = append(langs[int64(rows[i].TopicID)], rows[i].TargetLang)
		}
	}

	items := make([]sitemapItem, 0, len(topics)+len(wikis)+len(cats))
	for i := range topics {
		t := &topics[i]
		items = append(items, sitemapItem{
			Kind:         sitemapKindTopic,
			ID:           t.ID,
			Slug:         t.Slug,
			OriginalLang: t.ContentLang,
			Langs:        langs[int64(t.ID)],
			LastMod:      itemLastMod(t.UpdatedAt, t.CreatedAt),
		})
	}
	for i := range cats {
		c := &cats[i]
		items = append(items, sitemapItem{
			Kind:    sitemapKindCategory,
			ID:      c.ID,
			Slug:    topic.Slugify(c.Name),
			LastMod: itemLastMod(c.UpdatedAt, c.CreatedAt),
		})
	}
	for i := range wikis {
		w := &wikis[i]
		if !validSlug(w.Slug) {
			continue // 历史上手工写入的非法 slug 不进 sitemap
		}
		items = append(items, sitemapItem{
			Kind:    sitemapKindWiki,
			ID:      w.ID,
			Slug:    w.Slug,
			LastMod: itemLastMod(w.UpdatedAt, w.CreatedAt),
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID > items[j].ID })
	if len(items) > sitemapMaxURLs {
		items = items[:sitemapMaxURLs]
	}
	return items, nil
}

// itemLastMod 优先用更新时间，其次创建时间；都为空时用当前时间兜底。
func itemLastMod(updated, created time.Time) time.Time {
	if !updated.IsZero() {
		return updated
	}
	if !created.IsZero() {
		return created
	}
	return time.Now().UTC()
}

var (
	slugRe    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	slugClean = regexp.MustCompile(`[^a-z0-9]+`)
)

// normalizeSlug 与 wiki 模块的 slug 规则一致：小写、非字母数字折叠为 '-'、最长 120。
func normalizeSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = slugClean.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 120 {
		s = strings.Trim(s[:120], "-")
	}
	return s
}

func validSlug(s string) bool {
	return s != "" && len(s) <= 120 && slugRe.MatchString(s)
}

// likeArg 转义 LIKE 通配符，行为与 topic 模块一致。
func likeArg(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(s) + "%"
}
