package publicportal

import (
	"strings"
	"testing"
	"time"

	"nexforum--git/pkg/idgen"
)

func TestRenderTopicEscapesUserContent(t *testing.T) {
	when := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	view := topicView{
		pageMeta: pageMeta{
			Lang:        portalLang,
			SiteName:    "示例论坛",
			PageTitle:   `<script>alert("title")</script>`,
			Description: `"><script>alert("desc")</script>`,
			OGTitle:     "标题",
			OGType:      "article",
			Canonical:   "https://forum.example.com/t/1",
			Alternates: []alternate{
				{Lang: "en", URL: "https://forum.example.com/t/1?lang=en"},
				{Lang: "x-default", URL: "https://forum.example.com/t/1"},
			},
			JSONLD: toJSONLD(discussionLD{
				Context:       "https://schema.org",
				Type:          "DiscussionForumPosting",
				Headline:      `</script><script>alert("ld")</script>`,
				DatePublished: "2024-01-02T03:04:05Z",
				Author:        jsonLDAuthor{Type: "Person", Identifier: "9"},
				CommentCount:  1,
			}),
		},
		ID:                    1,
		Title:                 `<script>alert("title")</script>`,
		CategoryName:          `<b>分类</b>`,
		AuthorID:              idgen.ID(9),
		CreatedAt:             when,
		ReplyCount:            1,
		ContentLines:          contentLines("第一行\n<b>bold</b>"),
		Replies:               []replyView{{ID: 2, AuthorID: 3, CreatedAt: when, Lines: contentLines("<script>bad</script>")}},
		TranslationLang:       "en",
		TranslationStatusText: "已翻译",
	}
	body, err := renderPortal("topic", view)
	if err != nil {
		t.Fatalf("renderPortal: %v", err)
	}
	s := string(body)

	for _, raw := range []string{`<script>alert("title")</script>`, `<script>alert("desc")</script>`, `<script>bad</script>`} {
		if strings.Contains(s, raw) {
			t.Fatalf("rendered page contains raw user markup %q", raw)
		}
	}
	if !strings.Contains(s, "&lt;script&gt;") {
		t.Fatalf("user markup should be escaped")
	}
	if !strings.Contains(s, "第一行<br>&lt;b&gt;bold&lt;/b&gt;") {
		t.Fatalf("content lines should be escaped and separated by <br>")
	}
	if !strings.Contains(s, `\u003c/script\u003e`) {
		t.Fatalf("JSON-LD should escape closing script tags")
	}
	if !strings.Contains(s, `<html lang="zh-CN" dir="ltr">`) {
		t.Fatalf("html lang/dir missing")
	}
	if !strings.Contains(s, `hreflang="x-default"`) {
		t.Fatalf("hreflang alternates missing")
	}
	if !strings.Contains(s, `rel="canonical" href="https://forum.example.com/t/1"`) {
		t.Fatalf("canonical missing")
	}
	if !strings.Contains(s, `lang="en"`) {
		t.Fatalf("translation language marker missing")
	}
}

func TestRenderListShowsCardsAndPager(t *testing.T) {
	when := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	view := listView{
		pageMeta: pageMeta{
			Lang:      portalLang,
			SiteName:  "示例论坛",
			PageTitle: "主题 - 示例论坛",
			OGTitle:   "主题",
			OGType:    "website",
		},
		Categories: []categoryOption{
			{ID: 3, Name: `分类<1>`, Selected: true},
			{ID: 4, Name: "其他"},
		},
		Topics: []topicCard{{
			ID: 7, Title: `标题 & "引号"`, Summary: "摘要", Path: "/t/7", AuthorID: 9, ReplyCount: 2, CreatedAt: when,
		}},
		Keyword:     "kw",
		ShowFilters: true,
		Page:        1,
		PageSize:    20,
		TotalPages:  2,
		Total:       21,
		NextURL:     pageQuery(2, 20, "kw", 3),
	}
	body, err := renderPortal("list", view)
	if err != nil {
		t.Fatalf("renderPortal: %v", err)
	}
	s := string(body)
	for _, want := range []string{
		`href="/t/7"`,
		`标题 &amp; &#34;引号&#34;`,
		`分类&lt;1&gt;`,
		`<option value="3" selected>`,
		`page=2`,
		`keyword=kw`,
		`共 21 条`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("list page missing %q", want)
		}
	}
	if strings.Contains(s, "分类<1>") {
		t.Fatalf("category name should be escaped")
	}
}

func TestRenderWikiHasArticleJSONLD(t *testing.T) {
	when := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	view := wikiView{
		pageMeta: pageMeta{
			Lang:      portalLang,
			SiteName:  "示例论坛",
			PageTitle: "帮助 - 示例论坛",
			OGTitle:   "帮助",
			OGType:    "article",
			Canonical: "https://forum.example.com/wiki/help",
			JSONLD: toJSONLD(articleLD{
				Context:       "https://schema.org",
				Type:          "Article",
				Headline:      "帮助",
				DatePublished: "2024-01-02T03:04:05Z",
				DateModified:  "2024-01-03T03:04:05Z",
			}),
		},
		Title:     "帮助",
		Slug:      "help",
		CreatedAt: when,
		UpdatedAt: when,
	}
	body, err := renderPortal("wiki", view)
	if err != nil {
		t.Fatalf("renderPortal: %v", err)
	}
	s := string(body)
	if !strings.Contains(s, `"@type":"Article"`) {
		t.Fatalf("wiki JSON-LD missing Article type")
	}
	if !strings.Contains(s, `https://forum.example.com/wiki/help`) {
		t.Fatalf("wiki canonical missing")
	}
}

func TestRenderTopicAcceptedAnswer(t *testing.T) {
	when := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	view := topicView{
		pageMeta: pageMeta{
			Lang:      portalLang,
			SiteName:  "示例论坛",
			PageTitle: "问题 - 示例论坛",
			OGTitle:   "问题",
			OGType:    "article",
			Canonical: "https://forum.example.com/t/1-hello",
		},
		ID:           1,
		Title:        "问题",
		Path:         "/t/1-hello",
		CategoryName: "问答",
		CategoryPath: "/c/7-qa",
		CreatedAt:    when,
		Accepted: &replyView{
			ID: 2, AuthorID: 3, CreatedAt: when, Accepted: true, Lines: contentLines("这是最佳答案"),
		},
		Replies: []replyView{
			{ID: 2, AuthorID: 3, CreatedAt: when, Accepted: true, Lines: contentLines("这是最佳答案")},
			{ID: 4, AuthorID: 5, CreatedAt: when, Lines: contentLines("普通回复")},
		},
	}
	body, err := renderPortal("topic", view)
	if err != nil {
		t.Fatalf("renderPortal: %v", err)
	}
	s := string(body)
	for _, want := range []string{
		"最佳答案",
		"已采纳",
		`class="reply accepted"`,
		`href="/c/7-qa"`,
		`rel="canonical" href="https://forum.example.com/t/1-hello"`,
		"这是最佳答案",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("accepted answer page missing %q", want)
		}
	}
}

func TestRenderErrorIsNoIndex(t *testing.T) {
	view := errorView{
		pageMeta: pageMeta{
			Lang:      portalLang,
			SiteName:  "示例论坛",
			PageTitle: "页面不存在",
			OGTitle:   "页面不存在",
			OGType:    "website",
			NoIndex:   true,
		},
		Code:    404,
		Message: "页面不存在或未公开。",
	}
	body, err := renderPortal("error", view)
	if err != nil {
		t.Fatalf("renderPortal: %v", err)
	}
	if !strings.Contains(string(body), "noindex, nofollow") {
		t.Fatalf("error page should be noindex")
	}
}
