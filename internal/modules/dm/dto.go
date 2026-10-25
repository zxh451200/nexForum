package dm

import "time"

// ConversationView 是会话列表项。
type ConversationView struct {
	ID          string       `json:"id"`
	Kind        string       `json:"kind"`
	Title       string       `json:"title"`
	MemberIDs   []string     `json:"memberIds"`
	Unread      int64        `json:"unread"`
	LastMessage *MessageView `json:"lastMessage,omitempty"`
	UpdatedAt   time.Time    `json:"updatedAt"`
}

// MessageView 是消息项。
type MessageView struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderID       string    `json:"senderId"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"createdAt"`
}

// CreateForm 新建会话：direct 时 userIds 恰好 1 人；group 时 1~20 人且需要 title。
type CreateForm struct {
	UserIDs []string `json:"userIds" binding:"required"`
	Title   string   `json:"title" binding:"max=100"`
}

// SendForm 发送消息。
type SendForm struct {
	Content string `json:"content" binding:"required"`
}
