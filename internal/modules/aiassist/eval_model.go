package aiassist

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// EvalCase 对应表 ai_eval_case：input/expect 存 JSON 文本。
type EvalCase struct {
	database.TenantModel
	Name    string `gorm:"column:name"`
	Kind    string `gorm:"column:kind"`
	Input   string `gorm:"column:input"`
	Expect  string `gorm:"column:expect"`
	Enabled bool   `gorm:"column:enabled"`
}

func (EvalCase) TableName() string { return "ai_eval_case" }

// EvalRun 对应表 ai_eval_run：每次运行的通过情况与耗时。
type EvalRun struct {
	database.TenantModel
	CaseID    idgen.ID `gorm:"column:case_id"`
	UserID    idgen.ID `gorm:"column:user_id"`
	Passed    bool     `gorm:"column:passed"`
	Detail    string   `gorm:"column:detail"`
	LatencyMs int      `gorm:"column:latency_ms"`
}

func (EvalRun) TableName() string { return "ai_eval_run" }
