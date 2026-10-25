package mail

import (
	"html"
	"strings"
)

// 通知类型（与 notification 包的常量保持一致，避免循环依赖）。
const (
	KindReply             = "reply.created"
	KindMention           = "mention.user"
	KindSubscriptionReply = "subscription.reply"
	KindSubscriptionTopic = "subscription.topic"
	KindDigest            = "digest"
	KindEmailVerify       = "email.verify"
)

// IsChineseLocale 只按语言前缀判断，兼容 zh-Hans / zh-Hant / zh。
func IsChineseLocale(locale string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(locale)), "zh")
}

func localeGroup(locale string) string {
	l := strings.ToLower(strings.TrimSpace(locale))
	switch {
	case strings.HasPrefix(l, "zh"):
		return "zh"
	case strings.HasPrefix(l, "ja"):
		return "ja"
	case strings.HasPrefix(l, "ar"):
		return "ar"
	default:
		return "en"
	}
}

type message struct {
	subject string
	lead    string
	lang    string
	rtl     bool
}

var messages = map[string]map[string]message{
	"zh": {
		KindMention:           {subject: "有人提到了你", lead: "有人在社区回复中提到了你：", lang: "zh"},
		KindReply:             {subject: "收到新回复", lead: "你的主题收到了新回复：", lang: "zh"},
		KindSubscriptionReply: {subject: "订阅的主题有新回复", lead: "你订阅的主题有新回复：", lang: "zh"},
		KindSubscriptionTopic: {subject: "订阅的分类有新主题", lead: "你订阅的分类有新主题：", lang: "zh"},
		KindDigest:            {subject: "社区摘要", lead: "你订阅的社区动态摘要：", lang: "zh"},
		KindEmailVerify:       {subject: "请验证邮箱", lead: "请打开以下链接验证邮箱：", lang: "zh"},
	},
	"en": {
		KindMention:           {subject: "You were mentioned", lead: "Someone mentioned you in a reply:", lang: "en"},
		KindReply:             {subject: "New reply to your topic", lead: "Your topic received a new reply:", lang: "en"},
		KindSubscriptionReply: {subject: "New reply in a subscribed topic", lead: "A topic you subscribed to has a new reply:", lang: "en"},
		KindSubscriptionTopic: {subject: "New topic in a subscribed category", lead: "A category you subscribed to has a new topic:", lang: "en"},
		KindDigest:            {subject: "Community digest", lead: "Your community digest:", lang: "en"},
		KindEmailVerify:       {subject: "Verify your email", lead: "Open this link to verify your email:", lang: "en"},
	},
	"ja": {
		KindMention:           {subject: "あなたがメンションされました", lead: "コミュニティの返信であなたがメンションされました：", lang: "ja"},
		KindReply:             {subject: "新しい返信", lead: "あなたのトピックに新しい返信があります：", lang: "ja"},
		KindSubscriptionReply: {subject: "購読中のトピックに新着返信", lead: "購読中のトピックに新しい返信があります：", lang: "ja"},
		KindSubscriptionTopic: {subject: "購読中のカテゴリに新着トピック", lead: "購読中のカテゴリに新しいトピックがあります：", lang: "ja"},
		KindDigest:            {subject: "コミュニティダイジェスト", lead: "購読中のコミュニティ動向：", lang: "ja"},
		KindEmailVerify:       {subject: "メールアドレスの確認", lead: "次のリンクでメールアドレスを確認してください：", lang: "ja"},
	},
	"ar": {
		KindMention:           {subject: "تمت الإشارة إليك", lead: "أشار إليك شخص ما في رد:", lang: "ar", rtl: true},
		KindReply:             {subject: "رد جديد على موضوعك", lead: "تلقى موضوعك ردًا جديدًا:", lang: "ar", rtl: true},
		KindSubscriptionReply: {subject: "رد جديد في موضوع مشترك", lead: "يوجد رد جديد في موضوع اشتركت به:", lang: "ar", rtl: true},
		KindSubscriptionTopic: {subject: "موضوع جديد في فئة مشتركة", lead: "يوجد موضوع جديد في فئة اشتركت بها:", lang: "ar", rtl: true},
		KindDigest:            {subject: "ملخص المجتمع", lead: "ملخص نشاط المجتمع الذي تشترك به:", lang: "ar", rtl: true},
		KindEmailVerify:       {subject: "تحقق من بريدك الإلكتروني", lead: "افتح الرابط التالي للتحقق من بريدك:", lang: "ar", rtl: true},
	},
}

// Render 渲染主题与正文（纯文本 + 简单 HTML）；正文做 HTML 转义。
func Render(locale, kind, title, content string) (subject, text, htmlBody string) {
	m, ok := messages[localeGroup(locale)][kind]
	if !ok {
		m = messages["en"][kind]
		if m.subject == "" {
			m = messages["en"][KindReply]
		}
	}
	subject = m.subject
	text = m.lead + "\n\n" + title + "\n\n" + content
	dir := "ltr"
	if m.rtl {
		dir = "rtl"
	}
	htmlBody = `<div dir="` + dir + `" lang="` + m.lang + `"><p>` + m.lead +
		`</p><p><strong>` + html.EscapeString(title) + `</strong></p><p>` + html.EscapeString(content) + `</p></div>`
	return subject, text, htmlBody
}
