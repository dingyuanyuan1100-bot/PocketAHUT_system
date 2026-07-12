package application

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/domye/campus/common"
	"github.com/domye/campus/pkg/password"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
	"github.com/domye/campus/internal/mail"
)

// ---------- 用户查询 ----------

// GetUserByID returns the user view object for the given user ID.
func (s *Service) GetUserByID(ctx context.Context, userID string) (*UserVO, error) {
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toUserVO(user), nil
}

// ---------- 用户资料 ----------

// UpdateProfile updates the current user's profile (QQ number, username).
func (s *Service) UpdateProfile(ctx context.Context, userID string, req *UpdateProfileRequest) (*UserVO, error) {
	uid, err := strconv.Atoi(userID)
	if err != nil {
		return nil, errors.New("用户ID无效")
	}

	qqNumber := common.StringPtr(req.QQNumber)
	if err := s.userRepo.UpdateUserQQNumber(ctx, uid, qqNumber); err != nil {
		return nil, fmt.Errorf("更新QQ号失败: %w", err)
	}

	userName := strings.TrimSpace(req.Username)
	if userName != "" {
		if err := s.userRepo.UpdateUserUsername(ctx, uid, userName); err != nil {
			if infrastructure.IsDuplicateKeyError(err) {
				return nil, errors.New("用户名已存在")
			}
			return nil, fmt.Errorf("更新用户名失败: %w", err)
		}
	}

	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toUserVO(user), nil
}

// ---------- 密码管理 ----------

// ChangePassword changes the user's password (old password required unless first time for WeChat users).
func (s *Service) ChangePassword(ctx context.Context, userID string, req *ChangePasswordRequest) error {
	uid, err := strconv.Atoi(userID)
	if err != nil {
		return errors.New("用户ID无效")
	}

	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return errors.New("用户不存在")
	}

	if user.Password != nil {
		if req.OldPassword == "" {
			return errors.New("请输入旧密码")
		}
		if !password.CheckPassword(req.OldPassword, *user.Password) {
			return errors.New("旧密码错误")
		}
	}

	hashedPassword, err := password.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	if err := s.userRepo.UpdateUserPassword(ctx, uid, hashedPassword); err != nil {
		return fmt.Errorf("更新密码失败: %w", err)
	}

	s.revokeUserSessionsAfterPasswordChange(ctx, uid)
	return nil
}

// ForgotPasswordReset resets the password after verifying the email code.
func (s *Service) ForgotPasswordReset(ctx context.Context, req *ForgotPasswordResetRequest) error {
	if err := mail.VerifyEmailCode(ctx, req.Email, req.VerifyCode); err != nil {
		return err
	}

	user, err := s.userRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return errors.New("该邮箱未注册")
	}

	hashedPassword, err := password.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	if err := s.userRepo.UpdateUserPassword(ctx, user.ID, hashedPassword); err != nil {
		return fmt.Errorf("重置密码失败: %w", err)
	}

	s.revokeUserSessionsAfterPasswordChange(ctx, user.ID)
	return nil
}
