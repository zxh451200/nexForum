package aiassist

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// UsageLog 对应表 ai_usage_log：只存元数据与 token 数，不存提示词或原文。
type UsageLog struct {
	database.TenantModel
	UserID           idgen.ID `gorm:"column:user_id"`
	Kind             string   `gorm:"column:kind"`
	Provider         string   `gorm:"column:provider"`
	Model            string   `gorm:"column:model"`
	PromptTokens     int      `gorm:"column:prompt_tokens"`
	CompletionTokens int      `gorm:"column:completion_tokens"`
	TotalTokens      int      `gorm:"column:total_tokens"`
	LatencyMs        int      `gorm:"column:latency_ms"`
	Success          bool     `gorm:"column:success"`
	ErrorCode        string   `gorm:"column:error_code"`
}

func (UsageLog) TableName() string { return "ai_usage_log" }
