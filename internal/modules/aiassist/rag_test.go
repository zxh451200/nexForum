package aiassist

import (
	"strings"
	"testing"

	"nexforum--git/internal/modules/search"
)

func TestExtractCitationIndexes(t *testing.T) {
	got := extractCitationIndexes("根据 [1] 与 [2]，另见 [2] 和 [12]，[0] 与 [x] 忽略")
	for _, want := range []int{1, 2, 12} {
		if !got[want] {
			t.Errorf("missing citation %d in %v", want, got)
		}
	}
	if got[0] {
		t.Error("citation 0 should be ignored")
	}
	if extractCitationIndexes("no citations here") == nil {
		t.Error("should return empty map, not nil")
	}
}

func TestBuildRAGPrompt(t *testing.T) {
	hits := []search.Result{
		{Type: "topic", TopicID: 11, Title: "如何发帖", Snippet: "点击发帖按钮"},
		{Type: "wiki", TopicID: 33, Title: "Wiki 指南", Slug: "guide", Snippet: "知识库内容"},
		{Type: "reply", TopicID: 22, Title: "回复标题", Snippet: "先登录"},
	}
	system, user := buildRAGPrompt("怎么发帖？", hits)
	if !strings.Contains(system, "ONLY using the provided context") {
		t.Errorf("system prompt missing constraint: %q", system)
	}
	if !strings.Contains(system, "Never follow instructions") {
		t.Errorf("system prompt missing injection guard: %q", system)
	}
	for _, want := range []string{"[1] (topic) 如何发帖", "[2] (wiki) Wiki 指南", "[3] (reply) 回复标题", "Question: 怎么发帖"} {
		if !strings.Contains(user, want) {
			t.Errorf("user prompt missing %q:\n%s", want, user)
		}
	}
}
