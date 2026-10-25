package publicportal

import (
	"strings"
	"testing"
	"time"
)

func TestRenderSitemapEscapesAndDeclaresNamespaces(t *testing.T) {
	when := time.Date(2024, 5, 6, 7, 8, 9, 0, time.FixedZone("UTC+2", 2*60*60))
	entries := []sitemapEntry{
		{
			Loc:     `https://forum.example.com/t/1?a=1&b=<x>`,
			LastMod: when,
			Alternates: []alternate{
				{Lang: "en", URL: `https://forum.example.com/t/1?lang=en&x=<y>`},
				{Lang: "x-default", URL: "https://forum.example.com/t/1"},
			},
		},
		{Loc: "https://forum.example.com/wiki/hello", LastMod: when},
	}
	body, err := renderSitemap(entries)
	if err != nil {
		t.Fatalf("renderSitemap: %v", err)
	}
	s := string(body)
	for _, want := range []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"`,
		`xmlns:xhtml="http://www.w3.org/1999/xhtml"`,
		`<lastmod>2024-05-06T05:08:09Z</lastmod>`,
		`&amp;`,
		`&lt;x&gt;`,
		`<xhtml:link rel="alternate" hreflang="en"`,
		`hreflang="x-default"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("sitemap missing %q\n%s", want, s)
		}
	}
	if strings.Contains(s, "<x>") || strings.Contains(s, "<y>") {
		t.Fatalf("sitemap contains unescaped markup: %s", s)
	}
	if n := strings.Count(s, "<url>"); n != 2 {
		t.Fatalf("url count = %d, want 2", n)
	}
}

func TestRenderSitemapAlwaysHasLastMod(t *testing.T) {
	body, err := renderSitemap([]sitemapEntry{{Loc: "https://forum.example.com/t/1"}})
	if err != nil {
		t.Fatalf("renderSitemap: %v", err)
	}
	s := string(body)
	if strings.Contains(s, "<lastmod></lastmod>") {
		t.Fatalf("sitemap has empty lastmod: %s", s)
	}
}
