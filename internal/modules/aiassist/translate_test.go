package aiassist

import (
	"strings"
	"testing"

	"nexforum--git/internal/modules/topic"
)

func TestParseTranslationJSON(t *testing.T) {
	p, err := parseTranslationJSON(`{"title":"T","content":"C"}`)
	if err != nil || p.Title != "T" || p.Content != "C" {
		t.Fatalf("plain json: %+v, %v", p, err)
	}
	p, err = parseTranslationJSON("```json\n{\"title\":\"T2\",\"content\":\"C2\"}\n```")
	if err != nil || p.Title != "T2" {
		t.Fatalf("fenced json: %+v, %v", p, err)
	}
	for _, bad := range []string{"", "not json", `{"title":"","content":"C"}`, `{"title":"T","content":""}`} {
		if _, err := parseTranslationJSON(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}

func TestBuildTranslatePrompt(t *testing.T) {
	system, user := buildTranslatePrompt("en", &topic.Topic{Title: "中文标题", Content: "正文", ContentLang: "zh-Hans"})
	if !strings.Contains(system, "professional translator") || !strings.Contains(system, `"title"`) {
		t.Errorf("system prompt missing contract: %q", system)
	}
	for _, want := range []string{"Target language: en", "Title: 中文标题", "正文"} {
		if !strings.Contains(user, want) {
			t.Errorf("user prompt missing %q:\n%s", want, user)
		}
	}
}
