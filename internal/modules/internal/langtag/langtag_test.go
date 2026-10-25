package langtag

import "testing"

func TestNormalize(t *testing.T) {
	ok := map[string]string{
		"":           "",
		"en":         "en",
		"zh-hans":    "zh-Hans",
		"zh-Hans-CN": "zh-Hans-CN",
		"ja":         "ja",
	}
	for in, want := range ok {
		got, err := Normalize(in)
		if err != nil {
			t.Errorf("%q unexpected error %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
	for _, bad := range []string{"zh_CN", "english", "und", "x", "en US"} {
		if _, err := Normalize(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}
