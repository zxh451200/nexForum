package publicportal

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPlainExcerptTruncatesByRune(t *testing.T) {
	src := strings.Repeat("字", 200)
	got := plainExcerpt(src, 160)
	if n := utf8.RuneCountInString(got); n != 160 {
		t.Fatalf("rune count = %d, want 160", n)
	}
	if !utf8.ValidString(got) {
		t.Fatalf("excerpt is not valid UTF-8: %q", got)
	}
}

func TestPlainExcerptStripsMarkupAndCollapsesWhitespace(t *testing.T) {
	got := plainExcerpt("<p>你好 <b>世界</b></p>\n\n  第二行", 6)
	want := "你好 世界"
	if got != want {
		t.Fatalf("plainExcerpt = %q, want %q", got, want)
	}
}

func TestListSummaryAddsEllipsis(t *testing.T) {
	got := listSummary(strings.Repeat("多", 130), 120)
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("summary should end with ellipsis: %q", got)
	}
	if n := utf8.RuneCountInString(got); n != 121 {
		t.Fatalf("summary rune count = %d, want 121", n)
	}
	if !utf8.ValidString(got) {
		t.Fatalf("summary is not valid UTF-8")
	}
}

func TestContentLinesNormalizesLineEndings(t *testing.T) {
	got := contentLines("a\r\nb\rc\n")
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("lines = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
	if contentLines("") != nil {
		t.Fatalf("empty content should produce nil lines")
	}
}
