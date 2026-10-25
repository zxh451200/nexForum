package block

import "time"

// StatusResult 是屏蔽状态：PUT 返回 blocked=true，DELETE 返回 blocked=false。
type StatusResult struct {
	Blocked bool `json:"blocked"`
}

// MineItem 是“我的屏蔽”列表项；只暴露用户 ID 与时间，避免额外跨模块读取用户名。
type MineItem struct {
	UserID    string    `json:"userId"`
	CreatedAt time.Time `json:"createdAt"`
}
