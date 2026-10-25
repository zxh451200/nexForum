package poll

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nexforum--git/core/response"
	"nexforum--git/internal/modules/category"
	"nexforum--git/internal/modules/topic"
	"nexforum--git/pkg/idgen"
)

const (
	questionMax = 255
	optionMax   = 255
	optionMin   = 2
	optionLimit = 10
)

func badRequest(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func notFound(msg string) error { return response.NotFound("error.not_found").WithMsg(msg) }

func conflict(msg string) error { return response.Conflict("error.conflict").WithMsg(msg) }

// normalizeQuestion 去空格并校验长度（按 rune 计）。
func normalizeQuestion(raw string) (string, error) {
	q := strings.TrimSpace(raw)
	if q == "" {
		return "", errors.New("投票问题不能为空")
	}
	if utf8.RuneCountInString(q) > questionMax {
		return "", errors.New("投票问题不能超过 255 个字符")
	}
	return q, nil
}

// normalizeOptions 去空格、去空项、去重并保持顺序，最终要求 2~10 个选项。
func normalizeOptions(raw []string) ([]string, error) {
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		s := strings.TrimSpace(item)
		if s == "" {
			continue
		}
		if utf8.RuneCountInString(s) > optionMax {
			return nil, errors.New("投票选项不能超过 255 个字符")
		}
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	if len(out) < optionMin {
		return nil, errors.New("至少需要 2 个有效选项")
	}
	if len(out) > optionLimit {
		return nil, errors.New("最多允许 10 个选项")
	}
	return out, nil
}

// parseClosesAt 解析可选截止时间：必须为 RFC3339 且晚于 now。
func parseClosesAt(raw string, now time.Time) (*time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil, errors.New("closesAt 必须是 RFC3339 时间")
	}
	t = t.UTC()
	if !t.After(now) {
		return nil, errors.New("结束时间必须晚于当前时间")
	}
	return &t, nil
}

// pollClosed 判断投票是否已截止。
func pollClosed(closesAt *time.Time, now time.Time) bool {
	return closesAt != nil && now.After(*closesAt)
}

// normalizeOptionIDs 解析、去重选项 ID，保持请求顺序。
func normalizeOptionIDs(raw []string) ([]idgen.ID, error) {
	seen := make(map[idgen.ID]bool, len(raw))
	out := make([]idgen.ID, 0, len(raw))
	for _, item := range raw {
		id, err := idgen.Parse(strings.TrimSpace(item))
		if err != nil || id <= 0 {
			return nil, errors.New("选项 ID 不正确")
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	if len(out) == 0 {
		return nil, errors.New("请选择投票选项")
	}
	return out, nil
}

func ids64(ids []idgen.ID) []int64 {
	out := make([]int64, len(ids))
	for i, id := range ids {
		out[i] = int64(id)
	}
	return out
}

// optionCount 是 GROUP BY option_id 的聚合行。
type optionCount struct {
	OptionID int64 `gorm:"column:option_id"`
	N        int64 `gorm:"column:n"`
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// byTopic 按主题取投票；不存在返回 404。
func (s *Service) byTopic(ctx context.Context, topicID idgen.ID) (*Poll, error) {
	var p Poll
	err := s.db.WithContext(ctx).Where("topic_id = ?", int64(topicID)).Take(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("该主题还没有投票")
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// byID 按投票 ID 取投票；不存在返回 404。
func (s *Service) byID(ctx context.Context, id idgen.ID) (*Poll, error) {
	var p Poll
	err := s.db.WithContext(ctx).Where("id = ?", int64(id)).Take(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("投票不存在")
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Create 创建投票：仅主题作者或超管；投票与选项在同一事务写入。
func (s *Service) Create(ctx context.Context, me, topicID idgen.ID, f CreateForm, super bool) (*Result, error) {
	var t topic.Topic
	err := s.db.WithContext(ctx).Select("id", "author_id").
		Where("id = ?", int64(topicID)).Take(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("主题不存在")
	}
	if err != nil {
		return nil, err
	}
	if !super && t.AuthorID != me {
		return nil, response.Forbidden("error.forbidden").WithMsg("只有主题作者或超级管理员可以发起投票")
	}
	question, err := normalizeQuestion(f.Question)
	if err != nil {
		return nil, badRequest(err.Error())
	}
	options, err := normalizeOptions(f.Options)
	if err != nil {
		return nil, badRequest(err.Error())
	}
	closesAt, err := parseClosesAt(f.ClosesAt, time.Now().UTC())
	if err != nil {
		return nil, badRequest(err.Error())
	}

	p := Poll{TopicID: topicID, Question: question, Multiple: f.Multiple, ClosesAt: closesAt, CreatedBy: me}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing int64
		if err := tx.Model(&Poll{}).Where("topic_id = ?", int64(topicID)).Count(&existing).Error; err != nil {
			return err
		}
		if existing > 0 {
			return conflict("该主题已创建投票")
		}
		// 唯一索引兜底并发重复创建。
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&p)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return conflict("该主题已创建投票")
		}
		for i, text := range options {
			opt := PollOption{PollID: p.ID, Text: text, Sort: i}
			if err := tx.Create(&opt).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.result(ctx, &p, me)
}

// TopicPublic 判断主题是否为游客可见（已发布、非组织、公开分类）。
func (s *Service) TopicPublic(ctx context.Context, topicID idgen.ID) bool {
	cats := s.db.WithContext(ctx).Model(&category.Category{}).Select("id").Where("is_public = ?", true)
	var n int64
	err := s.db.WithContext(ctx).Model(&topic.Topic{}).
		Where("id = ? AND status = ? AND organization_id = 0 AND category_id IN (?)", int64(topicID), "published", cats).
		Count(&n).Error
	return err == nil && n > 0
}

// GetByTopic 返回登录态结果；viewer 为 0 时用于游客公开结果。
func (s *Service) GetByTopic(ctx context.Context, topicID, viewer idgen.ID) (*Result, error) {
	p, err := s.byTopic(ctx, topicID)
	if err != nil {
		return nil, err
	}
	return s.result(ctx, p, viewer)
}

// Vote 覆盖投票：事务内删除该用户旧票再插入新票。
func (s *Service) Vote(ctx context.Context, me, pollID idgen.ID, f VoteForm) (*Result, error) {
	p, err := s.byID(ctx, pollID)
	if err != nil {
		return nil, err
	}
	if pollClosed(p.ClosesAt, time.Now().UTC()) {
		return nil, badRequest("投票已结束")
	}
	optionIDs, err := normalizeOptionIDs(f.OptionIDs)
	if err != nil {
		return nil, badRequest(err.Error())
	}
	if !p.Multiple && len(optionIDs) != 1 {
		return nil, badRequest("该投票为单选，只能选择一个选项")
	}
	var n int64
	if err := s.db.WithContext(ctx).Model(&PollOption{}).
		Where("poll_id = ? AND id IN ?", int64(p.ID), ids64(optionIDs)).
		Count(&n).Error; err != nil {
		return nil, err
	}
	if n != int64(len(optionIDs)) {
		return nil, badRequest("包含不属于该投票的选项")
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("poll_id = ? AND user_id = ?", int64(p.ID), int64(me)).
			Delete(&PollVote{}).Error; err != nil {
			return err
		}
		for _, optionID := range optionIDs {
			vote := PollVote{PollID: p.ID, OptionID: optionID, UserID: me}
			if err := tx.Create(&vote).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.result(ctx, p, me)
}

// Unvote 删除本人投票；已截止返回 400。
func (s *Service) Unvote(ctx context.Context, me, pollID idgen.ID) (*Result, error) {
	p, err := s.byID(ctx, pollID)
	if err != nil {
		return nil, err
	}
	if pollClosed(p.ClosesAt, time.Now().UTC()) {
		return nil, badRequest("投票已结束")
	}
	if err := s.db.WithContext(ctx).
		Where("poll_id = ? AND user_id = ?", int64(p.ID), int64(me)).
		Delete(&PollVote{}).Error; err != nil {
		return nil, err
	}
	return s.result(ctx, p, me)
}

// result 聚合选项票数、总投票人数与我的选择（viewer=0 时 myOptionIds 为空数组）。
func (s *Service) result(ctx context.Context, p *Poll, viewer idgen.ID) (*Result, error) {
	var options []PollOption
	if err := s.db.WithContext(ctx).Where("poll_id = ?", int64(p.ID)).
		Order("sort ASC, id ASC").Find(&options).Error; err != nil {
		return nil, err
	}
	var rows []optionCount
	if err := s.db.WithContext(ctx).Model(&PollVote{}).
		Select("option_id, COUNT(*) AS n").
		Where("poll_id = ?", int64(p.ID)).
		Group("option_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	countByOption := make(map[int64]int64, len(rows))
	for i := range rows {
		countByOption[rows[i].OptionID] = rows[i].N
	}
	var total int64
	if err := s.db.WithContext(ctx).Model(&PollVote{}).
		Where("poll_id = ?", int64(p.ID)).
		Distinct("user_id").Count(&total).Error; err != nil {
		return nil, err
	}
	myOptionIDs := make([]string, 0)
	if viewer != 0 {
		var ids []int64
		if err := s.db.WithContext(ctx).Model(&PollVote{}).
			Where("poll_id = ? AND user_id = ?", int64(p.ID), int64(viewer)).
			Order("option_id ASC").Pluck("option_id", &ids).Error; err != nil {
			return nil, err
		}
		myOptionIDs = make([]string, len(ids))
		for i, id := range ids {
			myOptionIDs[i] = idgen.ID(id).String()
		}
	}
	items := make([]OptionResult, len(options))
	for i := range options {
		items[i] = OptionResult{
			ID:    options[i].ID.String(),
			Text:  options[i].Text,
			Count: countByOption[int64(options[i].ID)],
		}
	}
	return &Result{
		ID:          p.ID.String(),
		TopicID:     p.TopicID.String(),
		Question:    p.Question,
		Multiple:    p.Multiple,
		Closed:      pollClosed(p.ClosesAt, time.Now().UTC()),
		ClosesAt:    formatClosesAt(p.ClosesAt),
		Options:     items,
		TotalVoters: total,
		MyOptionIDs: myOptionIDs,
	}, nil
}
