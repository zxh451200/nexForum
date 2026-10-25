package attachment

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"nexforum--git/pkg/idgen"
)

var (
	pngHead  = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 13, 'I', 'H', 'D', 'R'}
	jpgHead  = []byte{0xff, 0xd8, 0xff, 0xe0, 0, 0x10, 'J', 'F', 'I', 'F', 0, 1, 1, 0, 0, 1}
	gifHead  = []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00")
	webpHead = []byte("RIFF\x00\x00\x00\x00WEBPVP8 ")
	pdfHead  = []byte("%PDF-1.7\n1 0 obj\n")
	txtHead  = []byte("hello world\n")
	zipHead  = []byte("PK\x03\x04\x14\x00\x00\x00")
)

func TestSanitizeFileName(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"../../etc/passwd", "passwd"},
		{`C:\Users\alice\报告.pdf`, "报告.pdf"},
		{"a\"b\r\nc.pdf", "a_bc.pdf"},
		{"  .hidden  ", "hidden"},
		{"", "file"},
		{"..", "file"},
		{"photo\u202eexe.png", "photoexe.png"},
	}
	for _, tc := range cases {
		if got := sanitizeFileName(tc.in); got != tc.want {
			t.Errorf("sanitizeFileName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	long := strings.Repeat("测", 200) + ".pdf"
	got := sanitizeFileName(long)
	if len(got) > maxFileNameBytes {
		t.Fatalf("sanitized name is %d bytes, want <= %d", len(got), maxFileNameBytes)
	}
	if !utf8.ValidString(got) || !strings.HasSuffix(got, ".pdf") {
		t.Fatalf("sanitized long name = %q", got)
	}
}

func TestValidateUploadWhitelist(t *testing.T) {
	cases := []struct {
		name     string
		head     []byte
		wantMime string
		wantExt  string
		wantErr  bool
	}{
		{"photo.PNG", pngHead, "image/png", ".png", false},
		{"photo.jpg", jpgHead, "image/jpeg", ".jpg", false},
		{"photo.jpeg", jpgHead, "image/jpeg", ".jpeg", false},
		{"anim.gif", gifHead, "image/gif", ".gif", false},
		{"pic.webp", webpHead, "image/webp", ".webp", false},
		{"doc.pdf", pdfHead, "application/pdf", ".pdf", false},
		{"notes.txt", txtHead, "text/plain", ".txt", false},
		{"bundle.zip", zipHead, "application/zip", ".zip", false},
		// content and extension disagree
		{"fake.png", pdfHead, "", "", true},
		{"photo.pdf", pngHead, "", "", true},
		{"noext", pngHead, "", "", true},
		// explicitly rejected types
		{"vector.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), "", "", true},
		{"page.html", []byte("<!DOCTYPE html><html><body>x</body></html>"), "", "", true},
		{"script.js", []byte("alert(document.cookie)"), "", "", true},
		{"photo.png", []byte("<!DOCTYPE html><html></html>"), "", "", true},
		{"evil.png", []byte("<?xml version=\"1.0\"?><svg></svg>"), "", "", true},
	}
	for _, tc := range cases {
		mimeType, ext, err := validateUpload(tc.name, tc.head)
		if tc.wantErr {
			if err == nil {
				t.Errorf("validateUpload(%q) = %q,%q, want error", tc.name, mimeType, ext)
			}
			continue
		}
		if err != nil {
			t.Errorf("validateUpload(%q) error: %v", tc.name, err)
			continue
		}
		if mimeType != tc.wantMime || ext != tc.wantExt {
			t.Errorf("validateUpload(%q) = %q,%q want %q,%q", tc.name, mimeType, ext, tc.wantMime, tc.wantExt)
		}
	}
}

func TestExtensionMapping(t *testing.T) {
	want := map[string][]string{
		"image/png":       {".png"},
		"image/jpeg":      {".jpg", ".jpeg"},
		"image/gif":       {".gif"},
		"image/webp":      {".webp"},
		"application/pdf": {".pdf"},
		"text/plain":      {".txt"},
		"application/zip": {".zip"},
	}
	if len(allowedMIMETypes) != len(want) {
		t.Fatalf("allowed MIME count = %d, want %d", len(allowedMIMETypes), len(want))
	}
	for mimeType, exts := range want {
		got, ok := allowedMIMETypes[mimeType]
		if !ok || len(got) != len(exts) {
			t.Fatalf("allowedMIMETypes[%q] = %v, want %v", mimeType, got, exts)
		}
		for i := range exts {
			if got[i] != exts[i] {
				t.Errorf("allowedMIMETypes[%q][%d] = %q, want %q", mimeType, i, got[i], exts[i])
			}
			if !sameExtension(exts[i]) {
				t.Errorf("sameExtension(%q) = false", exts[i])
			}
		}
	}
	for _, bad := range []string{"", ".svg", ".html", ".js", ".exe", "png"} {
		if sameExtension(bad) {
			t.Errorf("sameExtension(%q) should be false", bad)
		}
	}
}

func TestBuildStorageKey(t *testing.T) {
	now := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	key, err := buildStorageKey(7, 42, ".PNG", now)
	if err != nil {
		t.Fatalf("buildStorageKey: %v", err)
	}
	if key != "7/20240102/42.png" {
		t.Fatalf("key = %q", key)
	}
	for _, tc := range []struct {
		tenant, id idgen.ID
		ext        string
	}{
		{0, 42, ".png"},
		{7, 0, ".png"},
		{7, 42, ".svg"},
		{7, 42, ""},
		{7, 42, ".p/ng"},
		{7, 42, "../x"},
	} {
		if _, err := buildStorageKey(tc.tenant, tc.id, tc.ext, now); err == nil {
			t.Errorf("buildStorageKey(%d,%d,%q) should fail", tc.tenant, tc.id, tc.ext)
		}
	}
}

func TestValidateStorageKey(t *testing.T) {
	valid := []string{"1/20240102/42.png", "9/20240102/100.jpg"}
	for _, key := range valid {
		if err := validateStorageKey(key); err != nil {
			t.Errorf("validateStorageKey(%q) = %v", key, err)
		}
	}
	invalid := []string{
		"", "/etc/passwd", "../1.png", "1/../../x.png", "1/./x.png",
		"1//x.png", "1\\x.png", "1/x\x00.png", "1/x:y.png", ".",
	}
	for _, key := range invalid {
		if err := validateStorageKey(key); err == nil {
			t.Errorf("validateStorageKey(%q) should fail", key)
		}
	}
}

func TestContentDisposition(t *testing.T) {
	ascii := contentDisposition("report.pdf")
	wantASCII := `attachment; filename="report.pdf"; filename*=UTF-8''report.pdf`
	if ascii != wantASCII {
		t.Fatalf("contentDisposition(ascii) = %q, want %q", ascii, wantASCII)
	}

	unicode := contentDisposition("报告 1.pdf")
	wantUnicode := `attachment; filename="__ 1.pdf"; filename*=UTF-8''%E6%8A%A5%E5%91%8A%201.pdf`
	if unicode != wantUnicode {
		t.Fatalf("contentDisposition(unicode) = %q, want %q", unicode, wantUnicode)
	}
	for i := 0; i < len(unicode); i++ {
		if unicode[i] >= utf8.RuneSelf {
			t.Fatalf("contentDisposition contains non-ASCII byte at %d: %q", i, unicode)
		}
	}

	inject := contentDisposition("a\"; filename=evil.pdf\r\nX-Test: 1")
	if strings.ContainsAny(inject, "\r\n") {
		t.Fatalf("header injection not sanitized: %q", inject)
	}
	if strings.Count(inject, "filename*=") != 1 || !strings.HasPrefix(inject, `attachment; filename="`) {
		t.Fatalf("unexpected content-disposition: %q", inject)
	}
}

func TestCanViewTopic(t *testing.T) {
	public := topicVisibility{Status: "published", OrganizationID: 0, CategoryPublic: true}
	orgTopic := topicVisibility{Status: "published", OrganizationID: 5, CategoryPublic: true}
	draft := topicVisibility{Status: "draft", OrganizationID: 0, CategoryPublic: true}
	privateCat := topicVisibility{Status: "published", OrganizationID: 0, CategoryPublic: false}

	cases := []struct {
		name   string
		vis    topicVisibility
		author idgen.ID
		viewer idgen.ID
		super  bool
		role   string
		want   bool
	}{
		{"anonymous public", public, 9, 0, false, "", true},
		{"stranger public", public, 9, 10, false, "", true},
		{"anonymous draft", draft, 9, 0, false, "", false},
		{"author draft", draft, 9, 9, false, "", true},
		{"super draft", draft, 9, 10, true, "", true},
		{"org member org topic", orgTopic, 9, 10, false, "member", true},
		{"org outsider org topic", orgTopic, 9, 10, false, "", false},
		{"anonymous org topic", orgTopic, 9, 0, false, "", false},
		{"author private category", privateCat, 9, 9, false, "", true},
		{"stranger private category", privateCat, 9, 10, false, "", false},
		{"super without claims", draft, 9, 0, true, "", false},
	}
	for _, tc := range cases {
		if got := canViewTopic(tc.vis, tc.author, tc.viewer, tc.super, tc.role); got != tc.want {
			t.Errorf("%s: canViewTopic = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSafeMime(t *testing.T) {
	cases := map[string]string{
		"image/png":                   "image/png",
		" IMAGE/PNG; charset=binary ": "image/png",
		"application/pdf":             "application/pdf",
		"text/html":                   "application/octet-stream",
		"image/svg+xml":               "application/octet-stream",
		"application/octet-stream":    "application/octet-stream",
		"":                            "application/octet-stream",
		"not a mime":                  "application/octet-stream",
	}
	for in, want := range cases {
		if got := safeMime(in); got != want {
			t.Errorf("safeMime(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPublicDownloadURL(t *testing.T) {
	if got := publicDownloadURL(42); got != "/api/v1/public/attachments/42" {
		t.Fatalf("publicDownloadURL = %q", got)
	}
}

func TestUploaderAllowed(t *testing.T) {
	if err := uploaderAllowed(3, 0, 9, 0, 9, false); err != nil {
		t.Errorf("topic author should be allowed: %v", err)
	}
	if err := uploaderAllowed(3, 0, 9, 0, 10, false); err == nil {
		t.Error("non-author topic upload should be rejected")
	}
	if err := uploaderAllowed(3, 0, 9, 0, 10, true); err != nil {
		t.Errorf("super should be allowed: %v", err)
	}
	if err := uploaderAllowed(0, 4, 9, 11, 11, false); err != nil {
		t.Errorf("reply author should be allowed: %v", err)
	}
	if err := uploaderAllowed(0, 4, 9, 11, 10, false); err == nil {
		t.Error("non-author reply upload should be rejected")
	}
	if err := uploaderAllowed(3, 4, 9, 11, 9, true); err == nil {
		t.Error("topicId and replyId together should be rejected")
	}
	if err := uploaderAllowed(0, 0, 9, 11, 9, true); err == nil {
		t.Error("missing target should be rejected")
	}
}

func TestParseRangeHeader(t *testing.T) {
	if r := parseRangeHeader("bytes=0-99"); r == nil || r.Start != 0 || r.End != 99 {
		t.Fatalf("parseRangeHeader bytes=0-99 = %#v", r)
	}
	if r := parseRangeHeader("bytes=-50"); r == nil || r.Start != -50 || r.End != -1 {
		t.Fatalf("parseRangeHeader bytes=-50 = %#v", r)
	}
	if r := parseRangeHeader("bytes=10-"); r == nil || r.Start != 10 || r.End != -1 {
		t.Fatalf("parseRangeHeader bytes=10- = %#v", r)
	}
	for _, raw := range []string{"", "items=0-1", "bytes=0-1,3-4", "bytes=5-1", "bytes="} {
		if r := parseRangeHeader(raw); r != nil {
			t.Errorf("parseRangeHeader(%q) = %#v, want nil", raw, r)
		}
	}
}
