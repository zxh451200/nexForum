package search

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "search" }

// SeedOnStartup 为历史主题补全文检索向量（仅 PostgreSQL；分批处理，幂等）。
func (module) SeedOnStartup(db *gorm.DB) error {
	if db.Dialector.Name() != "postgres" {
		return nil
	}
	for i := 0; i < 20; i++ {
		res := db.Exec(`UPDATE topic SET search_vector = to_tsvector('simple', coalesce(title, '') || ' ' || coalesce(content, ''))
			WHERE id IN (SELECT id FROM topic WHERE search_vector IS NULL LIMIT 500)`)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			break
		}
	}
	return nil
}

// Register 注册搜索路由（/api/v1 下，要求登录）。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	// 游客只读搜索（仅已发布内容 + 公开分类）
	d.Public.GET("/public/search", h.Search)
	d.Public.GET("/public/search/fts", h.FTS)
	r.GET("/search", h.Search)
	r.GET("/search/fts", h.FTS)
}
