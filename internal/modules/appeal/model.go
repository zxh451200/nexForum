// Package appeal 提供举报申诉：被举报内容的作者可以对 hide/delete 处置结果申诉一次，
// 管理员通过 report:edit 权限接受或驳回；接受时按需恢复内容。
// 模型嵌入 TenantModel（多租户 + 雪花 ID），表名按业务表约定使用 biz_ 前缀。
package appeal

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// 申诉状态。pending 为默认；决定后进入 accepted / rejected，不可再次决定。
const (
	StatusPending  = "pending"
	StatusAccepted = "accepted"
	StatusRejected = "rejected"
)

// 管理员决定的白名单值。
const (
	DecisionAccept = "accept"
	DecisionReject = "reject"
)

// 内容状态：举报处置会写 hidden / deleted；申诉通过只恢复这两种状态。
const (
	statusPublished = "published"
	statusHidden    = "hidden"
	statusDeleted   = "deleted"
)

const (
	minReasonRunes = 10
	maxReasonRunes = 2000
	maxResolution  = 2000
)

// Appeal 对应表 biz_report_appeal：同一用户对同一举报只有一条记录。
type Appeal struct {
	database.TenantModel
	ReportID   idgen.ID `gorm:"column:report_id"`
	UserID     idgen.ID `gorm:"column:user_id"`
	Reason     string   `gorm:"column:reason"`
	Status     string   `gorm:"column:status"`
	ResolvedBy idgen.ID `gorm:"column:resolved_by"`
	Resolution string   `gorm:"column:resolution"`
}

func (Appeal) TableName() string { return "biz_report_appeal" }
