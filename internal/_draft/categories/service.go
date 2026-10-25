// Package categories provides category management functionality
package categories

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"nexforum--git/internal/modules/auth"
	"nexforum--git/pkg/database"
	"nexforum--git/pkg/response"
)

var ErrCategoryNotFound = errors.New("category not found")

// Category represents a forum category
type Category struct {
	database.TenantModel
	ID             string              `gorm:"type:uuid;primary_key"`
	Name           TranslationMap      `gorm:"type:jsonb"`
	Description    TranslationMap      `gorm:"type:jsonb"`
	ParentID       *string             `gorm:"type:uuid"`
	Icon           string              `gorm:"size:50"`
	Color          string              `gorm:"size:7"` // Tailwind color token
	SortOrder      int                 `gorm:"default:0"`
	PostCount      int64               `gorm:"default:0"`
	TopicCount     int64               `gorm:"default:0"`
	IsPublic       bool                `gorm:"default:true"`
	AllowAnonymous bool                `gorm:"default:false"`
	PermConfig     map[string][]string `gorm:"type:jsonb"` // read, write, moderate permissions
}

// Permission config example:
// {"read": ["public", "auth"], "write": ["auth"], "moderate": ["admin"]}

// TranslationMap maps language tags to translated strings
type TranslationMap map[string]string

// Create creates a new category
func (s *Service) Create(ctx context.Context, input *CreateCategoryInput) (*Category, error) {
	if err := s.validateInput(input); err != nil {
		return nil, err
	}

	category := &Category{
		TenantModel:    database.NewTenantModel(auth.GetTenantID(ctx)),
		ID:             uuid.New().String(),
		Name:           input.Name,
		Description:    input.Description,
		ParentID:       input.ParentID,
		Icon:           input.Icon,
		Color:          input.Color,
		SortOrder:      input.SortOrder,
		IsPublic:       input.IsPublic,
		AllowAnonymous: input.AllowAnonymous,
		PermConfig:     input.PermConfig,
	}

	if err := s.repo.Create(ctx, category); err != nil {
		return nil, handleDBError(err)
	}

	s.events.Publish("category.created", EventData{
		CategoryID: category.ID,
		TenantID:   auth.GetTenantID(ctx),
	})

	return category, nil
}

// Get retrieves a category by ID
func (s *Service) Get(ctx context.Context, id string) (*Category, error) {
	var category Category

	err := s.repo.WithContext(ctx).
		Where("id = ? AND tenant_id = ?", id, auth.GetTenantID(ctx)).
		First(&category).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCategoryNotFound
	}

	if err != nil {
		return nil, handleDBError(err)
	}

	return &category, nil
}

// List lists all categories with optional filtering
func (s *Service) List(ctx context.Context, filter *ListFilter) ([]*Category, error) {
	var categories []*Category

	query := s.repo.WithContext(ctx).
		Where("tenant_id = ? AND is_deleted = ?", auth.GetTenantID(ctx), false)

	// Apply filters
	if filter != nil {
		if filter.CategoryID != "" {
			query = query.Where("id = ?", filter.CategoryID)
		}
		if filter.IncludeDeleted {
			query = query.Unscoped()
		}
	}

	query.Find(&categories)

	return categories, nil
}

// Update updates a category
func (s *Service) Update(ctx context.Context, id string, input *UpdateCategoryInput) (*Category, error) {
	category, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	// Check permission
	if err := s.checkPermission(ctx, auth.GetUserID(ctx), "category:edit"); err != nil {
		return nil, err
	}

	// Apply updates
	input.applyTo(category)

	if err := s.repo.Save(ctx, category); err != nil {
		return nil, handleDBError(err)
	}

	s.events.Publish("category.updated", EventData{
		CategoryID: id,
		TenantID:   auth.GetTenantID(ctx),
	})

	return category, nil
}

// Delete soft deletes a category
func (s *Service) Delete(ctx context.Context, id string) error {
	category, err := s.Get(ctx, id)
	if err != nil {
		return err
	}

	// Check if has child categories or topics
	hasSubcategories, _ := s.repo.HasChildCategories(ctx, id)
	hasTopics, _ := s.repo.HasTopics(ctx, id)

	if hasSubcategories || hasTopics {
		return response.BadRequest("CATEGORY_HAS_CONTENT")
	}

	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return handleDBError(err)
	}

	s.events.Publish("category.deleted", EventData{
		CategoryID: id,
		TenantID:   auth.GetTenantID(ctx),
	})

	return nil
}

// Service implements category business logic
type Service struct {
	repo   Repository
	events EventPublisher
}

// NewService creates a new category service
func NewService(repo Repository, events EventPublisher) *Service {
	return &Service{
		repo:   repo,
		events: events,
	}
}

// Input structures
type CreateCategoryInput struct {
	Name           TranslationMap
	Description    TranslationMap
	ParentID       *string
	Icon           string
	Color          string
	SortOrder      int
	IsPublic       bool
	AllowAnonymous bool
	PermConfig     map[string][]string
}

type UpdateCategoryInput struct {
	Name           *TranslationMap
	Description    *TranslationMap
	ParentID       *string
	Icon           *string
	Color          *string
	SortOrder      *int
	IsPublic       *bool
	AllowAnonymous *bool
	PermConfig     *map[string][]string
}

type ListFilter struct {
	CategoryID     string
	IncludeDeleted bool
}

// Helper methods
func (s *Service) validateInput(input *CreateCategoryInput) error {
	if len(input.Name) == 0 {
		return response.BadRequest("TITLE_REQUIRED")
	}
	return nil
}

func (s *Service) checkPermission(ctx context.Context, userID, perm string) error {
	userPermissions := ctx.Value("permissions").([]auth.Permission)

	required := auth.Permission(perm)
	for _, userPerm := range userPermissions {
		if userPerm == required {
			return nil
		}
	}

	return response.Forbidden("PERMISSION_DENIED")
}

func handleDBError(err error) error {
	return response.InternalError("DATABASE_ERROR")
}

func (input *UpdateCategoryInput) applyTo(cat *Category) {
	if input.Name != nil {
		cat.Name = *input.Name
	}
	if input.Description != nil {
		cat.Description = *input.Description
	}
	if input.ParentID != nil {
		cat.ParentID = input.ParentID
	}
	if input.Icon != nil {
		cat.Icon = *input.Icon
	}
	if input.Color != nil {
		cat.Color = *input.Color
	}
	if input.SortOrder != nil {
		cat.SortOrder = *input.SortOrder
	}
	if input.IsPublic != nil {
		cat.IsPublic = *input.IsPublic
	}
	if input.AllowAnonymous != nil {
		cat.AllowAnonymous = *input.AllowAnonymous
	}
	if input.PermConfig != nil {
		cat.PermConfig = *input.PermConfig
	}
}
