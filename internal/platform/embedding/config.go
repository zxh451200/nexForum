// Package embedding 是 OpenAI 兼容 Embeddings 的最小客户端：应用侧语义检索用，
// 不依赖 pgvector，向量以 JSON 数组字符串存放在业务表里，cosine 在 Go 内计算。
//
// 配置优先级：NEXFORUM_EMBEDDING_* 环境变量 > sys_setting(section=ai) 的 JSON。
// 密钥只用于请求头，不写日志、不回传前端。
package embedding

import (
	"context"
	"encoding/json"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"nexforum--git/core/tenant"
)

const (
	// DefaultModel 是未显式配置模型时使用的 OpenAI 兼容模型名。
	DefaultModel = "text-embedding-3-small"
	// DefaultTimeout 是一次 Embeddings 请求的总超时。
	DefaultTimeout = 15 * time.Second
	// MaxTimeout 是配置超时的上限，防止请求长期占用 worker。
	MaxTimeout = 120 * time.Second
)

// Config 是一次 Embeddings 调用所需的配置。
type Config struct {
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
}

// String / GoString 不输出密钥，避免被 %v / %+v / %#v 误打进日志。
func (c Config) String() string {
	return "embedding.Config{base_url=" + c.BaseURL + " model=" + c.Model + " key_set=" + strconv.FormatBool(c.APIKey != "") + "}"
}

// GoString 见 String。
func (c Config) GoString() string { return c.String() }

// Normalize 去掉空白并补默认值。
func (c Config) Normalize() Config {
	c.BaseURL = strings.TrimSpace(c.BaseURL)
	c.APIKey = strings.TrimSpace(c.APIKey)
	c.Model = strings.TrimSpace(c.Model)
	if c.Model == "" {
		c.Model = DefaultModel
	}
	if c.Timeout <= 0 {
		c.Timeout = DefaultTimeout
	}
	if c.Timeout > MaxTimeout {
		c.Timeout = MaxTimeout
	}
	return c
}

// Ready 表示可以发起请求：地址是 http(s) 且模型名非空。公网地址要求配置 Key；
// 本机 / 内网地址（Ollama、vLLM 等）允许不填 Key，与 core/ai 的约定保持一致。
func (c Config) Ready() bool {
	if strings.TrimSpace(c.Model) == "" {
		return false
	}
	u, err := url.Parse(strings.TrimSpace(c.BaseURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return false
	}
	return strings.TrimSpace(c.APIKey) != "" || localHost(u.Hostname())
}

// endpoint 返回 Embeddings 地址；BaseURL 通常以 /v1 结尾。
func (c Config) endpoint() string {
	return strings.TrimRight(strings.TrimSpace(c.BaseURL), "/") + "/embeddings"
}

func localHost(h string) bool {
	if h == "localhost" {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()
	}
	return !strings.Contains(h, ".") // 容器内服务名，如 http://ollama:11434/v1
}

// FromEnv 从 NEXFORUM_EMBEDDING_* 读取配置。模型默认 text-embedding-3-small，
// 超时默认 15 秒；非法超时回落到默认值。
func FromEnv() Config {
	cfg := Config{
		BaseURL: strings.TrimSpace(os.Getenv("NEXFORUM_EMBEDDING_BASE_URL")),
		APIKey:  strings.TrimSpace(os.Getenv("NEXFORUM_EMBEDDING_API_KEY")),
		Model:   strings.TrimSpace(os.Getenv("NEXFORUM_EMBEDDING_MODEL")),
	}
	if v := strings.TrimSpace(os.Getenv("NEXFORUM_EMBEDDING_TIMEOUT_SECONDS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Timeout = time.Duration(n) * time.Second
		}
	}
	return cfg.Normalize()
}

// FromSettings 解析设置页 ai 分区的 JSON（sys_setting.content）。只覆盖 fallback 里为空的
// 字段，已通过环境变量显式配置的值优先。timeoutSec 不是独立配置项，因此忽略。
func FromSettings(row map[string]any, fallback Config) Config {
	baseSet := strings.TrimSpace(fallback.BaseURL) != ""
	keySet := strings.TrimSpace(fallback.APIKey) != ""
	modelSet := strings.TrimSpace(fallback.Model) != ""
	out := fallback.Normalize()
	if row == nil {
		return out
	}
	if s := settingsString(row["baseUrl"]); s != "" && !baseSet {
		out.BaseURL = s
	}
	if s := settingsString(row["apiKey"]); s != "" && !keySet {
		out.APIKey = s
	}
	if s := settingsString(row["embeddingModel"]); s != "" && !modelSet {
		out.Model = s
	}
	return out.Normalize()
}

// Resolve 读取最终配置：先读环境变量，缺失的字段再从 sys_setting(section=ai) 补。
// 数据库不可用或 JSON 无效时静默回落到环境变量，由 Ready() 决定是否降级。
func Resolve(ctx context.Context, db *gorm.DB) Config {
	cfg := FromEnv()
	envBase := strings.TrimSpace(os.Getenv("NEXFORUM_EMBEDDING_BASE_URL"))
	envKey := strings.TrimSpace(os.Getenv("NEXFORUM_EMBEDDING_API_KEY"))
	envModel := strings.TrimSpace(os.Getenv("NEXFORUM_EMBEDDING_MODEL"))
	if envBase != "" && envKey != "" && envModel != "" {
		return cfg
	}
	if db == nil {
		return cfg
	}
	var content string
	// sys_setting 是平台表，没有 tenant_id；显式 Skip 避免无租户 ctx 时报错。
	if err := db.WithContext(tenant.Skip(ctx)).Table("sys_setting").
		Where("section = ?", "ai").Limit(1).Pluck("content", &content).Error; err != nil || content == "" {
		return cfg
	}
	var row map[string]any
	if json.Unmarshal([]byte(content), &row) != nil {
		return cfg
	}
	if envBase == "" {
		cfg.BaseURL = settingsString(row["baseUrl"])
	}
	if envKey == "" {
		cfg.APIKey = settingsString(row["apiKey"])
	}
	if envModel == "" {
		model := settingsString(row["embeddingModel"])
		if model == "" {
			return Config{}
		}
		cfg.Model = model
	}
	return cfg.Normalize()
}

func settingsString(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}
