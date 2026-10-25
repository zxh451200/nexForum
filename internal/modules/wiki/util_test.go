package wiki

import (
	"strings"
	"testing"
)

func TestNormalizeSlug(t *testing.T) {
	cases := map[string]string{
		"  Hello World  ":     "hello-world",
		"NexForum_Guide 2026": "nexforum-guide-2026",
		"---":                 "",
		"中文标题":                "",
	}
	for in, want := range cases {
		if got := normalizeSlug(in); got != want {
			t.Errorf("normalizeSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFallbackSlug(t *testing.T) {
	a := fallbackSlug("中文标题")
	b := fallbackSlug("中文标题")
	if a != b || !strings.HasPrefix(a, "page-") || len(a) != len("page-")+8 {
		t.Errorf("fallback unstable: %q vs %q", a, b)
	}
	if fallbackSlug("另一个") == a {
		t.Error("different titles should differ")
	}
}

func TestValidateSlugAndStatus(t *testing.T) {
	for _, ok := range []string{"a", "hello-world", "v2-guide"} {
		if err := validateSlug(ok); err != nil {
			t.Errorf("%q should pass: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "Hello", "a--b", "a_b", strings.Repeat("a", 121)} {
		if err := validateSlug(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
	for _, s := range []string{"draft", "published", "hidden"} {
		if !validStatus(s) {
			t.Errorf("%q should be valid", s)
		}
	}
	if validStatus("deleted") {
		t.Error("deleted should not be a wiki status")
	}
}
