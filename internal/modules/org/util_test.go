package org

import "testing"

func TestNormalizeSlug(t *testing.T) {
	cases := map[string]string{
		"  NexForum Team ": "nexforum-team",
		"AI_Research":      "ai-research",
		"中文组织":             "",
		"--x--":            "x",
	}
	for in, want := range cases {
		if got := normalizeSlug(in); got != want {
			t.Errorf("normalizeSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRoles(t *testing.T) {
	if !validRole(RoleOwner) || !validRole(RoleAdmin) || !validRole(RoleMember) || validRole("guest") {
		t.Error("role whitelist broken")
	}
	if !canManage(RoleOwner, false) || !canManage(RoleAdmin, false) || canManage(RoleMember, false) {
		t.Error("canManage broken")
	}
	if !canManage("", true) {
		t.Error("super should always manage")
	}
	if !canAssign(RoleOwner, false, RoleAdmin) {
		t.Error("owner can assign admin")
	}
	if canAssign(RoleAdmin, false, RoleOwner) {
		t.Error("admin cannot assign owner")
	}
	if canAssign(RoleAdmin, false, RoleMember) == false {
		t.Error("admin can assign member")
	}
	if !canAssign("", true, RoleOwner) {
		t.Error("super can assign owner")
	}
}
