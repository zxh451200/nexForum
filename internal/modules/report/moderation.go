package report

import (
	"context"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/internal/modules/notification"
	"nexforum--git/internal/modules/reply"
	"nexforum--git/internal/modules/topic"
	"nexforum--git/internal/modules/webhook"
	"nexforum--git/pkg/idgen"
)

// 举报目标与状态、理由的白名单常量。
const (
	TargetTopic = "topic"
	TargetReply = "reply"

	StatusPending  = "pending"
	StatusResolved = "resolved"
	StatusRejected = "rejected"

	DecisionResolve = "resolve"
	DecisionReject  = "reject"

	ActionNone   = "none"
	ActionHide   = "hide"
	ActionDelete = "delete"

	maxReasonText = 2000
)

var (
	validTargets  = map[string]bool{TargetTopic: true, TargetReply: true}
	validReasons  = map[string]bool{"spam": true, "abuse": true, "inappropriate": true, "other": true}
	validDecision = map[string]string{DecisionResolve: StatusResolved, DecisionReject: StatusRejected}
	validActions  = map[string]string{ActionNone: "", ActionHide: "hidden", ActionDelete: "deleted"}
)

func validateAction(v string) error {
	if _, ok := validActions[v]; !ok {
		return badReq("不支持的处置动作")
	}
	return nil
}

func validateTargetType(v string) error {
	if !validTargets[v] {
		return badReq("不支持的举报目标类型")
	}
	return nil
}

func validateReason(v string) error {
	if !validReasons[v] {
		return badReq("不支持的举报理由")
	}
	return nil
}

// targetExists 按类型校验目标在当前租户内存在。
func (s *Service) targetExists(ctx context.Context, targetType string, targetID idgen.ID) (bool, error) {
	var cnt int64
	var err error
	switch targetType {
	case TargetTopic:
		err = s.db.WithContext(ctx).Model(&topic.Topic{}).Where("id = ?", int64(targetID)).Count(&cnt).Error
	case TargetReply:
		err = s.db.WithContext(ctx).Model(&reply.Reply{}).Where("id = ?", int64(targetID)).Count(&cnt).Error
	}
	return cnt > 0, err
}

// Submit 提交举报：强制举报人 = 当前用户、状态 = pending，并阻止重复待处理举报。
func (s *Service) Submit(ctx context.Context, f Form, actor idgen.ID) (*View, error) {
	if err := validateTargetType(f.TargetType); err != nil {
		return nil, err
	}
	if err := validateReason(f.ReasonCode); err != nil {
		return nil, err
	}
	if f.TargetID == 0 {
		return nil, badReq("请选择举报对象")
	}
	reason := strings.TrimSpace(f.ReasonText)
	if len([]rune(reason)) > maxReasonText {
		return nil, badReq("举报说明过长")
	}
	exists, err := s.targetExists(ctx, f.TargetType, f.TargetID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, response.NotFound("error.not_found")
	}
	var dup int64
	if err := s.db.WithContext(ctx).Model(&Report{}).
		Where("reporter_id = ? AND target_type = ? AND target_id = ? AND status = ?",
			int64(actor), f.TargetType, int64(f.TargetID), StatusPending).
		Count(&dup).Error; err != nil {
		return nil, err
	}
	if dup > 0 {
		return nil, response.Conflict("error.conflict").WithMsg("你已举报过该内容，正在处理")
	}
	r := Report{
		TargetType: f.TargetType,
		TargetID:   f.TargetID,
		ReasonCode: f.ReasonCode,
		ReasonText: reason,
		Status:     StatusPending,
		ReporterID: actor,
	}
	if err := s.db.WithContext(ctx).Create(&r).Error; err != nil {
		return nil, err
	}
	webhook.Enqueue(ctx, "report.created", map[string]any{
		"reportId": r.ID, "targetType": r.TargetType,
		"targetId": r.TargetID, "reasonCode": r.ReasonCode,
	})
	v := toView(&r)
	return &v, nil
}

// Mine 返回当前用户提交的举报。
func (s *Service) Mine(ctx context.Context, actor idgen.ID, page, size int) ([]View, int64, error) {
	base := s.db.WithContext(ctx).Model(&Report{}).Where("reporter_id = ?", int64(actor))
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Report
	if err := base.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]View, len(rows))
	for i := range rows {
		out[i] = toView(&rows[i])
	}
	return out, total, nil
}

// setTargetStatus 修改举报目标的可见状态；回复变化后重算所属主题统计。
func setTargetStatus(ctx context.Context, db *gorm.DB, rep *Report, status string) error {
	switch rep.TargetType {
	case TargetTopic:
		res := db.WithContext(ctx).Model(&topic.Topic{}).
			Where("id = ?", int64(rep.TargetID)).Update("status", status)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return response.NotFound("error.not_found")
		}
		return nil
	case TargetReply:
		var row struct {
			TopicID idgen.ID `gorm:"column:topic_id"`
		}
		if err := db.WithContext(ctx).Model(&reply.Reply{}).Select("topic_id").
			Where("id = ?", int64(rep.TargetID)).Take(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.NotFound("error.not_found")
			}
			return err
		}
		if err := db.WithContext(ctx).Model(&reply.Reply{}).
			Where("id = ?", int64(rep.TargetID)).Update("status", status).Error; err != nil {
			return err
		}
		return reply.SyncTopicStats(ctx, db, row.TopicID)
	default:
		return badReq("不支持的举报目标类型")
	}
}

// Decide 由管理员把 pending 举报改为 resolved / rejected，记录处理人，并按 action 处置内容。
// action=none 不改内容；hide/deleted 修改目标状态，使其立即从公开列表与搜索中消失。
func (s *Service) Decide(ctx context.Context, id idgen.ID, decision, action, resolution string, actor idgen.ID) error {
	status, ok := validDecision[decision]
	if !ok {
		return badReq("不支持的处理结果")
	}
	if action == "" {
		action = ActionNone
	}
	if err := validateAction(action); err != nil {
		return err
	}
	targetStatus := validActions[action]
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rep Report
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND status = ?", int64(id), StatusPending).Take(&rep).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Conflict("error.conflict").WithMsg("该举报不存在或已处理")
		}
		if err != nil {
			return err
		}
		if targetStatus != "" {
			if err := setTargetStatus(ctx, tx, &rep, targetStatus); err != nil {
				return err
			}
		}
		res := tx.Model(&Report{}).Where("id = ? AND status = ?", int64(id), StatusPending).Updates(map[string]any{
			"status":       status,
			"resolved_by":  int64(actor),
			"resolution":   strings.TrimSpace(resolution),
			"action_taken": action,
		})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return response.Conflict("error.conflict").WithMsg("该举报已被处理")
		}
		// 处置结果通知举报人：content 存稳定动作码（hide/delete/reject/resolve），由前端本地化。
		code := "resolve"
		switch {
		case decision == DecisionReject:
			code = "reject"
		case action == ActionHide:
			code = "hide"
		case action == ActionDelete:
			code = "delete"
		}
		if err := notification.Notify(ctx, tx, rep.ReporterID, actor, notification.TypeModerationDecision,
			"moderation.decision", code, notification.SubjectReport, rep.ID); err != nil {
			return err
		}
		return nil
	})
}

// targetContent 读取被举报内容的标题与正文（主题用标题，回复用占位标题）。
func (s *Service) targetContent(ctx context.Context, rep *Report) (title, content string, err error) {
	switch rep.TargetType {
	case TargetTopic:
		var t topic.Topic
		if err := s.db.WithContext(ctx).Model(&topic.Topic{}).
			Where("id = ?", int64(rep.TargetID)).Take(&t).Error; err != nil {
			return "", "", err
		}
		return t.Title, t.Content, nil
	case TargetReply:
		var r reply.Reply
		if err := s.db.WithContext(ctx).Model(&reply.Reply{}).
			Where("id = ?", int64(rep.TargetID)).Take(&r).Error; err != nil {
			return "", "", err
		}
		return "reply", r.Content, nil
	default:
		return "", "", badReq("不支持的举报目标类型")
	}
}

// AIReview POST /reports/:id/ai-review：给管理员一份 AI 初审建议，不自动处置。
func (h *Handler) AIReview(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	rep, err := h.svc.get(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	title, content, err := h.svc.targetContent(c.Request.Context(), rep)
	if err != nil {
		response.Fail(c, err)
		return
	}
	sugg, err := h.ai.ReviewContent(c.Request.Context(), cl.UserID, title, content)
	if err != nil {
		response.Fail(c, err)
		return
	}
	respond(c, gin.H{
		"reportId":   rep.ID,
		"targetType": rep.TargetType,
		"suggestion": sugg,
	}, nil)
}

// Submit POST /report
func (h *Handler) Submit(c *gin.Context) {
	var f Form
	if !response.BindJSON(c, &f) {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.Submit(c.Request.Context(), f, cl.UserID)
	respond(c, v, err)
}

// Mine GET /report/mine
func (h *Handler) Mine(c *gin.Context) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	page, size := response.ParsePage(c)
	list, total, err := h.svc.Mine(c.Request.Context(), cl.UserID, page, size)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, page, size)
}

// Decide POST /reports/:id/decide，请求体 {"decision":"resolve|reject","resolution":"..."}
func (h *Handler) Decide(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var body struct {
		Decision   string `json:"decision" binding:"required"`
		Action     string `json:"action"`
		Resolution string `json:"resolution"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	respond(c, nil, h.svc.Decide(c.Request.Context(), id, body.Decision, body.Action, body.Resolution, cl.UserID))
}

// Queue GET /reports/queue?status=&targetType=&page=&pageSize=
func (h *Handler) Queue(c *gin.Context) {
	page, size := response.ParsePage(c)
	v, err := h.svc.Queue(c.Request.Context(), QueueQuery{
		Status:     c.Query("status"),
		TargetType: c.Query("targetType"),
		Page:       page,
		PageSize:   size,
	})
	respond(c, v, err)
}
