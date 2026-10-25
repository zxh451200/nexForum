package trust

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/internal/modules/reply"
	"nexforum--git/internal/modules/topic"
	"nexforum--git/pkg/idgen"
)

func badReq(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// userExists 校验目标用户存在于当前租户。
func (s *Service) userExists(ctx context.Context, uid idgen.ID) (bool, error) {
	var n int64
	err := s.db.WithContext(ctx).Table("sys_user").
		Where("id = ? AND deleted_at IS NULL", int64(uid)).Count(&n).Error
	return n > 0, err
}

func (s *Service) counts(ctx context.Context, uid idgen.ID) (topics, replies int64, err error) {
	if err = s.db.WithContext(ctx).Model(&topic.Topic{}).
		Where("author_id = ? AND status <> ?", int64(uid), "deleted").
		Count(&topics).Error; err != nil {
		return 0, 0, err
	}
	if err = s.db.WithContext(ctx).Model(&reply.Reply{}).
		Where("author_id = ? AND status <> ?", int64(uid), "deleted").
		Count(&replies).Error; err != nil {
		return 0, 0, err
	}
	return topics, replies, nil
}

func (s *Service) find(ctx context.Context, uid idgen.ID) (*Current, error) {
	var row Current
	err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func toLevelView(uid idgen.ID, level int, topics, replies int64) LevelView {
	next, topicsTo, repliesTo := nextHint(level, topics, replies)
	return LevelView{
		UserID: int64(uid), Level: level,
		TopicsCount: topics, RepliesCount: replies,
		NextLevel: next, TopicsToNext: topicsTo, RepliesToNext: repliesTo,
	}
}

// Get 返回用户的信任等级（无记录时按 1 级 + 实时计数）。
func (s *Service) Get(ctx context.Context, uid idgen.ID) (*LevelView, error) {
	ok, err := s.userExists(ctx, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, response.NotFound("error.not_found")
	}
	topics, replies, err := s.counts(ctx, uid)
	if err != nil {
		return nil, err
	}
	level := 1
	if row, err := s.find(ctx, uid); err != nil {
		return nil, err
	} else if row != nil {
		level = row.Level
	}
	v := toLevelView(uid, level, topics, replies)
	return &v, nil
}

// Recompute 按当前活动量自动升级（只升不降），并记录历史。
func (s *Service) Recompute(ctx context.Context, uid, actor idgen.ID, super bool) (*LevelView, error) {
	if !super && actor != uid {
		return nil, response.Forbidden("error.forbidden").WithMsg("只能重算自己的信任等级")
	}
	ok, err := s.userExists(ctx, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, response.NotFound("error.not_found")
	}
	topics, replies, err := s.counts(ctx, uid)
	if err != nil {
		return nil, err
	}
	auto := ComputeLevel(topics, replies)
	row, err := s.find(ctx, uid)
	if err != nil {
		return nil, err
	}
	from := 1
	if row != nil {
		from = row.Level
	}
	to := from
	if auto > to {
		to = auto
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if row == nil {
			nr := Current{UserID: uid, Level: to, TopicsCount: topics, RepliesCount: replies}
			if err := tx.Create(&nr).Error; err != nil {
				return err
			}
		} else if err := tx.Model(&Current{}).Where("id = ?", int64(row.ID)).
			Updates(map[string]any{"level": to, "topics_count": topics, "replies_count": replies}).Error; err != nil {
			return err
		}
		if to != from {
			h := History{UserID: uid, FromLevel: from, ToLevel: to, Reason: "auto", ActorID: 0}
			return tx.Create(&h).Error
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	v := toLevelView(uid, to, topics, replies)
	return &v, nil
}

// SetLevel 人工设定等级（1~4），记录操作者与理由。
func (s *Service) SetLevel(ctx context.Context, uid idgen.ID, level int, reason string, actor idgen.ID) (*LevelView, error) {
	if level < 1 || level > MaxLevel {
		return nil, badReq("等级必须在 1 到 4 之间")
	}
	ok, err := s.userExists(ctx, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, response.NotFound("error.not_found")
	}
	topics, replies, err := s.counts(ctx, uid)
	if err != nil {
		return nil, err
	}
	row, err := s.find(ctx, uid)
	if err != nil {
		return nil, err
	}
	from := 1
	if row != nil {
		from = row.Level
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if row == nil {
			nr := Current{UserID: uid, Level: level, TopicsCount: topics, RepliesCount: replies}
			if err := tx.Create(&nr).Error; err != nil {
				return err
			}
		} else if err := tx.Model(&Current{}).Where("id = ?", int64(row.ID)).
			Updates(map[string]any{"level": level, "topics_count": topics, "replies_count": replies}).Error; err != nil {
			return err
		}
		if level != from {
			h := History{UserID: uid, FromLevel: from, ToLevel: level, Reason: reason, ActorID: actor}
			return tx.Create(&h).Error
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	v := toLevelView(uid, level, topics, replies)
	return &v, nil
}

// History 返回最近的等级变更记录。
func (s *Service) History(ctx context.Context, uid idgen.ID, limit int) ([]HistoryView, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var rows []History
	if err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).
		Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]HistoryView, len(rows))
	for i := range rows {
		out[i] = HistoryView{
			FromLevel: rows[i].FromLevel, ToLevel: rows[i].ToLevel,
			Reason: rows[i].Reason, ActorID: int64(rows[i].ActorID),
			CreatedAt: rows[i].CreatedAt,
		}
	}
	return out, nil
}
