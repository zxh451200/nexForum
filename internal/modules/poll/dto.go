package poll

import "time"

// CreateForm 是 POST /topics/:id/poll 的请求体；ClosesAt 为空表示不设截止时间。
type CreateForm struct {
	Question string   `json:"question"`
	Multiple bool     `json:"multiple"`
	Options  []string `json:"options"`
	ClosesAt string   `json:"closesAt"`
}

// VoteForm 是 POST /polls/:id/vote 的请求体。
type VoteForm struct {
	OptionIDs []string `json:"optionIds"`
}

// OptionResult 是投票选项及票数。
type OptionResult struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Count int64  `json:"count"`
}

// Result 是投票结果；ClosesAt 为 RFC3339 字符串或 null。
type Result struct {
	ID          string         `json:"id"`
	TopicID     string         `json:"topicId"`
	Question    string         `json:"question"`
	Multiple    bool           `json:"multiple"`
	Closed      bool           `json:"closed"`
	ClosesAt    *string        `json:"closesAt"`
	Options     []OptionResult `json:"options"`
	TotalVoters int64          `json:"totalVoters"`
	MyOptionIDs []string       `json:"myOptionIds"`
}

// formatClosesAt 把数据库时间转成 UTC 的 RFC3339 字符串。
func formatClosesAt(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}
