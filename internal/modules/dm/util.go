package dm

import (
	"errors"
	"strings"
)

const (
	directKind   = "direct"
	groupKind    = "group"
	maxGroupSize = 20
	maxContent   = 4000
)

var (
	errEmptyContent = errors.New("消息内容不能为空")
	errLongContent  = errors.New("消息内容过长")
)

// validateContent 校验消息正文（按 rune 计长度）。
func validateContent(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errEmptyContent
	}
	if len([]rune(s)) > maxContent {
		return "", errLongContent
	}
	return s, nil
}

// dedupeIDs 去重并剔除 0。
func dedupeIDs(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
