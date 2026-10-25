package wiki

import (
	"gorm.io/gorm"

	"nexforum--git/core/seed"
)

// seedMenus 补齐菜单与按钮权限：按业务键 code 匹配，不存在才插入，已存在（哪怕被改过）一律不动。
// 新增的菜单超管默认可见，普通角色需要到「角色管理」里分配。
func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, []seed.MenuItem{
		{Code: "wiki:list", Type: "menu", Title: "wiki.menu", Icon: "FileText", Path: "/wiki",
			Component: "wiki/WikiPage", Perm: "wiki:list", Sort: 100, KeepAlive: true},
		{Parent: "wiki:list", Code: "wiki:edit", Type: "button", Title: "common.edit", Perm: "wiki:edit", Sort: 10},
		{Parent: "wiki:list", Code: "wiki:delete", Type: "button", Title: "common.delete", Perm: "wiki:delete", Sort: 20},
	})
	return err
}
