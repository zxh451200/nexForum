package publicportal

import (
	"regexp"
	"strings"

	"nexforum--git/pkg/idgen"
)

// portalKeyRe 匹配公开门户的 :key 参数：纯数字 ID，或 "ID-slug"。
// slug 部分只用于可读性与 canonical，解析时一律以 ID 为准。
var portalKeyRe = regexp.MustCompile(`^([0-9]+)(?:-(.*))?$`)

// parseContentKey 解析 /topic/:key、/category/:key 的 key。
// "123" 与 "123-hello-world" 都会得到 ID=123；非法（空、非数字前缀、溢出、0）返回 errNotFound。
func parseContentKey(raw string) (idgen.ID, string, error) {
	m := portalKeyRe.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return 0, "", errNotFound
	}
	id, err := idgen.Parse(m[1])
	if err != nil || id <= 0 {
		return 0, "", errNotFound
	}
	return id, m[2], nil
}

// topicPath 生成主题的规范路径：有 slug 时 /t/{id}-{slug}，否则回退 /t/{id}。
// 历史数据（迁移前创建）slug 为空，仍保持旧 URL 可用。
func topicPath(id idgen.ID, slug string) string {
	if slug == "" {
		return "/t/" + id.String()
	}
	return "/t/" + id.String() + "-" + slug
}

// categoryPath 生成分类落地页的规范路径。分类没有 slug 字段，slug 由名称实时生成。
func categoryPath(id idgen.ID, slug string) string {
	if slug == "" {
		return "/c/" + id.String()
	}
	return "/c/" + id.String() + "-" + slug
}

// sitemapPath 返回 sitemap 条目对应的站内路径。
func sitemapPath(kind string, id idgen.ID, slug string) string {
	switch kind {
	case sitemapKindCategory:
		return categoryPath(id, slug)
	case sitemapKindWiki:
		return "/wiki/" + slug
	default:
		return topicPath(id, slug)
	}
}
