package subscription

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
	"nexforum--git/core/seed"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "subscription" }

// Register 注册订阅路由；全部要求登录，只能操作自己的订阅。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	r.PUT("/subscriptions", h.Add)
	r.DELETE("/subscriptions", h.Remove)
	r.GET("/subscriptions/status", h.Status)
	r.GET("/subscriptions/mine", h.Mine)
}

// seedMenus 补齐「我的订阅」菜单；按 code 幂等，已存在不覆盖。
func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, []seed.MenuItem{
		{Code: "subscription:list", Type: "menu", Title: "subscription.menu", Icon: "BellRing", Path: "/subscriptions",
			Component: "subscriptions/SubscriptionsPage", Sort: 125, KeepAlive: true},
	})
	return err
}

func (module) Seed(db *gorm.DB) error          { return seedMenus(db) }
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }
