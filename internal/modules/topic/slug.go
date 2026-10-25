package topic

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"nexforum--git/pkg/idgen"
)

// maxSlugLen 是 slug 的最大长度（ASCII 字符数）。
const maxSlugLen = 80

// fallbackSlug 是标题没有任何 ASCII 字母 / 数字时使用的稳定片段。
// 中文等非 ASCII 标题统一落到 "topic"，同租户冲突时由 uniqueSlug 追加 "-<id>"。
const fallbackSlug = "topic"

// Slugify 生成 URL 友好的 slug：转小写，仅保留 ASCII 字母 / 数字，其余折叠为 '-'，
// 去除首尾 '-'，最长 80；结果为空时返回 "topic"。
//
// 采用 ASCII 白名单是有意为之：slug 会出现在 canonical / sitemap / RSS 的路径里，
// 保持纯 ASCII 可以避免不同代理对百分号编码大小写处理不一致导致的重复 URL。
func Slugify(title string) string {
	s := strings.ToLower(strings.TrimSpace(title))
	var b strings.Builder
	b.Grow(len(s))
	dash := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteByte(c)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > maxSlugLen {
		out = strings.Trim(out[:maxSlugLen], "-")
	}
	if out == "" {
		return fallbackSlug
	}
	return out
}

// uniqueSlug 保证同一租户内 slug 不冲突：冲突时追加 "-<id>"（id 全局唯一）。
// 主题表只有普通索引，极端并发下仍可能产生重复；这里按创建时已有数据做尽力而为的去重。
func uniqueSlug(ctx context.Context, db *gorm.DB, base string, id idgen.ID) (string, error) {
	var n int64
	if err := db.WithContext(ctx).Model(&Topic{}).
		Where("slug = ? AND id <> ?", base, int64(id)).Count(&n).Error; err != nil {
		return "", err
	}
	if n == 0 {
		return base, nil
	}
	return base + "-" + id.String(), nil
}

// prepareCreate 为新主题预生成 ID 并写入 slug。预先取 ID 是为了在冲突时能用
// "-<id>" 后缀，同时避免“先插入再回写”的额外一次更新。
func (s *Service) prepareCreate(ctx context.Context, db *gorm.DB, m *Topic) error {
	if m.ID == 0 {
		id, err := idgen.Next()
		if err != nil {
			return err
		}
		m.ID = id
	}
	if m.Slug != "" {
		return nil
	}
	slug, err := uniqueSlug(ctx, db, Slugify(m.Title), m.ID)
	if err != nil {
		return err
	}
	m.Slug = slug
	return nil
}
