package userprofile

import (
	"strings"
	"testing"
)

func TestNormalizeWebsite(t *testing.T) {
	ok := []string{
		"",
		"https://example.com",
		"http://example.com/profile?tab=1",
		"https://例子.测试/路径",
	}
	for _, in := range ok {
		if _, err := normalizeWebsite(in); err != nil {
			t.Errorf("%q should pass: %v", in, err)
		}
	}

	bad := []string{
		"example.com",
		"javascript:alert(1)",
		"ftp://example.com",
		"https://",
		"https://user:pass@example.com",
		"https://exa mple.com",
		"https://example.com/\nnext",
	}
	for _, in := range bad {
		if _, err := normalizeWebsite(in); err == nil {
			t.Errorf("%q should fail", in)
		}
	}
}

func TestNormalizeWebsiteLength(t *testing.T) {
	base := "https://example.com/"
	if _, err := normalizeWebsite(base + strings.Repeat("a", maxWebsiteRunes-len(base))); err != nil {
		t.Errorf("255 characters should pass: %v", err)
	}
	if _, err := normalizeWebsite(base + strings.Repeat("a", maxWebsiteRunes-len(base)+1)); err == nil {
		t.Error("256 characters should fail")
	}
}

func TestNormalizeUpdateLengths(t *testing.T) {
	if _, err := normalizeUpdate(UpdateForm{Bio: strings.Repeat("简", maxBioRunes)}); err != nil {
		t.Errorf("bio at limit should pass: %v", err)
	}
	if _, err := normalizeUpdate(UpdateForm{Bio: strings.Repeat("简", maxBioRunes+1)}); err == nil {
		t.Error("bio over limit should fail")
	}
	if _, err := normalizeUpdate(UpdateForm{Location: strings.Repeat("地", maxLocationRunes)}); err != nil {
		t.Errorf("location at limit should pass: %v", err)
	}
	if _, err := normalizeUpdate(UpdateForm{Location: strings.Repeat("地", maxLocationRunes+1)}); err == nil {
		t.Error("location over limit should fail")
	}
}

func TestNormalizeUpdateTrims(t *testing.T) {
	got, err := normalizeUpdate(UpdateForm{Bio: "  hello  ", Website: " https://example.com ", Location: " 上海 "})
	if err != nil {
		t.Fatal(err)
	}
	if got.Bio != "hello" || got.Website != "https://example.com" || got.Location != "上海" {
		t.Errorf("unexpected normalized form: %+v", got)
	}
}
