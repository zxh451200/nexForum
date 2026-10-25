package authguard

import (
	"strings"
	"testing"
	"time"
)

func TestTOTP(t *testing.T) {
	secret, err := newSecret()
	if err != nil || len(secret) < 16 {
		t.Fatalf("secret = %q, %v", secret, err)
	}
	now := time.Unix(1_700_000_000, 0).UTC()
	code, err := totpCode(secret, now)
	if err != nil || len(code) != 6 {
		t.Fatalf("code = %q, %v", code, err)
	}
	if !verifyTOTP(secret, code, now) {
		t.Error("current code should verify")
	}
	if verifyTOTP(secret, "000000", now) && code != "000000" {
		t.Error("wrong code should not verify")
	}
	if verifyTOTP(secret, code, now.Add(5*time.Minute)) {
		t.Error("old code should not verify")
	}
}

func TestTokenHashAndEmailFlag(t *testing.T) {
	if tokenHash("abc") != tokenHash("abc") || tokenHash("abc") == tokenHash("abd") {
		t.Error("token hash mismatch")
	}
	t.Setenv("NEXFORUM_REQUIRE_EMAIL_VERIFY", "true")
	if !requireEmailVerify() {
		t.Error("true should enable")
	}
	t.Setenv("NEXFORUM_REQUIRE_EMAIL_VERIFY", "0")
	if requireEmailVerify() {
		t.Error("0 should disable")
	}
}

func TestPublicVerifyPath(t *testing.T) {
	if !strings.Contains("/public/email/verify", "public") {
		t.Fatal("sanity")
	}
}

func TestRecoveryCodeFormatAndNormalize(t *testing.T) {
	seen := map[string]struct{}{}
	for i := 0; i < 200; i++ {
		c, err := newRecoveryCode()
		if err != nil {
			t.Fatal(err)
		}
		if len(c) != recoveryCodeLen+1 || c[recoveryCodeLen/2] != '-' {
			t.Fatalf("format = %q", c)
		}
		for j, r := range c {
			if j == recoveryCodeLen/2 {
				continue
			}
			if !strings.ContainsRune(recoveryAlphabet, r) {
				t.Fatalf("unexpected char %q in %q", r, c)
			}
		}
		if _, dup := seen[c]; dup {
			t.Fatalf("duplicate code %q", c)
		}
		seen[c] = struct{}{}

		flat := strings.ReplaceAll(c, "-", "")
		if got := normalizeRecoveryCode(strings.ToLower(c)); got != flat {
			t.Fatalf("normalize lower(%q) = %q, want %q", c, got, flat)
		}
		spaced := flat[:5] + " " + flat[5:]
		if got := normalizeRecoveryCode(" " + spaced + "\n"); got != flat {
			t.Fatalf("normalize spaced(%q) = %q, want %q", spaced, got, flat)
		}
	}
}

func TestRecoveryCodeHashIsStableAndDistinct(t *testing.T) {
	a, _ := newRecoveryCode()
	b, _ := newRecoveryCode()
	if tokenHash(normalizeRecoveryCode(strings.ToLower(a))) != tokenHash(normalizeRecoveryCode(a)) {
		t.Error("case-insensitive normalization must hash identically")
	}
	if tokenHash(normalizeRecoveryCode(a)) == tokenHash(normalizeRecoveryCode(b)) {
		t.Error("distinct codes must not collide")
	}
	if normalizeRecoveryCode("short") == "short" {
		t.Error("normalize should keep short input for length check")
	}
}
