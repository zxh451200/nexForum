package sanction

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"

	"nexforum--git/core"
)

// expiryInterval 是过期禁言自动恢复的检查周期。
const expiryInterval = 10 * time.Minute

// StartExpiryWorker 启动后台恢复协程：每 10 分钟把已到期禁言对应的账号恢复为正常。
// 启动瞬间不执行（避免与迁移/种子/测试抢占）；返回的 stop 幂等，可登记到 Deps.OnClose。
func StartExpiryWorker(d *core.Deps) func() {
	if d == nil || d.DB == nil {
		return func() {}
	}
	svc := NewService(d.DB, d.Log)
	stopc := make(chan struct{})
	var once sync.Once

	if d.Log != nil {
		d.Log.Info("sanction: expiry worker started", zap.Duration("interval", expiryInterval))
	}
	go func() {
		ticker := time.NewTicker(expiryInterval)
		defer ticker.Stop()
		for {
			select {
			case <-stopc:
				if d.Log != nil {
					d.Log.Info("sanction: expiry worker stopped")
				}
				return
			case <-ticker.C:
				restored, err := svc.RestoreExpired(context.Background())
				switch {
				case err != nil:
					if d.Log != nil {
						d.Log.Warn("sanction: restore expired suspensions failed", zap.Error(err))
					}
				case restored > 0:
					if d.Log != nil {
						d.Log.Info("sanction: expired suspensions restored", zap.Int("users", restored))
					}
				}
			}
		}
	}()

	return func() { once.Do(func() { close(stopc) }) }
}
