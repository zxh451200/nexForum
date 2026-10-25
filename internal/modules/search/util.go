package search

import (
	"regexp"
	"strings"
)

var termRe = regexp.MustCompile(`[\p{L}\p{N}]+`)

// splitTerms 把查询拆成词（字母/数字块），过滤过短项、去重、限量。
func splitTerms(s string, max int) []string {
	raw := termRe.FindAllString(s, -1)
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, t := range raw {
		if len([]rune(t)) < 2 {
			continue
		}
		key := strings.ToLower(t)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, t)
		if len(out) >= max {
			break
		}
	}
	return out
}

// likeAny 生成「任一列匹配任一词」的 OR 条件，返回 SQL 与参数。
func likeAny(cols []string, terms []string) (string, []any) {
	ors := make([]string, 0, len(terms))
	args := make([]any, 0, len(terms)*len(cols))
	for _, term := range terms {
		parts := make([]string, 0, len(cols))
		for _, col := range cols {
			parts = append(parts, col+" LIKE ?")
			args = append(args, likeArg(term))
		}
		ors = append(ors, "("+strings.Join(parts, " OR ")+")")
	}
	return strings.Join(ors, " OR "), args
}

// likeArg 转义 LIKE 通配符并加前后通配，防止用户输入改变匹配语义。
func likeArg(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(s) + "%"
}

// snippet 折叠空白并按 rune 截断，避免把多字节字符截断成乱码。
func snippet(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if max <= 0 {
		return ""
	}
	rs := []rune(s)
	if len(rs) <= max {
		return s
	}
	return string(rs[:max]) + "…"
}

// normalizeType 把对外参数归一为内部白名单值；未知值返回空串（= 全部）。
func normalizeType(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "topic", "topics":
		return "topics"
	case "reply", "replies":
		return "replies"
	case "wiki", "wikis":
		return "wiki"
	default:
		return ""
	}
}
