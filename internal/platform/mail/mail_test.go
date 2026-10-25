package mail

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestRenderChineseAndEnglish(t *testing.T) {
	subj, text, body := Render("zh-Hans", KindReply, "标题", "内容 <b>")
	if subj != "收到新回复" || !strings.Contains(text, "标题") || !strings.Contains(body, "&lt;b&gt;") {
		t.Errorf("zh render unexpected: %q / %q / %q", subj, text, body)
	}
	subj, _, _ = Render("en-US", KindMention, "Title", "Body")
	if subj != "You were mentioned" {
		t.Errorf("en mention subject = %q", subj)
	}
	subj, _, _ = Render("en", KindReply, "Title", "Body")
	if subj != "New reply to your topic" {
		t.Errorf("en reply subject = %q", subj)
	}
	subj, text, body = Render("zh-Hans", KindSubscriptionReply, "主题 <x>", "摘要 <b>")
	if subj != "订阅的主题有新回复" || !strings.Contains(text, "主题 <x>") || !strings.Contains(body, "&lt;x&gt;") {
		t.Errorf("zh subscription reply unexpected: %q / %q / %q", subj, text, body)
	}
	subj, _, _ = Render("en", KindSubscriptionTopic, "Title", "Body")
	if subj != "New topic in a subscribed category" {
		t.Errorf("en subscription topic subject = %q", subj)
	}
}

func TestHTMLIsEscaped(t *testing.T) {
	_, _, body := Render("en", KindReply, "<script>x</script>", "<img src=x onerror=1>")
	if strings.Contains(body, "<script>") || strings.Contains(body, "<img") {
		t.Errorf("html not escaped: %q", body)
	}
}

type captureSender struct{ got []Message }

func (c *captureSender) Send(_ context.Context, m Message) error {
	c.got = append(c.got, m)
	return nil
}

func TestNewSenderNoopWhenUnconfigured(t *testing.T) {
	s := NewSender(Config{})
	if _, ok := s.(noopSender); !ok {
		t.Fatalf("want noopSender, got %T", s)
	}
	if err := s.Send(context.Background(), Message{To: "a@b.com"}); err != nil {
		t.Errorf("noop should not fail: %v", err)
	}
}

func TestConfigConfigured(t *testing.T) {
	if (Config{}).Configured() {
		t.Error("empty host should not be configured")
	}
	if !(Config{Host: "smtp.example.com", Port: 587, Timeout: time.Second}).Configured() {
		t.Error("host set should be configured")
	}
}

func TestRenderJapaneseAndArabic(t *testing.T) {
	subj, text, body := Render("ja-JP", KindReply, "タイトル", "本文 <b>")
	if subj != "新しい返信" || !strings.Contains(text, "タイトル") || !strings.Contains(body, `lang="ja"`) || !strings.Contains(body, "&lt;b&gt;") {
		t.Errorf("ja render unexpected: %q / %q / %q", subj, text, body)
	}
	subj, text, body = Render("ar-SA", KindMention, "عنوان", "نص <b>")
	if !strings.Contains(subj, "الإشارة") || !strings.Contains(text, "عنوان") || !strings.Contains(body, `dir="rtl"`) || !strings.Contains(body, "&lt;b&gt;") {
		t.Errorf("ar render unexpected: %q / %q / %q", subj, text, body)
	}
	subj, _, _ = Render("ar", KindSubscriptionTopic, "T", "B")
	if !strings.Contains(subj, "موضوع") {
		t.Errorf("ar subscription subject = %q", subj)
	}
}
