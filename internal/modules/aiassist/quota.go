package aiassist

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// 默认每人每日 200 次 AI 调用；NEXFORUM_AI_DAILY_QUOTA=0 表示不限制。
const defaultDailyQuota = 200

func dailyQuota() int64 {
	raw := strings.TrimSpace(os.Getenv("NEXFORUM_AI_DAILY_QUOTA"))
	if raw == "" {
		return defaultDailyQuota
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 0 {
		return defaultDailyQuota
	}
	return n
}

type Quota struct {
	Date        string `json:"date"`
	Limit       int64  `json:"limit"`
	Used        int64  `json:"used"`
	Remaining   int64  `json:"remaining"`
	TokensToday int64  `json:"tokensToday"`
	Enabled     bool   `json:"enabled"`
	ResetAt     string `json:"resetAt"`
}

func todayStartUTC(now time.Time) time.Time {
	y, m, d := now.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Service) usageToday(ctx context.Context, uid idgen.ID) (int64, int64, error) {
	start := todayStartUTC(time.Now())
	var row struct {
		N int64 `gorm:"column:n"`
		T int64 `gorm:"column:t"`
	}
	err := s.db.WithContext(ctx).Model(&UsageLog{}).
		Select("COUNT(*) AS n, COALESCE(SUM(total_tokens),0) AS t").
		Where("user_id = ? AND success = ? AND created_at >= ?", int64(uid), true, start).
		Scan(&row).Error
	return row.N, row.T, err
}

// Quota 返回当前用户今日 AI 用量；limit<=0 表示不限量。
func (s *Service) Quota(ctx context.Context, uid idgen.ID) (*Quota, error) {
	start := todayStartUTC(time.Now())
	used, tokens, err := s.usageToday(ctx, uid)
	if err != nil {
		return nil, err
	}
	limit := dailyQuota()
	remaining := int64(-1)
	if limit > 0 {
		remaining = limit - used
		if remaining < 0 {
			remaining = 0
		}
	}
	cfg := s.aiConfig(ctx)
	return &Quota{
		Date:        start.Format("2006-01-02"),
		Limit:       limit,
		Used:        used,
		Remaining:   remaining,
		TokensToday: tokens,
		Enabled:     cfg.Ready(),
		ResetAt:     start.Add(24 * time.Hour).Format(time.RFC3339),
	}, nil
}

// enforceQuota 在调用模型前检查日配额，超限返回 429（文档错误码 AI_DAILY_LIMIT_REACHED）。
func (s *Service) enforceQuota(ctx context.Context, uid idgen.ID) error {
	limit := dailyQuota()
	if limit <= 0 {
		return nil
	}
	used, _, err := s.usageToday(ctx, uid)
	if err != nil {
		return err
	}
	if used >= limit {
		return response.New(429, "ai.daily_limit").WithMsg(fmt.Sprintf("今日 AI 调用已达上限（%d 次），请明天再试", limit))
	}
	return nil
}

// QuotaHandler GET /assistant/quota
func (h *Handler) Quota(c *gin.Context) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.Quota(c.Request.Context(), cl.UserID)
	respond(c, v, err)
}
