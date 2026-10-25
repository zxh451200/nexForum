package preference

import "testing"

func TestValidateLocale(t *testing.T) {
	ok := map[string]string{
		"en":         "en",
		"zh-hans":    "zh-Hans",
		"zh-Hans-CN": "zh-Hans-CN",
		"ja":         "ja",
	}
	for in, want := range ok {
		got, err := validateLocale(in)
		if err != nil {
			t.Errorf("%q unexpected error %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("validateLocale(%q) = %q, want %q", in, got, want)
		}
	}
	for _, bad := range []string{"", "english", "zh_CN", "x", "und"} {
		if _, err := validateLocale(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}

func TestValidateTimezone(t *testing.T) {
	for _, ok := range []string{"UTC", "Asia/Shanghai", "America/New_York", "Europe/London"} {
		if _, err := validateTimezone(ok); err != nil {
			t.Errorf("%q should pass: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "GMT+8", "+08:00", "Mars/Olympus"} {
		if _, err := validateTimezone(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}

func TestValidateLangPrefs(t *testing.T) {
	got, err := validateLangPrefs([]LangPref{
		{Lang: "en", Weight: 0.5},
		{Lang: "zh-Hans", Weight: 1},
		{Lang: "en", Weight: 0.9},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("dedupe failed: %+v", got)
	}
	if got[0].Lang != "zh-Hans" || got[1].Lang != "en" {
		t.Errorf("weight sort failed: %+v", got)
	}
	if _, err := validateLangPrefs([]LangPref{{Lang: "en", Weight: 1.5}}); err == nil {
		t.Error("weight > 1 should fail")
	}
	tooMany := make([]LangPref, 6)
	for i := range tooMany {
		tooMany[i] = LangPref{Lang: "en", Weight: 1}
	}
	if _, err := validateLangPrefs(tooMany); err == nil {
		t.Error("more than 5 should fail")
	}
}

func TestDefaults(t *testing.T) {
	if !defaults.NotifyReplyInApp || !defaults.NotifyMentionInApp || !defaults.NotifyDMInApp || !defaults.NotifySubscriptionInApp {
		t.Error("in-app reply/mention/dm/subscription notification should default to enabled")
	}
	if defaults.NotifyReplyEmail || defaults.NotifyMentionEmail || defaults.NotifySubscriptionEmail {
		t.Error("email notifications should default to disabled (no SMTP configured)")
	}
	if defaults.Locale != "en" || defaults.Timezone != "UTC" || !defaults.TranslationEnable {
		t.Errorf("unexpected defaults: %+v", defaults)
	}
}

func TestLangPrefsJSONRoundTrip(t *testing.T) {
	in := []LangPref{{Lang: "zh-Hans", Weight: 1}, {Lang: "en", Weight: 0.3}}
	s := marshalLangPrefs(in)
	out := unmarshalLangPrefs(s)
	if len(out) != 2 || out[0].Lang != "zh-Hans" {
		t.Fatalf("round trip = %+v", out)
	}
	if got := unmarshalLangPrefs("not-json"); len(got) != 0 {
		t.Errorf("dirty data should yield empty, got %+v", got)
	}
}
