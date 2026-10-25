package authguard

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
	"nexforum--git/core/auth"
	"nexforum--git/core/event"
	"nexforum--git/core/middleware"
	"nexforum--git/core/seed"
	"nexforum--git/core/tenant"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "authguard" }

func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, []seed.MenuItem{
		{Code: "security:view", Type: "menu", Title: "security.menu", Icon: "ShieldCheck", Path: "/security",
			Component: "security/SecurityPage", Sort: 135, KeepAlive: true},
	})
	return err
}

func (module) Seed(db *gorm.DB) error          { return seedMenus(db) }
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }

func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	svc := NewService(d.DB, d.Log, d.Cache)
	h := NewHandler(svc)

	auth.SetLoginGuard(func(ctx context.Context, u *auth.User, otp string) error {
		return svc.Guard(ctx, u, otp)
	})
	event.Subscribe(event.SubscriberFunc(func(e event.Event) {
		if e.Name != event.UserCreated { // 只有新建用户才发验证邮件，更新/停用/删除不能重置验证状态
			return
		}
		data, ok := e.Data.(event.UserData)
		if !ok || data.ID == 0 {
			return
		}
		go func() {
			ctx, cancel := context.WithTimeout(tenant.With(context.Background(), e.TenantID), 30*time.Second)
			defer cancel()
			if err := svc.SendVerification(ctx, data.ID); err != nil && d.Log != nil {
				d.Log.Warn("authguard: send verification failed")
			}
		}()
	}))

	lim := middleware.RateLimit(d.Cache, d.Log, "authguard", middleware.ByUser(), 10, time.Minute)
	r.GET("/security/status", h.Status)
	r.POST("/security/2fa/setup", lim, h.Setup)
	r.POST("/security/2fa/enable", lim, h.Enable)
	r.POST("/security/2fa/disable", lim, h.Disable)
	r.GET("/security/2fa/recovery", h.RecoveryStatus)
	r.POST("/security/2fa/recovery", lim, h.GenerateRecovery)
	r.POST("/security/email/resend", lim, h.Resend)
	d.Public.GET("/public/email/verify", h.VerifyEmail)
}
