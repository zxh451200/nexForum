package report

import (
	"time"

	"nexforum--git/pkg/idgen"
)

// View 是接口返回的表示（ID 一律是字符串）。
type View struct {
	ID          idgen.ID  `json:"id"`
	TargetType  string    `json:"targetType"`
	TargetID    idgen.ID  `json:"targetId"`
	ReasonCode  string    `json:"reasonCode"`
	ReasonText  string    `json:"reasonText"`
	Status      string    `json:"status"`
	ReporterID  idgen.ID  `json:"reporterId"`
	ResolvedBy  idgen.ID  `json:"resolvedBy"`
	Resolution  string    `json:"resolution"`
	ActionTaken string    `json:"actionTaken"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// Form 是新增 / 修改的请求体。
type Form struct {
	TargetType string   `json:"targetType" binding:"required,max=255"`
	TargetID   idgen.ID `json:"targetId"`
	ReasonCode string   `json:"reasonCode" binding:"max=255"`
	ReasonText string   `json:"reasonText"`
	Status     string   `json:"status" binding:"max=255"`
	ReporterID idgen.ID `json:"reporterId"`
	ResolvedBy idgen.ID `json:"resolvedBy"`
	Resolution string   `json:"resolution"`
}

// ListQuery 是列表查询条件；Filters 的键是固定的列名（来自生成代码，不来自请求）。
type ListQuery struct {
	Keyword  string
	Filters  map[string]any
	Page     int
	PageSize int
}
