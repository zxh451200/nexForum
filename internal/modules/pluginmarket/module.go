package pluginmarket

import (
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
	"nexforum--git/core/middleware"
	"nexforum--git/core/seed"
	logmod "nexforum--git/modules/log"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "pluginmarket" }

// audit 在请求时再取 Default()（业务模块 init 早于内置 log 模块）；模块被停用时直接放行。
func audit(typ string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if s := logmod.Default(); s != nil {
			s.Middleware("pluginmarket", typ)(c)
			return
		}
		c.Next()
	}
}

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
	r.POST("/plugin-market/download", lim, audit("download"), h.Download)
}
