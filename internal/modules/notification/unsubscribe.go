package notification

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"nexforum--git/core/tenant"
	"nexforum--git/internal/modules/preference"
	"nexforum--git/pkg/idgen"
)

// 退订类别与偏好开关的映射。
const (
	unsubReply        = "reply"
	unsubMention      = "mention"
	unsubSubscription = "subscription"
	unsubDigest       = "digest"
)

func unsubscribeKind(noticeKind string) string {
	switch noticeKind {
	case TypeReplyCreated:
		return unsubReply
	case TypeMention:
		return unsubMention
	case TypeSubscriptionReply, TypeSubscriptionTopic:
		return unsubSubscription
	case "digest":
		return unsubDigest
	default:
		return ""
	}
}

func unsubscribeForm(kind string) (preference.UpdateForm, bool) {
	off := false
	switch kind {
	case unsubReply:
		return preference.UpdateForm{NotifyReplyEmail: &off}, true
	case unsubMention:
		return preference.UpdateForm{NotifyMentionEmail: &off}, true
	case unsubSubscription:
		return preference.UpdateForm{NotifySubscriptionEmail: &off}, true
	case unsubDigest:
		return preference.UpdateForm{NotifyDigestEmail: &off}, true
	default:
		return preference.UpdateForm{}, false
	}
}

func unsubscribeLabel(locale string) string {
	switch {
	case strings.HasPrefix(locale, "zh"):
		return "不想再收到这类邮件？点此退订"
	case strings.HasPrefix(locale, "ja"):
		return "この種のメールが不要な場合はこちらから配信停止できます"
	case strings.HasPrefix(locale, "ar"):
		return "لإلغاء الاشتراك في هذه الرسائل اضغط هنا"
	default:
		return "Unsubscribe from these emails"
	}
}

type unsubPayload struct {
	UID  uint64 `json:"u"`
	TID  uint64 `json:"t"`
	Kind string `json:"k"`
	Exp  int64  `json:"e"`
}

var (
	unsubOnce   sync.Once
	unsubSecret []byte
)

func unsubKey() []byte {
	unsubOnce.Do(func() {
		if v := strings.TrimSpace(os.Getenv("NEXFORUM_UNSUBSCRIBE_SECRET")); v != "" {
			unsubSecret = []byte(v)
			return
		}
		path := filepath.Join("data", "unsubscribe.secret")
		if raw, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(raw))) >= 16 {
			unsubSecret = []byte(strings.TrimSpace(string(raw)))
			return
		}
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			unsubSecret = []byte("nexforum-unsubscribe-fallback")
			return
		}
		_ = os.MkdirAll("data", 0o755)
		_ = os.WriteFile(path, []byte(hex.EncodeToString(buf)), 0o600)
		unsubSecret = buf
	})
	return unsubSecret
}

func signUnsub(p unsubPayload) string {
	raw, _ := json.Marshal(p)
	body := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, unsubKey())
	mac.Write([]byte(body))
	return body + "." + hex.EncodeToString(mac.Sum(nil))
}

func parseUnsub(token string) (unsubPayload, error) {
	var p unsubPayload
	parts := strings.SplitN(strings.TrimSpace(token), ".", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return p, errors.New("bad token")
	}
	mac := hmac.New(sha256.New, unsubKey())
	mac.Write([]byte(parts[0]))
	want := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(want), []byte(parts[1])) {
		return p, errors.New("bad signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || json.Unmarshal(raw, &p) != nil {
		return p, errors.New("bad payload")
	}
	if p.UID == 0 || p.Kind == "" {
		return p, errors.New("bad payload")
	}
	if p.Exp > 0 && time.Now().UTC().Unix() > p.Exp {
		return p, errors.New("expired")
	}
	return p, nil
}

// UnsubscribeURL 为通知邮件生成退订链接；未知类别返回空串（如邮箱验证邮件）。
func UnsubscribeURL(ctx context.Context, uid idgen.ID, noticeKind string) string {
	kind := unsubscribeKind(noticeKind)
	if kind == "" || uid == 0 {
		return ""
	}
	base := strings.TrimRight(os.Getenv("NEXFORUM_PUBLIC_BASE_URL"), "/")
	if base == "" {
		return ""
	}
	tid, _ := tenant.From(ctx)
	token := signUnsub(unsubPayload{
		UID: uint64(int64(uid)), TID: uint64(int64(tid)), Kind: kind,
		Exp: time.Now().UTC().Add(180 * 24 * time.Hour).Unix(),
	})
	return base + "/api/v1/public/email/unsubscribe?token=" + token
}

// Unsubscribe 校验 token 并关闭对应邮件开关；返回受影响用户的 locale 供结果页本地化。
func (s *Service) Unsubscribe(ctx context.Context, token string) (bool, string, error) {
	p, err := parseUnsub(token)
	if err != nil {
		return false, "", err
	}
	form, ok := unsubscribeForm(p.Kind)
	if !ok {
		return false, "", errors.New("unknown kind")
	}
	uid := idgen.ID(int64(p.UID))
	tctx := ctx
	if p.TID != 0 {
		tctx = tenant.With(ctx, idgen.ID(int64(p.TID)))
	}
	svc := preference.NewService(s.db)
	view, err := svc.Update(tctx, uid, form)
	if err != nil {
		return false, "", err
	}
	locale := "en"
	if view != nil && view.Locale != "" {
		locale = view.Locale
	}
	return true, locale, nil
}
