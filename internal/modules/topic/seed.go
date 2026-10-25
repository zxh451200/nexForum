package topic

import (
	"gorm.io/gorm"

	"nexforum--git/core/seed"
)

// seedMenus 补齐菜单与按钮权限：按业务键 code 匹配，不存在才插入，已存在（哪怕被改过）一律不动。
// 新增的菜单超管默认可见，普通角色需要到「角色管理」里分配。
func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, []seed.MenuItem{
		{Code: "topic:list", Type: "menu", Title: "topic.menu", Icon: "FileText", Path: "/topic",
			Component: "topic/TopicPage", Perm: "topic:list", Sort: 100, KeepAlive: true},
		{Parent: "topic:list", Code: "topic:edit", Type: "button", Title: "common.edit", Perm: "topic:edit", Sort: 10},
		{Parent: "topic:list", Code: "topic:delete", Type: "button", Title: "common.delete", Perm: "topic:delete", Sort: 20},
	})
	return err
}
