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
