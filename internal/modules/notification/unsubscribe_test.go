package notification

import (
	"strings"
	"testing"
	"time"
)

func TestUnsubTokenRoundTrip(t *testing.T) {
	t.Setenv("NEXFORUM_UNSUBSCRIBE_SECRET", "test-secret-0123456789")
	tok := signUnsub(unsubPayload{UID: 11, TID: 2, Kind: unsubReply, Exp: time.Now().Add(time.Hour).Unix()})
	p, err := parseUnsub(tok)
	if err != nil || p.UID != 11 || p.TID != 2 || p.Kind != unsubReply {
		t.Fatalf("parse = %+v, %v", p, err)
	}
	if _, err := parseUnsub(tok[:len(tok)-1] + "0"); err == nil {
		t.Fatal("tampered token must fail")
	}
	expired := signUnsub(unsubPayload{UID: 11, Kind: unsubDigest, Exp: time.Now().Add(-time.Minute).Unix()})
	if _, err := parseUnsub(expired); err == nil {
		t.Fatal("expired token must fail")
	}
	if _, err := parseUnsub(""); err == nil {
		t.Fatal("empty token must fail")
	}
}

func TestUnsubscribeKindMapping(t *testing.T) {
	cases := map[string]string{
		TypeReplyCreated:      unsubReply,
		TypeMention:           unsubMention,
		TypeSubscriptionReply: unsubSubscription,
		TypeSubscriptionTopic: unsubSubscription,
		"digest":              unsubDigest,
		"email.verify":        "",
		"unknown":             "",
	}
	for in, want := range cases {
		if got := unsubscribeKind(in); got != want {
			t.Errorf("kind(%q) = %q, want %q", in, got, want)
		}
	}
	for _, kind := range []string{unsubReply, unsubMention, unsubSubscription, unsubDigest} {
		if _, ok := unsubscribeForm(kind); !ok {
			t.Errorf("form missing for %q", kind)
		}
	}
	if _, ok := unsubscribeForm("nope"); ok {
		t.Error("unknown kind must not map to a form")
	}
	for _, locale := range []string{"zh-CN", "en-US", "ja-JP", "ar-SA"} {
		if strings.TrimSpace(unsubscribeLabel(locale)) == "" {
			t.Errorf("empty label for %q", locale)
		}
	}
}
