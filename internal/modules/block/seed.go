package block

import (
	"gorm.io/gorm"

	"nexforum--git/core/seed"
)

// menuItems 是“屏蔽管理”菜单出厂数据；按 code 幂等，已存在不覆盖。
func menuItems() []seed.MenuItem {
	return []seed.MenuItem{
		{Code: "blocks:view", Type: "menu", Title: "block.menu", Icon: "Ban", Path: "/blocks",
			Component: "blocks/BlocksPage", Sort: 130, KeepAlive: true},
	}
}

func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, menuItems())
	return err
}

func (module) Seed(db *gorm.DB) error          { return seedMenus(db) }
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }
