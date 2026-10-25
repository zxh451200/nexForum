package publicportal

import (
	"bytes"
	"encoding/xml"
	"time"
)

const (
	sitemapNamespace = "http://www.sitemaps.org/schemas/sitemap/0.9"
	xhtmlNamespace   = "http://www.w3.org/1999/xhtml"
)

// sitemapEntry 是一条 <url> 记录；Loc 与 href 必须是绝对 URL。
type sitemapEntry struct {
	Loc        string
	LastMod    time.Time
	Alternates []alternate
}

// renderSitemap 生成 sitemap XML。所有文本（loc / lastmod / hreflang / href）
// 都经 xml.EscapeText 转义，避免 &、<、引号破坏文档结构。
func renderSitemap(entries []sitemapEntry) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="` + sitemapNamespace + `" xmlns:xhtml="` + xhtmlNamespace + `">` + "\n")
	for _, e := range entries {
		b.WriteString("  <url>\n    <loc>")
		writeXMLEscaped(&b, e.Loc)
		b.WriteString("</loc>\n    <lastmod>")
		writeXMLEscaped(&b, sitemapLastMod(e.LastMod))
		b.WriteString("</lastmod>\n")
		for _, a := range e.Alternates {
			b.WriteString(`    <xhtml:link rel="alternate" hreflang="`)
			writeXMLEscaped(&b, a.Lang)
			b.WriteString(`" href="`)
			writeXMLEscaped(&b, a.URL)
			b.WriteString("\"/>\n")
		}
		b.WriteString("  </url>\n")
	}
	b.WriteString("</urlset>\n")
	return b.Bytes(), nil
}

func writeXMLEscaped(b *bytes.Buffer, s string) {
	// bytes.Buffer 写入不会失败；EscapeText 只返回 nil。
	_ = xml.EscapeText(b, []byte(s))
}

// sitemapLastMod 输出 UTC RFC3339；零值用当前时间兜底，保证每个 url 都有 <lastmod>。
func sitemapLastMod(t time.Time) string {
	if t.IsZero() {
		t = time.Now().UTC()
	}
	return t.UTC().Format(time.RFC3339)
}
