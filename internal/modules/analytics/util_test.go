package analytics

import (
	"testing"
	"time"
)

func TestClampDays(t *testing.T) {
	if clampDays(0) != defaultTrendDays || clampDays(-3) != defaultTrendDays {
		t.Error("non-positive should fall back to default")
	}
	if clampDays(7) != 7 {
		t.Error("7 should stay")
	}
	if clampDays(1000) != maxTrendDays {
		t.Error("should cap at max")
	}
}

func TestDayKeys(t *testing.T) {
	now := time.Date(2026, 10, 20, 15, 30, 0, 0, time.UTC)
	keys := dayKeys(3, now)
	want := []string{"2026-10-18", "2026-10-19", "2026-10-20"}
	if len(keys) != 3 {
		t.Fatalf("len = %d", len(keys))
	}
	for i := range want {
		if keys[i] != want[i] {
			t.Errorf("keys[%d] = %q, want %q", i, keys[i], want[i])
		}
	}
}
