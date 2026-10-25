// Package tag 由 nexadmin add module 生成：Tag 的增删改查。
// 模型嵌入 TenantModel（多租户 + 雪花 ID）；业务表不使用 sys_ 前缀。
package tag

import (
	"nexforum--git/core/database"
)

// Tag 对应表 tag。
type Tag struct {
	database.TenantModel
	Name        string `gorm:"column:name"`
	Description string `gorm:"column:description"`
	Color       string `gorm:"column:color"`
}

func (Tag) TableName() string { return "tag" }
