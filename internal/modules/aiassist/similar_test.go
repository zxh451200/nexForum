package aiassist

import (
	"strings"
	"testing"

	"nexforum--git/internal/modules/search"
)

func TestParseSimilarJSON(t *testing.T) {
	p, err := parseSimilarJSON(`{"matches":[{"index":1,"reason":"重复"}]}`)
	if err != nil || len(p.Matches) != 1 || p.Matches[0].Reason != "重复" {
		t.Fatalf("plain: %+v, %v", p, err)
	}
	p, err = parseSimilarJSON("```json\n{\"matches\":[]}\n```")
	if err != nil || len(p.Matches) != 0 {
		t.Fatalf("fenced empty: %+v, %v", p, err)
	}
	if _, err := parseSimilarJSON("not json"); err == nil {
		t.Error("invalid json should error")
	}
}

func TestBuildSimilarPrompt(t *testing.T) {
	system, user := buildSimilarPrompt("新标题", "新内容", []search.Result{
		{Type: "topic", TopicID: 1, Title: "候选一", Snippet: "片段一"},
		{Type: "reply", TopicID: 2, Title: "候选二", Snippet: "片段二"},
	})
	if !strings.Contains(system, "duplicate-detection") || !strings.Contains(system, `"matches"`) {
		t.Errorf("system missing contract: %q", system)
	}
	for _, want := range []string{"New topic title: 新标题", "[1] 候选一", "[2] 候选二", "片段一"} {
		if !strings.Contains(user, want) {
			t.Errorf("user missing %q:\n%s", want, user)
		}
	}
}

func TestItoa(t *testing.T) {
	for _, n := range []int{0, 1, 9, 10, 42, 9999} {
		want := map[int]string{0: "0", 1: "1", 9: "9", 10: "10", 42: "42", 9999: "9999"}[n]
		if got := itoa(n); got != want {
			t.Errorf("itoa(%d) = %q, want %q", n, got, want)
		}
	}
}
