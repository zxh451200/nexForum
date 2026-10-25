package subscription

import (
	"context"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nexforum--git/core/response"
	"nexforum--git/core/tenant"
	"nexforum--git/pkg/idgen"
)

const (
	// TargetTopic / TargetCategory 是当前允许的订阅目标类型。
	TargetTopic    = "topic"
	TargetCategory = "category"

	// mineLimit 限制“我的订阅”单次返回条数，避免一次拉取过多。
	mineLimit = 200
)

func badRequest(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func notFound(msg string) error { return response.NotFound("error.not_found").WithMsg(msg) }

// normalizeTargetType 归一化目标类型：去空格、转小写。
func normalizeTargetType(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func validTargetType(t string) bool {
	return t == TargetTopic || t == TargetCategory
}

// parseTarget 校验并解析 targetType/targetId；空类型不合法。
func parseTarget(rawType, rawID string) (string, idgen.ID, error) {
	tt := normalizeTargetType(rawType)
	if !validTargetType(tt) {
		return "", 0, badRequest("目标类型不正确，仅支持 topic 或 category")
	}
	id, err := idgen.Parse(rawID)
	if err != nil || id <= 0 {
		return "", 0, badRequest("目标 ID 不正确")
	}
	return tt, id, nil
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// ensureTarget 校验目标真实存在。这里使用原生表查询，必须显式带上 tenant_id：
// 不走 TenantModel 时租户插件不会自动追加条件。
func (s *Service) ensureTarget(ctx context.Context, targetType string, targetID, viewer idgen.ID, super bool) error {
	tid, _ := tenant.From(ctx)
	var err error
	switch targetType {
	case TargetTopic:
		var row struct {
			Status   string   `gorm:"column:status"`
			AuthorID idgen.ID `gorm:"column:author_id"`
		}
		err = s.db.WithContext(ctx).Table("topic").
			Select("status, author_id").
			Where("id = ? AND tenant_id = ?", int64(targetID), int64(tid)).
			Take(&row).Error
		if err == gorm.ErrRecordNotFound {
			return notFound("主题不存在")
		}
		if err != nil {
			return err
		}
		if row.Status != "published" && row.AuthorID != viewer && !super {
			return notFound("主题不存在")
		}
	case TargetCategory:
		var row struct {
			IsPublic bool `gorm:"column:is_public"`
		}
		err = s.db.WithContext(ctx).Table("category").
			Select("is_public").
			Where("id = ? AND tenant_id = ?", int64(targetID), int64(tid)).
			Take(&row).Error
		if err == gorm.ErrRecordNotFound {
			return notFound("分类不存在")
		}
		if err != nil {
			return err
		}
		if !row.IsPublic && !super {
			return notFound("分类不存在")
		}
	default:
		return badRequest("目标类型不正确，仅支持 topic 或 category")
	}
	return nil
}

// Add 幂等订阅：唯一索引冲突由数据库忽略，重复调用仍返回成功。
func (s *Service) Add(ctx context.Context, me idgen.ID, f Form, super bool) (*StatusResult, error) {
	tt, tid, err := parseTarget(f.TargetType, f.TargetID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureTarget(ctx, tt, tid, me, super); err != nil {
		return nil, err
	}
	m := Subscription{UserID: me, TargetType: tt, TargetID: tid}
	if err := s.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&m).Error; err != nil {
		return nil, err
	}
	return &StatusResult{Subscribed: true}, nil
}

// Remove 幂等取消订阅：记录不存在时也返回成功。
func (s *Service) Remove(ctx context.Context, me idgen.ID, rawType, rawID string) (*StatusResult, error) {
	tt, tid, err := parseTarget(rawType, rawID)
	if err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND target_type = ? AND target_id = ?", int64(me), tt, int64(tid)).
		Delete(&Subscription{}).Error; err != nil {
		return nil, err
	}
	return &StatusResult{Subscribed: false}, nil
}

// Status 查询当前用户是否订阅了目标；只读订阅记录，不额外校验目标是否仍存在。
func (s *Service) Status(ctx context.Context, me idgen.ID, rawType, rawID string) (*StatusResult, error) {
	tt, tid, err := parseTarget(rawType, rawID)
	if err != nil {
		return nil, err
	}
	var n int64
	if err := s.db.WithContext(ctx).Model(&Subscription{}).
		Where("user_id = ? AND target_type = ? AND target_id = ?", int64(me), tt, int64(tid)).
		Count(&n).Error; err != nil {
		return nil, err
	}
	return &StatusResult{Subscribed: n > 0}, nil
}

// Mine 返回我的订阅，按订阅 id 倒序，最多 200 条；targetType 为空表示全部。
func (s *Service) Mine(ctx context.Context, me idgen.ID, rawType string) ([]MineItem, error) {
	tt := normalizeTargetType(rawType)
	if tt != "" && !validTargetType(tt) {
		return nil, badRequest("目标类型不正确，仅支持 topic 或 category")
	}
	base := s.db.WithContext(ctx).Model(&Subscription{}).Where("user_id = ?", int64(me))
	if tt != "" {
		base = base.Where("target_type = ?", tt)
	}
	var rows []Subscription
	if err := base.Order("id DESC").Limit(mineLimit).Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []MineItem{}, nil
	}

	topicIDs := make([]int64, 0, len(rows))
	categoryIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		switch r.TargetType {
		case TargetTopic:
			topicIDs = append(topicIDs, int64(r.TargetID))
		case TargetCategory:
			categoryIDs = append(categoryIDs, int64(r.TargetID))
		}
	}
	titles, err := s.titles(ctx, topicIDs, categoryIDs)
	if err != nil {
		return nil, err
	}
	out := make([]MineItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, MineItem{
			TargetType: r.TargetType,
			TargetID:   r.TargetID,
			Title:      titles[r.TargetID],
			CreatedAt:  r.CreatedAt,
		})
	}
	return out, nil
}

// titles 批量读取主题标题与分类名称；目标已被删除时保持空标题，前端显示占位文案。
func (s *Service) titles(ctx context.Context, topicIDs, categoryIDs []int64) (map[idgen.ID]string, error) {
	tid, _ := tenant.From(ctx)
	out := make(map[idgen.ID]string, len(topicIDs)+len(categoryIDs))
	if len(topicIDs) > 0 {
		var rows []struct {
			ID    idgen.ID `gorm:"column:id"`
			Title string   `gorm:"column:title"`
		}
		if err := s.db.WithContext(ctx).Table("topic").
			Select("id, title").
			Where("tenant_id = ? AND id IN ?", int64(tid), topicIDs).
			Scan(&rows).Error; err != nil {
			return nil, err
		}
		for _, r := range rows {
			out[r.ID] = r.Title
		}
	}
	if len(categoryIDs) > 0 {
		var rows []struct {
			ID   idgen.ID `gorm:"column:id"`
			Name string   `gorm:"column:name"`
		}
		if err := s.db.WithContext(ctx).Table("category").
			Select("id, name").
			Where("tenant_id = ? AND id IN ?", int64(tid), categoryIDs).
			Scan(&rows).Error; err != nil {
			return nil, err
		}
		for _, r := range rows {
			out[r.ID] = r.Name
		}
	}
	return out, nil
}
