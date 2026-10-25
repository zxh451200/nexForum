package wiki

import (
	"crypto/sha1"
	"encoding/hex"
	"regexp"
	"strings"
)

var (
	slugRe    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	slugClean = regexp.MustCompile(`[^a-z0-9]+`)
)

// normalizeSlug 生成 URL 友好 slug：小写、非字母数字折叠为 '-'。
func normalizeSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = slugClean.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 120 {
		s = strings.Trim(s[:120], "-")
	}
	return s
}

// fallbackSlug 在纯非 ASCII 标题下给出稳定短 slug（标题哈希）。
func fallbackSlug(title string) string {
	sum := sha1.Sum([]byte(strings.TrimSpace(title)))
	return "page-" + hex.EncodeToString(sum[:4])
}

func validateSlug(s string) error {
	if s == "" || len(s) > 120 || !slugRe.MatchString(s) {
		return badReq("slug 只能包含小写字母、数字和连字符")
	}
	return nil
}

// likeArg 转义 LIKE 通配符（生成的列表查询使用）。
func likeArg(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(s) + "%"
}

func validStatus(s string) bool {
	switch s {
	case "draft", "published", "hidden":
		return true
	}
	return false
}
