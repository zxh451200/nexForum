package follow

import "time"

// Form 是 PUT /follows 的请求体。
type Form struct {
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId"`
}

// StatusResult 是关注状态。
type StatusResult struct {
	Following bool `json:"following"`
}

// MineItem 是“我的关注”列表项；Title 为用户 username 或主题标题。
type MineItem struct {
	TargetType string    `json:"targetType"`
	TargetID   string    `json:"targetId"`
	Title      string    `json:"title"`
	CreatedAt  time.Time `json:"createdAt"`
}

// FeedItem 是关注动态里的一条公开主题。
type FeedItem struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	AuthorID   string    `json:"authorId"`
	ReplyCount int       `json:"replyCount"`
	CreatedAt  time.Time `json:"createdAt"`
}
