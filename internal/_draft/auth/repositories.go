// Package repositories provides data access for authentication module
package repositories

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"nexforum--git/internal/modules/auth/models"
)

var ErrNotFound = errors.New("record not found")

// RefreshTokenRepository defines interface for refresh token persistence
type RefreshTokenRepository interface {
	Create(ctx, token *models.RefreshToken) error
	FindValidByUser(ctx, userID string) ([]*models.RefreshToken, error)
	Revoke(ctx, userID, token string) error
	CleanupExpired(ctx, before time.Time) (int64, error)
}

// PostgresRefreshTokenRepo implements RefreshTokenRepository for PostgreSQL
type PostgresRefreshTokenRepo struct {
	db *gorm.DB
}

// NewPostgresRefreshTokenRepo creates new PostgreSQL refresh token repository
func NewPostgresRefreshTokenRepo(db *gorm.DB) *PostgresRefreshTokenRepo {
	return &PostgresRefreshTokenRepo{db: db}
}

// Create saves a new refresh token to database
func (r *PostgresRefreshTokenRepo) Create(ctx context.Context, token *models.RefreshToken) error {
	return r.db.WithContext(ctx).Create(token).Error
}

// FindValidByUser finds all valid (not revoked, not expired) refresh tokens for user
func (r *PostgresRefreshTokenRepo) FindValidByUser(ctx context.Context, userID string) ([]*models.RefreshToken, error) {
	var tokens []*models.RefreshToken

	err := r.db.WithContext(ctx).
		Where("user_id = ? AND is_revoked = ? AND expires_at > ?", userID, false, time.Now()).
		Order("expires_at DESC").
		Find(&tokens).Error

	if err != nil {
		return nil, err
	}

	return tokens, nil
}

// Revoke marks a specific token as revoked
func (r *PostgresRefreshTokenRepo) Revoke(ctx context.Context, userID, token string) error {
	result := r.db.WithContext(ctx).
		Model(&models.RefreshToken{}).
		Where("user_id = ? AND token = ?", userID, token).
		Update("is_revoked", true)

	if result.RowsAffected == 0 {
		return ErrNotFound
	}

	return result.Error
}

// CleanupExpired removes old expired tokens
func (r *PostgresRefreshTokenRepo) CleanupExpired(ctx context.Context, before time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Where("expires_at < ? OR is_revoked = ?", before, true).
		Delete(&models.RefreshToken{})

	return result.RowsAffected, result.Error
}

// SessionRepository defines interface for session persistence
type SessionRepository interface {
	Create(ctx *Session) error
	DeleteExpired(ctx, before time.Time) (int64, error)
}

// Session represents active login session
type Session struct {
	ID         string
	UserID     string
	DeviceInfo string
	IPAddress  string
	UserAgent  string
	ExpiresAt  time.Time
	CreatedAt  time.Time
}

// PostgresSessionRepo implements SessionRepository
type PostgresSessionRepo struct {
	db *gorm.DB
}

// NewPostgresSessionRepo creates new session repository
func NewPostgresSessionRepo(db *gorm.DB) *PostgresSessionRepo {
	return &PostgresSessionRepo{db: db}
}

// Create saves new session
func (r *PostgresSessionRepo) Create(ctx *Session) error {
	return r.db.Create(ctx).Error
}

// DeleteExpired removes sessions older than specified time
func (r *PostgresSessionRepo) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Where("expires_at < ?", before).
		Delete(&Session{})

	return result.RowsAffected, result.Error
}
