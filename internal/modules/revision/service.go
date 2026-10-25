package revision

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"nexforum--git/pkg/idgen"
)

const (
	// TargetTopic / TargetReply 是允许记录快照的目标类型白名单。
	TargetTopic = "topic"
	TargetReply = "reply"

	// listLimit 是编辑历史接口单次返回的最大条数。
	listLimit = 100
)

// Item 是编辑历史接口的返回项，字段名与前端约定一致。
type Item struct {
	ID        idgen.ID  `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Status    string    `json:"status"`
	EditorID  idgen.ID  `json:"editorId"`
	CreatedAt time.Time `json:"createdAt"`
}

// ValidTarget 判断 targetType 是否在快照白名单内。
func ValidTarget(targetType string) bool {
	return targetType == TargetTopic || targetType == TargetReply
}

// Changed 判断标题、正文、状态是否有任一变化；内容相同的保存不产生历史。
func Changed(oldTitle, newTitle, oldContent, newContent, oldStatus, newStatus string) bool {
	return oldTitle != newTitle || oldContent != newContent || oldStatus != newStatus
}

// Record 插入一条编辑前的快照。
// 空 / 未知的 targetType、无效目标 ID 或编辑者 ID 直接返回 nil（不记录）；
// 写入失败返回 error，由调用方记录日志，且不应因此回滚已经进行的业务更新。
func Record(ctx context.Context, db *gorm.DB, targetType string, targetID, editorID idgen.ID, title, content, status string) error {
	if !ValidTarget(targetType) || targetID <= 0 || editorID <= 0 {
		return nil
	}
	if db == nil {
		return errors.New("revision: nil db")
	}
	m := Revision{
		TargetType: targetType,
		TargetID:   targetID,
		EditorID:   editorID,
		Title:      title,
		Content:    content,
		Status:     status,
	}
	return db.WithContext(ctx).Create(&m).Error
}

// List 按 id 倒序返回某个目标最近的编辑快照（最多 100 条）。
// 目标类型非法或 ID 无效时返回空数组而不是错误，方便接口直接输出 []。
func List(ctx context.Context, db *gorm.DB, targetType string, targetID idgen.ID) ([]Item, error) {
	out := make([]Item, 0, 16)
	if !ValidTarget(targetType) || targetID <= 0 || db == nil {
		return out, nil
	}
	rows := make([]Revision, 0, 16)
	err := db.WithContext(ctx).
		Where("target_type = ? AND target_id = ?", targetType, int64(targetID)).
		Order("id DESC").
		Limit(listLimit).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for i := range rows {
		out = append(out, Item{
			ID:        rows[i].ID,
			Title:     rows[i].Title,
			Content:   rows[i].Content,
			Status:    rows[i].Status,
			EditorID:  rows[i].EditorID,
			CreatedAt: rows[i].CreatedAt,
		})
	}
	return out, nil
}
