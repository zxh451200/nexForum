package bookmark

import (
	"gorm.io/gorm"

	"nexforum--git/core/seed"
)

// seedMenus 补齐「我的收藏」菜单；按 code 幂等，已存在不覆盖。
func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, []seed.MenuItem{
		{Code: "bookmark:list", Type: "menu", Title: "bookmark.menu", Icon: "Star", Path: "/bookmarks",
			Component: "bookmarks/BookmarksPage", Sort: 110, KeepAlive: true},
	})
	return err
}

func (module) Seed(db *gorm.DB) error          { return seedMenus(db) }
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }
