package notification

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
	mailpkg "nexforum--git/internal/platform/mail"
)

// 与 internal/modules/modules.go 里的空导入配合：init 注册，main.go 不用再改。
func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "notification" }

// 建表不用写代码：migrations/business/<引擎>/006_notification.sql 由框架迁移运行器在启动时自动执行（重启服务即可）。

// Seed 种入菜单与按钮权限（setup.Seeder，初始化向导 / init 时），幂等。
func (module) Seed(db *gorm.DB) error { return seedMenus(db) }

// SeedOnStartup 每次启动补齐缺失的菜单（setup.StartupSeeder）；已齐全时只有一次查询。
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }

// Register 注册路由（/api/v1 下，默认要求登录），权限码 notification:list / notification:edit / notification:delete。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	// 异步邮件通道：未配置 SMTP 时使用 noop；配置见 NEXFORUM_SMTP_* 环境变量。
	stopMail := StartMailWorker(d.DB, mailpkg.FromEnv(), d.Log)
	if d.OnClose != nil {
		d.OnClose(stopMail)
	}
	h := NewHandler(NewService(d.DB))
	// 当前用户自己的通知：只要求登录，无需管理权限。单数前缀避免与 /notifications/:id 路由参数冲突。
	d.Public.GET("/public/email/unsubscribe", h.Unsubscribe)
	r.GET("/notification/mine", h.Mine)
	r.GET("/notification/unread-count", h.UnreadCount)
	r.GET("/notification/stream", h.Stream)
	r.POST("/notification/read-all", h.ReadAllHandler)
	r.POST("/notification/:id/read", h.Read)
	r.GET("/notifications", core.Perm("notification:list"), h.List)
	r.GET("/notifications/:id", core.Perm("notification:list"), h.Get)
	r.POST("/notifications", core.Perm("notification:edit"), h.Create)
	r.PUT("/notifications/:id", core.Perm("notification:edit"), h.Update)
	r.DELETE("/notifications/:id", core.Perm("notification:delete"), h.Delete)
	r.DELETE("/notifications", core.Perm("notification:delete"), h.DeleteBatch)
}
