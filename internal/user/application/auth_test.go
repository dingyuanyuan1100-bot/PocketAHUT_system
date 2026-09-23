package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/apperror"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
)

type stubExtUserRepo struct{}
func (r *stubExtUserRepo) GetSysUserByUserID(_ context.Context, _, _ string) (*credential.BindingInfo, error) {
	return nil, nil
}
func (r *stubExtUserRepo) GetSysUserByUsername(_ context.Context, _, _ string) (*credential.BindingInfo, error) {
	return nil, nil
}
func (r *stubExtUserRepo) ListSysUsersByUserID(_ context.Context, _ string) ([]credential.BindingInfo, error) {
	return nil, nil
}
func (r *stubExtUserRepo) UpsertSysUser(_ context.Context, _, _, _, _ string) error { return nil }
func (r *stubExtUserRepo) DeleteSysUser(_ context.Context, _, _ string) error { return nil }
func (r *stubExtUserRepo) UpdateVpnEnabled(_ context.Context, _, _ string, _ *bool) error { return nil }

// newSession 构造有效的刷新会话。
func newSession(id, userID int, expiresIn time.Duration) *userDB.UserSession {
	return &userDB.UserSession{
		ID:        id,
		UserID:    userID,
		ExpiresAt: time.Now().Add(expiresIn),
	}
}

func TestRefreshToken(t *testing.T) {
	t.Run("success", func(t *testing.T) {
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
	})

	t.Run("session not found", func(t *testing.T) {
		svc, _, _, sessionRepo, _, _, _ := newTestService(t)
		sessionRepo.onGetSessionByHash = func(ctx context.Context, hash string) (*userDB.UserSession, error) {
			return nil, dbutil.ErrNotFound
		}

		_, err := svc.RefreshToken(context.Background(), &domain.RefreshTokenRequest{RefreshToken: "abc"})
		require.ErrorIs(t, err, ErrInvalidRefreshToken)
	})

	t.Run("session revoked", func(t *testing.T) {
		svc, _, _, sessionRepo, _, _, _ := newTestService(t)
		revokedAt := time.Now()
		session := newSession(1, 5, time.Hour)
		session.RevokedAt = &revokedAt
		sessionRepo.onGetSessionByHash = func(ctx context.Context, hash string) (*userDB.UserSession, error) {
			return session, nil
		}

		_, err := svc.RefreshToken(context.Background(), &domain.RefreshTokenRequest{RefreshToken: "abc"})
		require.ErrorIs(t, err, ErrInvalidRefreshToken)
	})

	t.Run("session expired", func(t *testing.T) {
		svc, _, _, sessionRepo, _, _, _ := newTestService(t)
		sessionRepo.onGetSessionByHash = func(ctx context.Context, hash string) (*userDB.UserSession, error) {
			return newSession(1, 5, -time.Hour), nil
		}

		_, err := svc.RefreshToken(context.Background(), &domain.RefreshTokenRequest{RefreshToken: "abc"})
		require.ErrorIs(t, err, ErrInvalidRefreshToken)
	})

	t.Run("user not found", func(t *testing.T) {
		svc, _, userRepo, sessionRepo, _, _, _ := newTestService(t)
		sessionRepo.onGetSessionByHash = func(ctx context.Context, hash string) (*userDB.UserSession, error) {
			return newSession(1, 5, time.Hour), nil
		}
		userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
			return nil, dbutil.ErrNotFound
		}

		_, err := svc.RefreshToken(context.Background(), &domain.RefreshTokenRequest{RefreshToken: "abc"})
		require.ErrorIs(t, err, ErrInvalidRefreshToken)
	})

	t.Run("rotation failed", func(t *testing.T) {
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
		appErr := apperror.AsAppError(err)
		require.Equal(t, apperror.ErrCodeDBError, appErr.Code)
		require.Equal(t, "更新登录会话失败", appErr.Message)
	})
}

func TestLogout(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, _, _, sessionRepo, _, _, _ := newTestService(t)
		var revokedHash string
		sessionRepo.onRevokeByHash = func(ctx context.Context, hash string, revokedAt time.Time) error {
			revokedHash = hash
			return nil
		}

		err := svc.Logout(context.Background(), "refresh-token-abc")
		require.NoError(t, err)
		require.NotEmpty(t, revokedHash)
	})
}

func TestCleanupExpiredRefreshTokens(t *testing.T) {
	t.Run("loops until batch below limit", func(t *testing.T) {
		svc, _, _, sessionRepo, _, _, _ := newTestService(t)
		var calls int
		sessionRepo.onDeleteExpired = func(ctx context.Context, before time.Time, limit int) (int64, error) {
			calls++
			if calls == 1 {
				return int64(refreshTokenCleanupBatch), nil
			}
			return 5, nil
		}

		require.NoError(t, svc.cleanupExpiredRefreshTokens(context.Background()))
		require.Equal(t, 2, calls)
	})

	t.Run("propagates error", func(t *testing.T) {
		svc, _, _, sessionRepo, _, _, _ := newTestService(t)
		sessionRepo.onDeleteExpired = func(ctx context.Context, before time.Time, limit int) (int64, error) {
			return 0, errors.New("redis down")
		}

		require.EqualError(t, svc.cleanupExpiredRefreshTokens(context.Background()), "redis down")
	})
}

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
