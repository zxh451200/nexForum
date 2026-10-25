package aiassist

import "testing"

func TestValidateEvalKind(t *testing.T) {
	for _, ok := range []string{evalKindRAG, evalKindModerate} {
		if err := validateEvalKind(ok); err != nil {
			t.Errorf("%q should pass: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "translate", "RAG", "x; DROP"} {
		if err := validateEvalKind(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}

func TestJudgeRAG(t *testing.T) {
	tru, fls := true, false
	res := &RAGAnswer{NoAnswer: false, Citations: []Citation{{Index: 1}}}
	if ok, _ := judgeRAG(ragExpect{NoAnswer: &fls, HasCitations: &tru}, res); !ok {
		t.Error("expected pass")
	}
	if ok, _ := judgeRAG(ragExpect{NoAnswer: &tru}, res); ok {
		t.Error("noAnswer mismatch should fail")
	}
	if ok, _ := judgeRAG(ragExpect{HasCitations: &fls}, res); ok {
		t.Error("citation mismatch should fail")
	}
	if ok, _ := judgeRAG(ragExpect{}, nil); ok {
		t.Error("nil result should fail")
	}
}

func TestJudgeModerate(t *testing.T) {
	if ok, _ := judgeModerate(moderateExpect{Risk: "high"}, &ModerationSuggestion{Risk: "high"}); !ok {
		t.Error("same risk should pass")
	}
	if ok, _ := judgeModerate(moderateExpect{Risk: "low"}, &ModerationSuggestion{Risk: "high"}); ok {
		t.Error("risk mismatch should fail")
	}
	if ok, _ := judgeModerate(moderateExpect{Risk: "low"}, nil); ok {
		t.Error("nil should fail")
	}
}
