package application

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/domye/campus/pkg/logger"

	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
	"gorm.io/gorm"
)

// ---------- 邮箱绑定 ----------

// BindEmail verifies the email code and binds the email to the user.
func (s *Service) BindEmail(ctx context.Context, userID string, email, code string) error {
	if err := s.mailSvc.VerifyEmailCode(ctx, email, code); err != nil {
		return err
	}

	uid, err := strconv.Atoi(userID)
	if err != nil {
		return errors.New("用户ID无效")
	}

	normalizedEmail := strings.TrimSpace(email)
	if err := s.userRepo.UpdateUserEmail(ctx, uid, &normalizedEmail); err != nil {
		if infrastructure.IsDuplicateKeyError(err) {
			return errors.New("该邮箱已被其他账号绑定")
		}
		return fmt.Errorf("绑定邮箱失败: %w", err)
	}

	return nil
}

// ---------- 密码重置邮件 ----------

// RequestPasswordReset sends a verification code to the user's email for password reset.
// 用户不存在时静默返回
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	if s.mailSvc == nil {
		logger.SysError("mail service not initialized for password reset")
		return nil
	}
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return fmt.Errorf("查询用户失败: %w", err)
	}
	if user == nil {
		return nil
	}
	return s.mailSvc.SendVerificationCodeToEmail(ctx, email)
}
