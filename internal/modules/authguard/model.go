package authguard

import (
	"time"

	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

type TwoFA struct {
	database.TenantModel
	UserID  idgen.ID `gorm:"column:user_id;not null"`
	Secret  string   `gorm:"column:secret;size:64"`
	Enabled bool     `gorm:"column:enabled"`
}

func (TwoFA) TableName() string { return "biz_user_2fa" }

type EmailVerification struct {
	database.TenantModel
	UserID     idgen.ID   `gorm:"column:user_id;not null"`
	Email      string     `gorm:"column:email;size:255"`
	TokenHash  string     `gorm:"column:token_hash;size:64"`
	ExpiresAt  time.Time  `gorm:"column:expires_at"`
	SentAt     time.Time  `gorm:"column:sent_at"`
	VerifiedAt *time.Time `gorm:"column:verified_at"`
}

func (EmailVerification) TableName() string { return "biz_email_verification" }

type RecoveryCode struct {
	database.TenantModel
	UserID   idgen.ID   `gorm:"column:user_id;not null"`
	CodeHash string     `gorm:"column:code_hash;size:64;not null"`
	UsedAt   *time.Time `gorm:"column:used_at"`
}

func (RecoveryCode) TableName() string { return "biz_user_2fa_recovery" }
