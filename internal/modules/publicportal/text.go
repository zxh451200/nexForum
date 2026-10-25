package publicportal

import (
	"html"
	"regexp"
	"strings"
	"unicode/utf8"
)

// htmlTagRe 只用于生成摘要：把正文里的标签当空白去掉，绝不用于“净化”后渲染。
// 页面正文始终交给 html/template 自动转义，按纯文本展示。
var htmlTagRe = regexp.MustCompile(`(?s)<[^>]*>`)

// truncateRunes 按 rune 截断，保证结果仍是合法 UTF-8，不会切坏多字节字符。
func truncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

// stripMarkup 去掉标签、解码实体并折叠空白，得到单行纯文本（摘要用）。
func stripMarkup(s string) string {
	s = html.UnescapeString(s)
	s = htmlTagRe.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(s), " ")
}

// plainExcerpt 返回最多 max 个 rune 的纯文本摘要（meta description）。
func plainExcerpt(s string, max int) string {
	return strings.TrimSpace(truncateRunes(stripMarkup(s), max))
}

// listSummary 返回列表摘要；发生截断时补一个省略号（仍按 rune 计算）。
func listSummary(s string, max int) string {
	plain := stripMarkup(s)
	if max <= 0 || utf8.RuneCountInString(plain) <= max {
		return plain
	}
	return strings.TrimSpace(truncateRunes(plain, max)) + "…"
}

// contentLines 把正文规整为按行展示的片段；模板只在行间插入 <br>，
// 每行内容仍由 html/template 自动转义。
func contentLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
