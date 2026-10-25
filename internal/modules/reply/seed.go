package reply

import (
	"gorm.io/gorm"

	"nexforum--git/core/seed"
)

// seedMenus 补齐菜单与按钮权限：按业务键 code 匹配，不存在才插入，已存在（哪怕被改过）一律不动。
// 新增的菜单超管默认可见，普通角色需要到「角色管理」里分配。
func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, []seed.MenuItem{
		{Code: "reply:list", Type: "menu", Title: "reply.menu", Icon: "FileText", Path: "/reply",
			Component: "reply/ReplyPage", Perm: "reply:list", Sort: 100, KeepAlive: true},
		{Parent: "reply:list", Code: "reply:edit", Type: "button", Title: "common.edit", Perm: "reply:edit", Sort: 10},
		{Parent: "reply:list", Code: "reply:delete", Type: "button", Title: "common.delete", Perm: "reply:delete", Sort: 20},
	})
	return err
}
