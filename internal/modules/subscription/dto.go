package subscription

import (
	"time"

	"nexforum--git/pkg/idgen"
)

// Form 是 PUT /subscriptions 的请求体。
type Form struct {
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId"`
}

// StatusResult 是订阅状态。
type StatusResult struct {
	Subscribed bool `json:"subscribed"`
}

// MineItem 是“我的订阅”列表项；Title 为主题标题或分类名称。
type MineItem struct {
	TargetType string    `json:"targetType"`
	TargetID   idgen.ID  `json:"targetId"`
	Title      string    `json:"title"`
	CreatedAt  time.Time `json:"createdAt"`
}
