package appeal

import (
	"time"

	"nexforum--git/pkg/idgen"
)

// Form 是 POST /reports/:id/appeal 的请求体。
type Form struct {
	Reason string `json:"reason"`
}

// DecisionForm 是 POST /report-appeals/:id/decide 的请求体。
type DecisionForm struct {
	Decision   string `json:"decision"`
	Resolution string `json:"resolution"`
}

// View 是申诉对象（提交、决定接口的返回体）。
type View struct {
	ID         idgen.ID  `json:"id"`
	ReportID   idgen.ID  `json:"reportId"`
	UserID     idgen.ID  `json:"userId"`
	Reason     string    `json:"reason"`
	Status     string    `json:"status"`
	ResolvedBy idgen.ID  `json:"resolvedBy"`
	Resolution string    `json:"resolution"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// Candidate 是当前用户可申诉的举报（“我的内容被 hide/delete”）。
// AppealStatus 为空表示尚未申诉；已申诉时展示 pending/accepted/rejected，便于前端禁用重复提交。
type Candidate struct {
	ReportID     idgen.ID  `json:"reportId"`
	TargetType   string    `json:"targetType"`
	TargetID     idgen.ID  `json:"targetId"`
	Title        string    `json:"title"`
	ActionTaken  string    `json:"actionTaken"`
	Resolution   string    `json:"resolution"`
	DecidedAt    time.Time `json:"decidedAt"`
	AppealStatus string    `json:"appealStatus"`
}

// MineItem 是“我的申诉”列表项，带举报目标的摘要。
type MineItem struct {
	ID          idgen.ID  `json:"id"`
	ReportID    idgen.ID  `json:"reportId"`
	Reason      string    `json:"reason"`
	Status      string    `json:"status"`
	Resolution  string    `json:"resolution"`
	ResolvedBy  idgen.ID  `json:"resolvedBy"`
	TargetType  string    `json:"targetType"`
	TargetID    idgen.ID  `json:"targetId"`
	TargetTitle string    `json:"targetTitle"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// AdminItem 是管理员申诉列表项：包含申诉理由、举报人、目标作者与目标标题。
type AdminItem struct {
	ID             idgen.ID  `json:"id"`
	ReportID       idgen.ID  `json:"reportId"`
	UserID         idgen.ID  `json:"userId"`
	Reason         string    `json:"reason"`
	Status         string    `json:"status"`
	Resolution     string    `json:"resolution"`
	ResolvedBy     idgen.ID  `json:"resolvedBy"`
	TargetType     string    `json:"targetType"`
	TargetID       idgen.ID  `json:"targetId"`
	TargetTitle    string    `json:"targetTitle"`
	TargetAuthorID idgen.ID  `json:"targetAuthorId"`
	ReporterID     idgen.ID  `json:"reporterId"`
	ActionTaken    string    `json:"actionTaken"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}
