package application

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/dbutil"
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
	isNew := dbutil.IsNotFound(err)
	if err != nil && !isNew {
		// 查询故障不得当成「用户不存在」：否则会为同一 openid 重复建号（数据分裂）。
		return nil, fmt.Errorf("查询微信用户失败: %w", err)
	}

	if isNew {
		user, err = s.createWeChatUser(ctx, session.OpenID)
		if err != nil {
			return nil, err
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

	loginType := oplog.LoginTypeWeChat
	if isNew {
		loginType = oplog.LoginTypeRegister
	}
	oplog.RecordLoginResult(s.recorder, oplog.LoginParams{
		UserID:    strconv.Itoa(user.ID),
		Username:  user.Username,
		IP:        ip,
		UserAgent: userAgent,
		LoginType: loginType,
	}, nil)

	return &domain.WeChatLoginResponse{
		Token:        tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		UserInfo:     toUserVO(user),
		IsNew:        isNew,
	}, nil
}

// createWeChatUser 通过微信 openid 自动注册用户；用户名冲突时追加随机后缀重试。
// 用户名由 openid 的 SHA-256 前 12 位派生，保证同一 openid 可重现且不易碰撞。
func (s *Service) createWeChatUser(ctx context.Context, openID string) (*userDB.User, error) {
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(openID)))[:12]
	baseUsername := "wx_" + hash
	username := baseUsername

	for retry := range 4 {
		user := &userDB.User{
			Username: username,
			WeChatID: &openID,
			Password: nil,
		}
		createErr := s.userRepo.CreateUser(ctx, user)
		if createErr == nil {
			return user, nil
		}
		if !dbutil.IsDuplicateKey(createErr) || retry == 3 {
			return nil, fmt.Errorf("创建用户失败: %w", createErr)
		}
		username = baseUsername + "_" + strutil.GetRandomString(4)
	}

	return nil, fmt.Errorf("创建用户失败: 用户名冲突重试耗尽")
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
