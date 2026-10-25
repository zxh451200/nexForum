// Package poll 提供主题投票能力（登录可看可投，游客可看公开结果）。
// 模型嵌入 TenantModel（多租户 + 雪花 ID），表名按业务表约定使用 biz_ 前缀。
package poll

import (
	"time"

	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Poll 对应表 biz_poll：每个主题最多一个投票。
type Poll struct {
	database.TenantModel
	TopicID   idgen.ID   `gorm:"column:topic_id"`
	Question  string     `gorm:"column:question"`
	Multiple  bool       `gorm:"column:multiple"`
	ClosesAt  *time.Time `gorm:"column:closes_at"`
	CreatedBy idgen.ID   `gorm:"column:created_by"`
}

func (Poll) TableName() string { return "biz_poll" }

// PollOption 对应表 biz_poll_option：sort 保持展示顺序。
type PollOption struct {
	database.TenantModel
	PollID idgen.ID `gorm:"column:poll_id"`
	Text   string   `gorm:"column:text"`
	Sort   int      `gorm:"column:sort"`
}

func (PollOption) TableName() string { return "biz_poll_option" }

// PollVote 对应表 biz_poll_vote：多选时同一用户可有多条。
type PollVote struct {
	database.TenantModel
	PollID   idgen.ID `gorm:"column:poll_id"`
	OptionID idgen.ID `gorm:"column:option_id"`
	UserID   idgen.ID `gorm:"column:user_id"`
}

func (PollVote) TableName() string { return "biz_poll_vote" }
