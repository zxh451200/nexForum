// Package tags provides tag management
package tags

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"nexforum--git/pkg/database"
)

type Tag struct {
	database.TenantModel
	ID          string         `gorm:"type:uuid;primary_key"`
	Name        TranslationMap `gorm:"type:jsonb;not null"`
	Slug        string         `gorm:"size:100;uniqueIndex:uk_tenant_slug"`
	Description TranslationMap `gorm:"type:jsonb"`
	TopicCount  int            `gorm:"default:0"`
}

type CreateTagInput struct {
	Name        TranslationMap
	Description TranslationMap
}

func normalizeName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "-")
	return name
}

func (s *Service) Create(ctx context.Context, input *CreateTagInput) (*Tag, error) {
	tag := &Tag{
		Name:        input.Name,
		Slug:        normalizeName(input.Name["en"]),
		Description: input.Description,
	}

	return tag, s.db.Create(tag).Error
}

func (s *Service) List(ctx context.Context) ([]*Tag, error) {
	var tags []*Tag
	return tags, s.db.Find(&tags).Error
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}
