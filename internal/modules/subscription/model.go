// Package subscription 提供主题/分类订阅能力与订阅通知编排。
// 模型嵌入 TenantModel（多租户 + 雪花 ID），表名按业务表约定使用 biz_ 前缀。
package subscription

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Subscription 对应表 biz_subscription：同一租户内同一用户对同一目标只允许一条订阅。
type Subscription struct {
	database.TenantModel
	UserID     idgen.ID `gorm:"column:user_id"`
	TargetType string   `gorm:"column:target_type"`
	TargetID   idgen.ID `gorm:"column:target_id"`
}

func (Subscription) TableName() string { return "biz_subscription" }
