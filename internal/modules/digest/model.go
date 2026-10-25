package digest

import (
	"time"

	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Log 记录某用户某天已发送的摘要，保证幂等。
type Log struct {
	database.TenantModel
	UserID idgen.ID  `gorm:"column:user_id"`
	SentOn time.Time `gorm:"column:sent_on;type:date"`
	Items  int       `gorm:"column:items"`
}

func (Log) TableName() string { return "biz_digest_log" }

type item struct {
	Title     string    `gorm:"column:title"`
	Snippet   string    `gorm:"column:snippet"`
	CreatedAt time.Time `gorm:"column:created_at"`
	Kind      string    `gorm:"column:kind"`
}
