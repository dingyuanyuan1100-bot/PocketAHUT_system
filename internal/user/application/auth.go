package application

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/pkg/jwt"
	userDB "github.com/domye/campus/storage/database/user"
)

// ---------- 身份令牌基础设施 ----------

type authTokenPair struct {
	AccessToken  string
	RefreshToken string
}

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

// currentAuthTokenStore is set once during init.
var currentAuthTokenStore authTokenStore

// setAuthTokenStoreForTesting replaces the token store for tests and returns a cleanup func.
func setAuthTokenStoreForTesting(store authTokenStore) func() {
	old := currentAuthTokenStore
	currentAuthTokenStore = store
	return func() {
		currentAuthTokenStore = old
	}
}

// ---------- 身份令牌管理 ----------

func (s *Service) issueAuthTokens(ctx context.Context, user *userDB.User) (*authTokenPair, error) {
	accessToken, err := jwt.GenerateToken(strconv.Itoa(user.ID), user.Username)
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
	if err := currentAuthTokenStore.CreateUserSession(ctx, session); err != nil {
		return nil, err
	}

	return &authTokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// revokeUserSessionsAfterPasswordChange is best-effort; errors are logged but not returned.
func (s *Service) revokeUserSessionsAfterPasswordChange(ctx context.Context, userID int) {
	if err := currentAuthTokenStore.RevokeUserSessionsByUserID(ctx, userID, time.Now()); err != nil {
		common.SysError("撤销用户 refresh token 失败: " + err.Error())
	}
}

// RefreshToken rotates the refresh token and returns a new token pair.
func (s *Service) RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*RefreshTokenResponse, error) {
	if req == nil || strings.TrimSpace(req.RefreshToken) == "" {
		return nil, errors.New("refresh token 不能为空")
	}

	oldRefreshToken := strings.TrimSpace(req.RefreshToken)
	oldHash := jwt.HashRefreshToken(oldRefreshToken)
	session, err := currentAuthTokenStore.GetUserSessionByRefreshTokenHash(ctx, oldHash)
	if err != nil {
		return nil, errors.New("refresh token 无效或已过期")
	}

	now := time.Now()
	if session.RevokedAt != nil || !session.ExpiresAt.After(now) {
		return nil, errors.New("refresh token 无效或已过期")
	}

	user, err := currentAuthTokenStore.GetUserByID(ctx, strconv.Itoa(session.UserID))
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	accessToken, err := jwt.GenerateToken(strconv.Itoa(user.ID), user.Username)
	if err != nil {
		return nil, err
	}
	newRefreshToken, err := jwt.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}
	newHash := jwt.HashRefreshToken(newRefreshToken)

	if err := currentAuthTokenStore.RotateUserSession(ctx, session.ID, oldHash, newHash, now.Add(jwt.RefreshTokenTTL), now); err != nil {
		return nil, errors.New("refresh token 无效或已过期")
	}

	return &RefreshTokenResponse{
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
	return currentAuthTokenStore.RevokeUserSessionByRefreshTokenHash(ctx, jwt.HashRefreshToken(refreshToken), time.Now())
}

// ---------- 后台清理 ----------

// StartAuthTokenCleanup launches a background goroutine that periodically deletes expired refresh tokens.
func (s *Service) StartAuthTokenCleanup(shutdown <-chan struct{}) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	run := func() {
		if err := s.cleanupExpiredRefreshTokens(context.Background(), 7*24*time.Hour, 1000); err != nil {
			common.SysError("refresh token 清理失败: " + err.Error())
		}
	}

	run()
	for {
		select {
		case <-shutdown:
			common.SysLog("refresh token 清理协程已退出")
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
		deleted, err := currentAuthTokenStore.DeleteExpiredUserSessions(ctx, before, limit)
		if err != nil {
			return err
		}
		if deleted > 0 {
			common.SysLog(fmt.Sprintf("refresh token 清理完成: deleted=%d before=%s", deleted, before.Format(time.RFC3339)))
		}
		if deleted < int64(limit) {
			return nil
		}
	}
}
