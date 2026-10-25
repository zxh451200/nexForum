package merge

import "nexforum--git/pkg/idgen"

// MergeForm 是 POST /topics/:id/merge 的请求体。
type MergeForm struct {
	TargetID idgen.ID `json:"targetId" binding:"required"`
}

// MergeResult 是合并结果；ID 统一由 idgen.ID 序列化为字符串。
type MergeResult struct {
	SourceID     idgen.ID `json:"sourceId"`
	TargetID     idgen.ID `json:"targetId"`
	MovedReplies int64    `json:"movedReplies"`
}
