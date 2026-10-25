// Package models provides data models for authentication system
package models

import (
	"time"

	"github.com/google/uuid"
)

// RefreshToken represents a refresh token stored in database
type RefreshToken struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key"`
	UserID    string    `gorm:"index;not null"`
	Token     string    `gorm:"uniqueIndex;size:512;not null"`
	ExpiresAt time.Time `gorm:"index;not null"`
	IsRevoked bool      `gorm:"default:false"`
	CreatedAt time.Time
}

// TableName specifies table name
func (RefreshToken) TableName() string {
	return "biz_refresh_tokens"
}

// TokenPair represents JWT access and refresh token pair
type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

// UserSession represents active user session metadata
type UserSession struct {
	ID         uuid.UUID
	UserID     string
	DeviceInfo string
	IPAddress  string
	UserAgent  string
	ExpiresAt  time.Time
	CreatedAt  time.Time
}

// TableName specifies table name
func (UserSession) TableName() string {
	return "biz_user_sessions"
}
