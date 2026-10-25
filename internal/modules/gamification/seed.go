package gamification

import (
	"gorm.io/gorm"

	"nexforum--git/core/seed"
)

func seedMenus(db *gorm.DB) error {
	_, err := seed.Menus(db, []seed.MenuItem{
		{Code: "leaderboard:view", Type: "menu", Title: "leaderboard.menu", Icon: "Trophy", Path: "/leaderboard",
			Component: "leaderboard/LeaderboardPage", Sort: 150, KeepAlive: true},
	})
	return err
}

func (module) Seed(db *gorm.DB) error          { return seedMenus(db) }
func (module) SeedOnStartup(db *gorm.DB) error { return seedMenus(db) }
