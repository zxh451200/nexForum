// Package revision 保存主题 / 回复的编辑快照（biz_revision）。
// 只被 topic、reply 依赖，不得反向导入 topic / reply，避免包循环。
package revision

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Revision 对应表 biz_revision：一次编辑前的内容快照。
// 嵌入 TenantModel 后，查询 / 写入自动带上当前租户。
type Revision struct {
	database.TenantModel
	TargetType string   `gorm:"column:target_type"`
	TargetID   idgen.ID `gorm:"column:target_id"`
	EditorID   idgen.ID `gorm:"column:editor_id"`
	Title      string   `gorm:"column:title"`
	Content    string   `gorm:"column:content"`
	Status     string   `gorm:"column:status"`
}

func (Revision) TableName() string { return "biz_revision" }
