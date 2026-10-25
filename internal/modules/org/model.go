package org

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Organization 对应表 organization。
type Organization struct {
	database.TenantModel
	Name        string   `gorm:"column:name"`
	Slug        string   `gorm:"column:slug"`
	Description string   `gorm:"column:description"`
	OwnerID     idgen.ID `gorm:"column:owner_id"`
}

func (Organization) TableName() string { return "organization" }

// Member 对应表 organization_member；Role: owner|admin|member。
type Member struct {
	database.TenantModel
	OrganizationID idgen.ID `gorm:"column:organization_id"`
	UserID         idgen.ID `gorm:"column:user_id"`
	Role           string   `gorm:"column:role"`
}

func (Member) TableName() string { return "organization_member" }
