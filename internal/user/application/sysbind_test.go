package application

import (
	"context"
	"errors"
	"testing"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/require"
)

func boolPtr(b bool) *bool { return &b }

func TestListSysBindsSuccess(t *testing.T) {
	svc, _, _, _, extRepo, _, _ := newTestService(t)
	extRepo.onListByUserID = func(ctx context.Context, userID string) ([]extSysUserDB.SysUser, error) {
		require.Equal(t, "5", userID)
		return []extSysUserDB.SysUser{
			{UserID: "5", SysCode: "jwxt", Username: "20260001", VpnEnabled: boolPtr(true), CreatedAt: 100, LastLoginAt: 200},
			{UserID: "5", SysCode: "dorm", Username: "dormacc", CreatedAt: 300},
		}, nil
	}

	vos, err := svc.ListSysBinds(context.Background(), "5")
	require.NoError(t, err)
	require.Len(t, vos, 2)
	require.Equal(t, "jwxt", vos[0].SysCode)
	require.Equal(t, "20260001", vos[0].Username)
	require.Equal(t, true, *vos[0].VpnEnabled)
	require.Equal(t, 100, vos[0].CreatedAt)
}

func TestListSysBindsError(t *testing.T) {
	svc, _, _, _, extRepo, _, _ := newTestService(t)
	extRepo.onListByUserID = func(ctx context.Context, userID string) ([]extSysUserDB.SysUser, error) {
		return nil, errors.New("db down")
	}

	_, err := svc.ListSysBinds(context.Background(), "5")
	require.EqualError(t, err, "db down")
}

func TestDeleteSysBind(t *testing.T) {
	svc, _, _, _, extRepo, _, _ := newTestService(t)
	var gotUser, gotCode string
	extRepo.onDelete = func(ctx context.Context, userID, sysCode string) error {
		gotUser, gotCode = userID, sysCode
		return nil
	}

	require.NoError(t, svc.DeleteSysBind(context.Background(), "5", "dorm"))
	require.Equal(t, "5", gotUser)
	require.Equal(t, "dorm", gotCode)
}

func TestCheckBindStatusBound(t *testing.T) {
	svc, _, _, _, extRepo, _, _ := newTestService(t)
	extRepo.onGetByUserID = func(ctx context.Context, userID, sysCode string) (*extSysUserDB.SysUser, error) {
		return &extSysUserDB.SysUser{UserID: userID, SysCode: sysCode}, nil
	}

	require.NoError(t, svc.CheckBindStatus(context.Background(), "5", "jwxt"))
}

func TestCheckBindStatusNotBound(t *testing.T) {
	svc, _, _, _, extRepo, _, _ := newTestService(t)
	extRepo.onGetByUserID = func(ctx context.Context, userID, sysCode string) (*extSysUserDB.SysUser, error) {
		return nil, dbutil.ErrNotFound
	}

	err := svc.CheckBindStatus(context.Background(), "5", "jwxt")
	require.Equal(t, apperror.ErrCodeNotBound, apperror.AsAppError(err).Code)
}

func TestToggleVpnEnabled(t *testing.T) {
	svc, _, _, _, extRepo, _, _ := newTestService(t)
	var gotUser, gotCode string
	var gotEnabled *bool
	extRepo.onUpdateVpn = func(ctx context.Context, userID, sysCode string, enabled *bool) error {
		gotUser, gotCode, gotEnabled = userID, sysCode, enabled
		return nil
	}

	require.NoError(t, svc.ToggleVpnEnabled(context.Background(), "5", true))
	require.Equal(t, "5", gotUser)
	require.Equal(t, extSysUserCache.JwxtSysCode, gotCode)
	require.NotNil(t, gotEnabled)
	require.True(t, *gotEnabled)
}

func TestToggleVpnEnabledFalse(t *testing.T) {
	svc, _, _, _, extRepo, _, _ := newTestService(t)
	var gotEnabled *bool
	extRepo.onUpdateVpn = func(ctx context.Context, userID, sysCode string, enabled *bool) error {
		gotEnabled = enabled
		return nil
	}

	require.NoError(t, svc.ToggleVpnEnabled(context.Background(), "5", false))
	require.NotNil(t, gotEnabled)
	require.False(t, *gotEnabled)
}
