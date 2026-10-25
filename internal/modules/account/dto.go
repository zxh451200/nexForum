package account

import (
	"time"

	"nexforum--git/internal/modules/preference"
	"nexforum--git/pkg/idgen"
)

// 导出上限：避免单次导出拖垮服务；超出时 Truncated=true。
const exportLimit = 1000

type TopicExport struct {
	ID        idgen.ID  `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ReplyExport struct {
	ID        idgen.ID  `json:"id"`
	TopicID   idgen.ID  `json:"topicId"`
	Content   string    `json:"content"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

// Export 是本人数据的导出结构（只含自己的内容，租户内的数据）。
type Export struct {
	ExportedAt        time.Time        `json:"exportedAt"`
	Truncated         bool             `json:"truncated"`
	Preferences       *preference.View `json:"preferences"`
	Topics            []TopicExport    `json:"topics"`
	Replies           []ReplyExport    `json:"replies"`
	NotificationCount int64            `json:"notificationCount"`
}

// DeleteResult 是自助删除的结果；账号行需管理员在框架内关闭。
type DeleteResult struct {
	TopicsDeleted         int64 `json:"topicsDeleted"`
	RepliesDeleted        int64 `json:"repliesDeleted"`
	NotificationsDeleted  int64 `json:"notificationsDeleted"`
	PreferencesDeleted    bool  `json:"preferencesDeleted"`
	AccountClosurePending bool  `json:"accountClosurePending"`
}

// DeletionStatus 是注销请求状态。
type DeletionStatus struct {
	Requested   bool       `json:"requested"`
	Status      string     `json:"status"`
	RequestedAt *time.Time `json:"requestedAt,omitempty"`
}
