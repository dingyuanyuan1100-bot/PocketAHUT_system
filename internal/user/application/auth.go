package application

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/jwt"
	"github.com/domye/campus/pkg/logger"
	userDB "github.com/domye/campus/storage/database/user"
)

// ---------- 身份令牌基础设施 ----------

type authTokenPair struct {
	AccessToken  string
	RefreshToken string
}

// ErrInvalidRefreshToken 刷新令牌无效或已过期的哨兵错误。
var ErrInvalidRefreshToken = errors.New("refresh token 无效或已过期")

// authTokenStore abstracts refresh-token persistence for testability.
type authTokenStore interface {
	CreateUserSession(ctx context.Context, session *userDB.UserSession) error
	GetUserSessionByRefreshTokenHash(ctx context.Context, hash string) (*userDB.UserSession, error)
	RotateUserSession(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error
	RevokeUserSessionByRefreshTokenHash(ctx context.Context, hash string, revokedAt time.Time) error
	RevokeUserSessionsByUserID(ctx context.Context, userID int, revokedAt time.Time) error
	DeleteExpiredUserSessions(ctx context.Context, before time.Time, limit int) (int64, error)
	GetUserByID(ctx context.Context, id string) (*userDB.User, error)
}

type modelAuthTokenStore struct {
	userRepo    userDB.UserRepoInterface
	sessionRepo userDB.UserSessionRepoInterface
}

func (s modelAuthTokenStore) CreateUserSession(ctx context.Context, session *userDB.UserSession) error {
	return s.sessionRepo.CreateUserSession(ctx, session)
}

func (s modelAuthTokenStore) GetUserSessionByRefreshTokenHash(ctx context.Context, hash string) (*userDB.UserSession, error) {
	return s.sessionRepo.GetUserSessionByRefreshTokenHash(ctx, hash)
}

func (s modelAuthTokenStore) RotateUserSession(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error {
	return s.sessionRepo.RotateUserSession(ctx, id, oldHash, newHash, expiresAt, usedAt)
}

func (s modelAuthTokenStore) RevokeUserSessionByRefreshTokenHash(ctx context.Context, hash string, revokedAt time.Time) error {
	return s.sessionRepo.RevokeUserSessionByRefreshTokenHash(ctx, hash, revokedAt)
}

func (s modelAuthTokenStore) RevokeUserSessionsByUserID(ctx context.Context, userID int, revokedAt time.Time) error {
	return s.sessionRepo.RevokeUserSessionsByUserID(ctx, userID, revokedAt)
}

func (s modelAuthTokenStore) DeleteExpiredUserSessions(ctx context.Context, before time.Time, limit int) (int64, error) {
	return s.sessionRepo.DeleteExpiredUserSessions(ctx, before, limit)
}

func (s modelAuthTokenStore) GetUserByID(ctx context.Context, id string) (*userDB.User, error) {
	return s.userRepo.GetUserByID(ctx, id)
}

// ---------- 身份令牌管理 ----------

func (s *Service) issueAuthTokens(ctx context.Context, user *userDB.User) (*authTokenPair, error) {
	accessToken, err := jwt.GenerateToken(strconv.Itoa(user.ID), user.Username, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	refreshToken, err := jwt.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	session := &userDB.UserSession{
		UserID:           user.ID,
		RefreshTokenHash: jwt.HashRefreshToken(refreshToken),
		ExpiresAt:        now.Add(jwt.RefreshTokenTTL),
	}
	if err := s.authTokenStore.CreateUserSession(ctx, session); err != nil {
		return nil, err
	}

	return &authTokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// revokeUserSessionsAfterPasswordChange is best-effort; errors are logged but not returned.
func (s *Service) revokeUserSessionsAfterPasswordChange(ctx context.Context, userID int) {
	if err := s.authTokenStore.RevokeUserSessionsByUserID(ctx, userID, time.Now()); err != nil {
		logger.SysError(fmt.Sprintf("撤销用户 refresh token 失败 user_id=%d: %v", userID, err))
		return
	}
	logger.SysLog(fmt.Sprintf("密码变更: 已撤销用户 %d 的全部活跃会话", userID))
}

// RefreshToken rotates the refresh token and returns a new token pair.
func (s *Service) RefreshToken(ctx context.Context, req *domain.RefreshTokenRequest) (*domain.RefreshTokenResponse, error) {
	if req == nil || strings.TrimSpace(req.RefreshToken) == "" {
		return nil, errors.New("refresh token 不能为空")
	}

	oldRefreshToken := strings.TrimSpace(req.RefreshToken)
	oldHash := jwt.HashRefreshToken(oldRefreshToken)
	session, err := s.authTokenStore.GetUserSessionByRefreshTokenHash(ctx, oldHash)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	now := time.Now()
	if session.RevokedAt != nil || !session.ExpiresAt.After(now) {
		return nil, ErrInvalidRefreshToken
	}

	user, err := s.authTokenStore.GetUserByID(ctx, strconv.Itoa(session.UserID))
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	accessToken, err := jwt.GenerateToken(strconv.Itoa(user.ID), user.Username, s.jwtSecret)
	if err != nil {
		return nil, err
	}
	newRefreshToken, err := jwt.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}
	newHash := jwt.HashRefreshToken(newRefreshToken)

	if err := s.authTokenStore.RotateUserSession(ctx, session.ID, oldHash, newHash, now.Add(jwt.RefreshTokenTTL), now); err != nil {
		return nil, ErrInvalidRefreshToken
	}

	return &domain.RefreshTokenResponse{
		Token:        accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

// Logout revokes the given refresh token.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return nil
	}
	return s.authTokenStore.RevokeUserSessionByRefreshTokenHash(ctx, jwt.HashRefreshToken(refreshToken), time.Now())
}

// finalizeLogin 更新登录时间、签发令牌、记录日志，返回统一的 LoginResponse。
func (s *Service) finalizeLogin(ctx context.Context, user *userDB.User, loginType shared.LoginType, ip, userAgent string) (*domain.LoginResponse, error) {
	now := time.Now().Unix()
	if err := s.userRepo.UpdateLastLoginTime(ctx, user.ID, now); err != nil {
		logger.SysError("更新用户登录时间失败: " + err.Error())
	}
	user.LastLoginAt = now

	pair, err := s.issueAuthTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	s.recorder.RecordLogin(&shared.LoginParams{
		UserID:    strconv.Itoa(user.ID),
		Username:  user.Username,
		IP:        ip,
		UserAgent: userAgent,
		LoginType: loginType,
		Success:   1,
	})

	return &domain.LoginResponse{
		Token:        pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		UserInfo:     toUserVO(user),
	}, nil
}

// ---------- 后台清理 ----------

// StartAuthTokenCleanup launches a background goroutine that periodically deletes expired refresh tokens.
func (s *Service) StartAuthTokenCleanup(shutdown <-chan struct{}) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	run := func() {
		if err := s.cleanupExpiredRefreshTokens(context.Background(), 7*24*time.Hour, 1000); err != nil {
			logger.SysError("refresh token 清理失败: " + err.Error())
		}
	}

	run()
	for {
		select {
		case <-shutdown:
			logger.SysLog("refresh token 清理协程已退出")
			return
		case <-ticker.C:
			run()
		}
	}
}

func (s *Service) cleanupExpiredRefreshTokens(ctx context.Context, retention time.Duration, limit int) error {
	if retention <= 0 {
		retention = 7 * 24 * time.Hour
	}
	if limit <= 0 {
		limit = 1000
	}

	before := time.Now().Add(-retention)
	for {
		deleted, err := s.authTokenStore.DeleteExpiredUserSessions(ctx, before, limit)
		if err != nil {
			return err
		}
		if deleted > 0 {
			logger.SysLog(fmt.Sprintf("refresh token 清理完成: deleted=%d before=%s", deleted, before.Format(time.RFC3339)))
		}
		if deleted < int64(limit) {
			return nil
		}
	}
}
