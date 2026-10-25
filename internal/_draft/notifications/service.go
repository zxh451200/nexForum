// Package notifications provides notification system
package notifications

import (
	"context"

	"nexforum--git/pkg/database"
)

type Notification struct {
	database.TenantModel
	ID          string                 `gorm:"type:uuid;primary_key"`
	UserID      string                 `gorm:"type:uuid;not null;index"`
	Type        string                 `gorm:"size:50;not null"`
	ActorID     *string                `gorm:"type:uuid"`
	SubjectType string                 `gorm:"size:50"`
	SubjectID   string                 `gorm:"type:uuid"`
	Data        map[string]interface{} `gorm:"type:jsonb"`
	IsRead      bool                   `gorm:"default:false"`
	ReadAt      *time.Time
}

type NotificationType string

const (
	NotificationReply              NotificationType = "reply.created"
	NotificationMention            NotificationType = "mention.user"
	NotificationReaction           NotificationType = "reaction.added"
	NotificationApproved           NotificationType = "topic.approved"
	NotificationRejected           NotificationType = "topic.rejected"
	NotificationSystemAnnouncement NotificationType = "system.announcement"
)

type NotificationPreferences struct {
	UserID       string `gorm:"primaryKey"`
	ReplyEmail   bool   `gorm:"default:true"`
	ReplyInApp   bool   `gorm:"default:true"`
	MentionEmail bool   `gorm:"default:true"`
	MentionInApp bool   `gorm:"default:true"`
	SystemInApp  bool   `gorm:"default:true"`
	DigestDaily  bool   `gorm:"default:false"`
}

func (s *Service) Create(ctx context.Context, notif *Notification) error {
	return s.db.WithContext(ctx).Create(notif).Error
}

func (s *Service) List(ctx context.Context, userID string, filter *NotificationFilter) ([]*Notification, error) {
	var notifs []*Notification

	query := s.db.WithContext(ctx).Where("user_id = ? AND tenant_id = ?", userID, database.GetTenantID(ctx))

	if filter != nil {
		if filter.Type != "" {
			query = query.Where("type = ?", filter.Type)
		}
		if filter.UnreadOnly {
			query = query.Where("is_read = ?", false)
		}
	}

	query.Order("created_at DESC").Limit(filter.Limit).Find(&notifs)

	return notifs, nil
}

func (s *Service) MarkAsRead(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).
		Model(&Notification{}).
		Where("id = ?", id).
		Update("is_read", true).Error
}

func (s *Service) MarkAllAsRead(ctx context.Context, userID string) error {
	return s.db.WithContext(ctx).
		Where("user_id = ? AND is_read = ?", userID, false).
		Update("is_read", true).Error
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

type NotificationFilter struct {
	Type       string
	UnreadOnly bool
	Limit      int
}
