package digest

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nexforum--git/core/tenant"
	"nexforum--git/internal/modules/notification"
	"nexforum--git/pkg/idgen"
)

const (
	window       = 24 * time.Hour
	maxItems     = 10
	snippetRunes = 80
)

type Service struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewService(db *gorm.DB, log *zap.Logger) *Service { return &Service{db: db, log: log} }

// RunOnce 给开启摘要邮件的用户发送过去 24 小时的订阅动态；返回实际发送人数。
func (s *Service) RunOnce(ctx context.Context) (int, error) {
	if s.db == nil {
		return 0, fmt.Errorf("digest: no database")
	}
	var prefs []struct {
		TenantID idgen.ID `gorm:"column:tenant_id"`
		UserID   idgen.ID `gorm:"column:user_id"`
	}
	if err := s.db.WithContext(tenant.Skip(ctx)).Table("user_preference").
		Select("tenant_id, user_id").Where("notify_digest_email = ?", true).Find(&prefs).Error; err != nil {
		return 0, err
	}
	sent := 0
	now := time.Now().UTC()
	for _, p := range prefs {
		ok, err := s.runUser(ctx, p.TenantID, p.UserID, now)
		if err != nil {
			if s.log != nil {
				s.log.Warn("digest: user failed", zap.Int64("user_id", int64(p.UserID)), zap.Error(err))
			}
			continue
		}
		if ok {
			sent++
		}
	}
	return sent, nil
}

func (s *Service) runUser(ctx context.Context, tid, uid idgen.ID, now time.Time) (bool, error) {
	userCtx := tenant.With(ctx, tid)
	items, err := s.collect(userCtx, tid, uid, now.Add(-window))
	if err != nil || len(items) == 0 {
		return false, err
	}
	day := now.Truncate(24 * time.Hour)
	entry := Log{UserID: uid, SentOn: day, Items: len(items)}
	res := s.db.WithContext(userCtx).Clauses(clause.OnConflict{DoNothing: true}).Create(&entry)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil // 当天已发送
	}
	notification.EnqueueMail(userCtx, "digest", "社区摘要", buildBody(items), uid)
	return true, nil
}

func (s *Service) collect(ctx context.Context, tid, uid idgen.ID, cutoff time.Time) ([]item, error) {
	var subs []struct {
		TargetType string `gorm:"column:target_type"`
		TargetID   int64  `gorm:"column:target_id"`
	}
	if err := s.db.WithContext(ctx).Table("biz_subscription").
		Select("target_type, target_id").
		Where("tenant_id = ? AND user_id = ?", int64(tid), int64(uid)).Find(&subs).Error; err != nil {
		return nil, err
	}
	var topicIDs, categoryIDs []int64
	for _, sub := range subs {
		if sub.TargetType == "topic" {
			topicIDs = append(topicIDs, sub.TargetID)
		} else if sub.TargetType == "category" {
			categoryIDs = append(categoryIDs, sub.TargetID)
		}
	}
	var items []item
	if len(topicIDs) > 0 {
		var replies []item
		err := s.db.WithContext(ctx).Table("reply AS r").
			Select("t.title AS title, r.content AS snippet, r.created_at AS created_at, 'reply' AS kind").
			Joins("JOIN topic AS t ON t.id = r.topic_id AND t.tenant_id = r.tenant_id").
			Where("r.tenant_id = ? AND r.status = ? AND t.status = ? AND r.created_at >= ? AND r.topic_id IN ?", int64(tid), "published", "published", cutoff, topicIDs).
			Order("r.id DESC").Limit(maxItems).Scan(&replies).Error
		if err != nil {
			return nil, err
		}
		items = append(items, replies...)
	}
	if len(categoryIDs) > 0 && len(items) < maxItems {
		var topics []item
		err := s.db.WithContext(ctx).Table("topic").
			Select("title AS title, content AS snippet, created_at AS created_at, 'topic' AS kind").
			Where("tenant_id = ? AND status = ? AND organization_id = 0 AND created_at >= ? AND category_id IN ?", int64(tid), "published", cutoff, categoryIDs).
			Order("id DESC").Limit(maxItems - len(items)).Scan(&topics).Error
		if err != nil {
			return nil, err
		}
		items = append(items, topics...)
	}
	return items, nil
}

func buildBody(items []item) string {
	var b strings.Builder
	for _, it := range items {
		label := "新主题"
		if it.Kind == "reply" {
			label = "新回复"
		}
		snip := strings.TrimSpace(it.Snippet)
		if utf8.RuneCountInString(snip) > snippetRunes {
			snip = string([]rune(snip)[:snippetRunes]) + "…"
		}
		fmt.Fprintf(&b, "【%s】%s\n%s\n\n", label, strings.TrimSpace(it.Title), snip)
	}
	return b.String()
}
