// Package notification 由 nexadmin add module 生成：Notification 的增删改查。
// 模型嵌入 TenantModel（多租户 + 雪花 ID）；业务表不使用 sys_ 前缀。
package notification

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Notification 对应表 notification。
type Notification struct {
	database.TenantModel
	Title       string   `gorm:"column:title"`
	Content     string   `gorm:"column:content"`
	Type        string   `gorm:"column:type"`
	IsRead      bool     `gorm:"column:is_read"`
	RecipientID idgen.ID `gorm:"column:recipient_id"`
	SubjectType string   `gorm:"column:subject_type"`
	SubjectID   idgen.ID `gorm:"column:subject_id"`
	ActorID     idgen.ID `gorm:"column:actor_id"`
}

func (Notification) TableName() string { return "notification" }
