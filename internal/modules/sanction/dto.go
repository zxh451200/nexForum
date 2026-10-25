package sanction

import (
	"time"

	"nexforum--git/pkg/idgen"
)

// WarningView 是警告列表项。只含处置相关信息，不返回目标用户的邮箱/手机号等敏感字段。
type WarningView struct {
	ID        idgen.ID  `json:"id"`
	UserID    idgen.ID  `json:"userId"`
	ActorID   idgen.ID  `json:"actorId"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"createdAt"`
}

// SanctionView 是处置列表项。Active 由 revoked_at / expires_at 实时计算：
// 未撤销，且未到期（或永久）。
type SanctionView struct {
	ID        idgen.ID   `json:"id"`
	UserID    idgen.ID   `json:"userId"`
	ActorID   idgen.ID   `json:"actorId"`
	Kind      string     `json:"kind"`
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expiresAt"`
	RevokedAt *time.Time `json:"revokedAt"`
	Active    bool       `json:"active"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// CreateWarningForm 是 POST /users/:id/warnings 的请求体。
type CreateWarningForm struct {
	Reason string `json:"reason"`
}

// CreateSanctionForm 是 POST /users/:id/sanctions 的请求体。
// ExpiresAt 用指针区分“未提供”和“空串”；ban 不允许提供，suspend 可省略（永久禁言）。
type CreateSanctionForm struct {
	Kind      string  `json:"kind"`
	Reason    string  `json:"reason"`
	ExpiresAt *string `json:"expiresAt"`
}
