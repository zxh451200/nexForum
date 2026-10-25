// Package sanction 提供用户警告 / 禁言（suspend）/ 封禁（ban）的管理能力：
// 记录写入 biz_user_warning / biz_user_sanction，并通过 sys_user.status='0' 让框架登录拒绝该账号。
// 后台任务在禁言到期后软恢复账号状态（仅当没有其他生效中的处置）。
package sanction

import (
	"time"

	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Warning 对应 biz_user_warning。
type Warning struct {
	database.TenantModel
	UserID  idgen.ID `gorm:"column:user_id"`
	ActorID idgen.ID `gorm:"column:actor_id"`
	Reason  string   `gorm:"column:reason"`
}

func (Warning) TableName() string { return "biz_user_warning" }

// Sanction 对应 biz_user_sanction。ExpiresAt 为空表示永久（仅 ban）；
// RevokedAt 非空表示已人工撤销。
type Sanction struct {
	database.TenantModel
	UserID    idgen.ID   `gorm:"column:user_id"`
	ActorID   idgen.ID   `gorm:"column:actor_id"`
	Kind      string     `gorm:"column:kind"`
	Reason    string     `gorm:"column:reason"`
	ExpiresAt *time.Time `gorm:"column:expires_at"`
	RevokedAt *time.Time `gorm:"column:revoked_at"`
}

func (Sanction) TableName() string { return "biz_user_sanction" }
