// Package userprofile 提供公开用户主页资料：匿名读取公开信息、登录用户维护自己的资料。
// 资料存在 biz_user_profile；用户名/昵称/头像/注册时间只读 sys_user，邮箱与手机号永不返回。
package userprofile

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Profile 对应 biz_user_profile：一个用户在当前租户内只有一行。
type Profile struct {
	database.TenantModel
	UserID   idgen.ID `gorm:"column:user_id"`
	Bio      string   `gorm:"column:bio"`
	Website  string   `gorm:"column:website"`
	Location string   `gorm:"column:location"`
}

func (Profile) TableName() string { return "biz_user_profile" }
