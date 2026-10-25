// Package follow 提供关注用户/主题与关注动态能力（登录用户可用）。
// 模型嵌入 TenantModel（多租户 + 雪花 ID），表名按业务表约定使用 biz_ 前缀。
package follow

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Follow 对应表 biz_follow：同一用户对同一目标只允许一条关注。
type Follow struct {
	database.TenantModel
	FollowerID idgen.ID `gorm:"column:follower_id"`
	TargetType string   `gorm:"column:target_type"`
	TargetID   idgen.ID `gorm:"column:target_id"`
}

func (Follow) TableName() string { return "biz_follow" }
