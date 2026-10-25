package topic

import (
	"testing"

	"nexforum--git/pkg/idgen"
)

func TestOrderClause(t *testing.T) {
	cases := map[string]string{
		"":         "id DESC",
		"pinned":   "is_pinned DESC, id DESC",
		"active":   "COALESCE(last_reply_at, created_at) DESC, id DESC",
		"oldest":   "id ASC",
		"bogus":    "id DESC",
		"id; DROP": "id DESC",
	}
	for in, want := range cases {
		if got := orderClause(in); got != want {
			t.Errorf("orderClause(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDedupeIDs(t *testing.T) {
	got := dedupeIDs([]idgen.ID{3, 1, 3, 0, 2, 1})
	want := []idgen.ID{3, 1, 2}
	if len(got) != len(want) {
		t.Fatalf("dedupeIDs = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("dedupeIDs = %v, want %v", got, want)
		}
	}
}

func TestValidateTagCount(t *testing.T) {
	if err := validateTagCount(maxTagsPerTopic); err != nil {
		t.Errorf("exactly max should pass, got %v", err)
	}
	if err := validateTagCount(maxTagsPerTopic + 1); err == nil {
		t.Error("over max should fail")
	}
}
