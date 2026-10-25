package report

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
	"nexforum--git/internal/modules/aiassist"
	logmod "nexforum--git/modules/log"
)

// 与 internal/modules/modules.go 里的空导入配合：init 注册，main.go 不用再改。
func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "report" }

// audit 在请求时再取 Default()（业务模块 init 早于内置 log 模块）；模块被停用时直接放行。
func audit(typ string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if s := logmod.Default(); s != nil {
			s.Middleware("report", typ)(c)
			return
		}
		c.Next()
	}
}

// 建表不用写代码：migrations/business/<引擎>/009_report.sql 由框架迁移运行器在启动时自动执行（重启服务即可）。

// Seed 种入菜单与按钮权限（setup.Seeder，初始化向导 / init 时），幂等。
func (module) Seed(db *gorm.DB) error { return seedMenus(db) }

// SeedOnStartup 每次启动补齐缺失的菜单（setup.StartupSeeder）；已齐全时只有一次查询。
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }

// Register 注册路由（/api/v1 下，默认要求登录），权限码 report:list / report:edit / report:delete。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB), aiassist.NewService(d.DB, d.Config))
	// 普通用户：提交举报、查看自己提交的举报（无需管理权限）
	r.POST("/report", h.Submit)
	r.GET("/report/mine", h.Mine)
	r.POST("/reports/:id/decide", core.Perm("report:edit"), audit("decide"), h.Decide)
	r.POST("/reports/:id/ai-review", core.Perm("report:edit"), h.AIReview)
	r.GET("/reports/queue", core.Perm("report:list"), h.Queue)
	r.GET("/reports", core.Perm("report:list"), h.List)
	r.GET("/reports/:id", core.Perm("report:list"), h.Get)
	r.POST("/reports", core.Perm("report:edit"), h.Create)
	r.PUT("/reports/:id", core.Perm("report:edit"), h.Update)
	r.DELETE("/reports/:id", core.Perm("report:delete"), audit("delete"), h.Delete)
	r.DELETE("/reports", core.Perm("report:delete"), audit("batch_delete"), h.DeleteBatch)
}
