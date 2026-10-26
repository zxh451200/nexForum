package follow

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nexforum--git/core/database"
	"nexforum--git/core/response"
	tn "nexforum--git/core/tenant"
	"nexforum--git/internal/modules/category"
	"nexforum--git/internal/modules/topic"
	"nexforum--git/pkg/idgen"
)

const (
	// TargetUser / TargetTopic / TargetCategory 是当前允许的关注目标类型。
	TargetUser     = "user"
	TargetTopic    = "topic"
	TargetCategory = "category"

	statusPublished = "published"
	mineLimit       = 200
)

func badRequest(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func notFound(msg string) error { return response.NotFound("error.not_found").WithMsg(msg) }

// normalizeTargetType 归一化目标类型：去空格、转小写。
func normalizeTargetType(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func validTargetType(t string) bool {
	return t == TargetUser || t == TargetTopic || t == TargetCategory
}

// parseTarget 校验并解析 targetType/targetId。
func parseTarget(rawType, rawID string) (string, idgen.ID, error) {
	tt := normalizeTargetType(rawType)
	if !validTargetType(tt) {
		return "", 0, badRequest("目标类型不正确，仅支持 user / topic / category")
	}
	id, err := idgen.Parse(strings.TrimSpace(rawID))
	if err != nil || id <= 0 {
		return "", 0, badRequest("目标 ID 不正确")
	}
	return tt, id, nil
}

// followTitle 在目标标题缺失时回退到 ID，保证列表项始终可读。
func followTitle(title, targetID string) string {
	if t := strings.TrimSpace(title); t != "" {
		return t
	}
	return targetID
}

// targetKey 用于批量查询标题时定位目标。
type targetKey struct {
	typ string
	id  int64
}

// feedRow 是关注动态的数据库行，避免额外 join 扫描整表模型。
type feedRow struct {
	ID         int64     `gorm:"column:id"`
	Title      string    `gorm:"column:title"`
	AuthorID   int64     `gorm:"column:author_id"`
	ReplyCount int       `gorm:"column:reply_count"`
	CreatedAt  time.Time `gorm:"column:created_at"`
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// ensureUser 校验目标用户存在于当前租户。
func (s *Service) ensureUser(ctx context.Context, uid idgen.ID) error {
	tid, ok := tn.From(ctx)
	if !ok {
		return database.ErrNoTenant
	}
	var n int64
	err := s.db.WithContext(ctx).Table("sys_user").
		Where("id = ? AND tenant_id = ? AND deleted_at IS NULL", int64(uid), int64(tid)).
		Count(&n).Error
	if err != nil {
		return err
	}
	if n == 0 {
		return notFound("用户不存在")
	}
	return nil
}

// ensureTarget 校验目标存在：用户必须存在，主题必须已发布。
func (s *Service) ensureTarget(ctx context.Context, targetType string, targetID idgen.ID) error {
	switch targetType {
	case TargetUser:
		return s.ensureUser(ctx, targetID)
	case TargetTopic:
		var n int64
		if err := s.db.WithContext(ctx).Model(&topic.Topic{}).
			Where("id = ? AND status = ?", int64(targetID), statusPublished).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			return notFound("主题不存在或未发布")
		}
		return nil
	case TargetCategory:
		var n int64
		if err := s.db.WithContext(ctx).Model(&category.Category{}).
			Where("id = ? AND is_public = ?", int64(targetID), true).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			return notFound("分类不存在或未公开")
		}
		return nil
	default:
		return badRequest("目标类型不正确，仅支持 user / topic / category")
	}
}

// Add 幂等关注：唯一冲突由数据库忽略，重复调用仍返回成功。
func (s *Service) Add(ctx context.Context, me idgen.ID, f Form) (*StatusResult, error) {
	tt, tid, err := parseTarget(f.TargetType, f.TargetID)
	if err != nil {
		return nil, err
	}
	if tt == TargetUser && tid == me {
		return nil, badRequest("不能关注自己")
	}
	if err := s.ensureTarget(ctx, tt, tid); err != nil {
		return nil, err
	}
	row := Follow{FollowerID: me, TargetType: tt, TargetID: tid}
	if err := s.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&row).Error; err != nil {
		return nil, err
	}
	return &StatusResult{Following: true}, nil
}

// Remove 幂等取消关注：记录不存在时也返回成功。
func (s *Service) Remove(ctx context.Context, me idgen.ID, rawType, rawID string) (*StatusResult, error) {
	tt, tid, err := parseTarget(rawType, rawID)
	if err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).
		Where("follower_id = ? AND target_type = ? AND target_id = ?", int64(me), tt, int64(tid)).
		Delete(&Follow{}).Error; err != nil {
		return nil, err
	}
	return &StatusResult{Following: false}, nil
}

// Mine 返回我的关注（按 id 倒序，最多 200）；targetType 为空表示全部。
func (s *Service) Mine(ctx context.Context, me idgen.ID, rawType string) ([]MineItem, error) {
	tt := normalizeTargetType(rawType)
	if tt != "" && !validTargetType(tt) {
		return nil, badRequest("目标类型不正确，仅支持 user / topic / category")
	}
	q := s.db.WithContext(ctx).Model(&Follow{}).Where("follower_id = ?", int64(me))
	if tt != "" {
		q = q.Where("target_type = ?", tt)
	}
	var rows []Follow
	if err := q.Order("id DESC").Limit(mineLimit).Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []MineItem{}, nil
	}
	titles, err := s.titles(ctx, rows)
	if err != nil {
		return nil, err
	}
	out := make([]MineItem, len(rows))
	for i := range rows {
		row := &rows[i]
		key := targetKey{typ: row.TargetType, id: int64(row.TargetID)}
		out[i] = MineItem{
			TargetType: row.TargetType,
			TargetID:   row.TargetID.String(),
			Title:      followTitle(titles[key], row.TargetID.String()),
			CreatedAt:  row.CreatedAt,
		}
	}
	return out, nil
}

// titles 批量取用户名与主题标题，避免 N+1。
func (s *Service) titles(ctx context.Context, rows []Follow) (map[targetKey]string, error) {
	userIDs := make([]int64, 0, len(rows))
	topicIDs := make([]int64, 0, len(rows))
	categoryIDs := make([]int64, 0, len(rows))
	seenUser := map[int64]bool{}
	seenTopic := map[int64]bool{}
	seenCategory := map[int64]bool{}
	for i := range rows {
		id := int64(rows[i].TargetID)
		switch rows[i].TargetType {
		case TargetUser:
			if !seenUser[id] {
				seenUser[id] = true
				userIDs = append(userIDs, id)
			}
		case TargetTopic:
			if !seenTopic[id] {
				seenTopic[id] = true
				topicIDs = append(topicIDs, id)
			}
		case TargetCategory:
			if !seenCategory[id] {
				seenCategory[id] = true
				categoryIDs = append(categoryIDs, id)
			}
		}
	}
	out := make(map[targetKey]string, len(userIDs)+len(topicIDs)+len(categoryIDs))
	if len(userIDs) > 0 {
		tid, ok := tn.From(ctx)
		if !ok {
			return nil, database.ErrNoTenant
		}
		var users []struct {
			ID       int64  `gorm:"column:id"`
			Username string `gorm:"column:username"`
		}
		if err := s.db.WithContext(ctx).Table("sys_user").
			Select("id, username").
			Where("tenant_id = ? AND id IN ? AND deleted_at IS NULL", int64(tid), userIDs).
			Scan(&users).Error; err != nil {
			return nil, err
		}
		for i := range users {
			out[targetKey{typ: TargetUser, id: users[i].ID}] = users[i].Username
		}
	}
	if len(topicIDs) > 0 {
		var topics []struct {
			ID    int64  `gorm:"column:id"`
			Title string `gorm:"column:title"`
		}
		if err := s.db.WithContext(ctx).Model(&topic.Topic{}).
			Select("id, title").Where("id IN ?", topicIDs).
			Scan(&topics).Error; err != nil {
			return nil, err
		}
		for i := range topics {
			out[targetKey{typ: TargetTopic, id: topics[i].ID}] = topics[i].Title
		}
	}
	if len(categoryIDs) > 0 {
		var cats []category.Category
		if err := s.db.WithContext(ctx).Model(&category.Category{}).
			Select("id", "name").Where("id IN ?", categoryIDs).Find(&cats).Error; err != nil {
			return nil, err
		}
		for i := range cats {
			out[targetKey{typ: TargetCategory, id: int64(cats[i].ID)}] = cats[i].Name
		}
	}
	return out, nil
}

// Feed 返回被关注用户/分类下的已发布公开主题（organization_id=0 且分类 is_public）。
func (s *Service) Feed(ctx context.Context, me idgen.ID, page, pageSize int) ([]FeedItem, int64, error) {
	authorIDs := make([]int64, 0)
	if err := s.db.WithContext(ctx).Model(&Follow{}).
		Where("follower_id = ? AND target_type = ?", int64(me), TargetUser).
		Pluck("target_id", &authorIDs).Error; err != nil {
		return nil, 0, err
	}
	categoryIDs := make([]int64, 0)
	if err := s.db.WithContext(ctx).Model(&Follow{}).
		Where("follower_id = ? AND target_type = ?", int64(me), TargetCategory).
		Pluck("target_id", &categoryIDs).Error; err != nil {
		return nil, 0, err
	}
	if len(authorIDs) == 0 && len(categoryIDs) == 0 {
		return []FeedItem{}, 0, nil
	}
	tid, ok := tn.From(ctx)
	if !ok {
		return nil, 0, database.ErrNoTenant
	}
	base := s.db.WithContext(ctx).Table("topic AS t").
		Joins("JOIN category AS c ON c.id = t.category_id AND c.tenant_id = t.tenant_id").
		Where("t.tenant_id = ?", int64(tid)).
		Where("t.status = ? AND t.organization_id = 0", statusPublished).
		Where("c.is_public = ?", true)
	if len(authorIDs) > 0 && len(categoryIDs) > 0 {
		base = base.Where("(t.author_id IN ? OR t.category_id IN ?)", authorIDs, categoryIDs)
	} else if len(authorIDs) > 0 {
		base = base.Where("t.author_id IN ?", authorIDs)
	} else {
		base = base.Where("t.category_id IN ?", categoryIDs)
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []feedRow
	if err := base.
		Select("t.id AS id, t.title AS title, t.author_id AS author_id, t.reply_count AS reply_count, t.created_at AS created_at").
		Order("t.id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]FeedItem, len(rows))
	for i := range rows {
		out[i] = FeedItem{
			ID:         idgen.ID(rows[i].ID).String(),
			Title:      rows[i].Title,
			AuthorID:   idgen.ID(rows[i].AuthorID).String(),
			ReplyCount: rows[i].ReplyCount,
			CreatedAt:  rows[i].CreatedAt,
		}
	}
	return out, total, nil
}
