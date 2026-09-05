package interfaces

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/domye/campus/pkg/password"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
)

func requireServerStorageFailure(t *testing.T, status int, resp *apiResp, secret string) {
	t.Helper()
	require.Equal(t, http.StatusInternalServerError, status)
	require.Equal(t, "DB_ERROR", resp.ErrorCode)
	require.NotContains(t, resp.Message, secret)
}

func TestStorageStandingRegisterDBFailure(t *testing.T) {
	h, _, userRepo, _, _, _, cacheRepo := newTestHandler(t)
	storeEmailCode(t, cacheRepo, "a@b.com", "123456")
	userRepo.onCreateUser = func(context.Context, *userDB.User) error {
		return errors.New("db down: private-db-detail")
	}

	w, resp := perform(h.Register, http.MethodPost, "/user/register",
		strings.NewReader(`{"username":"alice","password":"secret123","email":"a@b.com","verify_code":"123456"}`))
	requireServerStorageFailure(t, w.Code, resp, "private-db-detail")
}

func TestStorageStandingEmailLoginDBFailure(t *testing.T) {
	h, _, userRepo, _, _, _, cacheRepo := newTestHandler(t)
	storeEmailCode(t, cacheRepo, "a@b.com", "123456")
	userRepo.onGetUserByEmail = func(context.Context, string) (*userDB.User, error) {
		return nil, errors.New("db down: private-db-detail")
	}

	w, resp := perform(h.EmailLogin, http.MethodPost, "/user/email/login",
		strings.NewReader(`{"email":"a@b.com","verify_code":"123456"}`))
	requireServerStorageFailure(t, w.Code, resp, "private-db-detail")
}

func TestStorageStandingLoginDBFailure(t *testing.T) {
	h, _, userRepo, _, _, _, _ := newTestHandler(t)
	userRepo.onGetUserByUsername = func(context.Context, string) (*userDB.User, error) {
		return nil, errors.New("db down: private-db-detail")
	}

	w, resp := perform(h.Login, http.MethodPost, "/user/login",
		strings.NewReader(`{"username":"alice","password":"secret123"}`))
	requireServerStorageFailure(t, w.Code, resp, "private-db-detail")
}

func TestStorageStandingLoginSessionCreateFailure(t *testing.T) {
	h, _, userRepo, sessionRepo, _, _, _ := newTestHandler(t)
	hash, err := password.HashPassword("secret123")
	require.NoError(t, err)
	userRepo.onGetUserByUsername = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice", Password: &hash}, nil
	}
	sessionRepo.onCreateSession = func(context.Context, *userDB.UserSession) error {
		return errors.New("session store down: private-session-detail")
	}

	w, resp := perform(h.Login, http.MethodPost, "/user/login",
		strings.NewReader(`{"username":"alice","password":"secret123"}`))
	requireServerStorageFailure(t, w.Code, resp, "private-session-detail")
}

func TestStorageStandingRefreshLookupFailure(t *testing.T) {
	h, _, _, sessionRepo, _, _, _ := newTestHandler(t)
	sessionRepo.onGetSessionByHash = func(context.Context, string) (*userDB.UserSession, error) {
		return nil, errors.New("session store down: private-session-detail")
	}

	w, resp := perform(h.RefreshToken, http.MethodPost, "/user/token/refresh",
		strings.NewReader(`{"refresh_token":"tok"}`))
	requireServerStorageFailure(t, w.Code, resp, "private-session-detail")
}

func TestStorageStandingRefreshRotationFailure(t *testing.T) {
	h, _, userRepo, sessionRepo, _, _, _ := newTestHandler(t)
	sessionRepo.onGetSessionByHash = func(context.Context, string) (*userDB.UserSession, error) {
		return &userDB.UserSession{ID: 1, UserID: 1, ExpiresAt: time.Now().Add(time.Hour)}, nil
	}
	userRepo.onGetUserByID = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice"}, nil
	}
	sessionRepo.onRotateSession = func(context.Context, int, string, string, time.Time, time.Time) error {
		return errors.New("session rotate down: private-session-detail")
	}

	w, resp := perform(h.RefreshToken, http.MethodPost, "/user/token/refresh",
		strings.NewReader(`{"refresh_token":"tok"}`))
	requireServerStorageFailure(t, w.Code, resp, "private-session-detail")
}

func TestStorageStandingLogoutFailure(t *testing.T) {
	h, _, _, sessionRepo, _, _, _ := newTestHandler(t)
	sessionRepo.onRevokeByHash = func(context.Context, string, time.Time) error {
		return errors.New("session revoke down: private-session-detail")
	}

	w, resp := perform(h.Logout, http.MethodPost, "/user/logout",
		strings.NewReader(`{"refresh_token":"tok"}`))
	requireServerStorageFailure(t, w.Code, resp, "private-session-detail")
}

func TestStorageStandingBindEmailDBFailure(t *testing.T) {
	h, _, userRepo, _, _, _, cacheRepo := newTestHandler(t)
	storeEmailCode(t, cacheRepo, "a@b.com", "123456")
	userRepo.onUpdateEmail = func(context.Context, int, *string) error {
		return errors.New("db down: private-db-detail")
	}

	w, resp := perform(h.BindEmail, http.MethodPost, "/user/email/bind",
		strings.NewReader(`{"email":"a@b.com","verify_code":"123456"}`))
	requireServerStorageFailure(t, w.Code, resp, "private-db-detail")
}

func TestStorageStandingUpdateProfileDBFailure(t *testing.T) {
	h, _, userRepo, _, _, _, _ := newTestHandler(t)
	userRepo.onUpdateProfile = func(context.Context, int, map[string]any) error {
		return errors.New("db down: private-db-detail")
	}

	w, resp := perform(h.UpdateProfile, http.MethodPut, "/user/profile",
		strings.NewReader(`{"qq_number":"12345","username":"alice"}`))
	requireServerStorageFailure(t, w.Code, resp, "private-db-detail")
}

func TestStorageStandingSysStatusDBFailure(t *testing.T) {
	_, h, _, _, extRepo, _, _ := newTestHandler(t)
	extRepo.onGetByUserID = func(context.Context, string, string) (*extSysUserDB.SysUser, error) {
		return nil, errors.New("db down: private-db-detail")
	}

	w, resp := perform(h.SysStatus, http.MethodGet, "/user/sys/status?sys_code=jwxt", nil)
	requireServerStorageFailure(t, w.Code, resp, "private-db-detail")
}

func TestStorageStandingSysUnbindDBFailure(t *testing.T) {
	_, h, _, _, extRepo, _, _ := newTestHandler(t)
	extRepo.onDelete = func(context.Context, string, string) error {
		return errors.New("db down: private-db-detail")
	}

	w, resp := perform(h.SysUnbind, http.MethodPost, "/user/sys/unbind",
		strings.NewReader(`{"sys_code":"jwxt"}`))
	requireServerStorageFailure(t, w.Code, resp, "private-db-detail")
}

func TestStorageStandingSysVpnToggleDBFailure(t *testing.T) {
	_, h, _, _, extRepo, _, _ := newTestHandler(t)
	extRepo.onUpdateVpn = func(context.Context, string, string, *bool) error {
		return errors.New("db down: private-db-detail")
	}

	w, resp := perform(h.SysVpnToggle, http.MethodPut, "/user/sys/vpn",
		strings.NewReader(`{"enabled":true}`))
	requireServerStorageFailure(t, w.Code, resp, "private-db-detail")
}
