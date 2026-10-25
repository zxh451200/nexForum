package bookmark

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/pkg/idgen"
)

func TestReplyTitle(t *testing.T) {
	if got := replyTitle(""); got != fallbackReplyTitle {
		t.Errorf("empty = %q", got)
	}
	if got := replyTitle("  \n\t "); got != fallbackReplyTitle {
		t.Errorf("blank = %q", got)
	}
	if got := replyTitle("  第一行内容 \n"); got != "第一行内容" {
		t.Errorf("trim = %q", got)
	}
	long := strings.Repeat("字", replyTitleMax+5)
	got := replyTitle(long)
	if rs := []rune(got); len(rs) != replyTitleMax {
		t.Fatalf("rune length = %d, want %d", len(rs), replyTitleMax)
	}
	if !strings.HasPrefix(long, got) {
		t.Errorf("truncated result is not a prefix: %q", got)
	}
}

func TestParseTarget(t *testing.T) {
	tt, id, err := parseTarget(" TOPIC ", " 789 ")
	if err != nil || tt != TargetTopic || id != idgen.ID(789) {
		t.Fatalf("valid parse = %q %d %v", tt, id, err)
	}
	if tt, _, err := parseTarget("REPLY", "1"); err != nil || tt != TargetReply {
		t.Fatalf("reply normalize = %q, %v", tt, err)
	}
	bad := []struct{ typ, id string }{
		{"", "1"},
		{"wiki", "1"},
		{"topic", ""},
		{"topic", "0"},
		{"reply", "-2"},
		{"reply", "abc"},
	}
	for _, c := range bad {
		if _, _, err := parseTarget(c.typ, c.id); err == nil {
			t.Errorf("parseTarget(%q,%q) should fail", c.typ, c.id)
		}
	}
}

func TestNormalizeTargetType(t *testing.T) {
	cases := map[string]string{
		" topic ":  TargetTopic,
		"RePlY":    TargetReply,
		"":         "",
		" article": "article",
	}
	for in, want := range cases {
		if got := normalizeTargetType(in); got != want {
			t.Errorf("normalizeTargetType(%q) = %q, want %q", in, got, want)
		}
	}
	if validTargetType("wiki") || !validTargetType(TargetReply) {
		t.Error("validTargetType mismatch")
	}
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: e.Group("/api/v1")}
	module{}.Register(api, d)
}
