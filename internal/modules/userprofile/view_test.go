package userprofile

import (
	"encoding/json"
	"testing"
	"time"

	"nexforum--git/pkg/idgen"
)

// TestPublicViewJSONWhitelist 确认公开主页只输出白名单字段，绝不泄漏 email / phone。
func TestPublicViewJSONWhitelist(t *testing.T) {
	joined := time.Date(2025, 5, 1, 12, 0, 0, 0, time.UTC)
	u := &publicUser{ID: 42, Username: "alice", Nickname: "Alice", Avatar: "a.png", CreatedAt: joined}
	p := &Profile{Bio: "hi", Website: "https://example.com", Location: "上海"}

	v := newPublicView(u, p, 3, 5, 2)
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"id", "username", "nickname", "avatar", "bio", "website", "location",
		"joinedAt", "topicsCount", "repliesCount", "trustLevel",
	}
	if len(m) != len(want) {
		t.Fatalf("unexpected field count %d: %v", len(m), m)
	}
	for _, k := range want {
		if _, ok := m[k]; !ok {
			t.Errorf("missing field %q", k)
		}
	}
	for _, forbidden := range []string{"email", "phone", "password", "status", "tenantId"} {
		if _, ok := m[forbidden]; ok {
			t.Errorf("sensitive field %q must not be exposed", forbidden)
		}
	}
	if m["id"] != "42" {
		t.Errorf("id should be a string, got %v", m["id"])
	}
	if v.TopicsCount != 3 || v.RepliesCount != 5 || v.TrustLevel != 2 {
		t.Errorf("unexpected counters: %+v", v)
	}
}

func TestNewPublicViewWithoutProfile(t *testing.T) {
	u := &publicUser{ID: 7, Username: "bob", Nickname: "Bob"}
	v := newPublicView(u, nil, 0, 0, 1)
	if v.Bio != "" || v.Website != "" || v.Location != "" {
		t.Errorf("missing profile should yield empty fields: %+v", v)
	}
	if v.ID != idgen.ID(7) || v.Username != "bob" || v.TrustLevel != 1 {
		t.Errorf("unexpected view: %+v", v)
	}
}
