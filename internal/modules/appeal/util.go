package appeal

import "strings"

const (
	replyTitleMax      = 80
	fallbackReplyTitle = "（回复）"
)

// replyTitle 用回复正文摘要作为目标标题；空正文回退为“（回复）”。
func replyTitle(content string) string {
	s := strings.TrimSpace(content)
	if s == "" {
		return fallbackReplyTitle
	}
	rs := []rune(s)
	if len(rs) > replyTitleMax {
		return string(rs[:replyTitleMax])
	}
	return s
}
