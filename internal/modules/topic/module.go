package topic

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
)

// 与 internal/modules/modules.go 里的空导入配合：init 注册，main.go 不用再改。
func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "topic" }

// 建表不用写代码：migrations/business/<引擎>/002_topic.sql 由框架迁移运行器在启动时自动执行（重启服务即可）。

// Seed 种入菜单与按钮权限（setup.Seeder，初始化向导 / init 时），幂等。
func (module) Seed(db *gorm.DB) error { return seedMenus(db) }

// SeedOnStartup 每次启动补齐缺失的菜单（setup.StartupSeeder）；已齐全时只有一次查询。
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }

// Register 注册路由（/api/v1 下，默认要求登录），权限码 topic:list / topic:edit / topic:delete。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB, d.Log))
	// 游客只读：仅已发布且公开分类的主题
	d.Public.GET("/public/topics", h.PublicList)
	d.Public.GET("/public/topics/:id", h.PublicGet)
	r.GET("/topics", core.Perm("topic:list"), h.List)
	r.GET("/topics/:id", core.Perm("topic:list"), h.Get)
	r.GET("/topics/:id/revisions", h.Revisions)
	r.POST("/topics/:id/accept", core.Perm("topic:edit"), h.Accept)
	r.DELETE("/topics/:id/accept", core.Perm("topic:edit"), h.Unaccept)
	r.GET("/topics/:id/tags", core.Perm("topic:list"), h.Tags)
	r.PUT("/topics/:id/tags", core.Perm("topic:edit"), h.SetTags)
	d.Public.GET("/public/topics/:id/translations", h.PublicTranslation)
	r.GET("/topics/:id/translations", core.Perm("topic:list"), h.ListTranslations)
	r.PUT("/topics/:id/translations/:lang", core.Perm("topic:edit"), h.UpsertTranslation)
	r.DELETE("/topics/:id/translations/:lang", core.Perm("topic:edit"), h.DeleteTranslation)
	r.POST("/topics", core.Perm("topic:edit"), h.Create)
	r.PUT("/topics/:id", core.Perm("topic:edit"), h.Update)
	r.DELETE("/topics/:id", core.Perm("topic:delete"), h.Delete)
	r.DELETE("/topics", core.Perm("topic:delete"), h.DeleteBatch)
}
