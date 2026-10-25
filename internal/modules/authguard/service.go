package authguard

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nexforum--git/core/auth"
	"nexforum--git/core/cache"
	"nexforum--git/core/response"
	"nexforum--git/internal/modules/notification"
	"nexforum--git/pkg/idgen"
)

type Service struct {
	db    *gorm.DB
	log   *zap.Logger
	cache cache.Cache
}

func NewService(db *gorm.DB, log *zap.Logger, c cache.Cache) *Service {
	return &Service{db: db, log: log, cache: c}
}

func (s *Service) Status(ctx context.Context, uid idgen.ID) (map[string]any, error) {
	var row TwoFA
	totp := false
	if err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).Take(&row).Error; err == nil {
		totp = row.Enabled
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	verified, err := s.EmailVerified(ctx, uid)
	if err != nil {
		return nil, err
	}
	var recovery int64
	if totp {
		if recovery, err = s.RecoveryRemaining(ctx, uid); err != nil {
			return nil, err
		}
	}
	return map[string]any{"totpEnabled": totp, "emailVerified": verified, "emailRequired": requireEmailVerify(), "recoveryRemaining": recovery}, nil
}

func (s *Service) Setup(ctx context.Context, uid idgen.ID, username, password string) (map[string]any, error) {
	if err := s.checkPassword(ctx, uid, password); err != nil {
		return nil, err
	}
	var row TwoFA
	err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).Take(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	if err == nil && row.Enabled {
		return nil, response.Conflict("error.conflict").WithMsg("已启用动态验证码，请先关闭")
	}
	secret, err := newSecret()
	if err != nil {
		return nil, err
	}
	row = TwoFA{UserID: uid, Secret: secret, Enabled: false}
	if err := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"secret", "enabled", "updated_at"}),
	}).Create(&row).Error; err != nil {
		return nil, err
	}
	label := url.PathEscape("NexForum:" + username)
	uri := fmt.Sprintf("otpauth://totp/%s?secret=%s&issuer=NexForum", label, secret)
	return map[string]any{"secret": secret, "otpauthUrl": uri}, nil
}

func (s *Service) Enable(ctx context.Context, uid idgen.ID, code string) error {
	var row TwoFA
	if err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).Take(&row).Error; err != nil {
		return response.BadRequest("error.bad_request").WithMsg("请先获取动态验证码密钥")
	}
	if !verifyTOTP(row.Secret, code, time.Now().UTC()) {
		return response.BadRequest("error.bad_request").WithMsg("验证码不正确")
	}
	return s.db.WithContext(ctx).Model(&TwoFA{}).Where("user_id = ?", int64(uid)).Update("enabled", true).Error
}

func (s *Service) Disable(ctx context.Context, uid idgen.ID, code, password string) error {
	if err := s.checkPassword(ctx, uid, password); err != nil {
		return err
	}
	var row TwoFA
	if err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).Take(&row).Error; err != nil {
		return response.NotFound("error.not_found")
	}
	if row.Enabled && !verifyTOTP(row.Secret, code, time.Now().UTC()) {
		ok, err := s.consumeRecoveryCode(ctx, uid, code)
		if err != nil {
			return err
		}
		if !ok {
			return response.BadRequest("error.bad_request").WithMsg("验证码不正确")
		}
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&TwoFA{}).Where("user_id = ?", int64(uid)).
			Updates(map[string]any{"enabled": false, "secret": ""}).Error; err != nil {
			return err
		}
		return tx.Where("user_id = ?", int64(uid)).Delete(&RecoveryCode{}).Error
	})
}

// RecoveryRemaining 返回该用户尚未使用的恢复码数量。
func (s *Service) RecoveryRemaining(ctx context.Context, uid idgen.ID) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&RecoveryCode{}).
		Where("user_id = ? AND used_at IS NULL", int64(uid)).Count(&n).Error
	return n, err
}

// GenerateRecoveryCodes 校验当前动态验证码后整组替换恢复码；明文只返回这一次。
func (s *Service) GenerateRecoveryCodes(ctx context.Context, uid idgen.ID, code string) ([]string, error) {
	var row TwoFA
	if err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).Take(&row).Error; err != nil || !row.Enabled {
		return nil, response.BadRequest("error.bad_request").WithMsg("请先启用动态验证码")
	}
	if !verifyTOTP(row.Secret, code, time.Now().UTC()) {
		return nil, response.BadRequest("error.bad_request").WithMsg("验证码不正确")
	}
	codes := make([]string, 0, recoveryCodeQty)
	rows := make([]RecoveryCode, 0, recoveryCodeQty)
	for i := 0; i < recoveryCodeQty; i++ {
		c, err := newRecoveryCode()
		if err != nil {
			return nil, err
		}
		codes = append(codes, c)
		rows = append(rows, RecoveryCode{UserID: uid, CodeHash: tokenHash(normalizeRecoveryCode(c))})
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", int64(uid)).Delete(&RecoveryCode{}).Error; err != nil {
			return err
		}
		return tx.Create(&rows).Error
	})
	if err != nil {
		return nil, err
	}
	return codes, nil
}

// consumeRecoveryCode 原子消费一次性恢复码：只有当 used_at 仍为空时更新成功。
func (s *Service) consumeRecoveryCode(ctx context.Context, uid idgen.ID, code string) (bool, error) {
	normalized := normalizeRecoveryCode(code)
	if len(normalized) != recoveryCodeLen {
		return false, nil
	}
	res := s.db.WithContext(ctx).Model(&RecoveryCode{}).
		Where("user_id = ? AND code_hash = ? AND used_at IS NULL", int64(uid), tokenHash(normalized)).
		Update("used_at", time.Now().UTC())
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected == 1, nil
}

// Guard 是登录守卫：先校验 TOTP（如启用），再按需校验邮箱验证。
func (s *Service) Guard(ctx context.Context, u *auth.User, otp string) error {
	var row TwoFA
	if err := s.db.WithContext(ctx).Where("user_id = ?", int64(u.ID)).Take(&row).Error; err == nil && row.Enabled {
		if s.locked(ctx, u.ID) {
			e := response.New(423, "auth.totp_locked").WithMsg("尝试次数过多，请 15 分钟后再试")
			e.Reason = "TOTP_LOCKED"
			return e
		}
		if !verifyTOTP(row.Secret, otp, time.Now().UTC()) {
			used, cerr := s.consumeRecoveryCode(ctx, u.ID, otp)
			if cerr != nil {
				return cerr
			}
			if !used {
				s.fail(ctx, u.ID)
				e := response.Unauthorized("auth.totp_required").WithMsg("请输入动态验证码或恢复码")
				e.Reason = "TOTP_REQUIRED"
				return e
			}
		}
		s.resetFailures(ctx, u.ID)
	} else if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if requireEmailVerify() {
		ok, err := s.EmailVerified(ctx, u.ID)
		if err != nil {
			return err
		}
		if !ok {
			e := response.Unauthorized("auth.email_unverified").WithMsg("请先验证邮箱后再登录")
			e.Reason = "EMAIL_UNVERIFIED"
			return e
		}
	}
	return nil
}

// EmailVerified 无邮箱（纯 SSO 账号）视为无需验证；开启强制验证后，有邮箱但从未发起验证视为未验证。
func (s *Service) EmailVerified(ctx context.Context, uid idgen.ID) (bool, error) {
	var user struct {
		Email string `gorm:"column:email"`
	}
	if err := s.db.WithContext(ctx).Table("sys_user").Select("email").
		Where("id = ? AND deleted_at IS NULL", int64(uid)).Take(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	if strings.TrimSpace(user.Email) == "" {
		return true, nil
	}
	var ev EmailVerification
	err := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).Take(&ev).Error
	if err == gorm.ErrRecordNotFound {
		return !requireEmailVerify(), nil
	}
	if err != nil {
		return false, err
	}
	return ev.VerifiedAt != nil, nil
}

// SendVerification 生成一次性 token 并发送验证邮件（每用户保留最新 token）。
func (s *Service) SendVerification(ctx context.Context, uid idgen.ID) error {
	var user struct {
		Email string `gorm:"column:email"`
	}
	if err := s.db.WithContext(ctx).Table("sys_user").Select("email").
		Where("id = ? AND deleted_at IS NULL", int64(uid)).Take(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}
	if strings.TrimSpace(user.Email) == "" {
		return nil
	}
	// 已验证且邮箱未变：重发没有意义，不能把 verified_at 冲掉。
	var prev EmailVerification
	prevErr := s.db.WithContext(ctx).Where("user_id = ?", int64(uid)).Take(&prev).Error
	if prevErr == nil && prev.VerifiedAt != nil && strings.EqualFold(prev.Email, user.Email) {
		return nil
	}
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return err
	}
	token := hex.EncodeToString(buf)
	hash := tokenHash(token)
	now := time.Now().UTC()
	row := EmailVerification{
		UserID: uid, Email: user.Email, TokenHash: hash,
		ExpiresAt: now.Add(24 * time.Hour), SentAt: now,
	}
	// 邮箱变化才重置 verified_at；同邮箱重发必须保留已验证状态。
	cols := []string{"email", "token_hash", "expires_at", "sent_at", "updated_at"}
	if prevErr == nil && prev.Email != "" && !strings.EqualFold(prev.Email, user.Email) {
		cols = append(cols, "verified_at")
	}
	if err := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns(cols),
	}).Create(&row).Error; err != nil {
		return err
	}
	base := strings.TrimRight(os.Getenv("NEXFORUM_PUBLIC_BASE_URL"), "/")
	if base == "" {
		base = "http://localhost:3000"
	}
	link := base + "/api/v1/public/email/verify?token=" + token
	notification.EnqueueMail(ctx, "email.verify", "请验证邮箱", link, uid)
	return nil
}

func (s *Service) VerifyEmail(ctx context.Context, token string) (bool, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return false, nil
	}
	var row EmailVerification
	if err := s.db.WithContext(ctx).Where("token_hash = ?", tokenHash(token)).Take(&row).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	if row.VerifiedAt != nil {
		return true, nil
	}
	if time.Now().UTC().After(row.ExpiresAt) {
		return false, nil
	}
	now := time.Now().UTC()
	return true, s.db.WithContext(ctx).Model(&EmailVerification{}).
		Where("id = ?", int64(row.ID)).Update("verified_at", now).Error
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func requireEmailVerify() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("NEXFORUM_REQUIRE_EMAIL_VERIFY")))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

// checkPassword 对敏感操作做密码复验；纯 SSO 账号（无密码哈希）跳过。
func (s *Service) checkPassword(ctx context.Context, uid idgen.ID, password string) error {
	var u struct {
		Password string `gorm:"column:password"`
	}
	if err := s.db.WithContext(ctx).Table("sys_user").Select("password").
		Where("id = ? AND deleted_at IS NULL", int64(uid)).Take(&u).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return response.NotFound("error.not_found")
		}
		return err
	}
	if strings.TrimSpace(u.Password) == "" {
		return nil
	}
	if !auth.CheckPassword(u.Password, password) {
		return response.BadRequest("auth.password_invalid").WithMsg("密码不正确")
	}
	return nil
}

const otpFailLimit = 5

func otpFailKey(ctx context.Context, uid idgen.ID) string {
	return cache.Key(ctx, "authguard", "otp-fail", fmt.Sprint(int64(uid)))
}

func (s *Service) fail(ctx context.Context, uid idgen.ID) {
	if s.cache == nil {
		return
	}
	key := otpFailKey(ctx, uid)
	if c, ok := s.cache.(cache.Counter); ok {
		_, _, _ = c.Incr(ctx, key, 15*time.Minute)
		return
	}
	var n int64
	if raw, err := s.cache.Get(ctx, key); err == nil {
		n, _ = strconv.ParseInt(raw, 10, 64)
	}
	_ = s.cache.Set(ctx, key, strconv.FormatInt(n+1, 10), 15*time.Minute)
}

func (s *Service) locked(ctx context.Context, uid idgen.ID) bool {
	if s.cache == nil {
		return false
	}
	raw, err := s.cache.Get(ctx, otpFailKey(ctx, uid))
	if err != nil {
		return false
	}
	n, _ := strconv.ParseInt(raw, 10, 64)
	return n >= otpFailLimit
}

func (s *Service) resetFailures(ctx context.Context, uid idgen.ID) {
	if s.cache != nil {
		_ = s.cache.Del(ctx, otpFailKey(ctx, uid))
	}
}
