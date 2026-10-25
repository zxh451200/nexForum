package reply

import (
	"context"
	"regexp"
	"strings"

	"gorm.io/gorm"

	"nexforum--git/core/tenant"
	"nexforum--git/internal/modules/notification"
	"nexforum--git/pkg/idgen"
)

// 提及：ASCII 词边界 + @username（框架用户名的允许字符：字母开头，字母/数字/下划线，3~32 位）。
// 用 ASCII 边界而不是 Unicode 字母，避免把中文里的 @ 当成邮箱而漏掉提及。
var mentionRe = regexp.MustCompile(`(^|[^A-Za-z0-9_@])@([A-Za-z][A-Za-z0-9_]{2,31})`)

const maxMentionsPerReply = 10

// extractMentions 提取去重后的用户名（大小写不敏感去重，保留首次出现的写法）。
func extractMentions(content string) []string {
	matches := mentionRe.FindAllStringSubmatch(content, -1)
	seen := make(map[string]bool, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		name := m[2]
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, name)
		if len(out) >= maxMentionsPerReply {
			break
		}
	}
	return out
}

// notifyMentions 解析内容中的 @username，给存在的同租户用户发提及通知（跳过触发者自己），
// 返回实际收到通知的用户 ID（供事务提交后入邮件队列）。
func (s *Service) notifyMentions(ctx context.Context, db *gorm.DB, actor idgen.ID,
	topicTitle, content string, replyID idgen.ID) ([]idgen.ID, error) {
	names := extractMentions(content)
	if len(names) == 0 {
		return nil, nil
	}
	lowered := make([]string, len(names))
	for i, n := range names {
		lowered[i] = strings.ToLower(n)
	}
	tid, _ := tenant.From(ctx)
	var users []struct {
		ID       idgen.ID `gorm:"column:id"`
		Username string   `gorm:"column:username"`
	}
	if err := db.WithContext(ctx).Table("sys_user").
		Select("id, username").
		Where("tenant_id = ? AND deleted_at IS NULL", int64(tid)).
		Where("LOWER(username) IN ?", lowered).
		Find(&users).Error; err != nil {
		return nil, err
	}
	notified := make([]idgen.ID, 0, len(users))
	for _, u := range users {
		if err := notification.Notify(ctx, db, u.ID, actor,
			notification.TypeMention, "有人提到了你",
			excerpt(topicTitle+"："+content, 120),
			notification.SubjectReply, replyID); err != nil {
			return nil, err
		}
		if u.ID != actor {
			notified = append(notified, u.ID)
		}
	}
	return notified, nil
}
