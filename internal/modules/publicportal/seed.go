package publicportal

import (
	"gorm.io/gorm"

	"nexforum--git/core/seed"
)

// seedMenus 补齐「论坛」菜单；公开页面由服务端渲染，登录后的论坛页走前端路由。
func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, []seed.MenuItem{
		{Code: "forum:view", Type: "menu", Title: "forum.menu", Icon: "MessagesSquare", Path: "/forum",
			Component: "forum/ForumPage", Sort: 90, KeepAlive: true},
	})
	return err
}

func (module) Seed(db *gorm.DB) error          { return seedMenus(db) }
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }
