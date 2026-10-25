// Package hello 是最小可运行插件示例：公开 ping + 需要权限的 ping。
// 删除方式：删本目录、删 plugins/plugins.go 中对应空导入。
package hello

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/core/plugin"
	"nexforum--git/core/response"
)

func init() {
	plugin.Register(plugin.Plugin{
		ID: "hello", Name: "Hello 示例", Version: "0.1.0",
		Edition: plugin.Free, Module: &module{},
	})
}

type module struct{}

func (*module) Name() string { return "hello" }

// Register 约定：路由统一 /api/v1/plugins/<id>/...；权限码以 <id>: 开头。
func (*module) Register(r *gin.RouterGroup, d *core.Deps) {
	g := r.Group("/plugins/hello")
	g.GET("/ping", core.Perm("hello:ping"), func(c *gin.Context) {
		response.OK(c, gin.H{"pong": true, "plugin": "hello"})
	})
	d.Public.GET("/plugins/hello/public", func(c *gin.Context) {
		response.OK(c, gin.H{"hello": "nexforum"})
	})
}
