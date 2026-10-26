package bookmark

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "bookmark" }

// Register 注册收藏路由；全部要求登录，不新增权限码。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	r.PUT("/bookmarks", h.Add)
	r.DELETE("/bookmarks", h.Remove)
	r.PUT("/bookmarks/note", h.UpdateNote)
	r.GET("/bookmarks/status", h.Status)
	r.GET("/bookmarks/mine", h.Mine)
}
