package semantic

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// contentHash 对归一化后的标题与正文做 sha256，用于跳过未变化的主题。
// 归一化只折叠空白，不改变语义。
func contentHash(title, content string) string {
	sum := sha256.Sum256([]byte(strings.Join(strings.Fields(title), " ") + "\n" + strings.Join(strings.Fields(content), " ")))
	return hex.EncodeToString(sum[:])
}

// indexText 是送给 embeddings 的文本：标题在前，正文在后。
func indexText(title, content string) string {
	return strings.TrimSpace(title) + "\n" + strings.TrimSpace(content)
}

// snippet 折叠空白并按 rune 截断，避免截断多字节字符。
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

// normalizeLimit 把 limit 限制在 1..maxLimit；非法值返回默认值。
func normalizeLimit(n, def, max int) int {
	if n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}
