// Package bookmark 提供主题/回复的收藏能力（仅登录用户可用）。
// 模型嵌入 TenantModel（多租户 + 雪花 ID），表名按业务表约定使用 biz_ 前缀。
package bookmark

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Bookmark 对应表 biz_bookmark：同一用户对同一目标只允许一条收藏。
type Bookmark struct {
	database.TenantModel
	UserID     idgen.ID `gorm:"column:user_id"`
	TargetType string   `gorm:"column:target_type"`
	TargetID   idgen.ID `gorm:"column:target_id"`
	Note       string   `gorm:"column:note"`
}

func (Bookmark) TableName() string { return "biz_bookmark" }
