package dm

import (
	"time"

	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Conversation 对应表 dm_conversation。
type Conversation struct {
	database.TenantModel
	Kind          string     `gorm:"column:kind"`
	Title         string     `gorm:"column:title"`
	CreatedBy     idgen.ID   `gorm:"column:created_by"`
	LastMessageAt *time.Time `gorm:"column:last_message_at"`
}

func (Conversation) TableName() string { return "dm_conversation" }

// Member 对应表 dm_member：last_read_at 用于未读计数。
type Member struct {
	database.TenantModel
	ConversationID idgen.ID   `gorm:"column:conversation_id"`
	UserID         idgen.ID   `gorm:"column:user_id"`
	LastReadAt     *time.Time `gorm:"column:last_read_at"`
}

func (Member) TableName() string { return "dm_member" }

// Message 对应表 dm_message。
type Message struct {
	database.TenantModel
	ConversationID idgen.ID `gorm:"column:conversation_id"`
	SenderID       idgen.ID `gorm:"column:sender_id"`
	Content        string   `gorm:"column:content"`
}

func (Message) TableName() string { return "dm_message" }
