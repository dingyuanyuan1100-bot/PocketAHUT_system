package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/jwt"
	"github.com/stretchr/testify/require"
	userDB "github.com/domye/campus/storage/database/user"
)

// newSession 构造有效的刷新会话。
func newSession(id, userID int, expiresIn time.Duration) *userDB.UserSession {
	return &userDB.UserSession{
		ID:        id,
		UserID:    userID,
		ExpiresAt: time.Now().Add(expiresIn),
	}
}

func TestRefreshTokenSuccess(t *testing.T) {
	svc, _, userRepo, sessionRepo, _, _, _ := newTestService(t)
	sessionRepo.onGetSessionByHash = func(ctx context.Context, hash string) (*userDB.UserSession, error) {
		require.NotEmpty(t, hash)
		return newSession(1, 5, time.Hour), nil
	}
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		require.Equal(t, "5", id)
		return &userDB.User{ID: 5, Username: "alice"}, nil
	}
	var rotated bool
	sessionRepo.onRotateSession = func(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error {
		rotated = true
		require.Equal(t, 1, id)
		require.NotEmpty(t, newHash)
		return nil
	}

	resp, err := svc.RefreshToken(context.Background(), &domain.RefreshTokenRequest{RefreshToken: "refresh-token-abc"})
	require.NoError(t, err)
	require.NotEmpty(t, resp.Token)
	require.NotEmpty(t, resp.RefreshToken)
	require.True(t, rotated)
}

func TestRefreshTokenEmpty(t *testing.T) {
	svc, _, _, _, _, _, _ := newTestService(t)
	_, err := svc.RefreshToken(context.Background(), &domain.RefreshTokenRequest{RefreshToken: "  "})
	require.EqualError(t, err, "refresh token 不能为空")
}

func TestRefreshTokenSessionNotFound(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	sessionRepo.onGetSessionByHash = func(ctx context.Context, hash string) (*userDB.UserSession, error) {
		return nil, errors.New("not found")
	}

	_, err := svc.RefreshToken(context.Background(), &domain.RefreshTokenRequest{RefreshToken: "abc"})
	require.ErrorIs(t, err, ErrInvalidRefreshToken)
}

func TestRefreshTokenRevoked(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	revokedAt := time.Now()
	session := newSession(1, 5, time.Hour)
	session.RevokedAt = &revokedAt
	sessionRepo.onGetSessionByHash = func(ctx context.Context, hash string) (*userDB.UserSession, error) {
		return session, nil
	}

	_, err := svc.RefreshToken(context.Background(), &domain.RefreshTokenRequest{RefreshToken: "abc"})
	require.ErrorIs(t, err, ErrInvalidRefreshToken)
}

func TestRefreshTokenExpired(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	sessionRepo.onGetSessionByHash = func(ctx context.Context, hash string) (*userDB.UserSession, error) {
		return newSession(1, 5, -time.Hour), nil
	}

	_, err := svc.RefreshToken(context.Background(), &domain.RefreshTokenRequest{RefreshToken: "abc"})
	require.ErrorIs(t, err, ErrInvalidRefreshToken)
}

func TestRefreshTokenUserNotFound(t *testing.T) {
	svc, _, userRepo, sessionRepo, _, _, _ := newTestService(t)
	sessionRepo.onGetSessionByHash = func(ctx context.Context, hash string) (*userDB.UserSession, error) {
		return newSession(1, 5, time.Hour), nil
	}
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		return nil, errors.New("not found")
	}

	_, err := svc.RefreshToken(context.Background(), &domain.RefreshTokenRequest{RefreshToken: "abc"})
	require.EqualError(t, err, "用户不存在")
}

func TestRefreshTokenRotateFailed(t *testing.T) {
	svc, _, userRepo, sessionRepo, _, _, _ := newTestService(t)
	sessionRepo.onGetSessionByHash = func(ctx context.Context, hash string) (*userDB.UserSession, error) {
		return newSession(1, 5, time.Hour), nil
	}
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		return &userDB.User{ID: 5, Username: "alice"}, nil
	}
	sessionRepo.onRotateSession = func(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error {
		return errors.New("db down")
	}

	_, err := svc.RefreshToken(context.Background(), &domain.RefreshTokenRequest{RefreshToken: "abc"})
	require.ErrorIs(t, err, ErrInvalidRefreshToken)
}

func TestLogoutSuccess(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	var revokedHash string
	sessionRepo.onRevokeByHash = func(ctx context.Context, hash string, revokedAt time.Time) error {
		revokedHash = hash
		return nil
	}

	err := svc.Logout(context.Background(), "refresh-token-abc")
	require.NoError(t, err)
	require.Equal(t, jwt.HashRefreshToken("refresh-token-abc"), revokedHash)
}

func TestLogoutEmptyTokenSkipsRepo(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	called := false
	sessionRepo.onRevokeByHash = func(ctx context.Context, hash string, revokedAt time.Time) error {
		called = true
		return nil
	}

	err := svc.Logout(context.Background(), "   ")
	require.NoError(t, err)
	require.False(t, called, "空 refresh token 不应触发撤销")
}

func TestCleanupExpiredRefreshTokensEmpty(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	var calls int
	sessionRepo.onDeleteExpired = func(ctx context.Context, before time.Time, limit int) (int64, error) {
		calls++
		require.Equal(t, 1000, limit)
		return 0, nil
	}

	require.NoError(t, svc.cleanupExpiredRefreshTokens(context.Background(), time.Hour, 1000))
	require.Equal(t, 1, calls)
}

func TestCleanupExpiredRefreshTokensLoopsUntilBatchBelowLimit(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	var calls int
	sessionRepo.onDeleteExpired = func(ctx context.Context, before time.Time, limit int) (int64, error) {
		calls++
		if calls == 1 {
			return int64(limit), nil // 满批 → 继续
		}
		return 5, nil // 未满批 → 停止
	}

	require.NoError(t, svc.cleanupExpiredRefreshTokens(context.Background(), time.Hour, 1000))
	require.Equal(t, 2, calls)
}

func TestCleanupExpiredRefreshTokensError(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	sessionRepo.onDeleteExpired = func(ctx context.Context, before time.Time, limit int) (int64, error) {
		return 0, errors.New("redis down")
	}

	require.EqualError(t, svc.cleanupExpiredRefreshTokens(context.Background(), time.Hour, 1000), "redis down")
}

func TestCleanupExpiredRefreshTokensDefaults(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	var gotBefore time.Duration
	sessionRepo.onDeleteExpired = func(ctx context.Context, before time.Time, limit int) (int64, error) {
		gotBefore = time.Since(before)
		return 0, nil
	}
	// 传入 0 触发默认值（7 天保留期、1000 批量）
	require.NoError(t, svc.cleanupExpiredRefreshTokens(context.Background(), 0, 0))
	require.InDelta(t, 7*24*time.Hour, gotBefore, float64(time.Minute))
}

// TestStartAuthTokenCleanupExitsOnShutdown 验证后台清理协程首轮执行后随 shutdown 退出。
func TestStartAuthTokenCleanupExitsOnShutdown(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	called := make(chan struct{})
	sessionRepo.onDeleteExpired = func(ctx context.Context, before time.Time, limit int) (int64, error) {
		close(called)
		return 0, nil
	}

	shutdown := make(chan struct{})
	done := make(chan struct{})
	go func() {
		svc.StartAuthTokenCleanup(shutdown)
		close(done)
	}()

	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatal("首轮清理未执行")
	}
	close(shutdown)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("清理协程未随 shutdown 退出")
	}
}
