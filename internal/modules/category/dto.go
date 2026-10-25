package category

import (
	"time"

	"nexforum--git/pkg/idgen"
)

// View 是接口返回的表示（ID 一律是字符串）。
type View struct {
	ID          idgen.ID  `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Sort        int       `json:"sort"`
	ParentID    idgen.ID  `json:"parentId"`
	Icon        string    `json:"icon"`
	Color       string    `json:"color"`
	IsPublic    bool      `json:"isPublic"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// Form 是新增 / 修改的请求体。
type Form struct {
	Name        string   `json:"name" binding:"required,max=255"`
	Description string   `json:"description"`
	ParentID    idgen.ID `json:"parentId"`
	Icon        string   `json:"icon" binding:"max=255"`
	Color       string   `json:"color" binding:"max=255"`
	IsPublic    bool     `json:"isPublic"`
}

// ListQuery 是列表查询条件；Filters 的键是固定的列名（来自生成代码，不来自请求）。
type ListQuery struct {
	Keyword  string
	Filters  map[string]any
	Page     int
	PageSize int
}

// PermissionItem 是分类权限矩阵中的一行（按角色）。
type PermissionItem struct {
	RoleID      idgen.ID `json:"roleId"`
	CanRead     bool     `json:"canRead"`
	CanPost     bool     `json:"canPost"`
	CanReply    bool     `json:"canReply"`
	CanModerate bool     `json:"canModerate"`
}

// PermissionForm 是 PUT /categories/:id/permissions 的请求体：整组替换。
type PermissionForm struct {
	Items []PermissionItem `json:"items"`
}
