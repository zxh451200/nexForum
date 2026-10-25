package userprofile

import (
	"time"

	"nexforum--git/pkg/idgen"
)

// PublicView 是公开主页的响应结构。字段白名单固定：不包含 email / phone / 状态等敏感信息。
type PublicView struct {
	ID           idgen.ID  `json:"id"`
	Username     string    `json:"username"`
	Nickname     string    `json:"nickname"`
	Avatar       string    `json:"avatar"`
	Bio          string    `json:"bio"`
	Website      string    `json:"website"`
	Location     string    `json:"location"`
	JoinedAt     time.Time `json:"joinedAt"`
	TopicsCount  int64     `json:"topicsCount"`
	RepliesCount int64     `json:"repliesCount"`
	TrustLevel   int       `json:"trustLevel"`
}

// UpdateForm 是 PUT /profile/public 的请求体。
type UpdateForm struct {
	Bio      string `json:"bio"`
	Website  string `json:"website"`
	Location string `json:"location"`
}
