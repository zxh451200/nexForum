// Package reaction 提供主题/回复的点赞能力（登录可写，游客可读计数）。
// 模型嵌入 TenantModel（多租户 + 雪花 ID），表名按业务表约定使用 biz_ 前缀。
package reaction

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Reaction 对应表 biz_reaction：同一用户对同一目标同一 kind 只允许一条。
type Reaction struct {
	database.TenantModel
	UserID     idgen.ID `gorm:"column:user_id"`
	TargetType string   `gorm:"column:target_type"`
	TargetID   idgen.ID `gorm:"column:target_id"`
	Kind       string   `gorm:"column:kind"`
}

func (Reaction) TableName() string { return "biz_reaction" }
