package topic

import (
	"time"

	"nexforum--git/pkg/idgen"
)

// View 是接口返回的表示（ID 一律是字符串）。
type View struct {
	ID              idgen.ID   `json:"id"`
	Title           string     `json:"title"`
	CategoryID      idgen.ID   `json:"categoryId"`
	AuthorID        idgen.ID   `json:"authorId"`
	OrganizationID  idgen.ID   `json:"organizationId"`
	Content         string     `json:"content"`
	ContentLang     string     `json:"contentLang"`
	Status          string     `json:"status"`
	IsPinned        bool       `json:"isPinned"`
	IsLocked        bool       `json:"isLocked"`
	Slug            string     `json:"slug"`
	AcceptedReplyID idgen.ID   `json:"acceptedReplyId"`
	ReplyCount      int        `json:"replyCount"`
	LastReplyAt     *time.Time `json:"lastReplyAt"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

// Form 是新增 / 修改的请求体。
type Form struct {
	Title          string   `json:"title" binding:"required,max=255"`
	CategoryID     idgen.ID `json:"categoryId"`
	AuthorID       idgen.ID `json:"authorId"`
	OrganizationID idgen.ID `json:"organizationId"`
	Content        string   `json:"content"`
	ContentLang    string   `json:"contentLang"`
	Status         string   `json:"status" binding:"max=255"`
	IsPinned       bool     `json:"isPinned"`
	IsLocked       bool     `json:"isLocked"`
}

// AcceptForm 是采纳最佳答案的请求体；replyId 与其它接口一样接受字符串形式的雪花 ID。
type AcceptForm struct {
	ReplyID idgen.ID `json:"replyId"`
}

// ListQuery 是列表查询条件；Filters 的键是固定的列名（来自生成代码，不来自请求）。
// Order 只能取白名单值（见 orderClause），不接受任意排序表达式。
type ListQuery struct {
	Keyword  string
	Filters  map[string]any
	Order    string
	Page     int
	PageSize int
}
