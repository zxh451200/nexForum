package notification

import (
	"time"

	"nexforum--git/pkg/idgen"
)

// View 是接口返回的表示（ID 一律是字符串）。
type View struct {
	ID          idgen.ID  `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Type        string    `json:"type"`
	IsRead      bool      `json:"isRead"`
	RecipientID idgen.ID  `json:"recipientId"`
	SubjectType string    `json:"subjectType"`
	SubjectID   idgen.ID  `json:"subjectId"`
	ActorID     idgen.ID  `json:"actorId"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// Form 是新增 / 修改的请求体。
type Form struct {
	Title       string   `json:"title" binding:"required,max=255"`
	Content     string   `json:"content"`
	Type        string   `json:"type" binding:"max=255"`
	IsRead      bool     `json:"isRead"`
	RecipientID idgen.ID `json:"recipientId"`
}

// ListQuery 是列表查询条件；Filters 的键是固定的列名（来自生成代码，不来自请求）。
type ListQuery struct {
	Keyword  string
	Filters  map[string]any
	Page     int
	PageSize int
}
