package gamification

import (
	"time"

	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// UserBadge 是已颁发徽章记录。
type UserBadge struct {
	database.TenantModel
	UserID    idgen.ID  `gorm:"column:user_id;not null"`
	Code      string    `gorm:"column:code;size:64;not null"`
	AwardedAt time.Time `gorm:"column:awarded_at"`
}

func (UserBadge) TableName() string { return "biz_user_badge" }
