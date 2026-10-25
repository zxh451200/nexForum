package subscription

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"nexforum--git/internal/modules/notification"
	"nexforum--git/pkg/idgen"
)

// NotifyTopicReply 在回复事务内给主题订阅者写站内通知（跳过触发者本人），
// 返回收件人 ID 供事务提交后入邮件队列。
// 通知是否落库由 notification.Notify 读取收件人的 notify_subscription_inapp 决定；
// 返回值包含全部订阅者，邮件开关在发送时再按 notify_subscription_email 判断。
func NotifyTopicReply(ctx context.Context, db *gorm.DB, topicID idgen.ID, topicTitle string,
	actorID, replyID idgen.ID, excerpt string) ([]idgen.ID, error) {
	recipients, err := subscribers(ctx, db, TargetTopic, topicID, actorID)
	if err != nil {
		return nil, err
	}
	content := notificationContent(topicTitle, excerpt)
	for _, uid := range recipients {
		if err := notification.Notify(ctx, db, uid, actorID,
			notification.TypeSubscriptionReply, "订阅的主题有新回复", content,
			notification.SubjectReply, replyID); err != nil {
			return nil, err
		}
	}
	return recipients, nil
}

// NotifyCategoryTopic 在主题创建事务内给分类订阅者写站内通知（跳过作者本人），
// 返回收件人 ID 供事务提交后入邮件队列。
func NotifyCategoryTopic(ctx context.Context, db *gorm.DB, categoryID idgen.ID, topicTitle string,
	topicID, actorID idgen.ID, excerpt string) ([]idgen.ID, error) {
	recipients, err := subscribers(ctx, db, TargetCategory, categoryID, actorID)
	if err != nil {
		return nil, err
	}
	content := notificationContent(topicTitle, excerpt)
	for _, uid := range recipients {
		if err := notification.Notify(ctx, db, uid, actorID,
			notification.TypeSubscriptionTopic, "订阅的分类有新主题", content,
			notification.SubjectTopic, topicID); err != nil {
			return nil, err
		}
	}
	return recipients, nil
}

// subscribers 查询目标的订阅者并排除触发者；结果去重，顺序稳定。
func subscribers(ctx context.Context, db *gorm.DB, targetType string, targetID, actor idgen.ID) ([]idgen.ID, error) {
	var ids []idgen.ID
	if err := db.WithContext(ctx).Model(&Subscription{}).
		Where("target_type = ? AND target_id = ? AND user_id <> ?", targetType, int64(targetID), int64(actor)).
		Order("id ASC").
		Pluck("user_id", &ids).Error; err != nil {
		return nil, err
	}
	seen := make(map[idgen.ID]bool, len(ids))
	out := make([]idgen.ID, 0, len(ids))
	for _, id := range ids {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, nil
}

// notificationContent 优先使用调用方给出的摘要（含主题标题），为空时退回标题。
func notificationContent(topicTitle, excerpt string) string {
	if s := strings.TrimSpace(excerpt); s != "" {
		return s
	}
	return strings.TrimSpace(topicTitle)
}
