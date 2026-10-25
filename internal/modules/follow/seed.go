package follow

import (
	"gorm.io/gorm"

	"nexforum--git/core/seed"
)

// seedMenus 补齐「关注」菜单；按 code 幂等，已存在不覆盖。
func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, []seed.MenuItem{
		{Code: "follow:list", Type: "menu", Title: "follow.menu", Icon: "UserPlus", Path: "/follows",
			Component: "follows/FollowsPage", Sort: 120, KeepAlive: true},
	})
	return err
}

func (module) Seed(db *gorm.DB) error          { return seedMenus(db) }
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }
