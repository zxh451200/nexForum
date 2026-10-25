package publicportal

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestAlternateSet(t *testing.T) {
	got := alternateSet("https://forum.example.com", "/t/42", "zh-Hans",
		[]string{"en", "fr-FR", "EN", "bad_lang", ""})
	want := []alternate{
		{Lang: "zh-Hans", URL: "https://forum.example.com/t/42"},
		{Lang: "en", URL: "https://forum.example.com/t/42?lang=en"},
		{Lang: "fr-FR", URL: "https://forum.example.com/t/42?lang=fr-FR"},
		{Lang: "x-default", URL: "https://forum.example.com/t/42"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("alternateSet =\n%#v\nwant\n%#v", got, want)
	}
}

func TestAlternateSetWithoutOriginalLang(t *testing.T) {
	got := alternateSet("https://forum.example.com", "/t/7", "", []string{"ja"})
	want := []alternate{
		{Lang: "ja", URL: "https://forum.example.com/t/7?lang=ja"},
		{Lang: "x-default", URL: "https://forum.example.com/t/7"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("alternateSet =\n%#v\nwant\n%#v", got, want)
	}
}

func TestToJSONLDEscapesScriptTags(t *testing.T) {
	js := string(toJSONLD(discussionLD{
		Context:       "https://schema.org",
		Type:          "DiscussionForumPosting",
		Headline:      `</script><script>alert(1)</script>`,
		DatePublished: "2024-01-02T03:04:05Z",
		Author:        jsonLDAuthor{Type: "Person", Identifier: "9"},
		CommentCount:  3,
	}))
	if strings.Contains(js, "</script>") {
		t.Fatalf("JSON-LD contains raw closing script tag: %s", js)
	}
	if !strings.Contains(js, `\u003c/script\u003e`) {
		t.Fatalf("JSON-LD should escape angle brackets: %s", js)
	}
	if !strings.Contains(js, `"@type":"DiscussionForumPosting"`) {
		t.Fatalf("JSON-LD missing @type: %s", js)
	}
}

func TestRFC3339UsesUTC(t *testing.T) {
	if got := rfc3339(time.Time{}); got != "" {
		t.Fatalf("zero time = %q, want empty", got)
	}
	loc := time.FixedZone("UTC+8", 8*60*60)
	got := rfc3339(time.Date(2024, 1, 2, 11, 4, 5, 0, loc))
	if got != "2024-01-02T03:04:05Z" {
		t.Fatalf("rfc3339 = %q, want UTC RFC3339", got)
	}
}
