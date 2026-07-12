package application

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/domye/campus/common"
	"github.com/domye/campus/internal/mail"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
)

// ---------- 邮箱绑定 ----------

// BindEmail verifies the email code and binds the email to the user.
func (s *Service) BindEmail(ctx context.Context, userID string, email, code string) error {
	if err := mail.VerifyEmailCode(ctx, email, code); err != nil {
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
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	if s.mailSvc == nil {
		common.SysError("mail service not initialized for password reset")
		return nil
	}
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil || user == nil {
		return nil
	}
	return s.mailSvc.SendVerificationCodeToEmail(ctx, email)
}
