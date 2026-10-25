package webhook

import (
	"strings"
	"testing"
)

func TestValidateEvents(t *testing.T) {
	if err := validateEvents([]string{"reply.created", "report.created"}); err != nil {
		t.Errorf("valid events failed: %v", err)
	}
	if err := validateEvents(nil); err == nil {
		t.Error("empty should fail")
	}
	if err := validateEvents([]string{"unknown.event"}); err == nil {
		t.Error("unknown event should fail")
	}
	tooMany := make([]string, 11)
	for i := range tooMany {
		tooMany[i] = "reply.created"
	}
	if err := validateEvents(tooMany); err == nil {
		t.Error("too many events should fail")
	}
}

func TestValidateURL(t *testing.T) {
	t.Setenv("NEXFORUM_WEBHOOK_ALLOW_PRIVATE", "false")
	for _, ok := range []string{"https://example.com/hook", "http://example.com:8080/h"} {
		if err := validateURL(ok); err != nil {
			t.Errorf("%q should pass: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "ftp://example.com", "http://localhost/h", "http://127.0.0.1/h", "http://192.168.1.5/h", "http://10.0.0.1/h"} {
		if err := validateURL(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}

	t.Setenv("NEXFORUM_WEBHOOK_ALLOW_PRIVATE", "true")
	if err := validateURL("http://127.0.0.1:2727/hook"); err != nil {
		t.Errorf("private allowed should pass: %v", err)
	}
}

func TestSignature(t *testing.T) {
	body := []byte(`{"event":"reply.created"}`)
	s1 := signatureHeader("0123456789abcdef", body)
	s2 := signatureHeader("0123456789abcdef", body)
	if s1 != s2 || !strings.HasPrefix(s1, "sha256=") || len(s1) != len("sha256=")+64 {
		t.Errorf("signature unstable: %q vs %q", s1, s2)
	}
	if signatureHeader("other", body) == s1 {
		t.Error("different secret must produce different signature")
	}
}

func TestJoinSplitEvents(t *testing.T) {
	joined := joinEvents([]string{"reply.created", " reply.created ", "report.created", ""})
	if joined != "reply.created,report.created" {
		t.Errorf("join = %q", joined)
	}
	if got := splitEvents(joined); len(got) != 2 {
		t.Errorf("split = %v", got)
	}
}

func TestEventSubscribed(t *testing.T) {
	if !eventSubscribed("reply.created,report.created", "report.created") {
		t.Error("should be subscribed")
	}
	if eventSubscribed("reply.created", "report.created") {
		t.Error("should not be subscribed")
	}
}
