package search

import "testing"

func TestLikeArgEscapesWildcards(t *testing.T) {
	cases := map[string]string{
		`abc`:     `%abc%`,
		`a%b`:     `%a\%b%`,
		`a_b`:     `%a\_b%`,
		`a\b`:     `%a\\b%`,
		`50%_off`: `%50\%\_off%`,
	}
	for in, want := range cases {
		if got := likeArg(in); got != want {
			t.Errorf("likeArg(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSnippet(t *testing.T) {
	if got := snippet("  hello\n\n world\t!", 100); got != "hello world !" {
		t.Errorf("whitespace collapse = %q", got)
	}
	// 中文按 rune 截断，不能截出乱码
	got := snippet("这是一个很长的中文内容用于测试截断", 5)
	want := "这是一个很…"
	if got != want {
		t.Errorf("rune truncate = %q, want %q", got, want)
	}
	if snippet("", 10) != "" {
		t.Error("empty should stay empty")
	}
	if snippet("abc", 0) != "" {
		t.Error("max<=0 should return empty")
	}
}

func TestSplitTerms(t *testing.T) {
	got := splitTerms("NexForum 安装部署 想了解怎么安装 a 的", 5)
	want := []string{"NexForum", "安装部署", "想了解怎么安装"}
	if len(got) != len(want) {
		t.Fatalf("splitTerms = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitTerms = %v, want %v", got, want)
		}
	}
	if len(splitTerms("a b c d e f g h", 5)) != 0 {
		t.Error("all single-rune terms should be dropped")
	}
	if got := splitTerms("Hello hello HELLO world", 5); len(got) != 2 {
		t.Errorf("case-insensitive dedupe = %v", got)
	}
}

func TestLikeAny(t *testing.T) {
	clause, args := likeAny([]string{"title", "content"}, []string{"a%b", "c"})
	if clause == "" || len(args) != 4 {
		t.Fatalf("clause=%q args=%v", clause, args)
	}
	if args[0] != `%a\%b%` || args[2] != `%c%` {
		t.Errorf("escaping wrong: %v", args)
	}
}

func TestNormalizeType(t *testing.T) {
	cases := map[string]string{
		"":        "",
		"topic":   "topics",
		"topics":  "topics",
		"replies": "replies",
		"REPLY":   "replies",
		"posts":   "",
		"'; DROP": "",
	}
	for in, want := range cases {
		if got := normalizeType(in); got != want {
			t.Errorf("normalizeType(%q) = %q, want %q", in, got, want)
		}
	}
}
