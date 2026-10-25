package block

import (
	"context"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nexforum--git/core/database"
	"nexforum--git/core/response"
	tn "nexforum--git/core/tenant"
	"nexforum--git/pkg/idgen"
)

const mineLimit = 500

func badRequest(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func notFound(msg string) error { return response.NotFound("error.not_found").WithMsg(msg) }

// parseUserID 解析并校验路径里的用户 ID。
func parseUserID(raw string) (idgen.ID, error) {
	id, err := idgen.Parse(strings.TrimSpace(raw))
	if err != nil || id <= 0 {
		return 0, badRequest("用户 ID 不正确")
	}
	return id, nil
}

// blockedSet 把数据库列值转成查询用的集合；非正数 ID 不会进入集合。
func blockedSet(ids []int64) map[idgen.ID]bool {
	out := make(map[idgen.ID]bool, len(ids))
	for _, id := range ids {
		if id > 0 {
			out[idgen.ID(id)] = true
		}
	}
	return out
}

// BlockedIDs 返回 blockerID 屏蔽的用户集合，供其他模块（如私信）复用。
// 返回空 map 而不是 nil；blockerID 无效时直接返回空集合。
func BlockedIDs(ctx context.Context, db *gorm.DB, blockerID idgen.ID) (map[idgen.ID]bool, error) {
	if blockerID <= 0 {
		return map[idgen.ID]bool{}, nil
	}
	var ids []int64
	if err := db.WithContext(ctx).Model(&Block{}).
		Where("blocker_id = ?", int64(blockerID)).
		Pluck("blocked_id", &ids).Error; err != nil {
		return nil, err
	}
	return blockedSet(ids), nil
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

// Add 幂等屏蔽：不能屏蔽自己，目标必须是当前租户内存在的用户。
func (s *Service) Add(ctx context.Context, me, target idgen.ID) (*StatusResult, error) {
	if target == me {
		return nil, badRequest("不能屏蔽自己")
	}
	if err := s.ensureUser(ctx, target); err != nil {
		return nil, err
	}
	row := Block{BlockerID: me, BlockedID: target}
	if err := s.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&row).Error; err != nil {
		return nil, err
	}
	return &StatusResult{Blocked: true}, nil
}

// Remove 幂等取消屏蔽：记录不存在时也返回成功。
func (s *Service) Remove(ctx context.Context, me, target idgen.ID) (*StatusResult, error) {
	if err := s.db.WithContext(ctx).
		Where("blocker_id = ? AND blocked_id = ?", int64(me), int64(target)).
		Delete(&Block{}).Error; err != nil {
		return nil, err
	}
	return &StatusResult{Blocked: false}, nil
}

// Mine 返回我的屏蔽列表（按 id 倒序，最多 500）。
func (s *Service) Mine(ctx context.Context, me idgen.ID) ([]MineItem, error) {
	var rows []Block
	if err := s.db.WithContext(ctx).
		Where("blocker_id = ?", int64(me)).
		Order("id DESC").Limit(mineLimit).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]MineItem, len(rows))
	for i := range rows {
		out[i] = MineItem{UserID: rows[i].BlockedID.String(), CreatedAt: rows[i].CreatedAt}
	}
	return out, nil
}

// Status 返回我是否屏蔽了目标用户。
func (s *Service) Status(ctx context.Context, me, target idgen.ID) (*StatusResult, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&Block{}).
		Where("blocker_id = ? AND blocked_id = ?", int64(me), int64(target)).
		Count(&n).Error
	if err != nil {
		return nil, err
	}
	return &StatusResult{Blocked: n > 0}, nil
}
