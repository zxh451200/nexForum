package follow

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/pkg/idgen"
)

func TestNormalizeTargetType(t *testing.T) {
	cases := map[string]string{
		" USER ":  TargetUser,
		"Topic":   TargetTopic,
		"":        "",
		"article": "article",
	}
	for in, want := range cases {
		if got := normalizeTargetType(in); got != want {
			t.Errorf("normalizeTargetType(%q) = %q, want %q", in, got, want)
		}
	}
	if validTargetType("wiki") || !validTargetType(TargetUser) || !validTargetType(TargetTopic) {
		t.Error("validTargetType mismatch")
	}
}

func TestParseTarget(t *testing.T) {
	tt, id, err := parseTarget(" USER ", " 123 ")
	if err != nil || tt != TargetUser || id != idgen.ID(123) {
		t.Fatalf("valid parse = %q %d %v", tt, id, err)
	}
	bad := []struct{ typ, id string }{
		{"", "1"},
		{"wiki", "1"},
		{"user", ""},
		{"user", "0"},
		{"topic", "-1"},
		{"topic", "abc"},
	}
	for _, c := range bad {
		if _, _, err := parseTarget(c.typ, c.id); err == nil {
			t.Errorf("parseTarget(%q,%q) should fail", c.typ, c.id)
		}
	}
}

func TestFollowTitleFallback(t *testing.T) {
	if got := followTitle("  主题标题 ", "9"); got != "主题标题" {
		t.Errorf("trim = %q", got)
	}
	if got := followTitle("   ", "9"); got != "9" {
		t.Errorf("fallback = %q", got)
	}
	if got := followTitle("", "9"); got != "9" {
		t.Errorf("empty fallback = %q", got)
	}
	if got := followTitle(strings.Repeat("a", 3), "9"); got != "aaa" {
		t.Errorf("plain = %q", got)
	}
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: e.Group("/api/v1")}
	module{}.Register(api, d)
}
