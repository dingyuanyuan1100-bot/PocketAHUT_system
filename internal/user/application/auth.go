package application

import (
	"context"
	"errors"
	"fmt"
	"github.com/domye/campus/pkg/dbutil"
	"strconv"
	"strings"
	"time"

	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/apperror"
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

func invalidRefreshTokenError() *apperror.AppError {
	return apperror.WrapAppError(apperror.ErrCodeTokenInvalid, ErrInvalidRefreshToken.Error(), ErrInvalidRefreshToken)
}

// ---------- 身份令牌管理 ----------

func (s *Service) issueAuthTokens(ctx context.Context, user *userDB.User) (*authTokenPair, error) {
	accessToken, err := jwt.GenerateToken(strconv.Itoa(user.ID), user.Username, s.jwtSecret)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "签发访问令牌失败", err)
	}

	refreshToken, err := jwt.GenerateRefreshToken()
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "生成刷新令牌失败", err)
	}

	now := time.Now()
	session := &userDB.UserSession{
		UserID:           user.ID,
		RefreshTokenHash: jwt.HashRefreshToken(refreshToken),
		ExpiresAt:        now.Add(jwt.RefreshTokenTTL),
	}
	if err := s.authTokenStore.CreateUserSession(ctx, session); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "保存登录会话失败", err)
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
		return nil, invalidRefreshTokenError()
	}

	oldRefreshToken := strings.TrimSpace(req.RefreshToken)
	oldHash := jwt.HashRefreshToken(oldRefreshToken)

	session, err := s.loadActiveSession(ctx, oldHash)
	if err != nil {
		return nil, err
	}

	user, err := s.loadSessionUser(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	accessToken, err := jwt.GenerateToken(strconv.Itoa(user.ID), user.Username, s.jwtSecret)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "签发访问令牌失败", err)
	}
	newRefreshToken, err := jwt.GenerateRefreshToken()
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "生成刷新令牌失败", err)
	}

	if err := s.authTokenStore.RotateUserSession(ctx, session.ID, oldHash, jwt.HashRefreshToken(newRefreshToken), now.Add(jwt.RefreshTokenTTL), now); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "更新登录会话失败", err)
	}

	return &domain.RefreshTokenResponse{
		Token:        accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

// loadActiveSession 按 refresh token 哈希读取会话并校验其未撤销且未过期。
// 会话缺失、已撤销、已逾期的表现统一为 invalidRefreshTokenError，不泄露会话是否存在。
func (s *Service) loadActiveSession(ctx context.Context, oldHash string) (*userDB.UserSession, error) {
	session, err := s.authTokenStore.GetUserSessionByRefreshTokenHash(ctx, oldHash)
	if err != nil {
		if dbutil.IsNotFound(err) {
			return nil, invalidRefreshTokenError()
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "读取登录会话失败", err)
	}
	if session == nil || session.RevokedAt != nil || !session.ExpiresAt.After(time.Now()) {
		return nil, invalidRefreshTokenError()
	}
	return session, nil
}

// loadSessionUser 读取会话归属用户；不存在时同样按无效刷新令牌处理。
func (s *Service) loadSessionUser(ctx context.Context, userID int) (*userDB.User, error) {
	user, err := s.authTokenStore.GetUserByID(ctx, strconv.Itoa(userID))
	if err != nil {
		if dbutil.IsNotFound(err) {
			return nil, invalidRefreshTokenError()
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "读取用户失败", err)
	}
	if user == nil {
		return nil, invalidRefreshTokenError()
	}
	return user, nil
}

// Logout revokes the given refresh token.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return nil
	}
	if err := s.authTokenStore.RevokeUserSessionByRefreshTokenHash(ctx, jwt.HashRefreshToken(refreshToken), time.Now()); err != nil {
		return apperror.WrapAppError(apperror.ErrCodeDBError, "撤销登录会话失败", err)
	}
	return nil
}

// finalizeLogin 更新登录时间、签发令牌、记录日志，返回统一的 LoginResponse。
func (s *Service) finalizeLogin(ctx context.Context, user *userDB.User, loginType oplog.LoginType, ip, userAgent string) (*domain.LoginResponse, error) {
	now := time.Now().Unix()
	if err := s.userRepo.UpdateLastLoginTime(ctx, user.ID, now); err != nil {
		logger.SysError("更新用户登录时间失败: " + err.Error())
	}
	user.LastLoginAt = now

	pair, err := s.issueAuthTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	oplog.RecordLoginResult(s.recorder, oplog.LoginParams{
		UserID:    strconv.Itoa(user.ID),
		Username:  user.Username,
		IP:        ip,
		UserAgent: userAgent,
		LoginType: loginType,
	}, nil)

	return &domain.LoginResponse{
		Token:        pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		UserInfo:     toUserVO(user),
	}, nil
}

// ---------- 后台清理 ----------

const (
	// authTokenCleanupTimeout 单轮清理的总上界：DB 挂起时不得让清理协程永久占住一次循环。
	authTokenCleanupTimeout = 10 * time.Minute
	// refreshTokenRetention 过期 refresh token 的保留窗口（过期超过该时长即物理删除）。
	refreshTokenRetention = 7 * 24 * time.Hour
	// refreshTokenCleanupBatch 单批删除条数：分批避免大表长时间持锁。
	refreshTokenCleanupBatch = 1000
)

// StartAuthTokenCleanup launches a background goroutine that periodically deletes expired refresh tokens.
func (s *Service) StartAuthTokenCleanup(shutdown <-chan struct{}) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), authTokenCleanupTimeout)
		defer cancel()
		if err := s.cleanupExpiredRefreshTokens(ctx); err != nil {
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

func (s *Service) cleanupExpiredRefreshTokens(ctx context.Context) error {
	before := time.Now().Add(-refreshTokenRetention)
	for {
		// 达到整轮上界即停止（剩余批次留给下一轮），避免批次无限累积。
		if err := ctx.Err(); err != nil {
			return err
		}
		deleted, err := s.authTokenStore.DeleteExpiredUserSessions(ctx, before, refreshTokenCleanupBatch)
		if err != nil {
			return err
		}
		if deleted > 0 {
			logger.SysLog(fmt.Sprintf("refresh token 清理完成: deleted=%d before=%s", deleted, before.Format(time.RFC3339)))
		}
		if deleted < int64(refreshTokenCleanupBatch) {
			return nil
		}
	}
}
