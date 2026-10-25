package publicportal

import (
	"strings"
	"testing"
)

func TestRenderRobots(t *testing.T) {
	got := renderRobots("https://forum.example.com/")
	want := "User-agent: *\n" +
		"Allow: /\n" +
		"Disallow: /api/\n" +
		"Disallow: /login\n" +
		"Disallow: /system/\n" +
		"Disallow: /setup\n" +
		"\n" +
		"Sitemap: https://forum.example.com/sitemap.xml\n"
	if got != want {
		t.Fatalf("renderRobots =\n%q\nwant\n%q", got, want)
	}
}

func TestRenderRobotsStripsCRLF(t *testing.T) {
	got := renderRobots("https://forum.example.com\r\nDisallow: /")
	if strings.Contains(got, "\r") {
		t.Fatalf("robots contains carriage return: %q", got)
	}
	if strings.Contains(got, "comDisallow") || strings.Contains(got, "Disallow: /sitemap.xml") {
		t.Fatalf("injected text leaked into robots: %q", got)
	}
	if !strings.HasSuffix(got, "Sitemap: https://forum.example.com/sitemap.xml\n") {
		t.Fatalf("robots sitemap line wrong: %q", got)
	}
}
