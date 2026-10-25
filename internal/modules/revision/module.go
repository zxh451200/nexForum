package revision

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

// 与 internal/modules/modules.go 里的空导入配合：init 注册，main.go 不用再改。
func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "revision" }

// Register 不注册路由：编辑历史的读取接口由 topic / reply 各自注册，
// 这样 revision 不必反向导入这两个包（避免循环依赖），作者校验也留在业务模块内。
func (module) Register(*gin.RouterGroup, *core.Deps) {}
