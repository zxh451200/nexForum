package reply

import "testing"

func TestExcerpt(t *testing.T) {
	if got := excerpt("  hello\n\n world\t!", 100); got != "hello world !" {
		t.Errorf("whitespace collapse = %q", got)
	}
	if got := excerpt("这是一个很长的中文回复内容", 5); got != "这是一个很…" {
		t.Errorf("rune truncate = %q", got)
	}
	if excerpt("", 10) != "" {
		t.Error("empty should stay empty")
	}
	if excerpt("abc", 0) != "" {
		t.Error("max<=0 should return empty")
	}
}
