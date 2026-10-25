package poll

import (
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/pkg/idgen"
)

func TestNormalizeQuestion(t *testing.T) {
	got, err := normalizeQuestion("  你支持哪个方案？  ")
	if err != nil || got != "你支持哪个方案？" {
		t.Fatalf("trim = %q, %v", got, err)
	}
	if _, err := normalizeQuestion("   "); err == nil {
		t.Error("empty should fail")
	}
	if _, err := normalizeQuestion(strings.Repeat("字", questionMax+1)); err == nil {
		t.Error("too long should fail")
	}
}

func TestNormalizeOptions(t *testing.T) {
	got, err := normalizeOptions([]string{" A ", "B", "A", " ", "C"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"A", "B", "C"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if _, err := normalizeOptions([]string{"A", " ", "A"}); err == nil {
		t.Error("less than 2 valid options should fail")
	}
	if _, err := normalizeOptions([]string{"A", strings.Repeat("字", optionMax+1)}); err == nil {
		t.Error("option too long should fail")
	}
	many := make([]string, 0, optionLimit+1)
	for i := 0; i <= optionLimit; i++ {
		many = append(many, string(rune('A'+i)))
	}
	if _, err := normalizeOptions(many); err == nil {
		t.Error("more than 10 options should fail")
	}
}

func TestParseClosesAt(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if v, err := parseClosesAt("   ", now); err != nil || v != nil {
		t.Fatalf("empty = %v, %v", v, err)
	}
	if _, err := parseClosesAt("2026-01-02", now); err == nil {
		t.Error("non RFC3339 should fail")
	}
	if _, err := parseClosesAt("2026-01-02T03:04:05Z", now); err == nil {
		t.Error("past time should fail")
	}
	v, err := parseClosesAt("2026-01-02T05:04:05+01:00", now)
	if err != nil {
		t.Fatalf("future time: %v", err)
	}
	if v == nil || !v.Equal(time.Date(2026, 1, 2, 4, 4, 5, 0, time.UTC)) {
		t.Fatalf("utc conversion = %v", v)
	}
}

func TestPollClosed(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if pollClosed(nil, now) {
		t.Error("nil closesAt should not be closed")
	}
	future := now.Add(time.Minute)
	if pollClosed(&future, now) {
		t.Error("future closesAt should not be closed")
	}
	same := now
	if pollClosed(&same, now) {
		t.Error("equal closesAt should not be closed")
	}
	past := now.Add(-time.Minute)
	if !pollClosed(&past, now) {
		t.Error("past closesAt should be closed")
	}
}

func TestNormalizeOptionIDs(t *testing.T) {
	got, err := normalizeOptionIDs([]string{" 3 ", "1", "3", "2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []idgen.ID{3, 1, 2}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if _, err := normalizeOptionIDs([]string{"", " "}); err == nil {
		t.Error("empty should fail")
	}
	if _, err := normalizeOptionIDs([]string{"0"}); err == nil {
		t.Error("zero should fail")
	}
	if _, err := normalizeOptionIDs([]string{"abc"}); err == nil {
		t.Error("invalid id should fail")
	}
}

func TestFormatClosesAt(t *testing.T) {
	if formatClosesAt(nil) != nil {
		t.Error("nil should stay nil")
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("CST", 8*3600))
	got := formatClosesAt(&at)
	if got == nil || *got != "2026-01-01T19:04:05Z" {
		t.Fatalf("format = %v", got)
	}
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: e.Group("/api/v1")}
	module{}.Register(api, d)
}
