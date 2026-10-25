// Package modules 汇总业务模块。每个业务模块在自己包的 init() 里调用 core.RegisterBuiltin，
// 标记行之间的空导入由 `nexadmin add module` 维护，请勿手改；cmd/server/main.go 已空导入本包。
package modules

import (
	// nexadmin:modules:begin
	_ "nexforum--git/internal/modules/account"
	_ "nexforum--git/internal/modules/aiassist"
	_ "nexforum--git/internal/modules/analytics"
	_ "nexforum--git/internal/modules/appeal"
	_ "nexforum--git/internal/modules/attachment"
	_ "nexforum--git/internal/modules/authguard"
	_ "nexforum--git/internal/modules/block"
	_ "nexforum--git/internal/modules/bookmark"
	_ "nexforum--git/internal/modules/category"
	_ "nexforum--git/internal/modules/digest"
	_ "nexforum--git/internal/modules/dm"
	_ "nexforum--git/internal/modules/example"
	_ "nexforum--git/internal/modules/follow"
	_ "nexforum--git/internal/modules/gamification"
	_ "nexforum--git/internal/modules/merge"
	_ "nexforum--git/internal/modules/notification"
	_ "nexforum--git/internal/modules/org"
	_ "nexforum--git/internal/modules/poll"
	_ "nexforum--git/internal/modules/pluginmarket"
	_ "nexforum--git/internal/modules/preference"
	_ "nexforum--git/internal/modules/publicportal"
	_ "nexforum--git/internal/modules/reaction"
	_ "nexforum--git/internal/modules/reply"
	_ "nexforum--git/internal/modules/report"
	_ "nexforum--git/internal/modules/revision"
	_ "nexforum--git/internal/modules/sanction"
	_ "nexforum--git/internal/modules/search"
	_ "nexforum--git/internal/modules/semantic"
	_ "nexforum--git/internal/modules/subscription"
	_ "nexforum--git/internal/modules/tag"
	_ "nexforum--git/internal/modules/topic"
	_ "nexforum--git/internal/modules/trust"
	_ "nexforum--git/internal/modules/userprofile"
	_ "nexforum--git/internal/modules/webhook"
	_ "nexforum--git/internal/modules/wiki"
	// nexadmin:modules:end
)
