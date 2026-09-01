package application

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/password"
	"gorm.io/gorm"
	"github.com/domye/campus/pkg/strutil"
	userDB "github.com/domye/campus/storage/database/user"
)

func isDuplicateKeyError(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") || strings.Contains(msg, "1062") || strings.Contains(msg, "unique constraint")
}

// ---------- 用户注册 ----------

// Register creates a new user after verifying the email code.
func (s *Service) Register(ctx context.Context, req *domain.RegisterRequest, ip, userAgent string) (*domain.UserVO, error) {
	if err := s.mailSvc.VerifyEmailCode(ctx, req.Email, req.VerifyCode); err != nil {
		return nil, err
	}

	hashedPassword, err := password.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	normalizedEmail := strings.TrimSpace(req.Email)
	user := &userDB.User{
		Username: req.Username,
		Password: &hashedPassword,
		Email:    &normalizedEmail,
	}

	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		if isDuplicateKeyError(err) {
			if _, emailErr := s.userRepo.GetUserByEmail(ctx, normalizedEmail); emailErr == nil {
				return nil, errors.New("邮箱已被注册")
			}
			return nil, errors.New("用户名已存在")
		}
		return nil, err
	}

	vo := toUserVO(user)
	s.recorder.RecordLogin(&shared.LoginParams{
		UserID:    strconv.Itoa(vo.ID),
		Username:  vo.Username,
		IP:        ip,
		UserAgent: userAgent,
		LoginType: shared.LoginTypeRegister,
		Success:   1,
	})
	return vo, nil
}

// ---------- 用户登录 ----------

// EmailLogin authenticates a user by email verification code and issues auth tokens.
func (s *Service) EmailLogin(ctx context.Context, req *domain.EmailLoginRequest, ip, userAgent string) (*domain.LoginResponse, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(req.Email))

	if err := s.mailSvc.VerifyEmailCode(ctx, normalizedEmail, req.VerifyCode); err != nil {
		s.recorder.RecordLogin(&shared.LoginParams{
			Username:   normalizedEmail,
			IP:         ip,
			UserAgent:  userAgent,
			LoginType:  shared.LoginTypeEmail,
			Success:    0,
			FailReason: "验证码错误或已过期",
		})
		return nil, err
	}

	user, err := s.userRepo.GetUserByEmail(ctx, normalizedEmail)
	if err != nil || user == nil {
		s.recorder.RecordLogin(&shared.LoginParams{
			Username:   normalizedEmail,
			IP:         ip,
			UserAgent:  userAgent,
			LoginType:  shared.LoginTypeEmail,
			Success:    0,
			FailReason: "邮箱未注册",
		})
		return nil, errors.New("该邮箱未注册")
	}

		return s.finalizeLogin(ctx, user, shared.LoginTypeEmail, ip, userAgent)
}

// Login authenticates a user and issues auth tokens.
func (s *Service) Login(ctx context.Context, req *domain.LoginRequest, ip, userAgent string) (*domain.LoginResponse, error) {
	user, err := s.userRepo.GetUserByUsername(ctx, req.Username)
	if err != nil {
		s.recorder.RecordLogin(&shared.LoginParams{
			Username:   req.Username,
			IP:         ip,
			UserAgent:  userAgent,
			LoginType:  shared.LoginTypePassword,
			Success:    0,
			FailReason: "用户名或密码错误",
		})
		return nil, errors.New("用户名或密码错误")
	}

	if user.Password == nil || strutil.StringValue(user.Password) == "" {
		return nil, errors.New("不可登录空密码账号")
	}

	if !password.CheckPassword(req.Password, *user.Password) {
		s.recorder.RecordLogin(&shared.LoginParams{
			Username:   req.Username,
			IP:         ip,
			UserAgent:  userAgent,
			LoginType:  shared.LoginTypePassword,
			Success:    0,
			FailReason: "用户名或密码错误",
		})
		return nil, errors.New("用户名或密码错误")
	}

	return s.finalizeLogin(ctx, user, shared.LoginTypePassword, ip, userAgent)
}
