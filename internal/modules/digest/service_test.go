package digest

import (
	"strings"
	"testing"
	"time"
)

func TestBuildBody(t *testing.T) {
	items := []item{
		{Title: "Hello", Snippet: "World", Kind: "topic"},
		{Title: "Reply", Snippet: strings.Repeat("字", 100), Kind: "reply"},
	}
	body := buildBody(items)
	if !strings.Contains(body, "【新主题】Hello") || !strings.Contains(body, "【新回复】Reply") {
		t.Fatalf("unexpected body: %s", body)
	}
	if !strings.Contains(body, "…") {
		t.Error("long snippet should be truncated")
	}
}

func TestDigestWindowAndDay(t *testing.T) {
	now := time.Date(2026, 10, 25, 9, 30, 0, 0, time.UTC)
	if got := now.Add(-window); !got.Equal(time.Date(2026, 10, 24, 9, 30, 0, 0, time.UTC)) {
		t.Errorf("window cutoff = %v", got)
	}
	if day := now.Truncate(24 * time.Hour); !day.Equal(time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("day = %v", day)
	}
}

func TestEnabledDefaults(t *testing.T) {
	t.Setenv("NEXFORUM_DIGEST_ENABLED", "")
	if !enabled() {
		t.Error("default should be enabled")
	}
	t.Setenv("NEXFORUM_DIGEST_ENABLED", "false")
	if enabled() {
		t.Error("false should disable")
	}
	t.Setenv("NEXFORUM_DIGEST_HOUR", "25")
	if targetHour() != 9 {
		t.Error("invalid hour should fall back to 9")
	}
}
