// Package reply 由 nexadmin add module 生成：Reply 的增删改查。
// 模型嵌入 TenantModel（多租户 + 雪花 ID）；业务表不使用 sys_ 前缀。
package reply

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Reply 对应表 reply。
type Reply struct {
	database.TenantModel
	TopicID     idgen.ID `gorm:"column:topic_id"`
	AuthorID    idgen.ID `gorm:"column:author_id"`
	Content     string   `gorm:"column:content"`
	ContentLang string   `gorm:"column:content_lang"`
	ParentID    idgen.ID `gorm:"column:parent_id"`
	Status      string   `gorm:"column:status"`
}

func (Reply) TableName() string { return "reply" }
