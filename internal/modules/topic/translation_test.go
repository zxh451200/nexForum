package topic

import (
	"testing"
	"time"
)

func TestValidateTranslation(t *testing.T) {
	if err := validateTranslation("zh-Hans", "en", "Title", "Body"); err != nil {
		t.Errorf("valid case failed: %v", err)
	}
	if err := validateTranslation("zh-Hans", "zh-Hans", "Title", "Body"); err == nil {
		t.Error("same language should fail")
	}
	if err := validateTranslation("zh-Hans", "", "Title", "Body"); err == nil {
		t.Error("empty target should fail")
	}
	if err := validateTranslation("zh-Hans", "en", "  ", "Body"); err == nil {
		t.Error("blank title should fail")
	}
	if err := validateTranslation("zh-Hans", "en", "Title", "  "); err == nil {
		t.Error("blank content should fail")
	}
	if err := validateTranslation("", "en", "Title", "Body"); err != nil {
		t.Errorf("unknown original lang should allow any target: %v", err)
	}
}

func TestTranslationStatus(t *testing.T) {
	now := time.Now()
	old := now.Add(-time.Hour)
	if got := translationStatus(translationTranslated, now, old); got != translationTranslated {
		t.Errorf("fresh translation = %q", got)
	}
	if got := translationStatus(translationTranslated, old, now); got != translationOutdated {
		t.Errorf("source newer should be outdated, got %q", got)
	}
	if got := translationStatus(translationOutdated, now, old); got != translationOutdated {
		t.Errorf("stored outdated should stay outdated, got %q", got)
	}
}
