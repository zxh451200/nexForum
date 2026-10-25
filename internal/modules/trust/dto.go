package trust

import "time"

// LevelView 是信任等级与进度的返回结构。
type LevelView struct {
	UserID        int64 `json:"userId"`
	Level         int   `json:"level"`
	TopicsCount   int64 `json:"topicsCount"`
	RepliesCount  int64 `json:"repliesCount"`
	NextLevel     int   `json:"nextLevel"`
	TopicsToNext  int64 `json:"topicsToNext"`
	RepliesToNext int64 `json:"repliesToNext"`
}

// HistoryView 是历史记录项。
type HistoryView struct {
	FromLevel int       `json:"fromLevel"`
	ToLevel   int       `json:"toLevel"`
	Reason    string    `json:"reason"`
	ActorID   int64     `json:"actorId"`
	CreatedAt time.Time `json:"createdAt"`
}

// SetForm 是手动调整等级的请求体。
type SetForm struct {
	Level  int    `json:"level" binding:"required"`
	Reason string `json:"reason" binding:"max=100"`
}
