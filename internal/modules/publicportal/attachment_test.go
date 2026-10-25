package publicportal

import (
	"strings"
	"testing"

	"nexforum--git/pkg/idgen"
)

func TestAttachmentDownloadPath(t *testing.T) {
	cases := map[idgen.ID]string{
		0:   "/attachments/0",
		7:   "/attachments/7",
		123: "/attachments/123",
	}
	for id, want := range cases {
		if got := attachmentDownloadPath(id); got != want {
			t.Errorf("attachmentDownloadPath(%d) = %q, want %q", id, got, want)
		}
	}
}

func TestFormatSizeText(t *testing.T) {
	cases := []struct {
		size int64
		want string
	}{
		{-1, "0 B"},
		{0, "0 B"},
		{1023, "1023 B"},
		{1024, "1 KB"},
		{1536, "1.5 KB"},
		{10 * 1024 * 1024, "10 MB"},
	}
	for _, tc := range cases {
		if got := formatSizeText(tc.size); got != tc.want {
			t.Errorf("formatSizeText(%d) = %q, want %q", tc.size, got, tc.want)
		}
	}
}

func TestRenderTopicShowsAttachments(t *testing.T) {
	view := topicView{
		pageMeta: pageMeta{
			Lang:      portalLang,
			SiteName:  "示例论坛",
			PageTitle: "主题 - 示例论坛",
			OGTitle:   "主题",
			OGType:    "article",
		},
		ID:           1,
		Title:        "带附件的主题",
		ContentLines: []string{"正文"},
		Attachments: []attachmentView{
			{ID: 7, FileName: `<script>坏附件.pdf`, SizeText: "1.5 KB", URL: attachmentDownloadPath(7)},
			{ID: 8, FileName: "报告.pdf", SizeText: "10 MB", URL: attachmentDownloadPath(8)},
		},
	}
	body, err := renderPortal("topic", view)
	if err != nil {
		t.Fatalf("renderPortal: %v", err)
	}
	s := string(body)
	for _, want := range []string{
		`<section class="attachments">`,
		`<h2>附件</h2>`,
		`href="/attachments/7"`,
		`href="/attachments/8"`,
		`&lt;script&gt;坏附件.pdf`,
		`报告.pdf`,
		`1.5 KB`,
		`10 MB`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("topic page missing %q", want)
		}
	}
	if strings.Contains(s, `<script>坏附件`) {
		t.Fatalf("attachment name should be escaped")
	}
}
