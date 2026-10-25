package appeal

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
	logmod "nexforum--git/modules/log"
)

// 与 internal/modules/modules.go 里的空导入配合：init 注册，main.go 不用再改。
func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "appeal" }

// 建表不用写代码：migrations/business/<引擎>/039_appeal.sql 由框架迁移运行器在启动时自动执行（重启服务即可）。

// Seed 种入菜单（setup.Seeder，初始化向导 / init 时），幂等。
func (module) Seed(db *gorm.DB) error { return seedMenus(db) }

// SeedOnStartup 每次启动补齐缺失的菜单（setup.StartupSeeder）；已齐全时只有一次查询。
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }

// audit 在请求时再取 Default()（业务模块 init 早于内置 log 模块）；模块被停用时直接放行。
func audit(typ string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if s := logmod.Default(); s != nil {
			s.Middleware("appeal", typ)(c)
			return
		}
		c.Next()
	}
}

// Register 注册举报申诉路由（/api/v1 下，默认要求登录）。
// 提交/我的列表只要求登录；管理员列表与决定复用 report:edit 权限。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB, d.Log))
	r.POST("/reports/:id/appeal", audit("submit"), h.Submit)
	r.GET("/report-appeals/candidates", h.Candidates)
	r.GET("/report-appeals/mine", h.Mine)
	r.GET("/report-appeals", core.Perm("report:edit"), h.List)
	r.POST("/report-appeals/:id/decide", core.Perm("report:edit"), audit("decide"), h.Decide)
}
