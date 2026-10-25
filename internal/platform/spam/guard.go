// Package spam 是论坛主题 / 回复的基础反垃圾规则：受限词、链接数量与短时重复内容。
// 规则只依赖环境变量，不引入外部服务；查询失败时 fail-open，避免反垃圾故障阻断正常发帖。
package spam

import (
	"context"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/core/tenant"
	"nexforum--git/pkg/idgen"
)

const (
	envEnabled     = "NEXFORUM_SPAM_ENABLED"
	envMaxLinks    = "NEXFORUM_SPAM_MAX_LINKS"
	envBannedWords = "NEXFORUM_SPAM_BANNED_WORDS"

	defaultMaxLinks = 5

	// duplicateWindow / duplicateScanLimit 控制重复内容检测的召回范围：
	// 只比最近 10 分钟内该用户的 20 条内容，避免全表扫描，也避免误伤历史内容。
	duplicateWindow    = 10 * time.Minute
	duplicateScanLimit = 20
)

// Config 是反垃圾规则开关。MaxLinks 为 0 表示禁止任何链接。
type Config struct {
	Enabled     bool
	MaxLinks    int
	BannedWords []string
}

// FromEnv 读取 NEXFORUM_SPAM_* 环境变量。
//   - NEXFORUM_SPAM_ENABLED：默认 true；支持 true/false、1/0、yes/no、on/off。
//   - NEXFORUM_SPAM_MAX_LINKS：默认 5；非法或负数回退默认值，0 表示不允许链接。
//   - NEXFORUM_SPAM_BANNED_WORDS：逗号分隔，可为空；统一小写并压缩空白后按子串匹配。
func FromEnv() Config {
	enabled := true
	if raw := strings.TrimSpace(os.Getenv(envEnabled)); raw != "" {
		if v, err := strconv.ParseBool(raw); err == nil {
			enabled = v
		} else {
			switch strings.ToLower(raw) {
			case "yes", "on":
				enabled = true
			case "no", "off":
				enabled = false
			}
		}
	}

	maxLinks := defaultMaxLinks
	if raw := strings.TrimSpace(os.Getenv(envMaxLinks)); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 0 {
			maxLinks = v
		}
	}

	var words []string
	for _, w := range strings.Split(os.Getenv(envBannedWords), ",") {
		if w = Normalize(w); w != "" {
			words = append(words, w)
		}
	}

	return Config{Enabled: enabled, MaxLinks: maxLinks, BannedWords: words}
}

var (
	configOnce   sync.Once
	cachedConfig Config
)

// currentConfig 只读取一次环境变量；改配置需重启进程。
func currentConfig() Config {
	configOnce.Do(func() { cachedConfig = FromEnv() })
	return cachedConfig
}

// Normalize 去掉首尾空白、把连续空白压成一个空格并转小写，用于受限词与重复内容比较。
func Normalize(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

// CheckText 校验主题 / 回复文本：受限词优先于链接数量，禁用时直接放行。
func CheckText(title, content string) error {
	cfg := currentConfig()
	if !cfg.Enabled {
		return nil
	}

	text := Normalize(title + "\n" + content)
	for _, word := range cfg.BannedWords {
		word = Normalize(word)
		if word != "" && strings.Contains(text, word) {
			return response.BadRequest("spam.blocked").WithMsg("内容包含受限词，请修改后再发布")
		}
	}

	if countLinks(text) > cfg.maxLinks() {
		return response.BadRequest("spam.too_many_links").WithMsg("链接过多，请减少后重试")
	}
	return nil
}

// CheckDuplicateTopic 检测同作者最近 10 分钟内是否发布过相同内容（标题 + 正文）。
// 先取最近 20 条在 Go 侧比较，避免依赖各数据库的字符串函数差异。
func CheckDuplicateTopic(ctx context.Context, db *gorm.DB, authorID idgen.ID, title, content string) error {
	if !currentConfig().Enabled || db == nil || ctx == nil {
		return nil
	}
	q, ok := recentQuery(ctx, db, "topic")
	if !ok {
		return nil
	}

	var rows []topicCandidate
	err := q.Select("title, content").
		Where("author_id = ?", int64(authorID)).
		Where("created_at >= ?", time.Now().UTC().Add(-duplicateWindow)).
		Where("status <> ?", "deleted").
		Order("id DESC").
		Limit(duplicateScanLimit).
		Find(&rows).Error
	if err != nil {
		return nil // fail-open：反垃圾查询故障不阻断发帖。
	}

	want := Normalize(title + "\n" + content)
	for _, row := range rows {
		if Normalize(row.Title+"\n"+row.Content) == want {
			return duplicateErr()
		}
	}
	return nil
}

// CheckDuplicateReply 检测同作者在同一主题下最近 10 分钟内是否回复过相同内容。
func CheckDuplicateReply(ctx context.Context, db *gorm.DB, authorID, topicID idgen.ID, content string) error {
	if !currentConfig().Enabled || db == nil || ctx == nil {
		return nil
	}
	q, ok := recentQuery(ctx, db, "reply")
	if !ok {
		return nil
	}

	var rows []replyCandidate
	err := q.Select("content").
		Where("author_id = ?", int64(authorID)).
		Where("topic_id = ?", int64(topicID)).
		Where("created_at >= ?", time.Now().UTC().Add(-duplicateWindow)).
		Where("status <> ?", "deleted").
		Order("id DESC").
		Limit(duplicateScanLimit).
		Find(&rows).Error
	if err != nil {
		return nil // fail-open：反垃圾查询故障不阻断回复。
	}

	want := Normalize(content)
	for _, row := range rows {
		if Normalize(row.Content) == want {
			return duplicateErr()
		}
	}
	return nil
}

func duplicateErr() error {
	return response.BadRequest("spam.duplicate").WithMsg("请勿重复发布相同内容")
}

// maxLinks 兜底手工构造的负值配置；0 是有意义的“禁止链接”。
func (c Config) maxLinks() int {
	if c.MaxLinks < 0 {
		return defaultMaxLinks
	}
	return c.MaxLinks
}

// countLinks 统计 http:// 与 https:// 出现次数（已由 Normalize 转小写）。
func countLinks(text string) int {
	return strings.Count(text, "http://") + strings.Count(text, "https://")
}

// recentQuery 返回带租户过滤的查询。拿不到租户时返回 false，由调用方 fail-open，
// 避免在租户缺失时跨租户比对造成误判。超管显式 tenant.Skip 时不做租户过滤。
func recentQuery(ctx context.Context, db *gorm.DB, table string) (*gorm.DB, bool) {
	q := db.WithContext(ctx).Table(table)
	if tenant.Skipped(ctx) {
		return q, true
	}
	tid, ok := tenant.From(ctx)
	if !ok || tid == 0 {
		return nil, false
	}
	return q.Where("tenant_id = ?", int64(tid)), true
}

type topicCandidate struct {
	Title   string `gorm:"column:title"`
	Content string `gorm:"column:content"`
}

type replyCandidate struct {
	Content string `gorm:"column:content"`
}
