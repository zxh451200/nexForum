package gamification

import (
	"testing"
	"time"
)

func TestMetricValueAndParse(t *testing.T) {
	st := Stats{Topics: 3, Replies: 4, Likes: 5}
	if metricValue(st, "topic") != 3 || metricValue(st, "reply") != 4 || metricValue(st, "like_received") != 5 || metricValue(st, "post") != 7 {
		t.Fatalf("metricValue mismatch: %+v", st)
	}
	for _, in := range []string{"", "replies", "reply"} {
		if m, err := parseMetric(in); err != nil || m != "replies" {
			t.Errorf("parseMetric(%q) = %q, %v", in, m, err)
		}
	}
	if _, err := parseMetric("bad"); err == nil {
		t.Error("bad metric should fail")
	}
}

func TestPeriodCutoff(t *testing.T) {
	if c, err := periodCutoff("all"); err != nil || !c.IsZero() {
		t.Errorf("all = %v, %v", c, err)
	}
	c, err := periodCutoff("7d")
	if err != nil || time.Since(c) < 6*24*time.Hour {
		t.Errorf("7d cutoff = %v, %v", c, err)
	}
	if _, err := periodCutoff("1y"); err == nil {
		t.Error("invalid period should fail")
	}
}

func TestBadgesStaticAndLimit(t *testing.T) {
	if len(badgeDefs) < 5 {
		t.Fatalf("want >=5 badges, got %d", len(badgeDefs))
	}
	if parseLimit("", 20) != 20 || parseLimit("100", 20) != 50 || parseLimit("5", 20) != 5 {
		t.Error("parseLimit mismatch")
	}
}
