// Package modules 汇总框架内置模块。每个内置模块在自己的 init() 里调用 core.RegisterBuiltin，
// 并在此文件加一行空导入，例如：
//
//	_ "nexadmin/modules/system/user"
//
// 这样 core 不需要反向依赖 modules（避免循环引用），main.go 也不用改。
package modules

import (
	_ "nexforum--git/modules/about"
	_ "nexforum--git/modules/ai"
	_ "nexforum--git/modules/apimonitor"
	_ "nexforum--git/modules/cachemonitor"
	_ "nexforum--git/modules/clienterror"
	_ "nexforum--git/modules/dashboard"
	_ "nexforum--git/modules/exportcenter"
	_ "nexforum--git/modules/file"
	_ "nexforum--git/modules/log"
	_ "nexforum--git/modules/message"
	_ "nexforum--git/modules/notice"
	_ "nexforum--git/modules/online"
	_ "nexforum--git/modules/openapi"
	_ "nexforum--git/modules/plugin"
	_ "nexforum--git/modules/profile"
	_ "nexforum--git/modules/recycle"
	_ "nexforum--git/modules/region"
	_ "nexforum--git/modules/servermonitor"
	_ "nexforum--git/modules/sso"
	_ "nexforum--git/modules/system/backup"
	_ "nexforum--git/modules/system/config"
	_ "nexforum--git/modules/system/dept"
	_ "nexforum--git/modules/system/dict"
	_ "nexforum--git/modules/system/menu"
	_ "nexforum--git/modules/system/post"
	_ "nexforum--git/modules/system/role"
	_ "nexforum--git/modules/system/tenant"
	_ "nexforum--git/modules/system/user"
)
