package aiassist

import "testing"

func TestNormalizePage(t *testing.T) {
	cases := []struct{ page, size, wantP, wantS int }{
		{0, 0, 1, 10},
		{-3, 5, 1, 5},
		{2, 100, 2, 50},
		{1, 20, 1, 20},
	}
	for _, c := range cases {
		p, s := normalizePageForTest(c.page, c.size)
		if p != c.wantP || s != c.wantS {
			t.Errorf("normalizePage(%d,%d)=(%d,%d), want (%d,%d)", c.page, c.size, p, s, c.wantP, c.wantS)
		}
	}
}
