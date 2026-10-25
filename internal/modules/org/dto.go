package org

import "time"

// OrgView 是组织信息。
type OrgView struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	OwnerID     string    `json:"ownerId"`
	MyRole      string    `json:"myRole"`
	MemberCount int64     `json:"memberCount"`
	CreatedAt   time.Time `json:"createdAt"`
}

// MemberView 是成员信息。
type MemberView struct {
	UserID   string    `json:"userId"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joinedAt"`
}

// CreateForm 新建组织。
type CreateForm struct {
	Name        string `json:"name" binding:"required,max=100"`
	Slug        string `json:"slug" binding:"max=100"`
	Description string `json:"description" binding:"max=500"`
}

// UpdateForm 部分更新。
type UpdateForm struct {
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
}

// MemberForm 添加成员。
type MemberForm struct {
	UserID string `json:"userId" binding:"required"`
	Role   string `json:"role"`
}
