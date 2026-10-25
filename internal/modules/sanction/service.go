package sanction

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	tn "nexforum--git/core/tenant"
	"nexforum--git/pkg/idgen"
)

const (
	// sys_user.status 取值：1 = 正常，0 = 停用（框架登录与令牌校验都会拒绝）。
	statusOn  = "1"
	statusOff = "0"

	// listLimit 是单次列表返回上限，避免一次拉取过多历史记录。
	listLimit = 500
)

// Service 是警告 / 处置业务层。biz_* 模型由 TenantModel 自动追加租户条件；
// sys_user 上的读写显式带 tenant_id。
type Service struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewService(db *gorm.DB, log *zap.Logger) *Service { return &Service{db: db, log: log} }

func tenantID(ctx context.Context) (idgen.ID, error) {
	tid, ok := tn.From(ctx)
	if !ok {
		return 0, badReq("缺少租户上下文")
	}
	return tid, nil
}

// ensureUser 校验目标用户存在于当前租户且未软删除。
func (s *Service) ensureUser(ctx context.Context, uid idgen.ID) error {
	tid, err := tenantID(ctx)
	if err != nil {
		return err
	}
	var n int64
	err = s.db.WithContext(ctx).Table("sys_user").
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

// setUserStatus 更新目标账号状态；调用方保证 uid 属于当前租户。
func (s *Service) setUserStatus(tx *gorm.DB, ctx context.Context, uid idgen.ID, status string) error {
	tid, err := tenantID(ctx)
	if err != nil {
		return err
	}
	return tx.WithContext(ctx).Table("sys_user").
		Where("id = ? AND tenant_id = ? AND deleted_at IS NULL", int64(uid), int64(tid)).
		Update("status", status).Error
}

func warningView(m *Warning) WarningView {
	return WarningView{
		ID: m.ID, UserID: m.UserID, ActorID: m.ActorID, Reason: m.Reason, CreatedAt: m.CreatedAt,
	}
}

func sanctionView(m *Sanction, now time.Time) SanctionView {
	return SanctionView{
		ID: m.ID, UserID: m.UserID, ActorID: m.ActorID, Kind: m.Kind, Reason: m.Reason,
		ExpiresAt: m.ExpiresAt, RevokedAt: m.RevokedAt,
		Active:    isActive(m.RevokedAt, m.ExpiresAt, now),
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
}

// ListWarnings 返回用户的警告记录（新的在前）。
func (s *Service) ListWarnings(ctx context.Context, uid idgen.ID) ([]WarningView, error) {
	if err := s.ensureUser(ctx, uid); err != nil {
		return nil, err
	}
	var rows []Warning
	err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).
		Order("id DESC").Limit(listLimit).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]WarningView, len(rows))
	for i := range rows {
		out[i] = warningView(&rows[i])
	}
	return out, nil
}

// AddWarning 记录一条警告。操作者不能对自己发警告，目标必须存在。
func (s *Service) AddWarning(ctx context.Context, actor, target idgen.ID, f CreateWarningForm) (*WarningView, error) {
	if actor == target {
		return nil, badReq("不能对自己操作")
	}
	reason, err := normalizeReason(f.Reason)
	if err != nil {
		return nil, err
	}
	if err := s.ensureUser(ctx, target); err != nil {
		return nil, err
	}
	m := Warning{UserID: target, ActorID: actor, Reason: reason}
	if err := s.db.WithContext(ctx).Create(&m).Error; err != nil {
		return nil, err
	}
	v := warningView(&m)
	return &v, nil
}

// ListSanctions 返回用户的处置记录（新的在前），active 实时计算。
func (s *Service) ListSanctions(ctx context.Context, uid idgen.ID) ([]SanctionView, error) {
	if err := s.ensureUser(ctx, uid); err != nil {
		return nil, err
	}
	var rows []Sanction
	err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).
		Order("id DESC").Limit(listLimit).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	out := make([]SanctionView, len(rows))
	for i := range rows {
		out[i] = sanctionView(&rows[i], now)
	}
	return out, nil
}

// AddSanction 写入处置记录，并把账号状态置为停用（框架登录会拒绝）。
// 不能对自己操作；ban 不能带到期时间；suspend 可永久或到期自动恢复。
func (s *Service) AddSanction(ctx context.Context, actor, target idgen.ID, f CreateSanctionForm) (*SanctionView, error) {
	if actor == target {
		return nil, badReq("不能对自己操作")
	}
	kind, reason, expiresAt, err := normalizeSanctionInput(f, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	if err := s.ensureUser(ctx, target); err != nil {
		return nil, err
	}
	m := Sanction{UserID: target, ActorID: actor, Kind: kind, Reason: reason, ExpiresAt: expiresAt}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&m).Error; err != nil {
			return err
		}
		return s.setUserStatus(tx, ctx, target, statusOff)
	})
	if err != nil {
		return nil, err
	}
	v := sanctionView(&m, time.Now().UTC())
	return &v, nil
}

// getSanction 按用户 + 记录 ID 读取处置行。
func (s *Service) getSanction(ctx context.Context, target, sid idgen.ID) (*Sanction, error) {
	var m Sanction
	err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", int64(sid), int64(target)).Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("处置记录不存在")
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// RevokeSanction 撤销处置：置 revoked_at；若该用户已没有其他生效中的处置，
// 把账号状态恢复为正常（软恢复）。
func (s *Service) RevokeSanction(ctx context.Context, target, sid idgen.ID) (*SanctionView, error) {
	if err := s.ensureUser(ctx, target); err != nil {
		return nil, err
	}
	m, err := s.getSanction(ctx, target, sid)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if m.RevokedAt == nil {
			if err := tx.Model(&Sanction{}).Where("id = ?", int64(sid)).
				Update("revoked_at", now).Error; err != nil {
				return err
			}
		}
		var others int64
		if err := tx.Model(&Sanction{}).
			Where("user_id = ? AND id <> ? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > ?)",
				int64(target), int64(sid), now).
			Count(&others).Error; err != nil {
			return err
		}
		if others == 0 {
			return s.setUserStatus(tx, ctx, target, statusOn)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	updated, err := s.getSanction(ctx, target, sid)
	if err != nil {
		return nil, err
	}
	v := sanctionView(updated, now)
	return &v, nil
}

// RestoreExpired 是平台级后台任务：找出已到期且未撤销的禁言，若对应用户没有其他
// 生效中的处置，则把 sys_user.status 恢复为 '1'。返回恢复的账号数。
// 跨租户扫描使用 tenant.Skip，但每条状态更新都显式带 tenant_id。
func (s *Service) RestoreExpired(ctx context.Context) (int, error) {
	if s.db == nil {
		return 0, errors.New("sanction: database is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	qctx := tn.Skip(ctx)
	now := time.Now().UTC()

	var rows []struct {
		TenantID int64 `gorm:"column:tenant_id"`
		UserID   int64 `gorm:"column:user_id"`
	}
	if err := s.db.WithContext(qctx).Table("biz_user_sanction").
		Select("DISTINCT tenant_id, user_id").
		Where("kind = ? AND revoked_at IS NULL AND expires_at IS NOT NULL AND expires_at <= ?", KindSuspend, now).
		Scan(&rows).Error; err != nil {
		return 0, err
	}

	restored := 0
	for _, r := range rows {
		var active int64
		if err := s.db.WithContext(qctx).Table("biz_user_sanction").
			Where("tenant_id = ? AND user_id = ? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > ?)",
				r.TenantID, r.UserID, now).
			Count(&active).Error; err != nil {
			return restored, err
		}
		if active > 0 {
			continue
		}
		res := s.db.WithContext(qctx).Table("sys_user").
			Where("tenant_id = ? AND id = ? AND deleted_at IS NULL AND status = ?", r.TenantID, r.UserID, statusOff).
			Update("status", statusOn)
		if res.Error != nil {
			return restored, res.Error
		}
		if res.RowsAffected > 0 {
			restored++
		}
	}
	return restored, nil
}
