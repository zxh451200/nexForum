package appeal

import (
	"context"
	"errors"
	"strings"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/internal/modules/notification"
	"nexforum--git/internal/modules/reply"
	"nexforum--git/internal/modules/report"
	"nexforum--git/internal/modules/topic"
	"nexforum--git/pkg/idgen"
)

const (
	candidateLimit = 100
	// 站内通知类型 / 来源对象类型（对外稳定字符串）。
	notifTypeAppealDecided = "appeal.decided"
	notifSubjectAppeal     = "appeal"
)

var decisionStatus = map[string]string{
	DecisionAccept: StatusAccepted,
	DecisionReject: StatusRejected,
}

// Service 是申诉业务层；租户隔离由 TenantModel 自动追加。
type Service struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewService(db *gorm.DB, log *zap.Logger) *Service { return &Service{db: db, log: log} }

func badReq(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func notFound(msg string) error { return response.NotFound("error.not_found").WithMsg(msg) }

// validateReason 去掉首尾空白后校验 10..2000 个字符（按 rune 计）。
func validateReason(raw string) (string, error) {
	reason := strings.TrimSpace(raw)
	n := len([]rune(reason))
	if n < minReasonRunes {
		return "", badReq("申诉理由至少 10 个字")
	}
	if n > maxReasonRunes {
		return "", badReq("申诉理由不能超过 2000 个字")
	}
	return reason, nil
}

// actionRestoresContent 判断举报处置是否属于可申诉的 hide/delete；none 不可申诉也不恢复。
func actionRestoresContent(action string) bool {
	return action == report.ActionHide || action == report.ActionDelete
}

// restorableStatus 只有 hidden/deleted 会被恢复为 published。
func restorableStatus(status string) bool {
	return status == statusHidden || status == statusDeleted
}

// canAppeal 是申诉资格判定：举报已 resolved、处置为 hide/delete，且当前用户是目标内容作者。
func canAppeal(rep *report.Report, target *targetInfo, actor idgen.ID) bool {
	if rep == nil || target == nil || actor == 0 {
		return false
	}
	if rep.Status != report.StatusResolved || !actionRestoresContent(rep.ActionTaken) {
		return false
	}
	return target.AuthorID == actor
}

func validListStatus(status string) bool {
	switch status {
	case "", StatusPending, StatusAccepted, StatusRejected:
		return true
	default:
		return false
	}
}

func viewOf(m *Appeal) View {
	return View{
		ID:         m.ID,
		ReportID:   m.ReportID,
		UserID:     m.UserID,
		Reason:     m.Reason,
		Status:     m.Status,
		ResolvedBy: m.ResolvedBy,
		Resolution: m.Resolution,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
}

func ids64(ids []idgen.ID) []int64 {
	out := make([]int64, len(ids))
	for i, id := range ids {
		out[i] = int64(id)
	}
	return out
}

type targetKey struct {
	typ string
	id  idgen.ID
}

type targetInfo struct {
	Title    string
	AuthorID idgen.ID
	Status   string
	TopicID  idgen.ID
}

func (s *Service) getReport(ctx context.Context, id idgen.ID) (*report.Report, error) {
	var rep report.Report
	err := s.db.WithContext(ctx).Where("id = ?", int64(id)).Take(&rep).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("举报不存在")
	}
	if err != nil {
		return nil, err
	}
	return &rep, nil
}

func (s *Service) target(ctx context.Context, targetType string, targetID idgen.ID) (*targetInfo, error) {
	switch targetType {
	case report.TargetTopic:
		var t topic.Topic
		err := s.db.WithContext(ctx).Select("id", "author_id", "title", "status").
			Where("id = ?", int64(targetID)).Take(&t).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, notFound("被举报内容不存在")
		}
		if err != nil {
			return nil, err
		}
		return &targetInfo{Title: t.Title, AuthorID: t.AuthorID, Status: t.Status, TopicID: t.ID}, nil
	case report.TargetReply:
		var r reply.Reply
		err := s.db.WithContext(ctx).Select("id", "topic_id", "author_id", "content", "status").
			Where("id = ?", int64(targetID)).Take(&r).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, notFound("被举报内容不存在")
		}
		if err != nil {
			return nil, err
		}
		return &targetInfo{Title: replyTitle(r.Content), AuthorID: r.AuthorID, Status: r.Status, TopicID: r.TopicID}, nil
	default:
		return nil, badReq("不支持的举报目标类型")
	}
}

// loadTargets 批量读取目标（含已隐藏/删除的行），避免列表 N+1。
func (s *Service) loadTargets(ctx context.Context, reps []report.Report) (map[targetKey]targetInfo, error) {
	topicIDs := make([]int64, 0, len(reps))
	replyIDs := make([]int64, 0, len(reps))
	seenTopic := map[int64]bool{}
	seenReply := map[int64]bool{}
	for i := range reps {
		id := int64(reps[i].TargetID)
		switch reps[i].TargetType {
		case report.TargetTopic:
			if !seenTopic[id] {
				seenTopic[id] = true
				topicIDs = append(topicIDs, id)
			}
		case report.TargetReply:
			if !seenReply[id] {
				seenReply[id] = true
				replyIDs = append(replyIDs, id)
			}
		}
	}
	out := make(map[targetKey]targetInfo, len(topicIDs)+len(replyIDs))
	if len(topicIDs) > 0 {
		var rows []topic.Topic
		if err := s.db.WithContext(ctx).Select("id", "author_id", "title", "status").
			Where("id IN ?", topicIDs).Find(&rows).Error; err != nil {
			return nil, err
		}
		for i := range rows {
			out[targetKey{typ: report.TargetTopic, id: rows[i].ID}] = targetInfo{
				Title: rows[i].Title, AuthorID: rows[i].AuthorID, Status: rows[i].Status, TopicID: rows[i].ID,
			}
		}
	}
	if len(replyIDs) > 0 {
		var rows []reply.Reply
		if err := s.db.WithContext(ctx).Select("id", "topic_id", "author_id", "content", "status").
			Where("id IN ?", replyIDs).Find(&rows).Error; err != nil {
			return nil, err
		}
		for i := range rows {
			out[targetKey{typ: report.TargetReply, id: rows[i].ID}] = targetInfo{
				Title: replyTitle(rows[i].Content), AuthorID: rows[i].AuthorID, Status: rows[i].Status, TopicID: rows[i].TopicID,
			}
		}
	}
	return out, nil
}

func (s *Service) reportsByID(ctx context.Context, reportIDs []idgen.ID) (map[idgen.ID]report.Report, error) {
	out := make(map[idgen.ID]report.Report, len(reportIDs))
	if len(reportIDs) == 0 {
		return out, nil
	}
	var rows []report.Report
	if err := s.db.WithContext(ctx).Where("id IN ?", ids64(reportIDs)).Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		out[rows[i].ID] = rows[i]
	}
	return out, nil
}

// Submit 提交申诉：资格不符返回 403，重复申诉返回 409。
func (s *Service) Submit(ctx context.Context, reportID, userID idgen.ID, rawReason string) (*View, error) {
	reason, err := validateReason(rawReason)
	if err != nil {
		return nil, err
	}
	rep, err := s.getReport(ctx, reportID)
	if err != nil {
		return nil, err
	}
	target, err := s.target(ctx, rep.TargetType, rep.TargetID)
	if err != nil {
		return nil, err
	}
	if !canAppeal(rep, target, userID) {
		return nil, response.Forbidden("error.forbidden").WithMsg("你不符合该举报的申诉条件")
	}
	var n int64
	if err := s.db.WithContext(ctx).Model(&Appeal{}).
		Where("report_id = ? AND user_id = ?", int64(reportID), int64(userID)).
		Count(&n).Error; err != nil {
		return nil, err
	}
	if n > 0 {
		return nil, response.Conflict("error.conflict").WithMsg("你已申诉过该举报，请勿重复提交")
	}
	a := Appeal{ReportID: reportID, UserID: userID, Reason: reason, Status: StatusPending}
	if err := s.db.WithContext(ctx).Create(&a).Error; err != nil {
		// 并发提交由唯一索引兜底：确认已存在后转成 409，而不是暴露数据库错误。
		var dup int64
		if e := s.db.WithContext(ctx).Model(&Appeal{}).
			Where("report_id = ? AND user_id = ?", int64(reportID), int64(userID)).
			Count(&dup).Error; e == nil && dup > 0 {
			return nil, response.Conflict("error.conflict").WithMsg("你已申诉过该举报，请勿重复提交")
		}
		return nil, err
	}
	v := viewOf(&a)
	return &v, nil
}

// Candidates 返回当前用户可申诉的举报（最多 100 条），包含已申诉记录及其状态。
func (s *Service) Candidates(ctx context.Context, userID idgen.ID) ([]Candidate, error) {
	myTopics := s.db.WithContext(ctx).Model(&topic.Topic{}).Select("id").Where("author_id = ?", int64(userID))
	myReplies := s.db.WithContext(ctx).Model(&reply.Reply{}).Select("id").Where("author_id = ?", int64(userID))
	var reps []report.Report
	err := s.db.WithContext(ctx).Model(&report.Report{}).
		Where("status = ?", report.StatusResolved).
		Where("action_taken IN ?", []string{report.ActionHide, report.ActionDelete}).
		Where("((target_type = ? AND target_id IN (?)) OR (target_type = ? AND target_id IN (?)))",
			report.TargetTopic, myTopics, report.TargetReply, myReplies).
		Order("id DESC").Limit(candidateLimit).Find(&reps).Error
	if err != nil {
		return nil, err
	}
	out := make([]Candidate, 0, len(reps))
	if len(reps) == 0 {
		return out, nil
	}
	targets, err := s.loadTargets(ctx, reps)
	if err != nil {
		return nil, err
	}
	reportIDs := make([]idgen.ID, 0, len(reps))
	for i := range reps {
		reportIDs = append(reportIDs, reps[i].ID)
	}
	appealed, err := s.appealStatuses(ctx, userID, reportIDs)
	if err != nil {
		return nil, err
	}
	for i := range reps {
		rep := &reps[i]
		t, ok := targets[targetKey{typ: rep.TargetType, id: rep.TargetID}]
		if !ok {
			continue
		}
		out = append(out, Candidate{
			ReportID:     rep.ID,
			TargetType:   rep.TargetType,
			TargetID:     rep.TargetID,
			Title:        t.Title,
			ActionTaken:  rep.ActionTaken,
			Resolution:   rep.Resolution,
			DecidedAt:    rep.UpdatedAt,
			AppealStatus: appealed[rep.ID],
		})
	}
	return out, nil
}

func (s *Service) appealStatuses(ctx context.Context, userID idgen.ID, reportIDs []idgen.ID) (map[idgen.ID]string, error) {
	out := make(map[idgen.ID]string, len(reportIDs))
	if len(reportIDs) == 0 {
		return out, nil
	}
	var rows []Appeal
	if err := s.db.WithContext(ctx).Select("report_id", "status").
		Where("user_id = ? AND report_id IN ?", int64(userID), ids64(reportIDs)).Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		out[rows[i].ReportID] = rows[i].Status
	}
	return out, nil
}

// Mine 分页返回当前用户提交的申诉，按 id 倒序。
func (s *Service) Mine(ctx context.Context, userID idgen.ID, page, pageSize int) ([]MineItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	base := s.db.WithContext(ctx).Model(&Appeal{}).Where("user_id = ?", int64(userID))
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Appeal
	if err := base.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]MineItem, 0, len(rows))
	if len(rows) == 0 {
		return out, total, nil
	}
	reportIDs := make([]idgen.ID, 0, len(rows))
	for i := range rows {
		reportIDs = append(reportIDs, rows[i].ReportID)
	}
	reps, err := s.reportsByID(ctx, reportIDs)
	if err != nil {
		return nil, 0, err
	}
	repList := make([]report.Report, 0, len(reps))
	for _, rep := range reps {
		repList = append(repList, rep)
	}
	targets, err := s.loadTargets(ctx, repList)
	if err != nil {
		return nil, 0, err
	}
	for i := range rows {
		item := MineItem{
			ID: rows[i].ID, ReportID: rows[i].ReportID, Reason: rows[i].Reason, Status: rows[i].Status,
			Resolution: rows[i].Resolution, ResolvedBy: rows[i].ResolvedBy,
			CreatedAt: rows[i].CreatedAt, UpdatedAt: rows[i].UpdatedAt,
		}
		if rep, ok := reps[rows[i].ReportID]; ok {
			item.TargetType, item.TargetID = rep.TargetType, rep.TargetID
			if t, ok := targets[targetKey{typ: rep.TargetType, id: rep.TargetID}]; ok {
				item.TargetTitle = t.Title
			}
		}
		out = append(out, item)
	}
	return out, total, nil
}

// List 是管理员分页列表，可按 status 过滤；包含申诉理由、举报人、目标作者与标题。
func (s *Service) List(ctx context.Context, status string, page, pageSize int) ([]AdminItem, int64, error) {
	if !validListStatus(status) {
		return nil, 0, badReq("不支持的申诉状态")
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	base := s.db.WithContext(ctx).Model(&Appeal{})
	if status != "" {
		base = base.Where("status = ?", status)
	}
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Appeal
	if err := base.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]AdminItem, 0, len(rows))
	if len(rows) == 0 {
		return out, total, nil
	}
	reportIDs := make([]idgen.ID, 0, len(rows))
	for i := range rows {
		reportIDs = append(reportIDs, rows[i].ReportID)
	}
	reps, err := s.reportsByID(ctx, reportIDs)
	if err != nil {
		return nil, 0, err
	}
	repList := make([]report.Report, 0, len(reps))
	for _, rep := range reps {
		repList = append(repList, rep)
	}
	targets, err := s.loadTargets(ctx, repList)
	if err != nil {
		return nil, 0, err
	}
	for i := range rows {
		item := AdminItem{
			ID: rows[i].ID, ReportID: rows[i].ReportID, UserID: rows[i].UserID, Reason: rows[i].Reason,
			Status: rows[i].Status, Resolution: rows[i].Resolution, ResolvedBy: rows[i].ResolvedBy,
			CreatedAt: rows[i].CreatedAt, UpdatedAt: rows[i].UpdatedAt,
		}
		if rep, ok := reps[rows[i].ReportID]; ok {
			item.TargetType, item.TargetID = rep.TargetType, rep.TargetID
			item.ReporterID, item.ActionTaken = rep.ReporterID, rep.ActionTaken
			if t, ok := targets[targetKey{typ: rep.TargetType, id: rep.TargetID}]; ok {
				item.TargetTitle, item.TargetAuthorID = t.Title, t.AuthorID
			}
		}
		out = append(out, item)
	}
	return out, total, nil
}

// Decide 管理员处理申诉：仅 pending 可决定；接受时恢复 hidden/deleted 的内容。
// 条件更新 status='pending' 保证并发下只有一次决定成功，其余返回 409。
func (s *Service) Decide(ctx context.Context, id idgen.ID, decision, rawResolution string, actor idgen.ID) (*View, error) {
	status, ok := decisionStatus[decision]
	if !ok {
		return nil, badReq("不支持的处理结果")
	}
	resolution := strings.TrimSpace(rawResolution)
	if len([]rune(resolution)) > maxResolution {
		return nil, badReq("处理说明不能超过 2000 个字")
	}
	var out Appeal
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var a Appeal
		if err := tx.Where("id = ?", int64(id)).Take(&a).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return notFound("申诉不存在")
			}
			return err
		}
		if a.Status != StatusPending {
			return response.Conflict("error.conflict").WithMsg("该申诉已处理")
		}
		var rep report.Report
		if err := tx.Where("id = ?", int64(a.ReportID)).Take(&rep).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return notFound("关联举报不存在")
			}
			return err
		}
		res := tx.Model(&Appeal{}).Where("id = ? AND status = ?", int64(id), StatusPending).
			Updates(map[string]any{
				"status":      status,
				"resolved_by": int64(actor),
				"resolution":  resolution,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return response.Conflict("error.conflict").WithMsg("该申诉已处理")
		}
		if status == StatusAccepted {
			if err := restoreTarget(ctx, tx, &rep); err != nil {
				return err
			}
		}
		return tx.Where("id = ?", int64(id)).Take(&out).Error
	})
	if err != nil {
		return nil, err
	}
	s.notifyDecision(ctx, &out, status, actor, resolution)
	v := viewOf(&out)
	return &v, nil
}

// restoreTarget 恢复举报目标：只处理 hide/delete 且当前状态为 hidden/deleted 的内容。
// 回复恢复后重算所属主题统计；已经是 published 的目标不做改动。
func restoreTarget(ctx context.Context, tx *gorm.DB, rep *report.Report) error {
	if !actionRestoresContent(rep.ActionTaken) {
		return nil
	}
	switch rep.TargetType {
	case report.TargetTopic:
		var row struct {
			Status string `gorm:"column:status"`
		}
		if err := tx.WithContext(ctx).Model(&topic.Topic{}).Select("status").
			Where("id = ?", int64(rep.TargetID)).Take(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return notFound("被举报内容不存在")
			}
			return err
		}
		if !restorableStatus(row.Status) {
			return nil
		}
		return tx.WithContext(ctx).Model(&topic.Topic{}).
			Where("id = ? AND status IN ?", int64(rep.TargetID), []string{statusHidden, statusDeleted}).
			Update("status", statusPublished).Error
	case report.TargetReply:
		var row struct {
			TopicID idgen.ID `gorm:"column:topic_id"`
			Status  string   `gorm:"column:status"`
		}
		if err := tx.WithContext(ctx).Model(&reply.Reply{}).Select("topic_id", "status").
			Where("id = ?", int64(rep.TargetID)).Take(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return notFound("被举报内容不存在")
			}
			return err
		}
		if !restorableStatus(row.Status) {
			return nil
		}
		res := tx.WithContext(ctx).Model(&reply.Reply{}).
			Where("id = ? AND status IN ?", int64(rep.TargetID), []string{statusHidden, statusDeleted}).
			Update("status", statusPublished)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		return reply.SyncTopicStats(ctx, tx, row.TopicID)
	default:
		return badReq("不支持的举报目标类型")
	}
}

// notifyDecision 在事务提交后通知申诉人；通知失败只记日志，不影响处理结果。
func (s *Service) notifyDecision(ctx context.Context, a *Appeal, status string, actor idgen.ID, resolution string) {
	content := "你的申诉已通过，相关内容已恢复。"
	if status == StatusRejected {
		content = "你的申诉未通过。"
	}
	if resolution != "" {
		content += "处理说明：" + resolution
	}
	err := notification.Notify(ctx, s.db, a.UserID, actor, notifTypeAppealDecided,
		"申诉处理结果", content, notifSubjectAppeal, a.ID)
	if err != nil && s.log != nil {
		s.log.Warn("appeal: notify appellant failed",
			zap.String("appealId", a.ID.String()), zap.String("status", status), zap.Error(err))
	}
}
