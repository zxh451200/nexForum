package sanction

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

// TestRegisterRoutes 在无数据库环境下注册全部路由，捕获 Gin 的 method+path 冲突（panic）。
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: api}
	module{}.Register(api, d)

	want := []string{
		"GET /api/v1/users/:id/warnings",
		"POST /api/v1/users/:id/warnings",
		"GET /api/v1/users/:id/sanctions",
		"POST /api/v1/users/:id/sanctions",
		"DELETE /api/v1/users/:id/sanctions/:sid",
	}
	got := map[string]bool{}
	for _, r := range e.Routes() {
		got[r.Method+" "+r.Path] = true
	}
	for _, path := range want {
		if !got[path] {
			t.Errorf("route %q not registered", path)
		}
	}
}

// TestSanctionViewActive 确认列表项的 active 字段与撤销/到期规则一致。
func TestSanctionViewActive(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	future := now.Add(time.Hour)
	past := now.Add(-time.Hour)
	revoked := now.Add(-time.Minute)

	permanent := sanctionView(&Sanction{Kind: KindBan}, now)
	if !permanent.Active {
		t.Error("permanent ban should be active")
	}
	expired := sanctionView(&Sanction{Kind: KindSuspend, ExpiresAt: &past}, now)
	if expired.Active {
		t.Error("expired suspension should not be active")
	}
	futureView := sanctionView(&Sanction{Kind: KindSuspend, ExpiresAt: &future}, now)
	if !futureView.Active {
		t.Error("future suspension should be active")
	}
	revokedView := sanctionView(&Sanction{Kind: KindBan, RevokedAt: &revoked}, now)
	if revokedView.Active {
		t.Error("revoked sanction should not be active")
	}
}

// TestViewsDoNotExposeSensitiveFields 确认警告/处置响应不含邮箱、手机号等敏感字段。
func TestViewsDoNotExposeSensitiveFields(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	payloads := []any{
		warningView(&Warning{Reason: "spam"}),
		sanctionView(&Sanction{Kind: KindBan, Reason: "spam"}, now),
	}
	for _, p := range payloads {
		b, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		for _, forbidden := range []string{"email", "phone", "password", "username"} {
			if _, ok := m[forbidden]; ok {
				t.Errorf("%T must not expose %q", p, forbidden)
			}
		}
	}
}
