package aiassist

import "testing"

func TestDailyQuota(t *testing.T) {
	t.Setenv("NEXFORUM_AI_DAILY_QUOTA", "")
	if got := dailyQuota(); got != defaultDailyQuota {
		t.Fatalf("default = %d", got)
	}
	t.Setenv("NEXFORUM_AI_DAILY_QUOTA", "0")
	if got := dailyQuota(); got != 0 {
		t.Fatalf("unlimited = %d", got)
	}
	t.Setenv("NEXFORUM_AI_DAILY_QUOTA", "37")
	if got := dailyQuota(); got != 37 {
		t.Fatalf("explicit = %d", got)
	}
	for _, bad := range []string{"abc", "-5"} {
		t.Setenv("NEXFORUM_AI_DAILY_QUOTA", bad)
		if got := dailyQuota(); got != defaultDailyQuota {
			t.Fatalf("bad %q = %d", bad, got)
		}
	}
}
