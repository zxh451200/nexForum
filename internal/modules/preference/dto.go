package preference

import "time"

// LangPref 是内容语言偏好的一项：BCP 47 标签 + 权重（0~1）。
type LangPref struct {
	Lang   string  `json:"lang"`
	Weight float64 `json:"weight"`
}

// View 是偏好的返回结构；缺省用户返回默认值而不落库。
type View struct {
	Locale                  string     `json:"locale"`
	Timezone                string     `json:"timezone"`
	ContentLangPref         []LangPref `json:"contentLangPref"`
	TranslationEnable       bool       `json:"translationEnable"`
	NotifyReplyInApp        bool       `json:"notifyReplyInApp"`
	NotifyReplyEmail        bool       `json:"notifyReplyEmail"`
	NotifyMentionInApp      bool       `json:"notifyMentionInApp"`
	NotifyMentionEmail      bool       `json:"notifyMentionEmail"`
	NotifyDMInApp           bool       `json:"notifyDmInApp"`
	NotifySubscriptionInApp bool       `json:"notifySubscriptionInApp"`
	NotifySubscriptionEmail bool       `json:"notifySubscriptionEmail"`
	NotifyDigestEmail       bool       `json:"notifyDigestEmail"`
	UpdatedAt               *time.Time `json:"updatedAt,omitempty"`
}

// UpdateForm 是部分更新请求；字段为 nil 表示不修改。
type UpdateForm struct {
	Locale                  *string     `json:"locale"`
	Timezone                *string     `json:"timezone"`
	ContentLangPref         *[]LangPref `json:"contentLangPref"`
	TranslationEnable       *bool       `json:"translationEnable"`
	NotifyReplyInApp        *bool       `json:"notifyReplyInApp"`
	NotifyReplyEmail        *bool       `json:"notifyReplyEmail"`
	NotifyMentionInApp      *bool       `json:"notifyMentionInApp"`
	NotifyMentionEmail      *bool       `json:"notifyMentionEmail"`
	NotifyDMInApp           *bool       `json:"notifyDmInApp"`
	NotifySubscriptionInApp *bool       `json:"notifySubscriptionInApp"`
	NotifySubscriptionEmail *bool       `json:"notifySubscriptionEmail"`
	NotifyDigestEmail       *bool       `json:"notifyDigestEmail"`
}
