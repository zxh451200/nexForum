package trust

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Current 对应表 user_trust：等级与活动计数。
type Current struct {
	database.TenantModel
	UserID       idgen.ID `gorm:"column:user_id"`
	Level        int      `gorm:"column:level"`
	TopicsCount  int64    `gorm:"column:topics_count"`
	RepliesCount int64    `gorm:"column:replies_count"`
}

func (Current) TableName() string { return "user_trust" }

// History 对应表 trust_level_history。
type History struct {
	database.TenantModel
	UserID    idgen.ID `gorm:"column:user_id"`
	FromLevel int      `gorm:"column:from_level"`
	ToLevel   int      `gorm:"column:to_level"`
	Reason    string   `gorm:"column:reason"`
	ActorID   idgen.ID `gorm:"column:actor_id"`
}

func (History) TableName() string { return "trust_level_history" }
