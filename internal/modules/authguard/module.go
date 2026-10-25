package authguard

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
	"nexforum--git/core/auth"
	"nexforum--git/core/event"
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
	svc := NewService(d.DB, d.Log)
	h := NewHandler(svc)

	auth.SetLoginGuard(func(ctx context.Context, u *auth.User, otp string) error {
		return svc.Guard(ctx, u, otp)
	})
	event.Subscribe(event.SubscriberFunc(func(e event.Event) {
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

	r.GET("/security/status", h.Status)
	r.POST("/security/2fa/setup", h.Setup)
	r.POST("/security/2fa/enable", h.Enable)
	r.POST("/security/2fa/disable", h.Disable)
	r.GET("/security/2fa/recovery", h.RecoveryStatus)
	r.POST("/security/2fa/recovery", h.GenerateRecovery)
	r.POST("/security/email/resend", h.Resend)
	d.Public.GET("/public/email/verify", h.VerifyEmail)
}
