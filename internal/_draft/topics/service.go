// Package topics provides topic management functionality
package topics

import (
	"context"
	"time"

	"gorm.io/gorm"

	"nexforum--git/internal/modules/auth"
	"nexforum--git/pkg/database"
)

// Topic represents a forum topic
type Topic struct {
	database.TenantModel
	ID             string         `gorm:"type:uuid;primary_key"`
	Title          TranslationMap `gorm:"type:jsonb;not null"`
	CategoryID     string         `gorm:"type:uuid;not null;index"`
	AuthorID       string         `gorm:"type:uuid;not null;index"`
	OrganizationID *string        `gorm:"type:uuid"`
	
	Slug           string         `gorm:"size:255;uniqueIndex"`
	Content        string         `gorm:"type:text;not null"`
	ContentLang    string         `gorm:"size:10;not null"` // BCP47 language tag
	
	ViewCount      int64          `gorm:"default:0"`
	ReplyCount     int            `gorm:"default:0"`
	LastReplyAt    *time.Time
	
	Status         TopicStatus    `gorm:"size:20;not null"`
	IsPinned       bool           `gorm:"default:false"`
	IsLocked       bool           `gorm:"default:false"`
	
	PublishedAt    *time.Time
}

type TopicStatus string

const (
	TopicDraft    TopicStatus = "draft"
	TopicPublished TopicStatus = "published"
	TopicEdited   TopicStatus = "edited"
	TopicHidden   TopicStatus = "hidden"
	TopicDeleted  TopicStatus = "deleted"
)

// Create creates a new topic
func (s *Service) Create(ctx context.Context, input *CreateTopicInput) (*Topic, error) {
	topic := &Topic{
		TenantModel:    database.NewTenantModel(auth.GetTenantID(ctx)),
		ID:             uuid.New().String(),
		Title:          input.Title,
		CategoryID:     input.CategoryID,
		AuthorID:       auth.GetUserID(ctx),
		OrganizationID: input.OrganizationID,
		Slug:           generateSlug(input.Title["en"]),
		Content:        input.Content,
		ContentLang:    input.ContentLang,
		Status:         getInitialStatus(input),
	}
	
	if err := s.repo.Create(ctx, topic); err != nil {
		return nil, handleDBError(err)
	}
	
	s.events.Publish("topic.created", EventData{
		TopicID: topic.ID,
	})
	
	return topic, nil
}

// Get retrieves a topic with full details
func (s *Service) Get(ctx context.Context, id string) (*Topic, error) {
	var topic Topic
	
	err := s.repo.WithContext(ctx).
		Joins("JOIN categories ON topics.category_id = categories.id").
		Where("topics.id = ? AND topics.tenant_id = ? AND topics.status != ?", 
			id, auth.GetTenantID(ctx), TopicDeleted).
		First(&topic).Error
	
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTopicNotFound
	}
	
	if err != nil {
		return nil, handleDBError(err)
	}
	
	return &topic, nil
}

// List lists topics with pagination and filtering
func (s *Service) List(ctx context.Context, filter *TopicFilter) ([]*Topic, error) {
	var topics []*Topic
	
	query := s.repo.WithContext(ctx).
		Where("tenant_id = ? AND status = ?", auth.GetTenantID(ctx), TopicPublished)
	
	// Apply filters
	if filter.CategoryID != "" {
		query = query.Where("category_id = ?", filter.CategoryID)
	}
	if filter.AuthorID != "" {
		query = query.Where("author_id = ?", filter.AuthorID)
	}
	if filter.TagIDs != nil && len(filter.TagIDs) > 0 {
		// Join with topic_tags table
		query = query.Joins("JOIN topic_tags ON topic_tags.topic_id = topics.id")
			.Where("tag_id IN ?", filter.TagIDs)
	}
	
	// Ordering
	switch filter.OrderBy {
	case "latest":
		query = query.Order("last_reply_at DESC NULLS FIRST")
	case "newest":
		query = query.Order("published_at DESC")
	case "pinned_first":
		query = query.Order("is_pinned DESC, published_at DESC")
	default:
		query = query.Order("published_at DESC")
	}
	
	// Pagination
	if filter.Limit > 0 && filter.Limit <= 100 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}
	
	if err := query.Find(&topics).Error; err != nil {
		return nil, handleDBError(err)
	}
	
	return topics, nil
}

// Update updates topic content
func (s *Service) Update(ctx context.Context, id string, input *UpdateTopicInput) (*Topic, error) {
	topic, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	
	// Permission check
	if !canEdit(ctx, topic) {
		return nil, response.Forbidden("PERMISSION_DENIED")
	}
	
	// Apply updates
	if input.Title != nil {
		topic.Title = *input.Title
	}
	if input.Content != nil {
		topic.Content = *input.Content
	}
	
	topic.Status = TopicEdited
	topic.UpdatedAt = time.Now()
	
	if err := s.repo.Save(ctx, topic); err != nil {
		return nil, handleDBError(err)
	}
	
	return topic, nil
}

// Service implements topic business logic
type Service struct {
	repo   Repository
	events EventPublisher
}

// NewService creates a new topic service
func NewService(repo Repository, events EventPublisher) *Service {
	return &Service{
		repo:   repo,
		events: events,
	}
}
