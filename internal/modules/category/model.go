// Package category 由 nexadmin add module 生成：Category 的增删改查。
// 模型嵌入 TenantModel（多租户 + 雪花 ID）；业务表不使用 sys_ 前缀。
package category

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Category 对应表 category。
type Category struct {
	database.TenantModel
	Name        string   `gorm:"column:name"`
	Description string   `gorm:"column:description"`
	Sort        int      `gorm:"column:sort"`
	ParentID    idgen.ID `gorm:"column:parent_id"`
	Icon        string   `gorm:"column:icon"`
	Color       string   `gorm:"column:color"`
	IsPublic    bool     `gorm:"column:is_public"`
}

func (Category) TableName() string { return "category" }

// Permission 对应表 biz_category_permission：某个租户下，某分类给某角色的权限矩阵。
// 一个分类没有任何行时视为默认全开（兼容引入权限矩阵之前的旧数据）。
type Permission struct {
	database.TenantModel
	CategoryID  idgen.ID `gorm:"column:category_id"`
	RoleID      idgen.ID `gorm:"column:role_id"`
	CanRead     bool     `gorm:"column:can_read"`
	CanPost     bool     `gorm:"column:can_post"`
	CanReply    bool     `gorm:"column:can_reply"`
	CanModerate bool     `gorm:"column:can_moderate"`
}

func (Permission) TableName() string { return "biz_category_permission" }
