// Package auth provides authentication and authorization services for NexForum.
package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"nexforum--git/internal/modules/users"
)

var (
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrUserNotFound        = errors.New("user not found")
	ErrUserSuspended       = errors.New("user account is suspended")
	ErrEmailNotVerified    = errors.New("email not verified")
	ErrTokenExpired        = errors.New("access token has expired")
	ErrTokenInvalid        = errors.New("invalid or malformed token")
	ErrRefreshTokenExpired = errors.New("refresh token has expired")
	ErrRefreshTokenRevoked = errors.New("refresh token has been revoked")
)

// Claims represents JWT claims structure
type Claims struct {
	UserID      string       `json:"sub"`
	TenantID    string       `json:"tenant_id"`
	Email       string       `json:"email"`
	Roles       []string     `json:"roles,omitempty"`
	Permissions []Permission `json:"permissions,omitempty"`
	jwt.RegisteredClaims
}

// Permission represents an authorization permission
type Permission string

const (
	PermissionTopicCreate Permission = "topic:create"
	PermissionTopicEdit   Permission = "topic:edit"
	PermissionTopicDelete Permission = "topic:delete"
	PermissionUserView    Permission = "user:view"
	PermissionModeration  Permission = "moderation:flag"
)

// Config holds authentication configuration
type Config struct {
	AccessSecret  string
	RefreshSecret string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
}

// AuthService handles user authentication
type AuthService struct {
	config    Config
	userRepo  users.Repository
	tokenRepo TokenRepository
}

// NewAuthService creates a new authentication service
func NewAuthService(config Config, userRepo users.Repository, tokenRepo TokenRepository) *AuthService {
	return &AuthService{
		config:    config,
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
	}
}

// Register creates a new user account
func (s *AuthService) Register(ctx context.Context, email, password, nickname string) (*users.User, error) {
	// Validate email format
	if !isValidEmail(email) {
		return nil, response.BadRequest("INVALID_EMAIL_FORMAT")
	}

	// Hash password using bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, response.InternalError("PASSWORD_HASH_FAILED")
	}

	// Create user record
	user := &users.User{
		Email:        email,
		Nickname:     nickname,
		PasswordHash: string(hashedPassword),
		Status:       "active",
	}

	// Save to database
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, handleDBError(err)
	}

	// TODO: Send verification email
	// user.EmailVerified = false

	return user, nil
}

// Login authenticates user with email and password
func (s *AuthService) Login(ctx context.Context, email, password string) (string, string, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", "", ErrInvalidCredentials
	}

	// Check if account is active
	if user.Status != "active" {
		if user.Status == "suspended" {
			return "", "", ErrUserSuspended
		}
		return "", "", ErrUserNotFound
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", "", ErrInvalidCredentials
	}

	// Generate tokens
	accessToken, refreshToken, err := s.generateTokens(user)
	if err != nil {
		return "", "", response.InternalError("TOKEN_GENERATION_FAILED")
	}

	return accessToken, refreshToken, nil
}

// Logout invalidates the refresh token
func (s *AuthService) Logout(ctx context.Context, token string) error {
	// Parse and validate token
	claims, err := s.parseRefreshToken(token)
	if err != nil {
		return ErrTokenInvalid
	}

	// Revoke refresh token from database
	if err := s.tokenRepo.Revoke(ctx, claims.UserID, token); err != nil {
		return response.InternalError("TOKEN_REVOCATION_FAILED")
	}

	return nil
}

// GenerateAccessToken creates a new access token
func (s *AuthService) GenerateAccessToken(userID, tenantID, email string, roles []string, permissions []Permission) (string, error) {
	now := time.Now()
	expiresAt := now.Add(s.config.AccessExpiry)

	claims := Claims{
		UserID:      userID,
		TenantID:    tenantID,
		Email:       email,
		Roles:       roles,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.AccessSecret))
}

// ValidateToken validates a JWT token and returns claims
func (s *AuthService) ValidateToken(tokenString string, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return nil, ErrTokenInvalid
	}

	if !token.Valid {
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, ErrTokenInvalid
	}

	// Check expiration
	if claims.ExpiresAt.Before(time.Now()) {
		return nil, ErrTokenExpired
	}

	return claims, nil
}

// generateTokens creates both access and refresh tokens
func (s *AuthService) generateTokens(user *users.User) (string, string, error) {
	// Get user's roles and permissions
	roles, permissions, err := s.getUserRolesAndPermissions(user.ID)
	if err != nil {
		return "", "", err
	}

	// Generate access token
	accessToken, err := s.GenerateAccessToken(
		user.ID,
		user.TenantID,
		user.Email,
		roles,
		permissions,
	)
	if err != nil {
		return "", "", err
	}

	// Generate refresh token
	refreshToken, err := s.generateRefreshToken(user)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// generateRefreshToken creates and stores a refresh token
func (s *AuthService) generateRefreshToken(user *users.User) (string, error) {
	now := time.Now()
	expiresAt := now.Add(s.config.RefreshExpiry)

	// Simple UUID-based token (could use signed JWT too)
	refreshToken := generateUUID()

	// Store in database with expiration
	err := s.tokenRepo.Create(ctx, &RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: expiresAt,
		IsRevoked: false,
		CreatedAt: now,
	})

	return refreshToken, err
}

// getUserRolesAndPermissions fetches user's roles and corresponding permissions
func (s *AuthService) getUserRolesAndPermissions(userID string) ([]string, []Permission, error) {
	// This would query biz_user_roles and biz_role_permissions tables
	// For now, return minimal set of permissions
	return []string{"user"}, []Permission{
		PermissionTopicCreate,
	}
}

// parseRefreshToken parses and validates a refresh token
func (s *AuthService) parseRefreshToken(tokenString string) (*Claims, error) {
	return s.ValidateToken(tokenString, s.config.RefreshSecret)
}

// Middleware returns a Gin middleware for authentication
func (s *AuthService) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(401, response.Error("AUTH_REQUIRED"))
			c.Abort()
			return
		}

		// Parse Bearer token
		parts := split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(401, response.Error("INVALID_TOKEN"))
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Validate token
		claims, err := s.ValidateToken(tokenString, s.config.AccessSecret)
		if err != nil {
			if err == ErrTokenExpired {
				c.JSON(401, response.Error("TOKEN_EXPIRED"))
			} else {
				c.JSON(401, response.Error("INVALID_TOKEN"))
			}
			c.Abort()
			return
		}

		// Set claims in context
		c.Set("user_id", claims.UserID)
		c.Set("tenant_id", claims.TenantID)
		c.Set("email", claims.Email)
		c.Set("roles", claims.Roles)
		c.Set("permissions", claims.Permissions)

		c.Next()
	}
}

// Helper functions
func isValidEmail(email string) bool {
	// Simple email validation, could use proper regex library
	for i, r := range email {
		if r == '@' && i > 0 && i < len(email)-1 {
			return true
		}
	}
	return false
}

func split(s, sep string) []string {
	var result []string
	var current string
	for _, r := range s {
		if string(r) == sep {
			result = append(result, current)
			current = ""
		} else {
			current += string(r)
		}
	}
	result = append(result, current)
	return result
}

func handleDBError(err error) error {
	// Map database errors to business errors
	return response.InternalError("DATABASE_ERROR")
}

func generateUUID() string {
	// Import github.com/google/uuid
	return "dummy-uuid-here"
}
