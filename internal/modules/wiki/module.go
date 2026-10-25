package wiki

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
)

// 与 internal/modules/modules.go 里的空导入配合：init 注册，main.go 不用再改。
func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "wiki" }

// 建表不用写代码：migrations/business/<引擎>/025_wiki.sql 由框架迁移运行器在启动时自动执行（重启服务即可）。

// Seed 种入菜单与按钮权限（setup.Seeder，初始化向导 / init 时），幂等。
func (module) Seed(db *gorm.DB) error { return seedMenus(db) }

// SeedOnStartup 每次启动补齐缺失的菜单（setup.StartupSeeder）；已齐全时只有一次查询。
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }

// Register 注册路由（/api/v1 下，默认要求登录），权限码 wiki:list / wiki:edit / wiki:delete。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	// 游客只读：已发布且分类公开（或无分类）
	d.Public.GET("/public/wiki", h.PublicList)
	d.Public.GET("/public/wiki/:slug", h.PublicGetBySlug)
	r.GET("/wikis", core.Perm("wiki:list"), h.List)
	r.GET("/wikis/:id", core.Perm("wiki:list"), h.Get)
	r.POST("/wikis", core.Perm("wiki:edit"), h.Create)
	r.PUT("/wikis/:id", core.Perm("wiki:edit"), h.Update)
	r.DELETE("/wikis/:id", core.Perm("wiki:delete"), h.Delete)
	r.DELETE("/wikis", core.Perm("wiki:delete"), h.DeleteBatch)
}
