package org

import (
	"regexp"
	"strings"
)

const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
)

var slugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func normalizeSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	out := make([]rune, 0, len(s))
	lastDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			out = append(out, r)
			lastDash = false
		} else if !lastDash {
			out = append(out, '-')
			lastDash = true
		}
	}
	v := strings.Trim(string(out), "-")
	if len(v) > 100 {
		v = strings.Trim(v[:100], "-")
	}
	return v
}

func validateSlug(s string) error {
	if s == "" || len(s) > 100 || !slugRe.MatchString(s) {
		return badReq("slug 只能包含小写字母、数字和连字符")
	}
	return nil
}

func validRole(r string) bool {
	return r == RoleOwner || r == RoleAdmin || r == RoleMember
}

// roleRank 越大权限越高；空角色（非成员）为 0。
func roleRank(r string) int {
	switch r {
	case RoleOwner:
		return 3
	case RoleAdmin:
		return 2
	case RoleMember:
		return 1
	default:
		return 0
	}
}

// canManage 判断操作者能否管理组织（超管始终可以）。
func canManage(role string, super bool) bool {
	return super || roleRank(role) >= roleRank(RoleAdmin)
}

// canAssign 判断操作者能否授予/移除某角色：owner 角色只能由 owner 或超管操作。
func canAssign(actorRole string, super bool, targetRole string) bool {
	if super {
		return true
	}
	if !canManage(actorRole, false) {
		return false
	}
	if targetRole == RoleOwner {
		return actorRole == RoleOwner
	}
	return true
}
