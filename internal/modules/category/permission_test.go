package category

import (
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/pkg/idgen"
)

func row(role idgen.ID, read, post, reply, moderate bool) permissionRow {
	return permissionRow{RoleID: role, CanRead: read, CanPost: post, CanReply: reply, CanModerate: moderate}
}

func TestDecide_DefaultAllow(t *testing.T) {
	// 没有任何权限行：旧数据兼容，所有动作默认放行（含 actor 没有任何角色）。
	for _, action := range []permissionAction{actionRead, actionPost, actionReply, actionModerate} {
		if !decide(nil, nil, action) {
			t.Errorf("empty matrix must allow action %d", action)
		}
		if !decide(nil, []int64{7}, action) {
			t.Errorf("empty matrix must allow action %d with roles", action)
		}
	}
}

func TestDecide_RoleFlagMatrix(t *testing.T) {
	rows := []permissionRow{
		row(1, true, false, false, false), // 只读角色
		row(2, true, true, false, false),  // 可发帖角色
		row(3, false, false, true, true),  // 可回复/管理角色
	}
	cases := []struct {
		name   string
		roles  []int64
		action permissionAction
		want   bool
	}{
		{"只读角色可读", []int64{1}, actionRead, true},
		{"只读角色不可发帖", []int64{1}, actionPost, false},
		{"只读角色不可回复", []int64{1}, actionReply, false},
		{"只读角色不可管理", []int64{1}, actionModerate, false},
		{"发帖角色可发帖", []int64{2}, actionPost, true},
		{"发帖角色不可回复", []int64{2}, actionReply, false},
		{"回复角色可回复", []int64{3}, actionReply, true},
		{"回复角色可管理", []int64{3}, actionModerate, true},
		{"回复角色不可读", []int64{3}, actionRead, false},
		{"多角色取并集（有任一 true 即放行）", []int64{1, 2}, actionPost, true},
		{"多角色取并集（回复）", []int64{1, 3}, actionReply, true},
		{"多角色全 false 仍拒绝", []int64{1, 2}, actionReply, false},
		{"未配置的角色被拒绝", []int64{99}, actionRead, false},
		{"actor 没有角色被拒绝", nil, actionRead, false},
		{"空角色列表被拒绝", []int64{}, actionPost, false},
	}
	for _, tc := range cases {
		if got := decide(rows, tc.roles, tc.action); got != tc.want {
			t.Errorf("%s: decide = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestDecide_ExplicitDeny(t *testing.T) {
	rows := []permissionRow{row(5, false, false, false, false)}
	for _, action := range []permissionAction{actionRead, actionPost, actionReply, actionModerate} {
		if decide(rows, []int64{5}, action) {
			t.Errorf("explicit false must deny action %d", action)
		}
	}
	// 有行即代表“该分类已显式配置”，即使 actor 的角色不在矩阵里也拒绝。
	if decide(rows, []int64{6}, actionRead) {
		t.Error("role outside matrix must be denied")
	}
}

func TestPermissionRow_Allows(t *testing.T) {
	r := row(1, true, false, true, false)
	cases := map[permissionAction]bool{
		actionRead:     true,
		actionPost:     false,
		actionReply:    true,
		actionModerate: false,
	}
	for action, want := range cases {
		if got := r.allows(action); got != want {
			t.Errorf("allows(%d) = %v, want %v", action, got, want)
		}
	}
}

// TestPermissionRoutesRegistered 不连库，只验证矩阵端点的 method+path 已注册。
func TestPermissionRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: e.Group("/api/v1")}
	module{}.Register(api, d)

	want := map[string]bool{
		"GET /api/v1/categories/:id/permissions": false,
		"PUT /api/v1/categories/:id/permissions": false,
	}
	for _, r := range e.Routes() {
		key := r.Method + " " + r.Path
		if _, ok := want[key]; ok {
			want[key] = true
		}
	}
	for key, found := range want {
		if !found {
			t.Errorf("未注册路由 %s", key)
		}
	}
}
