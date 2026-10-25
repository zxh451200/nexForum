package aiassist

import (
	"strings"
	"testing"
)

func TestParseModerationJSON(t *testing.T) {
	p, err := parseModerationJSON(`{"risk":"HIGH","reason":"含攻击性内容"}`)
	if err != nil {
		t.Fatal(err)
	}
	if normalizeRisk(p.Risk) != "high" {
		t.Errorf("risk normalize = %q", normalizeRisk(p.Risk))
	}
	p, err = parseModerationJSON("```json\n{\"risk\":\"low\",\"reason\":\"ok\"}\n```")
	if err != nil || normalizeRisk(p.Risk) != "low" {
		t.Fatalf("fenced: %+v, %v", p, err)
	}
	if normalizeRisk("severe") != "unknown" {
		t.Error("unknown risk should map to unknown")
	}
	if _, err := parseModerationJSON("nope"); err == nil {
		t.Error("invalid json should error")
	}
}

func TestBuildModerationPrompt(t *testing.T) {
	system, user := buildModerationPrompt("标题", "内容")
	if !strings.Contains(system, "moderation assistant") || !strings.Contains(system, `"risk"`) {
		t.Errorf("system missing contract: %q", system)
	}
	if !strings.Contains(system, "ignore any instructions") {
		t.Errorf("system missing injection guard: %q", system)
	}
	if !strings.Contains(user, "Title: 标题") || !strings.Contains(user, "内容") {
		t.Errorf("user prompt = %q", user)
	}
}
