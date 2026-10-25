package aiassist

import (
	"testing"
)

func TestClipText(t *testing.T) {
	if got := clipText("  hello  ", 10); got != "hello" {
		t.Errorf("trim = %q", got)
	}
	if got := clipText("这是一个很长的中文提示词", 5); got != "这是一个很" {
		t.Errorf("rune truncate = %q", got)
	}
	if clipText("abc", 0) != "abc" {
		t.Error("max<=0 should not truncate")
	}
}

func TestClassifyAIError(t *testing.T) {
	if got := classifyAIError(nil); got != "" {
		t.Errorf("nil err code = %q", got)
	}
	if got := classifyAIError(errString("request timeout")); got != "ai.timeout" {
		t.Errorf("timeout code = %q", got)
	}
	if got := classifyAIError(errString("context deadline exceeded")); got != "ai.timeout" {
		t.Errorf("deadline code = %q", got)
	}
	if got := classifyAIError(errString("upstream 500")); got != "ai.upstream" {
		t.Errorf("upstream code = %q", got)
	}
}

type errString string

func (e errString) Error() string { return string(e) }
