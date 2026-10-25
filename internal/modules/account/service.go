package account

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/internal/modules/notification"
	"nexforum--git/internal/modules/preference"
	"nexforum--git/internal/modules/reply"
	"nexforum--git/internal/modules/topic"
	"nexforum--git/pkg/idgen"
)

const (
	deletionPending = "pending"
	confirmPhrase   = "DELETE"
)

func badReq(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

// validateConfirm 要求显式确认口令，防止误触注销。
func validateConfirm(v string) error {
	if v != confirmPhrase {
		return badReq("请提交确认口令 DELETE")
	}
	return nil
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// Export 导出本人内容与偏好；超出 exportLimit 时标记 truncated。
func (s *Service) Export(ctx context.Context, uid idgen.ID) (*Export, error) {
	out := &Export{ExportedAt: time.Now().UTC(), Topics: []TopicExport{}, Replies: []ReplyExport{}}

	prefs, err := preference.NewService(s.db).Get(ctx, uid)
	if err != nil {
		return nil, err
	}
	out.Preferences = prefs

	var topics []topic.Topic
	if err := s.db.WithContext(ctx).Model(&topic.Topic{}).
		Where("author_id = ?", int64(uid)).
		Order("id DESC").Limit(exportLimit + 1).Find(&topics).Error; err != nil {
		return nil, err
	}
	if len(topics) > exportLimit {
		topics = topics[:exportLimit]
		out.Truncated = true
	}
	for _, t := range topics {
		out.Topics = append(out.Topics, TopicExport{
			ID: t.ID, Title: t.Title, Content: t.Content, Status: t.Status,
			CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
		})
	}

	var replies []reply.Reply
	if err := s.db.WithContext(ctx).Model(&reply.Reply{}).
		Where("author_id = ?", int64(uid)).
		Order("id DESC").Limit(exportLimit + 1).Find(&replies).Error; err != nil {
		return nil, err
	}
	if len(replies) > exportLimit {
		replies = replies[:exportLimit]
		out.Truncated = true
	}
	for _, r := range replies {
		out.Replies = append(out.Replies, ReplyExport{
			ID: r.ID, TopicID: r.TopicID, Content: r.Content,
			Status: r.Status, CreatedAt: r.CreatedAt,
		})
	}

	if err := s.db.WithContext(ctx).Model(&notification.Notification{}).
		Where("recipient_id = ?", int64(uid)).Count(&out.NotificationCount).Error; err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteSelf 立即删除本人业务数据（内容置为 deleted、通知与偏好物理删除），
// 并留下注销请求；账号行由管理员在框架内关闭。
func (s *Service) DeleteSelf(ctx context.Context, uid idgen.ID) (*DeleteResult, error) {
	res := &DeleteResult{}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var topicIDs []int64
		if err := tx.Model(&reply.Reply{}).Where("author_id = ?", int64(uid)).
			Pluck("topic_id", &topicIDs).Error; err != nil {
			return err
		}

		r := tx.Model(&reply.Reply{}).Where("author_id = ?", int64(uid)).
			Update("status", "deleted")
		if r.Error != nil {
			return r.Error
		}
		res.RepliesDeleted = r.RowsAffected

		t := tx.Model(&topic.Topic{}).Where("author_id = ?", int64(uid)).
			Update("status", "deleted")
		if t.Error != nil {
			return t.Error
		}
		res.TopicsDeleted = t.RowsAffected

		seen := make(map[int64]bool, len(topicIDs))
		for _, tid := range topicIDs {
			if tid == 0 || seen[tid] {
				continue
			}
			seen[tid] = true
			if err := reply.SyncTopicStats(ctx, tx, idgen.ID(tid)); err != nil {
				return err
			}
		}

		n := tx.Where("recipient_id = ?", int64(uid)).Delete(&notification.Notification{})
		if n.Error != nil {
			return n.Error
		}
		res.NotificationsDeleted = n.RowsAffected

		p := tx.Where("user_id = ?", int64(uid)).Delete(&preference.Preference{})
		if p.Error != nil {
			return p.Error
		}
		res.PreferencesDeleted = p.RowsAffected > 0

		return recordRequest(tx, ctx, uid)
	})
	if err != nil {
		return nil, err
	}
	res.AccountClosurePending = true
	return res, nil
}

func recordRequest(tx *gorm.DB, ctx context.Context, uid idgen.ID) error {
	var req DeletionRequest
	err := tx.WithContext(ctx).Where("user_id = ?", int64(uid)).Take(&req).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return tx.WithContext(ctx).Create(&DeletionRequest{UserID: uid, Status: deletionPending}).Error
	}
	if err != nil {
		return err
	}
	return tx.WithContext(ctx).Model(&DeletionRequest{}).
		Where("id = ?", int64(req.ID)).
		Updates(map[string]any{"status": deletionPending, "updated_at": time.Now().UTC()}).Error
}

// Status 返回本人的注销请求状态。
func (s *Service) Status(ctx context.Context, uid idgen.ID) (*DeletionStatus, error) {
	var req DeletionRequest
	err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).Take(&req).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &DeletionStatus{Requested: false, Status: ""}, nil
	}
	if err != nil {
		return nil, err
	}
	return &DeletionStatus{Requested: true, Status: req.Status, RequestedAt: &req.UpdatedAt}, nil
}
