package preference

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Preference 对应表 user_preference：每个用户一行，按租户隔离。
type Preference struct {
	database.TenantModel
	UserID             idgen.ID `gorm:"column:user_id"`
	Locale             string   `gorm:"column:locale"`
	Timezone           string   `gorm:"column:timezone"`
	ContentLangPref    string   `gorm:"column:content_lang_pref"` // JSON 数组文本
	TranslationEnable  bool     `gorm:"column:translation_enable"`
	NotifyReplyInApp   bool     `gorm:"column:notify_reply_inapp"`
	NotifyReplyEmail   bool     `gorm:"column:notify_reply_email"`
	NotifyMentionInApp bool     `gorm:"column:notify_mention_inapp"`
	NotifyMentionEmail bool     `gorm:"column:notify_mention_email"`
	NotifyDMInApp      bool     `gorm:"column:notify_dm_inapp"`
	// 主题/分类订阅通知：站内与邮件分别控制。
	NotifySubscriptionInApp bool `gorm:"column:notify_subscription_inapp"`
	NotifySubscriptionEmail bool `gorm:"column:notify_subscription_email"`
	NotifyDigestEmail       bool `gorm:"column:notify_digest_email"`
}

func (Preference) TableName() string { return "user_preference" }
