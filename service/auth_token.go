package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/domye/campus/common"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/domye/campus/types"
)

type authTokenPair struct {
	AccessToken  string
	RefreshToken string
}

type authTokenStore interface {
	CreateUserSession(ctx context.Context, session *userDB.UserSession) error
	GetUserSessionByRefreshTokenHash(ctx context.Context, hash string) (*userDB.UserSession, error)
	RotateUserSession(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error
	RevokeUserSessionByRefreshTokenHash(ctx context.Context, hash string, revokedAt time.Time) error
	RevokeUserSessionsByUserID(ctx context.Context, userID int, revokedAt time.Time) error
	DeleteExpiredUserSessions(ctx context.Context, before time.Time, limit int) (int64, error)
	GetUserByID(ctx context.Context, id string) (*userDB.User, error)
}

type modelAuthTokenStore struct{}

func (modelAuthTokenStore) CreateUserSession(ctx context.Context, session *userDB.UserSession) error {
	return userDB.CreateUserSession(ctx, session)
}

func (modelAuthTokenStore) GetUserSessionByRefreshTokenHash(ctx context.Context, hash string) (*userDB.UserSession, error) {
	return userDB.GetUserSessionByRefreshTokenHash(ctx, hash)
}

func (modelAuthTokenStore) RotateUserSession(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error {
	return userDB.RotateUserSession(ctx, id, oldHash, newHash, expiresAt, usedAt)
}

func (modelAuthTokenStore) RevokeUserSessionByRefreshTokenHash(ctx context.Context, hash string, revokedAt time.Time) error {
	return userDB.RevokeUserSessionByRefreshTokenHash(ctx, hash, revokedAt)
}

func (modelAuthTokenStore) RevokeUserSessionsByUserID(ctx context.Context, userID int, revokedAt time.Time) error {
	return userDB.RevokeUserSessionsByUserID(ctx, userID, revokedAt)
}

func (modelAuthTokenStore) DeleteExpiredUserSessions(ctx context.Context, before time.Time, limit int) (int64, error) {
	return userDB.DeleteExpiredUserSessions(ctx, before, limit)
}

func (modelAuthTokenStore) GetUserByID(ctx context.Context, id string) (*userDB.User, error) {
	return userDB.GetUserByID(ctx, id)
}

// currentAuthTokenStore is set once during init or test setup.
// caller must not mutate after first concurrent read (single-writer during init only).
var currentAuthTokenStore authTokenStore = modelAuthTokenStore{}

func setAuthTokenStoreForTesting(store authTokenStore) func() {
	old := currentAuthTokenStore
	currentAuthTokenStore = store
	return func() {
		currentAuthTokenStore = old
	}
}

func issueAuthTokens(ctx context.Context, user *userDB.User) (*authTokenPair, error) {
	accessToken, err := common.GenerateToken(strconv.Itoa(user.ID), user.Username)
	if err != nil {
		return nil, err
	}

	refreshToken, err := common.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	session := &userDB.UserSession{
		UserID:           user.ID,
		RefreshTokenHash: common.HashRefreshToken(refreshToken),
		ExpiresAt:        now.Add(common.RefreshTokenTTL),
	}
	if err := currentAuthTokenStore.CreateUserSession(ctx, session); err != nil {
		return nil, err
	}

	return &authTokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func RefreshToken(ctx context.Context, req *types.RefreshTokenRequest) (*types.RefreshTokenResponse, error) {
	if req == nil || strings.TrimSpace(req.RefreshToken) == "" {
		return nil, errors.New("refresh token 不能为空")
	}

	oldRefreshToken := strings.TrimSpace(req.RefreshToken)
	oldHash := common.HashRefreshToken(oldRefreshToken)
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

	accessToken, err := common.GenerateToken(strconv.Itoa(user.ID), user.Username)
	if err != nil {
		return nil, err
	}
	newRefreshToken, err := common.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}
	newHash := common.HashRefreshToken(newRefreshToken)

	if err := currentAuthTokenStore.RotateUserSession(ctx, session.ID, oldHash, newHash, now.Add(common.RefreshTokenTTL), now); err != nil {
		return nil, errors.New("refresh token 无效或已过期")
	}

	return &types.RefreshTokenResponse{
		Token:        accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func Logout(ctx context.Context, refreshToken string) error {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return nil
	}
	return currentAuthTokenStore.RevokeUserSessionByRefreshTokenHash(ctx, common.HashRefreshToken(refreshToken), time.Now())
}

// revokeUserSessionsAfterPasswordChange is best-effort; errors are logged but not returned
// because revocation failure must not block password / reset flows.
func revokeUserSessionsAfterPasswordChange(ctx context.Context, userID int) {
	if err := currentAuthTokenStore.RevokeUserSessionsByUserID(ctx, userID, time.Now()); err != nil {
		common.SysError("撤销用户 refresh token 失败: " + err.Error())
	}
}

func StartAuthTokenCleanup(shutdown <-chan struct{}) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	run := func() {
		if err := cleanupExpiredRefreshTokens(context.Background(), 7*24*time.Hour, 1000); err != nil {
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

func cleanupExpiredRefreshTokens(ctx context.Context, retention time.Duration, limit int) error {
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
