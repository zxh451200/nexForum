// Package auth provides HTTP handlers for authentication
package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"nexforum--git/pkg/database"
	"nexforum--git/pkg/response"
)

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=128"`
}

func HandleLogin(ctx *gin.Context) {
	var req LoginRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error("VALIDATION_ERROR"))
		return
	}

	// TODO: Implement actual login logic using AuthService
	c := NewAuthService(Config{
		AccessSecret:  getEnv("JWT_SECRET", "change-me"),
		RefreshSecret: getEnv("JWT_REFRESH_SECRET", "change-me-too"),
		AccessExpiry:  time.Hour,
		RefreshExpiry: 7 * 24 * time.Hour,
	}, users.NewGormRepository(database.GetDB()), tokens.NewGormTokenRepository(database.GetDB()))

	accessToken, refreshToken, err := c.Login(ctx.Request.Context(), req.Email, req.Password)
	if err != nil {
		handleAuthError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, TokenResponse{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    3600,
		RefreshToken: refreshToken,
	})
}

func handleAuthError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		ctx.JSON(http.StatusUnauthorized, response.Error("INVALID_CREDENTIALS"))
	default:
		ctx.JSON(http.StatusInternalServerError, response.Error("AUTH_FAILED"))
	}
}
