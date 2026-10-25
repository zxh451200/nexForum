package account

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// DeletionRequest 对应表 account_deletion：用户自助删除业务数据后留下的待处理记录。
type DeletionRequest struct {
	database.TenantModel
	UserID idgen.ID `gorm:"column:user_id"`
	Status string   `gorm:"column:status"`
}

func (DeletionRequest) TableName() string { return "account_deletion" }
