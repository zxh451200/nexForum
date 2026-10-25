package aiassist

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	coreai "nexforum--git/core/ai"
	"nexforum--git/core/config"
	"nexforum--git/core/response"
	tn "nexforum--git/core/tenant"
	"nexforum--git/pkg/idgen"
)

const providerName = "openai-compatible"

// Answer 是助手返回结构。
type Answer struct {
	UsageID          idgen.ID `json:"usageId"`
	Content          string   `json:"content"`
	Model            string   `json:"model"`
	PromptTokens     int      `json:"promptTokens"`
	CompletionTokens int      `json:"completionTokens"`
	TotalTokens      int      `json:"totalTokens"`
}

// StatusView 是 AI 可用状态。
type StatusView struct {
	Enabled bool   `json:"enabled"`
	Model   string `json:"model"`
}

type Service struct {
	db       *gorm.DB
	fallback coreai.Config
	client   coreai.Client
}

func NewService(db *gorm.DB, cfg *config.Config) *Service {
	var fb coreai.Config
	if cfg != nil {
		fb = coreai.Config{BaseURL: cfg.AI.BaseURL, APIKey: cfg.AI.APIKey, Model: cfg.AI.Model}
	}
	return &Service{db: db, fallback: fb}
}

// aiConfig 复刻框架的设置读取：sys_setting(section=ai) 覆盖 config.yaml 的 ai.*。
func (s *Service) aiConfig(ctx context.Context) coreai.Config {
	fb := s.fallback
	var rows []string
	if err := s.db.WithContext(tn.Skip(ctx)).Table("sys_setting").
		Where("section = ?", "ai").Limit(1).Pluck("content", &rows).Error; err != nil || len(rows) == 0 {
		return coreai.FromSettings(nil, fb)
	}
	var m map[string]any
	if json.Unmarshal([]byte(rows[0]), &m) != nil {
		return coreai.FromSettings(nil, fb)
	}
	return coreai.FromSettings(m, fb)
}

// fallbackModel 读取同一 ai 分区里的可选回退模型（主模型繁忙时使用）。
func (s *Service) fallbackModel(ctx context.Context) string {
	var rows []string
	if err := s.db.WithContext(tn.Skip(ctx)).Table("sys_setting").
		Where("section = ?", "ai").Limit(1).Pluck("content", &rows).Error; err != nil || len(rows) == 0 {
		return ""
	}
	var m map[string]any
	if json.Unmarshal([]byte(rows[0]), &m) != nil {
		return ""
	}
	v, _ := m["fallbackModel"].(string)
	return strings.TrimSpace(v)
}

// Status 返回是否可用与当前模型（不泄露地址或密钥）。
func (s *Service) Status(ctx context.Context) *StatusView {
	cfg := s.aiConfig(ctx)
	return &StatusView{Enabled: cfg.Ready(), Model: cfg.Model}
}

func (s *Service) logUsage(ctx context.Context, uid idgen.ID, kind, model string,
	res *coreai.Result, latency time.Duration, err error) idgen.ID {
	row := &UsageLog{
		UserID:    uid,
		Kind:      kind,
		Provider:  providerName,
		Model:     model,
		LatencyMs: int(latency.Milliseconds()),
		Success:   err == nil,
		ErrorCode: classifyAIError(err),
	}
	if res != nil {
		row.PromptTokens = res.PromptTokens
		row.CompletionTokens = res.CompletionTokens
		row.TotalTokens = res.TotalTokens
	}
	_ = s.db.WithContext(ctx).Create(row).Error // 指标记录失败不影响业务
	return row.ID
}

// Ask 执行一次补全；AI 未配置/关闭时返回稳定错误码 ai.disabled。
func (s *Service) Ask(ctx context.Context, uid idgen.ID, kind, system, prompt string, maxTokens int) (*Answer, error) {
	cfg := s.aiConfig(ctx)
	if !cfg.Ready() {
		return nil, response.New(503, "ai.disabled").WithMsg("AI 功能未启用或未配置")
	}
	if err := s.enforceQuota(ctx, uid); err != nil {
		return nil, err
	}
	if maxTokens <= 0 || maxTokens > cfg.MaxTokens {
		maxTokens = cfg.MaxTokens
	}
	start := time.Now()
	usedModel := cfg.Model
	res, err := s.client.Chat(ctx, cfg, system, prompt, maxTokens)
	latency := time.Since(start)
	usageID := s.logUsage(ctx, uid, kind, cfg.Model, res, latency, err)
	if err != nil {
		// 主模型繁忙、超时或上游失败时尝试可选回退模型（例如 glm-4.7-flash -> glm-4-flash）。
		if fb := s.fallbackModel(ctx); fb != "" && fb != cfg.Model {
			cfg2 := cfg
			cfg2.Model = fb
			start2 := time.Now()
			res2, err2 := s.client.Chat(ctx, cfg2, system, prompt, maxTokens)
			usage2 := s.logUsage(ctx, uid, kind+"_fallback", fb, res2, time.Since(start2), err2)
			if err2 == nil {
				res, err, usedModel = res2, nil, fb
				usageID = usage2
			}
		}
	}
	if err != nil {
		switch classifyAIError(err) {
		case "ai.timeout":
			return nil, response.New(504, "ai.timeout").WithMsg("AI 响应超时，请稍后重试")
		default:
			return nil, response.New(502, "ai.upstream").WithMsg("AI 服务暂不可用，请稍后重试")
		}
	}
	return &Answer{
		UsageID:          usageID,
		Content:          res.Content,
		Model:            usedModel,
		PromptTokens:     res.PromptTokens,
		CompletionTokens: res.CompletionTokens,
		TotalTokens:      res.TotalTokens,
	}, nil
}

// Handler 是 HTTP 层。
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func respond(c *gin.Context, data any, err error) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// Status GET /assistant/status
func (h *Handler) Status(c *gin.Context) {
	respond(c, h.svc.Status(c.Request.Context()), nil)
}

// Summarize POST /assistant/summarize
func (h *Handler) Summarize(c *gin.Context) {
	var body struct {
		Text string `json:"text" binding:"required"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	text := clipText(body.Text, 8000)
	if text == "" {
		response.Fail(c, response.BadRequest("error.bad_request").WithMsg("内容不能为空"))
		return
	}
	cl := authClaims(c)
	if cl == 0 {
		return
	}
	v, err := h.svc.Ask(c.Request.Context(), cl, "summarize", summarizeSystem, text, 512)
	respond(c, v, err)
}

// Chat POST /assistant/chat
func (h *Handler) Chat(c *gin.Context) {
	var body struct {
		Prompt    string `json:"prompt" binding:"required"`
		MaxTokens int    `json:"maxTokens"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	prompt := clipText(body.Prompt, 4000)
	if prompt == "" {
		response.Fail(c, response.BadRequest("error.bad_request").WithMsg("问题不能为空"))
		return
	}
	if body.MaxTokens < 0 || body.MaxTokens > 1024 {
		body.MaxTokens = 512
	}
	cl := authClaims(c)
	if cl == 0 {
		return
	}
	v, err := h.svc.Ask(c.Request.Context(), cl, "chat", chatSystem, prompt, body.MaxTokens)
	respond(c, v, err)
}

const summarizeSystem = "You are a helpful forum assistant. Summarize the user's content concisely in the same language. Do not invent facts."

const chatSystem = "You are a helpful community assistant. Answer concisely and never claim access to private data."
