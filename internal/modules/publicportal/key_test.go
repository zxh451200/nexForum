package publicportal

import (
	"testing"
)

func TestParseContentKey(t *testing.T) {
	cases := []struct {
		input    string
		wantID   int64
		wantSlug string
		wantErr  bool
	}{
		{input: "123", wantID: 123},
		{input: "123-hello-world", wantID: 123, wantSlug: "hello-world"},
		{input: " 123-hello ", wantID: 123, wantSlug: "hello"},
		{input: "00123", wantID: 123},
		{input: "123-", wantID: 123},
		{input: "123-中文", wantID: 123, wantSlug: "中文"},
		{input: "0", wantErr: true},
		{input: "abc", wantErr: true},
		{input: "-123", wantErr: true},
		{input: "12x", wantErr: true},
		{input: "123abc", wantErr: true},
		{input: "999999999999999999999999", wantErr: true},
		{input: "", wantErr: true},
	}
	for _, tc := range cases {
		id, slug, err := parseContentKey(tc.input)
		if tc.wantErr {
			if err == nil {
				t.Errorf("parseContentKey(%q) should fail, got id=%d slug=%q", tc.input, id, slug)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseContentKey(%q): %v", tc.input, err)
			continue
		}
		if int64(id) != tc.wantID || slug != tc.wantSlug {
			t.Errorf("parseContentKey(%q) = %d,%q want %d,%q", tc.input, id, slug, tc.wantID, tc.wantSlug)
		}
	}
}

func TestTopicPath(t *testing.T) {
	if got := topicPath(42, ""); got != "/t/42" {
		t.Fatalf("topicPath without slug = %q", got)
	}
	if got := topicPath(42, "hello-world"); got != "/t/42-hello-world" {
		t.Fatalf("topicPath = %q", got)
	}
}

func TestCategoryPath(t *testing.T) {
	if got := categoryPath(7, ""); got != "/c/7" {
		t.Fatalf("categoryPath without slug = %q", got)
	}
	if got := categoryPath(7, "news"); got != "/c/7-news" {
		t.Fatalf("categoryPath = %q", got)
	}
}

func TestSitemapPath(t *testing.T) {
	if got := sitemapPath(sitemapKindTopic, 1, "hello"); got != "/t/1-hello" {
		t.Fatalf("topic sitemap path = %q", got)
	}
	if got := sitemapPath(sitemapKindCategory, 2, "news"); got != "/c/2-news" {
		t.Fatalf("category sitemap path = %q", got)
	}
	if got := sitemapPath(sitemapKindWiki, 3, "help"); got != "/wiki/help" {
		t.Fatalf("wiki sitemap path = %q", got)
	}
}

func TestCanonicalURLIncludesSlug(t *testing.T) {
	got := publicURL("https://forum.example.com", topicPath(42, "hello"), nil)
	if got != "https://forum.example.com/t/42-hello" {
		t.Fatalf("canonical = %q", got)
	}
	got = publicURL("https://forum.example.com", categoryPath(7, "news"), nil)
	if got != "https://forum.example.com/c/7-news" {
		t.Fatalf("category canonical = %q", got)
	}
}
