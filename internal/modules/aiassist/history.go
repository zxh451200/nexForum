package aiassist

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nexforum--git/core/auth"
	"nexforum--git/core/database"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// Feedback 对应 biz_ai_feedback：一条 AI 用量最多一条反馈。
type Feedback struct {
	database.TenantModel
	UserID  idgen.ID `gorm:"column:user_id"`
	UsageID idgen.ID `gorm:"column:usage_id"`
	Rating  string   `gorm:"column:rating"`
	Comment string   `gorm:"column:comment;size:500"`
}

func (Feedback) TableName() string { return "biz_ai_feedback" }

type HistoryItem struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Model       string `json:"model"`
	TotalTokens int    `json:"totalTokens"`
	LatencyMs   int    `json:"latencyMs"`
	Success     bool   `json:"success"`
	ErrorCode   string `json:"errorCode,omitempty"`
	CreatedAt   string `json:"createdAt"`
	Rating      string `json:"rating,omitempty"`
}

type HistoryView struct {
	List     []HistoryItem `json:"list"`
	Total    int64         `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
}

func normalizePage(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if size > 50 {
		size = 50
	}
	return page, size
}

// History 返回当前用户的 AI 调用记录（只含元数据，不含提示词/原文）。
func (s *Service) History(ctx context.Context, uid idgen.ID, page, size int) (*HistoryView, error) {
	page, size = normalizePage(page, size)
	base := s.db.WithContext(ctx).Model(&UsageLog{}).Where("user_id = ?", int64(uid))
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []UsageLog
	if err := base.Session(&gorm.Session{}).Order("id DESC").
		Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, int64(r.ID))
	}
	ratings := map[int64]string{}
	if len(ids) > 0 {
		var fbs []Feedback
		if err := s.db.WithContext(ctx).Where("user_id = ? AND usage_id IN ?", int64(uid), ids).Find(&fbs).Error; err == nil {
			for _, f := range fbs {
				ratings[int64(f.UsageID)] = f.Rating
			}
		}
	}
	out := make([]HistoryItem, len(rows))
	for i, r := range rows {
		out[i] = HistoryItem{
			ID:          strconv.FormatInt(int64(r.ID), 10),
			Kind:        r.Kind,
			Model:       r.Model,
			TotalTokens: r.TotalTokens,
			LatencyMs:   r.LatencyMs,
			Success:     r.Success,
			ErrorCode:   r.ErrorCode,
			CreatedAt:   r.CreatedAt.UTC().Format(time.RFC3339),
			Rating:      ratings[int64(r.ID)],
		}
	}
	return &HistoryView{List: out, Total: total, Page: page, PageSize: size}, nil
}

// SubmitFeedback 记录/更新对某次 AI 调用的评价；只能评价自己的调用记录。
func (s *Service) SubmitFeedback(ctx context.Context, uid idgen.ID, usageID idgen.ID, rating, comment string) error {
	rating = strings.ToLower(strings.TrimSpace(rating))
	if rating != "up" && rating != "down" {
		return response.BadRequest("error.bad_request").WithMsg("rating 只能是 up 或 down")
	}
	comment = strings.TrimSpace(comment)
	if len([]rune(comment)) > 200 {
		comment = string([]rune(comment)[:200])
	}
	var n int64
	if err := s.db.WithContext(ctx).Model(&UsageLog{}).
		Where("id = ? AND user_id = ?", int64(usageID), int64(uid)).Count(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return response.NotFound("error.not_found")
	}
	row := Feedback{UserID: uid, UsageID: usageID, Rating: rating, Comment: comment}
	return s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "user_id"}, {Name: "usage_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"rating", "comment", "updated_at"}),
	}).Create(&row).Error
}

// HistoryHandler GET /assistant/history
func (h *Handler) History(c *gin.Context) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	page, size := response.ParsePage(c)
	v, err := h.svc.History(c.Request.Context(), cl.UserID, page, size)
	respond(c, v, err)
}

// FeedbackHandler POST /assistant/feedback
func (h *Handler) FeedbackHandler(c *gin.Context) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	var body struct {
		UsageID string `json:"usageId" binding:"required"`
		Rating  string `json:"rating" binding:"required,max=8"`
		Comment string `json:"comment" binding:"max=500"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	uid, err := idgen.Parse(body.UsageID)
	if err != nil || uid <= 0 {
		response.Fail(c, response.BadRequest("error.bad_request").WithMsg("usageId 无效"))
		return
	}
	if err := h.svc.SubmitFeedback(c.Request.Context(), cl.UserID, uid, body.Rating, body.Comment); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func normalizePageForTest(page, size int) (int, int) { return normalizePage(page, size) }
