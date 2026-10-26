package bookmark

import (
	"context"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nexforum--git/core/response"
	"nexforum--git/internal/modules/reply"
	"nexforum--git/internal/modules/topic"
	"nexforum--git/pkg/idgen"
)

const (
	// TargetTopic / TargetReply 是当前允许的收藏目标类型。
	TargetTopic = "topic"
	TargetReply = "reply"

	statusPublished = "published"
	replyTitleMax   = 80
)

const (
	fallbackTopicTitle = "（主题）"
	fallbackReplyTitle = "（回复）"
)

func badRequest(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func notFound(msg string) error { return response.NotFound("error.not_found").WithMsg(msg) }

// normalizeTargetType 归一化目标类型：去空格、转小写。
func normalizeTargetType(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func validTargetType(t string) bool {
	return t == TargetTopic || t == TargetReply
}

// parseTarget 校验并解析 targetType/targetId；空类型不合法（列表过滤场景单独处理）。
func parseTarget(rawType, rawID string) (string, idgen.ID, error) {
	tt := normalizeTargetType(rawType)
	if !validTargetType(tt) {
		return "", 0, badRequest("目标类型不正确，仅支持 topic 或 reply")
	}
	id, err := idgen.Parse(rawID)
	if err != nil || id <= 0 {
		return "", 0, badRequest("目标 ID 不正确")
	}
	return tt, id, nil
}

// replyTitle 取正文前 80 个 rune 作为标题，空正文回退为“（回复）”。
func replyTitle(content string) string {
	s := strings.TrimSpace(content)
	if s == "" {
		return fallbackReplyTitle
	}
	rs := []rune(s)
	if len(rs) > replyTitleMax {
		return string(rs[:replyTitleMax])
	}
	return s
}

type targetKey struct {
	typ string
	id  int64
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// ensureTarget 校验目标真实存在且已发布；租户条件由 TenantModel 自动追加。
func (s *Service) ensureTarget(ctx context.Context, targetType string, targetID idgen.ID) error {
	var n int64
	var err error
	switch targetType {
	case TargetTopic:
		err = s.db.WithContext(ctx).Model(&topic.Topic{}).
			Where("id = ? AND status = ?", int64(targetID), statusPublished).Count(&n).Error
		if err != nil {
			return err
		}
		if n == 0 {
			return notFound("主题不存在或未发布")
		}
	case TargetReply:
		err = s.db.WithContext(ctx).Model(&reply.Reply{}).
			Where("id = ? AND status = ?", int64(targetID), statusPublished).Count(&n).Error
		if err != nil {
			return err
		}
		if n == 0 {
			return notFound("回复不存在或未发布")
		}
	default:
		return badRequest("目标类型不正确，仅支持 topic 或 reply")
	}
	return nil
}

// Add 幂等收藏：唯一冲突由数据库忽略，重复调用仍返回成功。
func (s *Service) Add(ctx context.Context, me idgen.ID, f Form) (*StatusResult, error) {
	tt, tid, err := parseTarget(f.TargetType, f.TargetID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureTarget(ctx, tt, tid); err != nil {
		return nil, err
	}
	b := Bookmark{UserID: me, TargetType: tt, TargetID: tid}
	if err := s.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&b).Error; err != nil {
		return nil, err
	}
	return &StatusResult{Bookmarked: true}, nil
}

// Remove 幂等取消收藏：记录不存在时也返回成功。
func (s *Service) Remove(ctx context.Context, me idgen.ID, rawType, rawID string) (*StatusResult, error) {
	tt, tid, err := parseTarget(rawType, rawID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureTarget(ctx, tt, tid); err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND target_type = ? AND target_id = ?", int64(me), tt, int64(tid)).
		Delete(&Bookmark{}).Error; err != nil {
		return nil, err
	}
	return &StatusResult{Bookmarked: false}, nil
}

// UpdateNote 设置/清空收藏备注；只更新已存在的收藏记录。
func (s *Service) UpdateNote(ctx context.Context, me idgen.ID, f NoteForm) (*StatusResult, error) {
	tt, tid, err := parseTarget(f.TargetType, f.TargetID)
	if err != nil {
		return nil, err
	}
	note := strings.TrimSpace(f.Note)
	if len([]rune(note)) > 500 {
		return nil, badRequest("备注最多 500 个字符")
	}
	var n int64
	if err := s.db.WithContext(ctx).Model(&Bookmark{}).
		Where("user_id = ? AND target_type = ? AND target_id = ?", int64(me), tt, int64(tid)).
		Count(&n).Error; err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, notFound("请先收藏再填写备注")
	}
	// MySQL 默认 RowsAffected 只算“变化行”，备注未变时会是 0，不能据此判不存在。
	if err := s.db.WithContext(ctx).Model(&Bookmark{}).
		Where("user_id = ? AND target_type = ? AND target_id = ?", int64(me), tt, int64(tid)).
		Update("note", note).Error; err != nil {
		return nil, err
	}
	return &StatusResult{Bookmarked: true}, nil
}

// Status 查询当前用户是否收藏了目标。
func (s *Service) Status(ctx context.Context, me idgen.ID, rawType, rawID string) (*StatusResult, error) {
	tt, tid, err := parseTarget(rawType, rawID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureTarget(ctx, tt, tid); err != nil {
		return nil, err
	}
	var n int64
	if err := s.db.WithContext(ctx).Model(&Bookmark{}).
		Where("user_id = ? AND target_type = ? AND target_id = ?", int64(me), tt, int64(tid)).
		Count(&n).Error; err != nil {
		return nil, err
	}
	return &StatusResult{Bookmarked: n > 0}, nil
}

// Mine 分页返回我的收藏；只包含仍然存在且已发布的目标，按收藏 id 倒序。
// targetType 为空表示全部；非法值返回 400。
func (s *Service) Mine(ctx context.Context, me idgen.ID, rawType string, page, pageSize int) ([]MineItem, int64, error) {
	tt := normalizeTargetType(rawType)
	if tt != "" && !validTargetType(tt) {
		return nil, 0, badRequest("目标类型不正确，仅支持 topic 或 reply")
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	base := s.db.WithContext(ctx).Model(&Bookmark{}).Where("user_id = ?", int64(me))
	if tt != "" {
		base = base.Where("target_type = ?", tt)
	}
	// 用子查询在数据库侧过滤掉已删除/未发布目标，保证 total 与分页一致；
	// topic/reply 子查询同样会被租户插件追加 tenant_id 条件。
	validTopics := s.db.WithContext(ctx).Model(&topic.Topic{}).Select("id").Where("status = ?", statusPublished)
	validReplies := s.db.WithContext(ctx).Model(&reply.Reply{}).Select("id").Where("status = ?", statusPublished)
	base = base.Where("((target_type = ? AND target_id IN (?)) OR (target_type = ? AND target_id IN (?)))",
		TargetTopic, validTopics, TargetReply, validReplies)
	base = base.Session(&gorm.Session{})

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Bookmark
	if err := base.Order("id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return []MineItem{}, total, nil
	}
	titles, err := s.titles(ctx, rows)
	if err != nil {
		return nil, 0, err
	}
	items := make([]MineItem, len(rows))
	for i := range rows {
		b := &rows[i]
		title, ok := titles[targetKey{typ: b.TargetType, id: int64(b.TargetID)}]
		if !ok || (b.TargetType == TargetTopic && strings.TrimSpace(title) == "") {
			title = fallbackTopicTitle
			if b.TargetType == TargetReply {
				title = fallbackReplyTitle
			}
		}
		items[i] = MineItem{
			ID: b.ID.String(), TargetType: b.TargetType, TargetID: b.TargetID.String(),
			Title: title, Note: b.Note, CreatedAt: b.CreatedAt,
		}
	}
	return items, total, nil
}

// titles 批量取标题：topic 用标题，reply 用正文摘要（避免 N+1）。
func (s *Service) titles(ctx context.Context, rows []Bookmark) (map[targetKey]string, error) {
	topicIDs := make([]int64, 0, len(rows))
	replyIDs := make([]int64, 0, len(rows))
	seenTopic := map[int64]bool{}
	seenReply := map[int64]bool{}
	for i := range rows {
		id := int64(rows[i].TargetID)
		switch rows[i].TargetType {
		case TargetTopic:
			if !seenTopic[id] {
				seenTopic[id] = true
				topicIDs = append(topicIDs, id)
			}
		case TargetReply:
			if !seenReply[id] {
				seenReply[id] = true
				replyIDs = append(replyIDs, id)
			}
		}
	}
	out := make(map[targetKey]string, len(topicIDs)+len(replyIDs))
	if len(topicIDs) > 0 {
		var topics []topic.Topic
		if err := s.db.WithContext(ctx).Select("id", "title").
			Where("id IN ? AND status = ?", topicIDs, statusPublished).Find(&topics).Error; err != nil {
			return nil, err
		}
		for i := range topics {
			out[targetKey{typ: TargetTopic, id: int64(topics[i].ID)}] = topics[i].Title
		}
	}
	if len(replyIDs) > 0 {
		var replies []reply.Reply
		if err := s.db.WithContext(ctx).Select("id", "content").
			Where("id IN ? AND status = ?", replyIDs, statusPublished).Find(&replies).Error; err != nil {
			return nil, err
		}
		for i := range replies {
			out[targetKey{typ: TargetReply, id: int64(replies[i].ID)}] = replyTitle(replies[i].Content)
		}
	}
	return out, nil
}
