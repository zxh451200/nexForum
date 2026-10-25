package userprofile

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	tn "nexforum--git/core/tenant"
	"nexforum--git/pkg/idgen"
)

// statusPublished 是主题/回复的发布状态；统计只计入已发布内容。
const statusPublished = "published"

// defaultTrustLevel 与 trust 模块一致：没有 user_trust 行时按 1 级展示。
const defaultTrustLevel = 1

// Service 是公开主页业务层。租户隔离：模型查询由 TenantModel 自动追加，
// 原生表（sys_user/topic/reply/user_trust）显式带 tenant_id。
type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// parseUserID 解析并校验路径里的用户 ID。
func parseUserID(raw string) (idgen.ID, error) {
	id, err := idgen.Parse(strings.TrimSpace(raw))
	if err != nil || id <= 0 {
		return 0, badReq("用户 ID 不正确")
	}
	return id, nil
}

func tenantID(ctx context.Context) (idgen.ID, error) {
	tid, ok := tn.From(ctx)
	if !ok {
		return 0, badReq("缺少租户上下文")
	}
	return tid, nil
}

// publicUser 是 sys_user 的公开列。这里刻意不查询 email / phone。
type publicUser struct {
	ID        int64     `gorm:"column:id"`
	Username  string    `gorm:"column:username"`
	Nickname  string    `gorm:"column:nickname"`
	Avatar    string    `gorm:"column:avatar"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// user 读取当前租户内未删除的用户；不存在按 404 处理。
func (s *Service) user(ctx context.Context, uid idgen.ID) (*publicUser, error) {
	tid, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var u publicUser
	err = s.db.WithContext(ctx).Table("sys_user").
		Select("id, username, nickname, avatar, created_at").
		Where("id = ? AND tenant_id = ? AND deleted_at IS NULL", int64(uid), int64(tid)).
		Take(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("用户不存在")
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// profile 读取扩展资料；没有记录返回 nil（主页展示空资料）。
func (s *Service) profile(ctx context.Context, uid idgen.ID) (*Profile, error) {
	var p Profile
	err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).Take(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// counts 统计已发布主题数与已发布回复数（回复所属主题也必须已发布）。
func (s *Service) counts(ctx context.Context, uid idgen.ID) (topics, replies int64, err error) {
	tid, err := tenantID(ctx)
	if err != nil {
		return 0, 0, err
	}
	if err = s.db.WithContext(ctx).Table("topic").
		Where("tenant_id = ? AND author_id = ? AND status = ?", int64(tid), int64(uid), statusPublished).
		Count(&topics).Error; err != nil {
		return 0, 0, err
	}
	err = s.db.WithContext(ctx).Table("reply AS r").
		Joins("JOIN topic AS t ON t.id = r.topic_id AND t.tenant_id = r.tenant_id AND t.status = ?", statusPublished).
		Where("r.tenant_id = ? AND r.author_id = ? AND r.status = ?", int64(tid), int64(uid), statusPublished).
		Count(&replies).Error
	return topics, replies, err
}

// trustLevel 读取 user_trust.level；无记录时按 1 级。
func (s *Service) trustLevel(ctx context.Context, uid idgen.ID) (int, error) {
	tid, err := tenantID(ctx)
	if err != nil {
		return 0, err
	}
	var row struct {
		Level int `gorm:"column:level"`
	}
	err = s.db.WithContext(ctx).Table("user_trust").Select("level").
		Where("tenant_id = ? AND user_id = ?", int64(tid), int64(uid)).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return defaultTrustLevel, nil
	}
	if err != nil {
		return 0, err
	}
	return row.Level, nil
}

// newPublicView 组装白名单字段；p 为 nil 时资料部分为空串。
func newPublicView(u *publicUser, p *Profile, topics, replies int64, level int) *PublicView {
	v := &PublicView{
		ID:           idgen.ID(u.ID),
		Username:     u.Username,
		Nickname:     u.Nickname,
		Avatar:       u.Avatar,
		JoinedAt:     u.CreatedAt,
		TopicsCount:  topics,
		RepliesCount: replies,
		TrustLevel:   level,
	}
	if p != nil {
		v.Bio = p.Bio
		v.Website = p.Website
		v.Location = p.Location
	}
	return v
}

// Public 返回公开主页；用户不存在（或已软删除）返回 404。
func (s *Service) Public(ctx context.Context, uid idgen.ID) (*PublicView, error) {
	u, err := s.user(ctx, uid)
	if err != nil {
		return nil, err
	}
	p, err := s.profile(ctx, uid)
	if err != nil {
		return nil, err
	}
	topics, replies, err := s.counts(ctx, uid)
	if err != nil {
		return nil, err
	}
	level, err := s.trustLevel(ctx, uid)
	if err != nil {
		return nil, err
	}
	return newPublicView(u, p, topics, replies, level), nil
}

// UpdateMine 校验后 upsert 自己的资料，返回与公开主页一致的结构。
// 并发首次写入由唯一索引 (tenant_id, user_id) + ON CONFLICT 保证幂等。
func (s *Service) UpdateMine(ctx context.Context, uid idgen.ID, f UpdateForm) (*PublicView, error) {
	f, err := normalizeUpdate(f)
	if err != nil {
		return nil, err
	}
	row := Profile{UserID: uid, Bio: f.Bio, Website: f.Website, Location: f.Location}
	if err := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"bio", "website", "location", "updated_at"}),
	}).Create(&row).Error; err != nil {
		return nil, err
	}
	return s.Public(ctx, uid)
}
