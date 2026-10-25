package sanction

import (
	"testing"
	"time"
)

func TestNormalizeKind(t *testing.T) {
	ok := map[string]string{"suspend": KindSuspend, "SUSPEND": KindSuspend, " ban ": KindBan}
	for in, want := range ok {
		got, err := normalizeKind(in)
		if err != nil || got != want {
			t.Errorf("normalizeKind(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "mute", "delete"} {
		if _, err := normalizeKind(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}

func TestNormalizeReason(t *testing.T) {
	if _, err := normalizeReason("  spam!  "); err != nil {
		t.Errorf("5-char reason should pass: %v", err)
	}
	if _, err := normalizeReason("abc"); err == nil {
		t.Error("reason shorter than 5 should fail")
	}
	if _, err := normalizeReason(""); err == nil {
		t.Error("empty reason should fail")
	}
	tooLong := make([]rune, maxReasonRunes+1)
	for i := range tooLong {
		tooLong[i] = 'a'
	}
	if _, err := normalizeReason(string(tooLong)); err == nil {
		t.Error("reason over 500 should fail")
	}
}

func TestNormalizeExpiresAt(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	future := "2026-06-01T12:00:00Z"
	past := "2025-12-01T00:00:00Z"
	empty := ""

	// ban 必须永久。
	if got, err := normalizeExpiresAt(KindBan, nil, now); err != nil || got != nil {
		t.Errorf("ban without expires should pass: %v, %v", got, err)
	}
	if _, err := normalizeExpiresAt(KindBan, &future, now); err == nil {
		t.Error("ban with expiresAt should fail")
	}
	if _, err := normalizeExpiresAt(KindBan, &empty, now); err != nil {
		t.Errorf("ban with empty expiresAt should pass: %v", err)
	}

	// suspend 可永久、可到期。
	if got, err := normalizeExpiresAt(KindSuspend, nil, now); err != nil || got != nil {
		t.Errorf("suspend without expires should pass: %v, %v", got, err)
	}
	if got, err := normalizeExpiresAt(KindSuspend, &empty, now); err != nil || got != nil {
		t.Errorf("suspend with empty expires should pass: %v, %v", got, err)
	}
	got, err := normalizeExpiresAt(KindSuspend, &future, now)
	if err != nil || got == nil || !got.Equal(time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("suspend with future expires should pass: %v, %v", got, err)
	}
	if _, err := normalizeExpiresAt(KindSuspend, &past, now); err == nil {
		t.Error("suspend with past expires should fail")
	}
	bad := "2026-06-01"
	if _, err := normalizeExpiresAt(KindSuspend, &bad, now); err == nil {
		t.Error("non-RFC3339 expires should fail")
	}
}

func TestNormalizeSanctionInput(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	future := "2026-06-01T12:00:00Z"

	kind, reason, expires, err := normalizeSanctionInput(CreateSanctionForm{
		Kind: " Suspend ", Reason: " repeated spam ", ExpiresAt: &future,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if kind != KindSuspend || reason != "repeated spam" || expires == nil {
		t.Errorf("unexpected normalized input: %q %q %v", kind, reason, expires)
	}

	if _, _, _, err := normalizeSanctionInput(CreateSanctionForm{Kind: "ban", Reason: "bad"}, now); err == nil {
		t.Error("short reason should fail")
	}
	if _, _, _, err := normalizeSanctionInput(CreateSanctionForm{Kind: "ban", Reason: "permanent ban", ExpiresAt: &future}, now); err == nil {
		t.Error("ban with expires should fail")
	}
}

func TestIsActive(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)
	revoked := now.Add(-time.Minute)

	cases := []struct {
		name    string
		revoked *time.Time
		expires *time.Time
		want    bool
	}{
		{"permanent", nil, nil, true},
		{"not expired", nil, &future, true},
		{"expired", nil, &past, false},
		{"revoked", &revoked, nil, false},
		{"revoked and future expiry", &revoked, &future, false},
	}
	for _, c := range cases {
		if got := isActive(c.revoked, c.expires, now); got != c.want {
			t.Errorf("%s: isActive = %v, want %v", c.name, got, c.want)
		}
	}
}
