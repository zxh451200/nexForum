package sanction

import (
	"strings"
	"time"

	"nexforum--git/core/response"
)

// 处置类型：suspend = 禁言（可带到期时间）；ban = 封禁（必须永久）。
const (
	KindSuspend = "suspend"
	KindBan     = "ban"
)

const (
	minReasonRunes = 5
	maxReasonRunes = 500
)

func badReq(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func notFound(msg string) error { return response.NotFound("error.not_found").WithMsg(msg) }

// normalizeReason 去首尾空白后校验 5..500 个字符（按 rune 计）。
func normalizeReason(raw string) (string, error) {
	reason := strings.TrimSpace(raw)
	n := len([]rune(reason))
	if n < minReasonRunes {
		return "", badReq("理由至少 5 个字符")
	}
	if n > maxReasonRunes {
		return "", badReq("理由不能超过 500 个字符")
	}
	return reason, nil
}

// normalizeKind 只接受 suspend / ban。
func normalizeKind(raw string) (string, error) {
	kind := strings.ToLower(strings.TrimSpace(raw))
	if kind != KindSuspend && kind != KindBan {
		return "", badReq("处置类型只支持 suspend 或 ban")
	}
	return kind, nil
}

// normalizeExpiresAt 校验到期时间：必须是 RFC3339；ban 禁止设置；suspend 必须是未来时间。
func normalizeExpiresAt(kind string, raw *string, now time.Time) (*time.Time, error) {
	hasValue := raw != nil && strings.TrimSpace(*raw) != ""
	if kind == KindBan {
		if hasValue {
			return nil, badReq("封禁不能设置到期时间")
		}
		return nil, nil
	}
	if !hasValue {
		return nil, nil
	}
	v := strings.TrimSpace(*raw)
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil, badReq("到期时间必须是 RFC3339 格式")
	}
	t = t.UTC()
	if !t.After(now) {
		return nil, badReq("到期时间必须晚于当前时间")
	}
	return &t, nil
}

// normalizeSanctionInput 校验并规整创建处置的入参。
func normalizeSanctionInput(f CreateSanctionForm, now time.Time) (kind, reason string, expiresAt *time.Time, err error) {
	kind, err = normalizeKind(f.Kind)
	if err != nil {
		return "", "", nil, err
	}
	reason, err = normalizeReason(f.Reason)
	if err != nil {
		return "", "", nil, err
	}
	expiresAt, err = normalizeExpiresAt(kind, f.ExpiresAt, now)
	if err != nil {
		return "", "", nil, err
	}
	return kind, reason, expiresAt, nil
}

// isActive 判断处置是否生效中：未撤销，且未到期（空到期时间 = 永久）。
func isActive(revokedAt, expiresAt *time.Time, now time.Time) bool {
	if revokedAt != nil {
		return false
	}
	return expiresAt == nil || expiresAt.After(now)
}
