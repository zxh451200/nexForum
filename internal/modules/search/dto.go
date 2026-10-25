// Package search 提供跨主题与回复的关键字搜索（按 id 倒序、分页）。
// 当前实现为数据库无关的 LIKE 方案（自动转义通配符、按租户隔离）；
// PostgreSQL 环境后续可切换为 FTS/pgvector 而不改接口契约。
package search

import (
	"time"

	"nexforum--git/pkg/idgen"
)

// Result 是统一的搜索结果项：type=topic 时 Title 有值，type=reply 时 TopicID 指向所属主题。
type Result struct {
	Type      string    `json:"type"`
	ID        idgen.ID  `json:"id"`
	TopicID   idgen.ID  `json:"topicId"`
	Title     string    `json:"title"`
	Slug      string    `json:"slug,omitempty"` // wiki 专用
	Snippet   string    `json:"snippet"`
	AuthorID  idgen.ID  `json:"authorId"`
	CreatedAt time.Time `json:"createdAt"`
}

// Params 是搜索参数；Type 只接受空串（全部）、topics、replies。
type Params struct {
	Query      string
	Type       string
	Lang       string // 规范化后的 BCP 47 标签；空串表示不过滤
	CategoryID idgen.ID
	AuthorID   idgen.ID
	Page       int
	PageSize   int
}
