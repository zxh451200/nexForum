package aiassist

import "testing"

func TestParseWriteJSON(t *testing.T) {
	p, err := parseWriteJSON("```json\n{\"titles\":[\" A \",\"B\",\"C\",\"D\"],\"body\":\"这是一个足够长的正文草稿内容，用于验证解析逻辑是否正常。\"}\n```")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Titles) != 3 || p.Titles[0] != "A" || p.Body != "这是一个足够长的正文草稿内容，用于验证解析逻辑是否正常。" {
		t.Fatalf("parsed = %+v", p)
	}
	for _, bad := range []string{`{}`, `{"titles":["a"],"body":""}`, `not-json`, `{"titles":[],"body":"x"}`} {
		if _, err := parseWriteJSON(bad); err == nil {
			t.Errorf("must reject %q", bad)
		}
	}
}

func TestBuildWritePrompt(t *testing.T) {
	sys, prompt := buildWritePrompt("ja-JP", "标题", "正文", "方向")
	if sys == "" || prompt == "" {
		t.Fatal("empty prompt")
	}
	for _, want := range []string{"ja-JP", "标题", "正文", "方向"} {
		if !contains(prompt, want) {
			t.Errorf("prompt missing %q", want)
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
