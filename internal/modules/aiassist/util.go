package aiassist

import (
	"strings"
)

// clipText 折叠空白并按 rune 截断（提示词长度上限用）。
func clipText(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || len([]rune(s)) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

// classifyAIError 把底层错误归为稳定错误码，供客户端本地化。
func classifyAIError(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "timeout") || strings.Contains(msg, "deadline") {
		return "ai.timeout"
	}
	return "ai.upstream"
}
