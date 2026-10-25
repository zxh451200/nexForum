// Package block 提供用户屏蔽能力：屏蔽后，被屏蔽者的公开内容由前端按列表过滤展示，
// 私信模块复用 BlockedIDs 阻止与被屏蔽用户建立直聊或继续发送消息。
// 模型嵌入 TenantModel（多租户 + 雪花 ID），表名按业务表约定使用 biz_ 前缀。
package block

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Block 对应表 biz_block：同一屏蔽者对同一用户只允许一条记录。
type Block struct {
	database.TenantModel
	BlockerID idgen.ID `gorm:"column:blocker_id"`
	BlockedID idgen.ID `gorm:"column:blocked_id"`
}

func (Block) TableName() string { return "biz_block" }
