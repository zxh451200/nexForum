package gamification

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "gamification" }

func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	h := NewHandler(NewService(d.DB))
	d.Public.GET("/public/badges", h.Badges)
	d.Public.GET("/public/users/:id/badges", h.UserBadges)
	d.Public.GET("/public/leaderboard", h.Leaderboard)
}
