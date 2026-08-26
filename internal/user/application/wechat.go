package application

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/internal/shared/dbutil"
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/strutil"
	userDB "github.com/domye/campus/storage/database/user"
)

// ---------- 微信登录/绑定 ----------

// WeChatLogin performs login or auto-registration via WeChat code.
func (s *Service) WeChatLogin(ctx context.Context, code, ip, userAgent string) (*domain.WeChatLoginResponse, error) {
	session, err := GetWeChatOpenID(code)
	if err != nil {
		return nil, fmt.Errorf("微信登录失败: %w", err)
	}

	if session.OpenID == "" {
		return nil, errors.New("获取 openid 失败")
	}

	user, err := s.userRepo.GetUserByWeChatID(ctx, session.OpenID)
	isNew := false

	if err != nil {
		isNew = true

		hash := fmt.Sprintf("%x", sha256.Sum256([]byte(session.OpenID)))[:12]
		baseUsername := "wx_" + hash
		username := baseUsername

		for retry := range 4 {
			user = &userDB.User{
				Username: username,
				WeChatId: &session.OpenID,
				Password: nil,
			}
			createErr := s.userRepo.CreateUser(ctx, user)
			if createErr == nil {
				break
			}
			if !dbutil.IsDuplicateKeyError(createErr) || retry == 3 {
				return nil, fmt.Errorf("创建用户失败: %w", createErr)
			}
			username = baseUsername + "_" + strutil.GetRandomString(4)
		}
	}

	now := time.Now().Unix()
	if err := s.userRepo.UpdateLastLoginTime(ctx, user.ID, now); err != nil {
		logger.SysError("微信登录-更新用户登录时间失败: " + err.Error())
	}
	user.LastLoginAt = now

	tokenPair, err := s.issueAuthTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	loginType := shared.LoginTypeWeChat
	if isNew {
		loginType = shared.LoginTypeRegister
	}
	s.recorder.RecordLogin(&shared.LoginParams{
		UserID:    strconv.Itoa(user.ID),
		Username:  user.Username,
		IP:        ip,
		UserAgent: userAgent,
		LoginType: loginType,
		Success:   1,
	})

	return &domain.WeChatLoginResponse{
		Token:        tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		UserInfo:     toUserVO(user),
		IsNew:        isNew,
	}, nil
}

// BindWeChat binds a WeChat account to an existing user.
func (s *Service) BindWeChat(ctx context.Context, userID string, code string) error {
	session, err := GetWeChatOpenID(code)
	if err != nil {
		return fmt.Errorf("获取微信信息失败: %w", err)
	}

	uid, err := strconv.Atoi(userID)
	if err != nil {
		return fmt.Errorf("用户ID无效: %w", err)
	}
	return s.userRepo.UpdateUserWeChatID(ctx, uid, &session.OpenID)
}
