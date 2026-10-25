// Package users provides user management functionality
package users

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"nexforum--git/internal/modules/auth"
	"nexforum--git/pkg/database"
)

var ErrUserNotFound = errors.New("user not found")

type User struct {
	database.TenantModel
	ID            string `gorm:"type:uuid;primary_key"`
	Email         string `gorm:"not null;uniqueIndex:uk_tenant_email"`
	EmailVerified bool   `gorm:"default:false"`
	Nickname      string `gorm:"size:32;not null"`
	AvatarURL     string `gorm:"size:500"`
	Status        string `gorm:"size:20;not null;default:active"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	LastLoginAt   *time.Time
}

type UserProfile struct {
	UserID   string `gorm:"primaryKey"`
	Bio      string
	Location string         `gorm:"size:100"`
	Website  string         `gorm:"size:255"`
	Social   TranslationMap `gorm:"type:jsonb"`
	Pronouns string         `gorm:"size:20"`
}

type UserPreferences struct {
	UserID            string         `gorm:"primaryKey"`
	Locale            string         `gorm:"size:10;not null;default:en"`
	Timezone          string         `gorm:"size:50;not null;default:UTC"`
	Theme             string         `gorm:"size:20;not null;default:auto"`
	ContentLangPref   []LanguagePref `gorm:"type:jsonb"`
	TranslationEnable bool           `gorm:"default:true"`
}

type LanguagePref struct {
	lang   string
	weight float64
}

func (s *Service) Get(ctx context.Context, id string) (*User, error) {
	var user User

	err := s.repo.WithContext(ctx).
		Where("id = ? AND tenant_id = ?", id, auth.GetTenantID(ctx)).
		First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}

	return &user, err
}

func (s *Service) UpdateProfile(ctx context.Context, userID string, input *UpdateProfileInput) error {
	profile := &UserProfile{UserID: userID}

	s.db.WithContext(ctx).First(profile)

	if input.Bio != nil {
		profile.Bio = *input.Bio
	}
	if input.Location != nil {
		profile.Location = *input.Location
	}
	if input.Website != nil {
		profile.Website = *input.Website
	}
	if input.Pronouns != nil {
		profile.Pronouns = *input.Pronouns
	}

	return s.db.WithContext(ctx).Save(profile).Error
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

type UpdateProfileInput struct {
	Bio      *string
	Location *string
	Website  *string
	Pronouns *string
}
