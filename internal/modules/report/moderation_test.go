package report

import "testing"

func TestValidateTargetType(t *testing.T) {
	for _, v := range []string{TargetTopic, TargetReply} {
		if err := validateTargetType(v); err != nil {
			t.Errorf("%q should pass, got %v", v, err)
		}
	}
	for _, v := range []string{"", "user", "topic; DROP TABLE report", "TOPIC"} {
		if err := validateTargetType(v); err == nil {
			t.Errorf("%q should fail", v)
		}
	}
}

func TestValidateReason(t *testing.T) {
	for _, v := range []string{"spam", "abuse", "inappropriate", "other"} {
		if err := validateReason(v); err != nil {
			t.Errorf("%q should pass, got %v", v, err)
		}
	}
	for _, v := range []string{"", "hate", "spam' OR '1'='1"} {
		if err := validateReason(v); err == nil {
			t.Errorf("%q should fail", v)
		}
	}
}

func TestValidateAction(t *testing.T) {
	for _, ok := range []string{ActionNone, ActionHide, ActionDelete} {
		if err := validateAction(ok); err != nil {
			t.Errorf("%q should pass: %v", ok, err)
		}
	}
	if err := validateAction(""); err == nil {
		t.Error("empty action should be rejected by validateAction (Decide normalizes it to none beforehand)")
	}
	for _, bad := range []string{"purge", "DELETE", "hide; DROP TABLE report"} {
		if err := validateAction(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
	if validActions[ActionHide] != "hidden" || validActions[ActionDelete] != "deleted" || validActions[ActionNone] != "" {
		t.Errorf("unexpected action mapping: %+v", validActions)
	}
}

func TestDecisionMapping(t *testing.T) {
	if validDecision[DecisionResolve] != StatusResolved {
		t.Error("resolve should map to resolved")
	}
	if validDecision[DecisionReject] != StatusRejected {
		t.Error("reject should map to rejected")
	}
	if _, ok := validDecision["delete"]; ok {
		t.Error("unknown decision must not be allowed")
	}
}
