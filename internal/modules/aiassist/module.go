package aiassist

import (
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core"
	"nexforum--git/core/middleware"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "aiassist" }

func (module) Seed(db *gorm.DB) error          { return seedEvalCases(db) }
func (module) SeedOnStartup(db *gorm.DB) error { return seedEvalCases(db) }

// Register 注册论坛 AI 助手路由。状态匿名可读；补全需登录并限流。
// 不复用 /ai/*（框架已占用），避免路由冲突。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB, d.Config))
	d.Public.GET("/assistant/status", h.Status)
	lim := middleware.RateLimit(d.Cache, d.Log, "assistant", middleware.ByUser(), 20, time.Minute)
	r.POST("/assistant/summarize", lim, h.Summarize)
	r.POST("/assistant/chat", lim, h.Chat)
	r.POST("/assistant/ask", lim, h.Ask)
	r.POST("/assistant/translate-topic", lim, h.TranslateTopic)
	r.POST("/assistant/write-suggestion", lim, h.WriteSuggestion)
	r.GET("/assistant/quota", h.Quota)
	r.GET("/assistant/history", h.History)
	r.POST("/assistant/feedback", lim, h.FeedbackHandler)
	r.POST("/assistant/similar", lim, h.FindSimilar)
	r.POST("/assistant/moderate", lim, h.Moderate)
	// 评测管理（管理员）：用例增删查与一键运行
	r.GET("/ai-eval/cases", core.Perm("ai:eval"), h.ListEvalCases)
	r.POST("/ai-eval/cases", core.Perm("ai:eval"), h.CreateEvalCase)
	r.DELETE("/ai-eval/cases/:id", core.Perm("ai:eval"), h.DeleteEvalCase)
	r.POST("/ai-eval/run", core.Perm("ai:eval"), h.RunEval)
}
