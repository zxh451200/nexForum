package reply

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
)

// 与 internal/modules/modules.go 里的空导入配合：init 注册，main.go 不用再改。
func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "reply" }

// 建表不用写代码：migrations/business/<引擎>/007_reply.sql 由框架迁移运行器在启动时自动执行（重启服务即可）。

// Seed 种入菜单与按钮权限（setup.Seeder，初始化向导 / init 时），幂等。
func (module) Seed(db *gorm.DB) error { return seedMenus(db) }

// SeedOnStartup 每次启动补齐缺失的菜单（setup.StartupSeeder）；已齐全时只有一次查询。
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }

// Register 注册路由（/api/v1 下，默认要求登录），权限码 reply:list / reply:edit / reply:delete。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB, d.Log))
	r.GET("/replies", core.Perm("reply:list"), h.List)
	r.GET("/replies/:id", core.Perm("reply:list"), h.Get)
	r.GET("/replies/:id/revisions", h.Revisions)
	r.POST("/replies", core.Perm("reply:edit"), h.Create)
	r.PUT("/replies/:id", core.Perm("reply:edit"), h.Update)
	r.DELETE("/replies/:id", core.Perm("reply:delete"), h.Delete)
	r.DELETE("/replies", core.Perm("reply:delete"), h.DeleteBatch)
}
