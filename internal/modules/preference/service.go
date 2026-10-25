package preference

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"nexforum--git/pkg/idgen"
)

// 缺省偏好：未设置过的用户按英文 / UTC / 不声明内容语言 / 开启翻译。
var defaults = View{
	Locale:             "en",
	Timezone:           "UTC",
	ContentLangPref:    []LangPref{},
	TranslationEnable:  true,
	NotifyReplyInApp:   true,
	NotifyReplyEmail:   false, // 邮件通道未接入前默认关闭，避免造成"已发送"的误解
	NotifyMentionInApp: true,
	NotifyMentionEmail: false, // 未配置 SMTP 前默认关闭
	NotifyDMInApp:      true,
	// 订阅通知：站内默认开、邮件默认关，与回复/提及保持一致。
	NotifySubscriptionInApp: true,
	NotifySubscriptionEmail: false,
	NotifyDigestEmail:       false,
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func toView(m *Preference) *View {
	return &View{
		Locale:                  m.Locale,
		Timezone:                m.Timezone,
		ContentLangPref:         unmarshalLangPrefs(m.ContentLangPref),
		TranslationEnable:       m.TranslationEnable,
		NotifyReplyInApp:        m.NotifyReplyInApp,
		NotifyReplyEmail:        m.NotifyReplyEmail,
		NotifyMentionInApp:      m.NotifyMentionInApp,
		NotifyMentionEmail:      m.NotifyMentionEmail,
		NotifyDMInApp:           m.NotifyDMInApp,
		NotifySubscriptionInApp: m.NotifySubscriptionInApp,
		NotifySubscriptionEmail: m.NotifySubscriptionEmail,
		NotifyDigestEmail:       m.NotifyDigestEmail,
		UpdatedAt:               &m.UpdatedAt,
	}
}

func (s *Service) find(ctx context.Context, uid idgen.ID) (*Preference, error) {
	var m Preference
	err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// Get 返回当前用户偏好；从未设置过时返回默认值（不写库）。
func (s *Service) Get(ctx context.Context, uid idgen.ID) (*View, error) {
	m, err := s.find(ctx, uid)
	if err != nil {
		return nil, err
	}
	if m == nil {
		v := defaults
		v.ContentLangPref = []LangPref{}
		return &v, nil
	}
	return toView(m), nil
}

// Update 部分更新偏好并持久化（不存在则创建）。
func (s *Service) Update(ctx context.Context, uid idgen.ID, f UpdateForm) (*View, error) {
	// 先完成全部校验，任一失败都不产生写入。
	var (
		locale, tz  *string
		prefsJSON   *string
		translation *bool
	)
	if f.Locale != nil {
		v, err := validateLocale(*f.Locale)
		if err != nil {
			return nil, err
		}
		locale = &v
	}
	if f.Timezone != nil {
		v, err := validateTimezone(*f.Timezone)
		if err != nil {
			return nil, err
		}
		tz = &v
	}
	if f.ContentLangPref != nil {
		prefs, err := validateLangPrefs(*f.ContentLangPref)
		if err != nil {
			return nil, err
		}
		v := marshalLangPrefs(prefs)
		prefsJSON = &v
	}
	translation = f.TranslationEnable

	m, err := s.find(ctx, uid)
	if err != nil {
		return nil, err
	}
	if m == nil {
		m = &Preference{
			UserID:                  uid,
			Locale:                  defaults.Locale,
			Timezone:                defaults.Timezone,
			ContentLangPref:         "[]",
			TranslationEnable:       defaults.TranslationEnable,
			NotifyReplyInApp:        defaults.NotifyReplyInApp,
			NotifyReplyEmail:        defaults.NotifyReplyEmail,
			NotifyMentionInApp:      defaults.NotifyMentionInApp,
			NotifyMentionEmail:      defaults.NotifyMentionEmail,
			NotifyDMInApp:           defaults.NotifyDMInApp,
			NotifySubscriptionInApp: defaults.NotifySubscriptionInApp,
			NotifySubscriptionEmail: defaults.NotifySubscriptionEmail,
			NotifyDigestEmail:       defaults.NotifyDigestEmail,
		}
	}
	if locale != nil {
		m.Locale = *locale
	}
	if tz != nil {
		m.Timezone = *tz
	}
	if prefsJSON != nil {
		m.ContentLangPref = *prefsJSON
	}
	if translation != nil {
		m.TranslationEnable = *translation
	}
	if f.NotifyReplyInApp != nil {
		m.NotifyReplyInApp = *f.NotifyReplyInApp
	}
	if f.NotifyReplyEmail != nil {
		m.NotifyReplyEmail = *f.NotifyReplyEmail
	}
	if f.NotifyMentionInApp != nil {
		m.NotifyMentionInApp = *f.NotifyMentionInApp
	}
	if f.NotifyMentionEmail != nil {
		m.NotifyMentionEmail = *f.NotifyMentionEmail
	}
	if f.NotifyDMInApp != nil {
		m.NotifyDMInApp = *f.NotifyDMInApp
	}
	if f.NotifySubscriptionInApp != nil {
		m.NotifySubscriptionInApp = *f.NotifySubscriptionInApp
	}
	if f.NotifySubscriptionEmail != nil {
		m.NotifySubscriptionEmail = *f.NotifySubscriptionEmail
	}
	if f.NotifyDigestEmail != nil {
		m.NotifyDigestEmail = *f.NotifyDigestEmail
	}
	if err := s.db.WithContext(ctx).Save(m).Error; err != nil {
		return nil, err
	}
	return toView(m), nil
}
