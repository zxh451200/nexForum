// Package semantic 提供应用侧语义检索：调用 OpenAI 兼容 embeddings，向量以 JSON 存在
// biz_embedding，cosine 在 Go 内计算，不依赖 pgvector。
//
// 索引由启动回填、后台队列和显式 reindex 维护；本包不修改 topic/reply 模块。
package semantic

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
	"nexforum--git/core/middleware"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "semantic" }

// SeedOnStartup 把最近 200 条已发布公开主题放入后台队列，不阻塞启动。
func (module) SeedOnStartup(db *gorm.DB) error { return shared.SeedOnStartup(db) }

// Register 注册语义检索路由（/api/v1 下）。后台 worker 随模块启动，停止时关闭。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	shared.configure(d.DB, d.Log)
	shared.Start()
	if d.OnClose != nil {
		d.OnClose(shared.Stop)
	}
	h := NewHandler(shared)
	// 游客只读：仅已发布、organization_id=0、公开分类的内容会返回。
	d.Public.GET("/public/search/semantic", h.Search)
	r.GET("/search/semantic", h.Search)
	// 登录用户可刷新自己主题的索引；超管可全局重建。
	r.PUT("/semantic/topics/:id", h.IndexTopic)
	r.POST("/semantic/reindex", middleware.RequireSuper(), h.Reindex)
}
