package merge

import (
	"gorm.io/gorm"

	"nexforum--git/core/seed"
)

func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, menuItems())
	return err
}

// menuItems 是主题合并的出厂菜单：无 perm，页面内按钮由前端按超管身份显示。
func menuItems() []seed.MenuItem {
	return []seed.MenuItem{
		{Code: "merge:view", Type: "menu", Title: "merge.menu", Icon: "Combine", Path: "/moderation",
			Component: "merge/ModerationPage", Sort: 140},
	}
}
