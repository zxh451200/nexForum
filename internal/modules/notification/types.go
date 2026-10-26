package notification

import (
	"context"

	"gorm.io/gorm"

	"nexforum--git/internal/modules/preference"
	"nexforum--git/pkg/idgen"
)

// 通知类型与来源对象类型（对外稳定字符串，客户端据此本地化展示）。
const (
	TypeReplyCreated       = "reply.created"
	TypeMention            = "mention.user"
	TypeDM                 = "dm.message"
	TypeSubscriptionReply  = "subscription.reply"
	TypeSubscriptionTopic  = "subscription.topic"
	TypeModerationDecision = "moderation.decision"

	SubjectReply        = "reply"
	SubjectConversation = "conversation"
	SubjectTopic        = "topic"
	SubjectReport       = "report"
)

// Notify 写入一条通知：收件人为空或与触发者相同时静默跳过（不自通知）。
// db 可传事务，保证与业务写入原子提交。
func Notify(ctx context.Context, db *gorm.DB, recipient, actor idgen.ID,
	notifType, title, content, subjectType string, subjectID idgen.ID) error {
	if recipient == 0 || recipient == actor {
		return nil
	}
	if !inAppAllowed(ctx, db, recipient, notifType) {
		return nil
	}
	n := &Notification{
		Title:       title,
		Content:     content,
		Type:        notifType,
		RecipientID: recipient,
		SubjectType: subjectType,
		SubjectID:   subjectID,
		ActorID:     actor,
	}
	return db.WithContext(ctx).Create(n).Error
}

// inAppAllowed 读取收件人偏好；通知不是关键路径，读失败时按允许处理（fail-open）。
func inAppAllowed(ctx context.Context, db *gorm.DB, recipient idgen.ID, notifType string) bool {
	prefs, err := preference.NewService(db).Get(ctx, recipient)
	if err != nil {
		return true
	}
	switch notifType {
	case TypeReplyCreated:
		return prefs.NotifyReplyInApp
	case TypeMention:
		return prefs.NotifyMentionInApp
	case TypeDM:
		return prefs.NotifyDMInApp
	case TypeSubscriptionReply, TypeSubscriptionTopic:
		return prefs.NotifySubscriptionInApp
	default:
		return true
	}
}

// RemoveBySubject 删除来源对象关联的通知（如回复被删除）。
func RemoveBySubject(ctx context.Context, db *gorm.DB, subjectType string, subjectIDs []int64) error {
	if len(subjectIDs) == 0 {
		return nil
	}
	return db.WithContext(ctx).
		Where("subject_type = ? AND subject_id IN ?", subjectType, subjectIDs).
		Delete(&Notification{}).Error
}
