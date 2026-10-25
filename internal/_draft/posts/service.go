// Package posts provides post/reply management functionality
package posts

import (
	"context"
	"time"

	"nexforum--git/internal/modules/topics"
)

type Post struct {
	ID        string         `gorm:"type:uuid;primary_key"`
	TenantID  string         `gorm:"index;not null"`
	TopicID   string         `gorm:"type:uuid;not null;index"`
	AuthorID  string         `gorm:"type:uuid;not null;index"`
	ParentID  *string        `gorm:"type:uuid"`
	Content   string         `gorm:"type:text;not null"`
	ContentLang string       string        `gorm:"size:10;not null"`
	EditCount int            `gorm:"default:0"`
	Status    PostStatus     `gorm:"size:20;not null"`
}

type PostStatus string

const (
	PostPublished PostStatus = "published"
	PostDraft     PostStatus = "draft"
	PostHidden    PostStatus = "hidden"
	PostDeleted   PostStatus = "deleted"
)

type CreatePostInput struct {
	TopicID     string
	Content     string
	ContentLang string
	ParentID    *string
}

type PostService struct{}

func NewPostService() *PostService {
	return &PostService{}
}

func (s *PostService) Create(ctx context.Context, input *CreatePostInput) (*Post, error) {
	topic, err := topics.Get(ctx, input.TopicID)
	if err != nil {
		return nil, err
	}
	
	post := &Post{
		TenantID:    topic.TenantID,
		TopicID:     input.TopicID,
		AuthorID:    "current-user-id", // TODO: get from context
		Content:     input.Content,
		ContentLang: input.ContentLang,
		ParentID:    input.ParentID,
		Status:      PostPublished,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	
	return post, nil
}

func (s *PostService) List(ctx context.Context, topicID string, filter *PostListFilter) ([]*Post, error) {
	var posts []*Post
	
	query := s.db.Where("topic_id = ? AND status = ?", topicID, PostPublished)
	
	if filter != nil && filter.After != "" {
		query = query.Where("created_at > ?", filter.After)
	}
	
	query.Find(&posts)
	
	return posts, nil
}
