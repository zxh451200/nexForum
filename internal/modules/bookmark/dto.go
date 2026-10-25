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

// MineItem 是“我的收藏”列表项；Title 为 topic 标题或 reply 正文摘要。
type MineItem struct {
	ID         string    `json:"id"`
	TargetType string    `json:"targetType"`
	TargetID   string    `json:"targetId"`
	Title      string    `json:"title"`
	CreatedAt  time.Time `json:"createdAt"`
}
