// Package report 由 nexadmin add module 生成：Report 的增删改查。
// 模型嵌入 TenantModel（多租户 + 雪花 ID）；业务表不使用 sys_ 前缀。
package report

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Report 对应表 report。
type Report struct {
	database.TenantModel
	TargetType  string   `gorm:"column:target_type"`
	TargetID    idgen.ID `gorm:"column:target_id"`
	ReasonCode  string   `gorm:"column:reason_code"`
	ReasonText  string   `gorm:"column:reason_text"`
	Status      string   `gorm:"column:status"`
	ReporterID  idgen.ID `gorm:"column:reporter_id"`
	ResolvedBy  idgen.ID `gorm:"column:resolved_by"`
	Resolution  string   `gorm:"column:resolution"`
	ActionTaken string   `gorm:"column:action_taken"`
}

func (Report) TableName() string { return "report" }
