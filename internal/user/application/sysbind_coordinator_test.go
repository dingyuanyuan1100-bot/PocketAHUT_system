package application

import (
	"context"
	"testing"

	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/stretchr/testify/require"
)

// newEmptyCoordinator 构造空注册表的绑定编排器（仅验证分发与守卫分支）。
func newEmptyCoordinator(t *testing.T) *BindCoordinator {
	t.Helper()
	svc, _, _, _, _, _, _ := newTestService(t)
	return NewBindCoordinator(svc, nil)
}

func TestBindCoordinatorUnsupportedSysCode(t *testing.T) {
	c := newEmptyCoordinator(t)
	_, appErr := c.Bind(context.Background(), "5", &domain.BindRequest{SysCode: "unknown", Account: "a", Password: "p"})
	require.NotNil(t, appErr)
	require.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}

func TestBindCoordinatorDormNotInitialized(t *testing.T) {
	c := newEmptyCoordinator(t)
	_, appErr := c.Bind(context.Background(), "5", &domain.BindRequest{SysCode: "dorm", Account: "a", Password: "p"})
	require.NotNil(t, appErr)
	require.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}

func TestBindCoordinatorChaoxingNotInitialized(t *testing.T) {
	c := newEmptyCoordinator(t)
	_, appErr := c.Bind(context.Background(), "5", &domain.BindRequest{SysCode: "chaoxing", Account: "a", Password: "p"})
	require.NotNil(t, appErr)
	require.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}

func TestBindCoordinatorJwxtNotInitialized(t *testing.T) {
	c := newEmptyCoordinator(t)
	_, appErr := c.Bind(context.Background(), "5", &domain.BindRequest{SysCode: "jwxt", Account: "a", Password: "p"})
	require.NotNil(t, appErr)
	require.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}

func TestBindCoordinatorVpnCasNotInitialized(t *testing.T) {
	c := newEmptyCoordinator(t)
	_, appErr := c.Bind(context.Background(), "5", &domain.BindRequest{SysCode: "vpncas", Account: "a", Password: "p"})
	require.NotNil(t, appErr)
	require.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}
