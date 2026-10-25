package merge

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
	logmod "nexforum--git/modules/log"
)

// 与 internal/modules/modules.go 里的空导入配合：init 注册，main.go 不用再改。
func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "merge" }

// 不新建表：topic.merged_into 由 migrations/business/<引擎>/038_topic_merge.sql 增加。

func (module) Seed(db *gorm.DB) error { return seedMenus(db) }

func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }

// audit 在请求时再取 Default()（业务模块 init 早于内置 log 模块）。
func audit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if s := logmod.Default(); s != nil {
			s.Middleware("merge", "merge")(c)
			return
		}
		c.Next()
	}
}

// Register 注册主题合并路由。合并只允许超管（superOnly），不新增权限码；
// 菜单 merge:view 无 perm，保证页面可达、但页面内操作区由前端按 super 显示。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	r.POST("/topics/:id/merge", superOnly(), audit(), h.Merge)
}
