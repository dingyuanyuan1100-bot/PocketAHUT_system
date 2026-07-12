package application

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/pkg/password"
	userDB "github.com/domye/campus/storage/database/user"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
)

// ---------- 用户注册 ----------

// Register creates a new user after verifying the email code.
func (s *Service) Register(ctx context.Context, req *RegisterRequest, ip, userAgent string) (*UserVO, error) {
	if err := mail.VerifyEmailCode(ctx, req.Email, req.VerifyCode); err != nil {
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
		if infrastructure.IsDuplicateKeyError(err) {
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

// Login authenticates a user and issues auth tokens.
func (s *Service) Login(ctx context.Context, req *LoginRequest, ip, userAgent string) (*LoginResponse, error) {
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

	if user.Password == nil || common.StringValue(user.Password) == "" {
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

	now := time.Now().Unix()
	if err := s.userRepo.UpdateLastLoginTime(ctx, user.ID, now); err != nil {
		common.SysError("登录-更新用户登录时间失败: " + err.Error())
	}
	user.LastLoginAt = now

	tokenPair, err := s.issueAuthTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	s.recorder.RecordLogin(&shared.LoginParams{
		UserID:    strconv.Itoa(user.ID),
		Username:  user.Username,
		IP:        ip,
		UserAgent: userAgent,
		LoginType: shared.LoginTypePassword,
		Success:   1,
	})

	return &LoginResponse{
		Token:        tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		UserInfo:     toUserVO(user),
	}, nil
}
