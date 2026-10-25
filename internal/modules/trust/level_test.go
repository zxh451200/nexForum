package trust

import "testing"

func TestComputeLevel(t *testing.T) {
	cases := []struct {
		topics, replies int64
		want            int
	}{
		{0, 0, 1},
		{2, 9, 1},
		{3, 0, 2},
		{0, 10, 2},
		{9, 49, 2},
		{10, 0, 3},
		{0, 50, 3},
		{100, 1000, 3}, // 自动封顶 3，4 需人工
	}
	for _, c := range cases {
		if got := ComputeLevel(c.topics, c.replies); got != c.want {
			t.Errorf("ComputeLevel(%d,%d) = %d, want %d", c.topics, c.replies, got, c.want)
		}
	}
}

func TestNextHint(t *testing.T) {
	next, topicsTo, repliesTo := nextHint(1, 1, 4)
	if next != 2 || topicsTo != 2 || repliesTo != 6 {
		t.Errorf("nextHint(1,1,4) = (%d,%d,%d)", next, topicsTo, repliesTo)
	}
	next, _, _ = nextHint(2, 5, 20)
	if next != 3 {
		t.Errorf("nextHint level 2 should point to 3, got %d", next)
	}
	next, topicsTo, repliesTo = nextHint(3, 100, 100)
	if next != 0 || topicsTo != 0 || repliesTo != 0 {
		t.Errorf("level 3 should have no auto next, got (%d,%d,%d)", next, topicsTo, repliesTo)
	}
}
