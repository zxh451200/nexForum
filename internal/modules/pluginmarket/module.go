package pluginmarket

import (
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
	"nexforum--git/core/middleware"
	"nexforum--git/core/seed"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "pluginmarket" }

func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, []seed.MenuItem{
		{Code: "pluginMarket:view", Type: "menu", Title: "pluginMarket.menu", Icon: "Store", Path: "/plugin-market",
			Component: "pluginmarket/PluginMarketPage", Sort: 230, KeepAlive: true},
	})
	return err
}

func (module) Seed(db *gorm.DB) error          { return seedMenus(db) }
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }

func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.Log))
	lim := middleware.RateLimit(d.Cache, d.Log, "plugin-market", middleware.ByUser(), 20, time.Minute)

	r.GET("/plugin-market/catalog", h.Catalog)
	r.POST("/plugin-market/download", lim, h.Download)
}
