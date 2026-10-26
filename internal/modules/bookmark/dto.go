package bookmark

import "time"

// Form 是 PUT /bookmarks 的请求体。
type Form struct {
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId"`
}

// StatusResult 是收藏状态。
type StatusResult struct {
	Bookmarked bool `json:"bookmarked"`
}

// NoteForm 是 PUT /bookmarks/note 的请求体（最多 500 个字符）。
type NoteForm struct {
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId"`
	Note       string `json:"note"`
}

// MineItem 是“我的收藏”列表项；Title 为 topic 标题或 reply 正文摘要。
type MineItem struct {
	ID         string    `json:"id"`
	TargetType string    `json:"targetType"`
	TargetID   string    `json:"targetId"`
	Title      string    `json:"title"`
	Note       string    `json:"note,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
}
