package application

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/password"
	"github.com/domye/campus/pkg/strutil"
	"gorm.io/gorm"
)

// ---------- 用户查询 ----------

// GetUserByID returns the user view object for the given user ID.
func (s *Service) GetUserByID(ctx context.Context, userID string) (*domain.UserVO, error) {
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toUserVO(user), nil
}

// ---------- 用户资料 ----------

// UpdateProfile updates the current user's profile (QQ number, username).
func (s *Service) UpdateProfile(ctx context.Context, userID string, req *domain.UpdateProfileRequest) (*domain.UserVO, error) {
	uid, err := strconv.Atoi(userID)
	if err != nil {
		return nil, apperror.NewAppError(apperror.ErrCodeBadRequest, "用户ID无效")
	}

	// 合并 QQ 号与用户名为一次 UPDATE，减少写表次数；用户名未变更时不写入
	updates := make(map[string]any, 2)
	updates["qq_number"] = strutil.StringPtr(req.QQNumber)
	userName := strings.TrimSpace(req.Username)
	if userName != "" {
		updates["username"] = userName
	}
	if err := s.userRepo.UpdateUserProfile(ctx, uid, updates); err != nil {
		if isDuplicateKeyError(err) {
			return nil, apperror.NewAppError(apperror.ErrCodeBadRequest, "用户名已存在")
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "更新资料失败", err)
	}

	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "读取用户失败", err)
	}
	return toUserVO(user), nil
}

// ---------- 密码管理 ----------

// updatePasswordAndRevoke 哈希新密码、更新并撤销该用户旧会话。
// errMsg 用于区分调用场景（改密/重置）的错误提示。
func (s *Service) updatePasswordAndRevoke(ctx context.Context, userID int, newPassword, errMsg string) error {
	hashedPassword, err := password.HashPassword(newPassword)
	if err != nil {
		return apperror.WrapAppError(apperror.ErrCodeInternal, "密码处理失败", err)
	}
	if err := s.userRepo.UpdateUserPassword(ctx, userID, hashedPassword); err != nil {
		return apperror.WrapAppError(apperror.ErrCodeDBError, errMsg, err)
	}
	s.revokeUserSessionsAfterPasswordChange(ctx, userID)
	return nil
}

// ChangePassword changes the user's password (old password required unless first time for WeChat users).
func (s *Service) ChangePassword(ctx context.Context, userID string, req *domain.ChangePasswordRequest) error {
	uid, err := strconv.Atoi(userID)
	if err != nil {
		return apperror.NewAppError(apperror.ErrCodeInvalidUserID, "用户ID无效")
	}

	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperror.NewAppError(apperror.ErrCodeNotFound, "用户不存在")
		}
		return apperror.WrapAppError(apperror.ErrCodeDBError, "读取用户失败", err)
	}

	if user.Password != nil {
		if req.OldPassword == "" {
			return apperror.NewAppError(apperror.ErrCodeMissingParam, "请输入旧密码")
		}
		if !password.CheckPassword(req.OldPassword, *user.Password) {
			return apperror.NewAppError(apperror.ErrCodeInvalidParam, "旧密码错误")
		}
	}

	if err := s.updatePasswordAndRevoke(ctx, uid, req.NewPassword, "更新密码失败"); err != nil {
		return err
	}
	return nil
}

// ForgotPasswordReset resets the password after verifying the email code.
func (s *Service) ForgotPasswordReset(ctx context.Context, req *domain.ForgotPasswordResetRequest) error {
	if err := s.mailSvc.VerifyEmailCode(ctx, req.Email, req.VerifyCode); err != nil {
		switch {
		case errors.Is(err, mail.ErrVerificationCodeInvalid):
			return apperror.NewAppError(apperror.ErrCodeVerifyCodeInvalid, err.Error())
		case errors.Is(err, mail.ErrVerificationCodeExpired):
			return apperror.NewAppError(apperror.ErrCodeVerifyCodeExpired, err.Error())
		default:
			return apperror.WrapAppError(apperror.ErrCodeInternal, "验证码验证失败", err)
		}
	}

	user, err := s.userRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperror.NewAppError(apperror.ErrCodeNotFound, "该邮箱未注册")
		}
		return apperror.WrapAppError(apperror.ErrCodeDBError, "读取用户失败", err)
	}

	if err := s.updatePasswordAndRevoke(ctx, user.ID, req.NewPassword, "重置密码失败"); err != nil {
		return err
	}
	return nil
}
