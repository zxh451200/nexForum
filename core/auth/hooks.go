package auth

import (
	"context"
	"sync"
)

// LoginGuard 是登录成功后的业务钩子（例如 TOTP / 邮箱验证）。
// 返回 error 时登录失败；可用 response.Error.Reason 告知前端需要补充验证码。
var loginGuard struct {
	mu sync.RWMutex
	fn func(ctx context.Context, u *User, otp string) error
}

// SetLoginGuard 注册登录守卫（后注册覆盖先注册）；传 nil 取消。
func SetLoginGuard(fn func(ctx context.Context, u *User, otp string) error) {
	loginGuard.mu.Lock()
	loginGuard.fn = fn
	loginGuard.mu.Unlock()
}

func runLoginGuard(ctx context.Context, u *User, otp string) error {
	loginGuard.mu.RLock()
	fn := loginGuard.fn
	loginGuard.mu.RUnlock()
	if fn == nil {
		return nil
	}
	return fn(ctx, u, otp)
}
