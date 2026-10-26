package notification

import (
	"gorm.io/gorm"

	"nexforum--git/core/seed"
)

// seedMenus 补齐菜单与按钮权限：按业务键 code 匹配，不存在才插入，已存在（哪怕被改过）一律不动。
// 新增的菜单超管默认可见，普通角色需要到「角色管理」里分配。
func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, []seed.MenuItem{
		{Code: "notification:list", Type: "menu", Title: "notification.menu", Icon: "FileText", Path: "/notification",
			Component: "notification/NotificationPage", Perm: "notification:list", Sort: 100, KeepAlive: true},
		{Parent: "notification:list", Code: "notification:edit", Type: "button", Title: "common.edit", Perm: "notification:edit", Sort: 10},
		{Parent: "notification:list", Code: "notification:delete", Type: "button", Title: "common.delete", Perm: "notification:delete", Sort: 20},
		{Code: "myNotifications:view", Type: "menu", Title: "myNotifications.menu", Icon: "Bell", Path: "/my-notifications",
			Component: "mynotifications/MyNotificationsPage", Sort: 125, KeepAlive: true},
	})
	return err
}
