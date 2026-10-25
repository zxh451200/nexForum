package sanction

import (
	"gorm.io/gorm"

	"nexforum--git/core/seed"
)

// seedMenus 补齐用户处罚管理菜单（仅 report:edit 可见）。
func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, []seed.MenuItem{
		{Code: "user-admin:view", Type: "menu", Title: "userAdmin.menu", Icon: "ShieldAlert", Path: "/user-admin",
			Component: "useradmin/UserAdminPage", Perm: "report:edit", Sort: 146, KeepAlive: true},
	})
	return err
}

func (module) Seed(db *gorm.DB) error          { return seedMenus(db) }
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }
