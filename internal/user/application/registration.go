package application

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/password"
	"github.com/domye/campus/pkg/strutil"
	userDB "github.com/domye/campus/storage/database/user"
	"gorm.io/gorm"
)

func isDuplicateKeyError(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") || strings.Contains(msg, "1062") || strings.Contains(msg, "unique constraint")
}

// verificationFailure preserves expected user-facing verification failures while
// failing closed on verification-store or other unexpected infrastructure errors.
func verificationFailure(err error, businessCode apperror.ErrorCode) *apperror.AppError {
	switch {
	case errors.Is(err, mail.ErrVerificationEmailRequired),
		errors.Is(err, mail.ErrVerificationCodeInvalid),
		errors.Is(err, mail.ErrVerificationCodeExpired):
		return apperror.NewAppError(businessCode, err.Error())
	default:
		return apperror.WrapAppError(apperror.ErrCodeInternal, "验证码验证失败", err)
	}
}

// ---------- 用户注册 ----------

// Register creates a new user after verifying the email code.
func (s *Service) Register(ctx context.Context, req *domain.RegisterRequest, ip, userAgent string) (*domain.UserVO, error) {
	if err := s.mailSvc.VerifyEmailCode(ctx, req.Email, req.VerifyCode); err != nil {
		return nil, verificationFailure(err, apperror.ErrCodeBadRequest)
	}

	hashedPassword, err := password.HashPassword(req.Password)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "密码处理失败", err)
	}

	normalizedEmail := strings.TrimSpace(req.Email)
	user := &userDB.User{
		Username: req.Username,
		Password: &hashedPassword,
		Email:    &normalizedEmail,
	}

	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		if isDuplicateKeyError(err) {
			_, emailErr := s.userRepo.GetUserByEmail(ctx, normalizedEmail)
			switch {
			case emailErr == nil:
				return nil, apperror.NewAppError(apperror.ErrCodeBadRequest, "邮箱已被注册")
			case errors.Is(emailErr, gorm.ErrRecordNotFound):
				return nil, apperror.NewAppError(apperror.ErrCodeBadRequest, "用户名已存在")
			default:
				return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "检查邮箱占用状态失败", emailErr)
			}
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "创建用户失败", err)
	}

	vo := toUserVO(user)
	shared.RecordLoginResult(s.recorder, shared.LoginParams{
		UserID:    strconv.Itoa(vo.ID),
		Username:  vo.Username,
		IP:        ip,
		UserAgent: userAgent,
		LoginType: shared.LoginTypeRegister,
	}, nil)
	return vo, nil
}

// ---------- 用户登录 ----------

// EmailLogin authenticates a user by email verification code and issues auth tokens.
func (s *Service) EmailLogin(ctx context.Context, req *domain.EmailLoginRequest, ip, userAgent string) (*domain.LoginResponse, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(req.Email))

	if err := s.mailSvc.VerifyEmailCode(ctx, normalizedEmail, req.VerifyCode); err != nil {
		shared.RecordLoginResult(s.recorder, shared.LoginParams{
			Username:   normalizedEmail,
			IP:         ip,
			UserAgent:  userAgent,
			LoginType:  shared.LoginTypeEmail,
			FailReason: "验证码错误或已过期",
		}, err)
		if errors.Is(err, mail.ErrVerificationCodeInvalid) || errors.Is(err, mail.ErrVerificationCodeExpired) {
			return nil, apperror.NewAppError(apperror.ErrCodeLoginFailed, "验证码错误或已过期")
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "验证码验证失败", err)
	}

	user, err := s.userRepo.GetUserByEmail(ctx, normalizedEmail)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "查询用户失败", err)
		}
		user = nil
	}
	if user == nil {
		appErr := apperror.NewAppError(apperror.ErrCodeLoginFailed, "该邮箱未注册")
		shared.RecordLoginResult(s.recorder, shared.LoginParams{
			Username:   normalizedEmail,
			IP:         ip,
			UserAgent:  userAgent,
			LoginType:  shared.LoginTypeEmail,
			FailReason: "邮箱未注册",
		}, appErr)
		return nil, appErr
	}

	return s.finalizeLogin(ctx, user, shared.LoginTypeEmail, ip, userAgent)
}

// Login authenticates a user and issues auth tokens.
// account 字段支持用户名或邮箱，自动识别。
func (s *Service) Login(ctx context.Context, req *domain.LoginRequest, ip, userAgent string) (*domain.LoginResponse, error) {
	account := strings.TrimSpace(req.Username)

	user, err := s.resolveUserByAccount(ctx, account, req.Password)
	if err != nil {
		// 只记录业务层登录失败，DB 错误不记录（由上层监控）
		var appErr *apperror.AppError
		if errors.As(err, &appErr) && appErr.Code == apperror.ErrCodeLoginFailed {
			shared.RecordLoginResult(s.recorder, shared.LoginParams{
				Username:   account,
				IP:         ip,
				UserAgent:  userAgent,
				LoginType:  shared.LoginTypePassword,
				FailReason: appErr.Message,
			}, appErr)
		}
		return nil, err
	}

	return s.finalizeLogin(ctx, user, shared.LoginTypePassword, ip, userAgent)
}

// resolveUserByAccount 根据输入自动判定用户名或邮箱，查找用户。
func (s *Service) resolveUserByAccount(ctx context.Context, account, plainPassword string) (*userDB.User, error) {
	var (
		user *userDB.User
		err  error
	)

	if strings.Contains(account, "@") {
		normalized := strings.ToLower(account)
		user, err = s.userRepo.GetUserByEmail(ctx, normalized)
	} else {
		user, err = s.userRepo.GetUserByUsername(ctx, account)
	}

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "查询用户失败", err)
		}
		return nil, apperror.NewAppError(apperror.ErrCodeLoginFailed, "用户名或密码错误")
	}

	if user.Password == nil || strutil.StringValue(user.Password) == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeLoginFailed, "不可登录空密码账号")
	}

	if !password.CheckPassword(plainPassword, *user.Password) {
		return nil, apperror.NewAppError(apperror.ErrCodeLoginFailed, "用户名或密码错误")
	}

	return user, nil
}
