package topic

import (
	"strings"
	"testing"
)

func TestSlugify(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"basic", "Hello World", "hello-world"},
		{"collapse and trim", "  Hello,   World!! ", "hello-world"},
		{"digits", "Go 1.22 Release", "go-1-22-release"},
		{"chinese only", "中文标题", "topic"},
		{"mixed chinese", "中文 Title 测试", "title"},
		{"symbols only", "!!!---???", "topic"},
		{"empty", "   ", "topic"},
		{"underscore", "a_b", "a-b"},
		{"accented", "Café", "caf"},
		{"long", strings.Repeat("a", 90), strings.Repeat("a", 80)},
		{"long trims trailing dash", strings.Repeat("a", 79) + "-bcd", strings.Repeat("a", 79)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Slugify(tc.input); got != tc.want {
				t.Fatalf("Slugify(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestSlugifyLengthAndCharset(t *testing.T) {
	long := Slugify(strings.Repeat("Word ", 50))
	if len(long) > maxSlugLen {
		t.Fatalf("slug length = %d, want <= %d", len(long), maxSlugLen)
	}
	if strings.HasPrefix(long, "-") || strings.HasSuffix(long, "-") {
		t.Fatalf("slug %q must not have leading/trailing dash", long)
	}
	for _, r := range long {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' {
			t.Fatalf("slug %q contains non-ASCII-safe rune %q", long, r)
		}
	}
}
