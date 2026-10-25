package semantic

import (
	"nexforum--git/core/database"
)

// TargetTopic 是 biz_embedding.target_type 当前支持的唯一取值。
const TargetTopic = "topic"

// Embedding 对应 biz_embedding：一个租户、一个目标、一个模型一条记录。
// Vector 是 JSON 数组字符串（如 [0.1,-0.2]），避免依赖 pgvector。
type Embedding struct {
	database.TenantModel
	TargetType  string `gorm:"column:target_type"`
	TargetID    int64  `gorm:"column:target_id"`
	Model       string `gorm:"column:model"`
	ContentHash string `gorm:"column:content_hash"`
	Vector      string `gorm:"column:vector"`
}

func (Embedding) TableName() string { return "biz_embedding" }
