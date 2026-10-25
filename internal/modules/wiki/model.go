// Package wiki 由 nexadmin add module 生成：Wiki 的增删改查。
// 模型嵌入 TenantModel（多租户 + 雪花 ID）；业务表不使用 sys_ 前缀。
package wiki

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Wiki 对应表 wiki。
type Wiki struct {
	database.TenantModel
	Title      string   `gorm:"column:title"`
	Slug       string   `gorm:"column:slug"`
	CategoryID idgen.ID `gorm:"column:category_id"`
	Content    string   `gorm:"column:content"`
	Status     string   `gorm:"column:status"`
	Version    int      `gorm:"column:version"`
}

func (Wiki) TableName() string { return "wiki" }
