package di

import (
	"context"
	"testing"

	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	userDomain "github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/apperror"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/require"
)

// stubBinder 最小 SystemBinder 替身。
type stubBinder struct{}

func (stubBinder) Bind(context.Context, string, string, string) (any, *apperror.AppError) {
	return nil, nil
}

// TestBindersRejectsUnknownSysCode 绑定注册表的 key 必须属于凭证命名空间。
// 回归：constants 与 extsysuser 两套 sysCode 曾失配，导致「绑定成功但解析不到（未绑定）」
// 且无编译期保护。
func TestBindersRejectsUnknownSysCode(t *testing.T) {
	ctx := &Context{binders: map[string]userDomain.SystemBinder{}}
	ctx.ProvideBinder("not-a-real-syscode", stubBinder{})

	_, err := ctx.Binders()
	require.ErrorContains(t, err, "不在凭证命名空间内")
}

// TestBindersReportsMissingRequired 必需系统缺提供方时必须报错（由组合根转为启动失败），
// 而不是等到用户发起绑定时才返回「不支持的系统类型」。
func TestBindersReportsMissingRequired(t *testing.T) {
	ctx := &Context{binders: map[string]userDomain.SystemBinder{}}
	ctx.ProvideBinder(extSysUserCache.DormSysCode, stubBinder{})

	got, err := ctx.Binders(extSysUserCache.DormSysCode)
	require.NoError(t, err)
	require.Len(t, got, 1)

	_, err = ctx.Binders(extSysUserCache.DormSysCode, extSysUserCache.JwxtSysCode)
	require.ErrorContains(t, err, extSysUserCache.JwxtSysCode)
}

// TestMissingSlotsListsUnfilledCapabilities 未填充的跨模块能力槽位必须被列出（启动期诊断）。
func TestMissingSlotsListsUnfilledCapabilities(t *testing.T) {
	ctx := &Context{}
	require.Len(t, ctx.missingSlots(), 4)

	ctx.JwxtSvc = &jwxtApp.Service{}
	missing := ctx.missingSlots()
	require.NotContains(t, missing, "JwxtSvc")
	require.Contains(t, missing, "VpnCasSvc")
}
