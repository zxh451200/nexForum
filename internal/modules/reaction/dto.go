package reaction

// ToggleForm 是 PUT /reactions 的请求体；Kind 为空时按 like 处理。
type ToggleForm struct {
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId"`
	Kind       string `json:"kind"`
}

// ToggleResult 是添加/取消点赞后的状态。
type ToggleResult struct {
	Active bool  `json:"active"`
	Count  int64 `json:"count"`
}

// MySummary 是登录态汇总：mine 表示当前用户是否点过赞。
type MySummary struct {
	Count int64            `json:"count"`
	Mine  bool             `json:"mine"`
	Kinds map[string]int64 `json:"kinds"`
}

// PublicSummary 是游客汇总：不包含 mine。
type PublicSummary struct {
	Count int64            `json:"count"`
	Kinds map[string]int64 `json:"kinds"`
}
