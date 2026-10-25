package appeal

import (
	"gorm.io/gorm"

	"nexforum--git/core/seed"
)

func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, menuItems())
	return err
}

// menuItems 是举报申诉的出厂菜单：页面本身不设权限，处理标签页由前端按 report:edit 显示。
func menuItems() []seed.MenuItem {
	return []seed.MenuItem{
		{Code: "appeal:view", Type: "menu", Title: "appeal.menu", Icon: "Scale", Path: "/appeals",
			Component: "appeals/AppealsPage", Sort: 145},
	}
}
