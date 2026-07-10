package service

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/domye/campus/types"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type fakeAuthTokenStore struct {
	sessions             map[string]*userDB.UserSession
	users                map[int]*userDB.User
	deleteExpiredCalls   []deleteExpiredCall
	deleteExpiredResults []int64
}

type authTokenStoreFunc struct {
	revokeUserSessionsByUserID func(context.Context, int, time.Time) error
}

func (s authTokenStoreFunc) CreateUserSession(context.Context, *userDB.UserSession) error {
	return nil
}

func (s authTokenStoreFunc) GetUserSessionByRefreshTokenHash(context.Context, string) (*userDB.UserSession, error) {
	return nil, gorm.ErrRecordNotFound
}

func (s authTokenStoreFunc) RotateUserSession(context.Context, int, string, string, time.Time, time.Time) error {
	return nil
}

func (s authTokenStoreFunc) RevokeUserSessionByRefreshTokenHash(context.Context, string, time.Time) error {
	return nil
}

func (s authTokenStoreFunc) RevokeUserSessionsByUserID(ctx context.Context, userID int, revokedAt time.Time) error {
	return s.revokeUserSessionsByUserID(ctx, userID, revokedAt)
}

func (s authTokenStoreFunc) DeleteExpiredUserSessions(context.Context, time.Time, int) (int64, error) {
	return 0, nil
}

func (s authTokenStoreFunc) GetUserByID(context.Context, string) (*userDB.User, error) {
	return nil, gorm.ErrRecordNotFound
}

type deleteExpiredCall struct {
	before time.Time
	limit  int
}

func newFakeAuthTokenStore() *fakeAuthTokenStore {
	return &fakeAuthTokenStore{
		sessions: make(map[string]*userDB.UserSession),
		users:    make(map[int]*userDB.User),
	}
}

func (s *fakeAuthTokenStore) CreateUserSession(_ context.Context, session *userDB.UserSession) error {
	cp := *session
	if cp.ID == 0 {
		cp.ID = len(s.sessions) + 1
	}
	s.sessions[cp.RefreshTokenHash] = &cp
	return nil
}

func (s *fakeAuthTokenStore) GetUserSessionByRefreshTokenHash(_ context.Context, hash string) (*userDB.UserSession, error) {
	session, ok := s.sessions[hash]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *session
	return &cp, nil
}

func (s *fakeAuthTokenStore) RotateUserSession(_ context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error {
	session, ok := s.sessions[oldHash]
	if !ok || session.ID != id || session.RevokedAt != nil {
		return gorm.ErrRecordNotFound
	}
	delete(s.sessions, oldHash)
	session.RefreshTokenHash = newHash
	session.ExpiresAt = expiresAt
	session.LastUsedAt = &usedAt
	s.sessions[newHash] = session
	return nil
}

func (s *fakeAuthTokenStore) RevokeUserSessionByRefreshTokenHash(_ context.Context, hash string, revokedAt time.Time) error {
	session, ok := s.sessions[hash]
	if !ok {
		return nil
	}
	session.RevokedAt = &revokedAt
	return nil
}

func (s *fakeAuthTokenStore) RevokeUserSessionsByUserID(_ context.Context, userID int, revokedAt time.Time) error {
	for _, session := range s.sessions {
		if session.UserID == userID && session.RevokedAt == nil {
			session.RevokedAt = &revokedAt
		}
	}
	return nil
}

func (s *fakeAuthTokenStore) DeleteExpiredUserSessions(_ context.Context, before time.Time, limit int) (int64, error) {
	s.deleteExpiredCalls = append(s.deleteExpiredCalls, deleteExpiredCall{before: before, limit: limit})
	if len(s.deleteExpiredResults) == 0 {
		return 0, nil
	}
	deleted := s.deleteExpiredResults[0]
	s.deleteExpiredResults = s.deleteExpiredResults[1:]
	return deleted, nil
}

func (s *fakeAuthTokenStore) GetUserByID(_ context.Context, id string) (*userDB.User, error) {
	for _, user := range s.users {
		if id == strconv.Itoa(user.ID) {
			cp := *user
			return &cp, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func timePtr(t time.Time) *time.Time {
	return &t
}

func setupAuthTokenServiceTest(t *testing.T) *fakeAuthTokenStore {
	t.Helper()
	config.SetForTesting(config.Config{
		Auth: config.AuthConfig{JWTSecret: "auth-token-test-secret"},
	})
	store := newFakeAuthTokenStore()
	restore := setAuthTokenStoreForTesting(store)
	t.Cleanup(restore)
	return store
}

func TestIssueAuthTokensCreatesAccessTokenAndStoredRefreshTokenHash(t *testing.T) {
	store := setupAuthTokenServiceTest(t)

	tokenPair, err := issueAuthTokens(context.Background(), &userDB.User{ID: 42, Username: "alice"})

	require.NoError(t, err)
	require.NotEmpty(t, tokenPair.AccessToken)
	require.NotEmpty(t, tokenPair.RefreshToken)

	claims, err := common.ParseToken(tokenPair.AccessToken)
	require.NoError(t, err)
	require.Equal(t, "42", claims.UserID)
	require.Equal(t, "alice", claims.Username)

	session := store.sessions[common.HashRefreshToken(tokenPair.RefreshToken)]
	require.NotNil(t, session)
	require.Equal(t, 42, session.UserID)
	require.NotContains(t, session.RefreshTokenHash, tokenPair.RefreshToken)
	require.WithinDuration(t, time.Now().Add(30*24*time.Hour), session.ExpiresAt, time.Minute)
}

func TestRefreshTokenRotatesRefreshTokenAndReturnsNewAccessToken(t *testing.T) {
	store := setupAuthTokenServiceTest(t)
	store.users[42] = &userDB.User{ID: 42, Username: "alice"}
	oldRefreshToken := "old-refresh-token"
	oldHash := common.HashRefreshToken(oldRefreshToken)
	store.sessions[oldHash] = &userDB.UserSession{
		ID:               7,
		UserID:           42,
		RefreshTokenHash: oldHash,
		ExpiresAt:        time.Now().Add(time.Hour),
	}

	resp, err := RefreshToken(context.Background(), &types.RefreshTokenRequest{RefreshToken: oldRefreshToken})

	require.NoError(t, err)
	require.NotEmpty(t, resp.Token)
	require.NotEmpty(t, resp.RefreshToken)
	require.NotEqual(t, oldRefreshToken, resp.RefreshToken)
	require.Nil(t, store.sessions[oldHash])

	newSession := store.sessions[common.HashRefreshToken(resp.RefreshToken)]
	require.NotNil(t, newSession)
	require.NotNil(t, newSession.LastUsedAt)

	claims, err := common.ParseToken(resp.Token)
	require.NoError(t, err)
	require.Equal(t, "42", claims.UserID)
	require.Equal(t, "alice", claims.Username)
}

func TestRefreshTokenRejectsInvalidExpiredAndRevokedSessions(t *testing.T) {
	tests := []struct {
		name    string
		session *userDB.UserSession
	}{
		{name: "unknown", session: nil},
		{name: "expired", session: &userDB.UserSession{ID: 1, UserID: 42, ExpiresAt: time.Now().Add(-time.Minute)}},
		{name: "revoked", session: &userDB.UserSession{ID: 1, UserID: 42, ExpiresAt: time.Now().Add(time.Hour), RevokedAt: timePtr(time.Now())}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := setupAuthTokenServiceTest(t)
			refreshToken := "refresh-token"
			if tt.session != nil {
				hash := common.HashRefreshToken(refreshToken)
				tt.session.RefreshTokenHash = hash
				store.sessions[hash] = tt.session
			}

			resp, err := RefreshToken(context.Background(), &types.RefreshTokenRequest{RefreshToken: refreshToken})

			require.Error(t, err)
			require.Nil(t, resp)
		})
	}
}

func TestRefreshTokenReturnsErrorWhenUserNoLongerExists(t *testing.T) {
	store := setupAuthTokenServiceTest(t)
	refreshToken := "refresh-token"
	hash := common.HashRefreshToken(refreshToken)
	store.sessions[hash] = &userDB.UserSession{
		ID:               1,
		UserID:           42,
		RefreshTokenHash: hash,
		ExpiresAt:        time.Now().Add(time.Hour),
	}

	resp, err := RefreshToken(context.Background(), &types.RefreshTokenRequest{RefreshToken: refreshToken})

	require.Error(t, err)
	require.Nil(t, resp)
}

func TestLogoutRevokesRefreshToken(t *testing.T) {
	store := setupAuthTokenServiceTest(t)
	refreshToken := "refresh-token"
	hash := common.HashRefreshToken(refreshToken)
	store.sessions[hash] = &userDB.UserSession{
		ID:               1,
		UserID:           42,
		RefreshTokenHash: hash,
		ExpiresAt:        time.Now().Add(time.Hour),
	}

	err := Logout(context.Background(), refreshToken)

	require.NoError(t, err)
	require.NotNil(t, store.sessions[hash].RevokedAt)
}

func TestCleanupExpiredRefreshTokensUsesRetentionWindowAndBatches(t *testing.T) {
	store := setupAuthTokenServiceTest(t)
	store.deleteExpiredResults = []int64{1000, 1000, 20, 0}

	err := cleanupExpiredRefreshTokens(context.Background(), 7*24*time.Hour, 1000)

	require.NoError(t, err)
	require.Len(t, store.deleteExpiredCalls, 3)
	for _, call := range store.deleteExpiredCalls {
		require.Equal(t, 1000, call.limit)
		require.WithinDuration(t, time.Now().Add(-7*24*time.Hour), call.before, time.Minute)
	}
}

func TestRevokeUserSessionsIgnoresStoreErrorsForPasswordChanges(t *testing.T) {
	restore := setAuthTokenStoreForTesting(authTokenStoreFunc{
		revokeUserSessionsByUserID: func(context.Context, int, time.Time) error {
			return errors.New("store unavailable")
		},
	})
	t.Cleanup(restore)

	require.NotPanics(t, func() {
		revokeUserSessionsAfterPasswordChange(context.Background(), 42)
	})
}
