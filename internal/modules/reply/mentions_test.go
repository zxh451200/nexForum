package reply

import "testing"

func TestExtractMentions(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"simple", "hello @admin please check", []string{"admin"}},
		{"chinese context", "请看下 @admin，谢谢", []string{"admin"}},
		{"dedupe case-insensitive", "@bob @Bob @BOB", []string{"bob"}},
		{"email not mention", "write to a@b.com", nil},
		{"email-like in text", "foo@bar.com and @admin", []string{"admin"}},
		{"too short name", "@ab nope", nil},
		{"invalid chars", "@ad-min nope", nil},
		{"multiple", "@alice @bob", []string{"alice", "bob"}},
	}
	for _, tc := range cases {
		got := extractMentions(tc.in)
		if len(got) != len(tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
				break
			}
		}
	}
}

func TestExtractMentionsLimit(t *testing.T) {
	content := ""
	for i := 0; i < 15; i++ {
		content += "@user" + string(rune('a'+i)) + " "
	}
	if got := extractMentions(content); len(got) != maxMentionsPerReply {
		t.Errorf("limit = %d, want %d", len(got), maxMentionsPerReply)
	}
}
