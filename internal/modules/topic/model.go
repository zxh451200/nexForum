// Package topic 由 nexadmin add module 生成：Topic 的增删改查。
// 模型嵌入 TenantModel（多租户 + 雪花 ID）；业务表不使用 sys_ 前缀。
package topic

import (
	"time"

	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Topic 对应表 topic。
type Topic struct {
	database.TenantModel
	Title          string   `gorm:"column:title"`
	CategoryID     idgen.ID `gorm:"column:category_id"`
	AuthorID       idgen.ID `gorm:"column:author_id"`
	OrganizationID idgen.ID `gorm:"column:organization_id"`
	Content        string   `gorm:"column:content"`
	ContentLang    string   `gorm:"column:content_lang"`
	Status         string   `gorm:"column:status"`
	IsPinned       bool     `gorm:"column:is_pinned"`
	IsLocked       bool     `gorm:"column:is_locked"`
	// Slug 是创建时由标题生成的 SEO 片段；更新标题时保持不变，保证 URL 稳定。
	Slug string `gorm:"column:slug"`
	// AcceptedReplyID 是最佳答案的回复 ID；0 表示未采纳。回复被删除时保留原值，
	// 公开渲染会重新校验回复是否存在且已发布。
	AcceptedReplyID idgen.ID `gorm:"column:accepted_reply_id"`
	// 以下两列由 reply 模块在回复变更后重算，业务写入时不直接赋值。
	ReplyCount  int        `gorm:"column:reply_count"`
	LastReplyAt *time.Time `gorm:"column:last_reply_at"`
}

func (Topic) TableName() string { return "topic" }
