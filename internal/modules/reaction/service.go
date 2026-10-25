package reaction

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
	// TargetTopic / TargetReply 是当前允许的点赞目标类型。
	TargetTopic = "topic"
	TargetReply = "reply"

	// 互动类型：与文档一致（👍 😮 🎉 💡 ❤️）；同一用户对同一目标只能保留一种。
	KindLike      = "like"
	KindWow       = "wow"
	KindCelebrate = "celebrate"
	KindIdea      = "idea"
	KindLove      = "love"

	statusPublished = "published"
)

// allowedKinds 用于保证汇总结果里始终出现已知 kind（没有记录时也是 0）。
var allowedKinds = []string{KindLike, KindWow, KindCelebrate, KindIdea, KindLove}

var kindSet = map[string]struct{}{
	KindLike: {}, KindWow: {}, KindCelebrate: {}, KindIdea: {}, KindLove: {},
}

func badRequest(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func notFound(msg string) error { return response.NotFound("error.not_found").WithMsg(msg) }

// normalizeTargetType 归一化目标类型：去空格、转小写。
func normalizeTargetType(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func validTargetType(t string) bool {
	return t == TargetTopic || t == TargetReply
}

// normalizeKind 归一化 kind：空值按默认 like 处理。
func normalizeKind(raw string) string {
	k := strings.ToLower(strings.TrimSpace(raw))
	if k == "" {
		return KindLike
	}
	return k
}

func validKind(k string) bool {
	_, ok := kindSet[k]
	return ok
}

// parseTarget 校验并解析 targetType/targetId，统一返回小写类型与雪花 ID。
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

// parseKind 校验 kind，空值走默认 like。
func parseKind(raw string) (string, error) {
	k := normalizeKind(raw)
	if !validKind(k) {
		return "", badRequest("点赞类型不正确")
	}
	return k, nil
}

// kindCount 是 GROUP BY kind 的聚合行。
type kindCount struct {
	Kind string `gorm:"column:kind"`
	N    int64  `gorm:"column:n"`
}

// aggregate 把分组结果汇总成总数 + 各 kind 计数；未知 kind 不计入，已知 kind 补 0。
func aggregate(rows []kindCount) (int64, map[string]int64) {
	kinds := make(map[string]int64, len(allowedKinds))
	for _, k := range allowedKinds {
		kinds[k] = 0
	}
	var total int64
	for _, row := range rows {
		if row.N <= 0 {
			continue
		}
		k := normalizeKind(row.Kind)
		if !validKind(k) {
			continue
		}
		kinds[k] += row.N
		total += row.N
	}
	return total, kinds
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

// counts 统计目标下各 kind 的数量；tenant 条件由 GORM 自动追加。
func (s *Service) counts(ctx context.Context, targetType string, targetID idgen.ID) (int64, map[string]int64, error) {
	var rows []kindCount
	err := s.db.WithContext(ctx).Model(&Reaction{}).
		Select("kind, COUNT(*) AS n").
		Where("target_type = ? AND target_id = ?", targetType, int64(targetID)).
		Group("kind").Scan(&rows).Error
	if err != nil {
		return 0, nil, err
	}
	total, kinds := aggregate(rows)
	return total, kinds, nil
}

// myKinds 返回当前用户在该目标上保留的 kind（正常最多一个）。
func (s *Service) myKinds(ctx context.Context, me idgen.ID, targetType string, targetID idgen.ID) ([]string, error) {
	var rows []string
	err := s.db.WithContext(ctx).Model(&Reaction{}).
		Where("user_id = ? AND target_type = ? AND target_id = ?", int64(me), targetType, int64(targetID)).
		Pluck("kind", &rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, k := range rows {
		k = normalizeKind(k)
		if validKind(k) {
			out = append(out, k)
		}
	}
	return out, nil
}

// Add 幂等点赞：唯一冲突由数据库忽略，重复调用仍返回成功。
func (s *Service) Add(ctx context.Context, me idgen.ID, f ToggleForm) (*ToggleResult, error) {
	tt, tid, err := parseTarget(f.TargetType, f.TargetID)
	if err != nil {
		return nil, err
	}
	kind, err := parseKind(f.Kind)
	if err != nil {
		return nil, err
	}
	if err := s.ensureTarget(ctx, tt, tid); err != nil {
		return nil, err
	}
	r := Reaction{UserID: me, TargetType: tt, TargetID: tid, Kind: kind}
	// 文档要求“同一用户对同一主题只能有一种 reaction”：切换前清掉其它 kind。
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND target_type = ? AND target_id = ? AND kind <> ?",
			int64(me), tt, int64(tid), kind).Delete(&Reaction{}).Error; err != nil {
			return err
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&r).Error
	}); err != nil {
		return nil, err
	}
	count, _, err := s.counts(ctx, tt, tid)
	if err != nil {
		return nil, err
	}
	return &ToggleResult{Active: true, Count: count}, nil
}

// Remove 幂等取消点赞：记录不存在时也返回成功。
func (s *Service) Remove(ctx context.Context, me idgen.ID, rawType, rawID, rawKind string) (*ToggleResult, error) {
	tt, tid, err := parseTarget(rawType, rawID)
	if err != nil {
		return nil, err
	}
	kind, err := parseKind(rawKind)
	if err != nil {
		return nil, err
	}
	if err := s.ensureTarget(ctx, tt, tid); err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND target_type = ? AND target_id = ? AND kind = ?",
			int64(me), tt, int64(tid), kind).
		Delete(&Reaction{}).Error; err != nil {
		return nil, err
	}
	count, _, err := s.counts(ctx, tt, tid)
	if err != nil {
		return nil, err
	}
	return &ToggleResult{Active: false, Count: count}, nil
}

// Summary 返回登录态汇总（含当前用户是否点过）。
func (s *Service) Summary(ctx context.Context, me idgen.ID, rawType, rawID string) (*MySummary, error) {
	tt, tid, err := parseTarget(rawType, rawID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureTarget(ctx, tt, tid); err != nil {
		return nil, err
	}
	count, kinds, err := s.counts(ctx, tt, tid)
	if err != nil {
		return nil, err
	}
	myKinds, err := s.myKinds(ctx, me, tt, tid)
	if err != nil {
		return nil, err
	}
	mine := false
	for _, k := range myKinds {
		if k == KindLike {
			mine = true
			break
		}
	}
	return &MySummary{Count: count, Mine: mine, Kinds: kinds, MyKinds: myKinds}, nil
}

// PublicSummary 返回游客可见的汇总（不含 mine）。
func (s *Service) PublicSummary(ctx context.Context, rawType, rawID string) (*PublicSummary, error) {
	tt, tid, err := parseTarget(rawType, rawID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureTarget(ctx, tt, tid); err != nil {
		return nil, err
	}
	count, kinds, err := s.counts(ctx, tt, tid)
	if err != nil {
		return nil, err
	}
	return &PublicSummary{Count: count, Kinds: kinds}, nil
}
