package subscription

import (
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/pkg/idgen"
)

func TestParseTarget(t *testing.T) {
	tt, id, err := parseTarget(" TOPIC ", " 789 ")
	if err != nil || tt != TargetTopic || id != idgen.ID(789) {
		t.Fatalf("valid parse = %q %d %v", tt, id, err)
	}
	if tt, _, err := parseTarget("CATEGORY", "1"); err != nil || tt != TargetCategory {
		t.Fatalf("category normalize = %q, %v", tt, err)
	}
	bad := []struct{ typ, id string }{
		{"", "1"},
		{"reply", "1"},
		{"topic", ""},
		{"topic", "0"},
		{"category", "-2"},
		{"category", "abc"},
	}
	for _, c := range bad {
		if _, _, err := parseTarget(c.typ, c.id); err == nil {
			t.Errorf("parseTarget(%q,%q) should fail", c.typ, c.id)
		}
	}
}

func TestNotificationContent(t *testing.T) {
	if got := notificationContent("主题标题", "摘要正文"); got != "摘要正文" {
		t.Errorf("excerpt should win, got %q", got)
	}
	if got := notificationContent("  主题标题 ", "  "); got != "主题标题" {
		t.Errorf("blank excerpt should fall back to title, got %q", got)
	}
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: e.Group("/api/v1")}
	module{}.Register(api, d)

	found := map[string]bool{}
	for _, r := range e.Routes() {
		found[r.Method+" "+r.Path] = true
	}
	for _, want := range []string{
		"PUT /api/v1/subscriptions",
		"DELETE /api/v1/subscriptions",
		"GET /api/v1/subscriptions/status",
		"GET /api/v1/subscriptions/mine",
	} {
		if !found[want] {
			t.Errorf("missing route %s", want)
		}
	}
}
