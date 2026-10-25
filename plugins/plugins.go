// Package plugins 汇总已安装的源码插件。
// 标记行之间的空导入由 `go run ./cmd/nexadmin plugin install|remove` 维护，请勿手改。
package plugins

import (
	// nexadmin:plugins:begin
	_ "nexforum--git/plugins/hello" // 最小示例插件（可删）
	// nexadmin:plugins:end
)
