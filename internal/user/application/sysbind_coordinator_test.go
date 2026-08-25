package application

import (
	"github.com/domye/campus/internal/user/domain"
	"context"
	"testing"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/constants"
	"github.com/stretchr/testify/require"
)

// newEmptyCoordinator 构造全部下游服务为 nil 的绑定编排器（仅验证分发与守卫分支）。
func newEmptyCoordinator(t *testing.T) *BindCoordinator {
	t.Helper()
	svc, _, _, _, _, _, _ := newTestService(t)
	return NewBindCoordinator(svc, nil, nil, nil, nil)
}

func TestBindCoordinatorUnsupportedSysCode(t *testing.T) {
	c := newEmptyCoordinator(t)
	_, appErr := c.Bind(context.Background(), "5", &domain.BindRequest{SysCode: "unknown", Account: "a", Password: "p"})
	require.NotNil(t, appErr)
	require.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}

func TestBindCoordinatorDormNotInitialized(t *testing.T) {
	c := newEmptyCoordinator(t)
	_, appErr := c.Bind(context.Background(), "5", &domain.BindRequest{SysCode: constants.DormSysCode, Account: "a", Password: "p"})
	require.NotNil(t, appErr)
	require.Equal(t, apperror.ErrCodeInternal, appErr.Code)
	require.Contains(t, appErr.Message, "宿舍服务未初始化")
}

func TestBindCoordinatorChaoxingNotInitialized(t *testing.T) {
	c := newEmptyCoordinator(t)
	_, appErr := c.Bind(context.Background(), "5", &domain.BindRequest{SysCode: constants.ChaoxingSysCode, Account: "a", Password: "p"})
	require.NotNil(t, appErr)
	require.Equal(t, apperror.ErrCodeInternal, appErr.Code)
	require.Contains(t, appErr.Message, "学习通服务未初始化")
}

func TestBindCoordinatorJwxtNotInitialized(t *testing.T) {
	c := newEmptyCoordinator(t)
	_, appErr := c.Bind(context.Background(), "5", &domain.BindRequest{SysCode: constants.JwxtSysCode, Account: "a", Password: "p"})
	require.NotNil(t, appErr)
	require.Equal(t, apperror.ErrCodeInternal, appErr.Code)
	require.Contains(t, appErr.Message, "教务服务未初始化")
}

func TestBindCoordinatorVpnCasNotInitialized(t *testing.T) {
	c := newEmptyCoordinator(t)
	_, appErr := c.Bind(context.Background(), "5", &domain.BindRequest{SysCode: constants.VpnCasSysCode, Account: "a", Password: "p"})
	require.NotNil(t, appErr)
	require.Equal(t, apperror.ErrCodeInternal, appErr.Code)
	require.Contains(t, appErr.Message, "智慧校园服务未初始化")
}
