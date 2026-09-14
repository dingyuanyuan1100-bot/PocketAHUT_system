package di

import (
	"context"

	chaoxingApp "github.com/domye/campus/internal/chaoxing/application"
	dormApp "github.com/domye/campus/internal/dorm/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	userDomain "github.com/domye/campus/internal/user/domain"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/apperror"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

// buildBinders 按 sysCode 组装各模块的外部系统绑定能力，统一为 userDomain.SystemBinder。
// 适配器把各模块差异化的 Bind 签名收敛到统一接口，使 user 模块不依赖这些模块。
func buildBinders(
	dormSvc *dormApp.Service,
	jwxtSvc *jwxtApp.Service,
	chaoxingSvc *chaoxingApp.Service,
	vpnCasSvc *vpncasApp.Service,
) map[string]userDomain.SystemBinder {
	return map[string]userDomain.SystemBinder{
		extSysUserCache.DormSysCode:     &dormBinderAdapter{dormSvc},
		extSysUserCache.JwxtSysCode:     &jwxtBinderAdapter{jwxtSvc},
		extSysUserCache.ChaoxingSysCode: &chaoxingBinderAdapter{chaoxingSvc},
		extSysUserCache.VpnCasSysCode:   &vpnCasBinderAdapter{vpnCasSvc},
	}
}

// ---------- 适配器：将各模块差异化的 Bind 签名统一为 userDomain.SystemBinder ----------

type dormBinderAdapter struct{ svc *dormApp.Service }

func (a *dormBinderAdapter) Bind(ctx context.Context, userID, account, password string) (any, *apperror.AppError) {
	return a.svc.BindDorm(ctx, userID, account, password)
}

type jwxtBinderAdapter struct{ svc *jwxtApp.Service }

func (a *jwxtBinderAdapter) Bind(ctx context.Context, userID, account, password string) (any, *apperror.AppError) {
	result, err := a.svc.BindJwxt(ctx, userID, account, password)
	if err != nil {
		return nil, apperror.NewAppError(apperror.ErrCodeBindFailed, "绑定失败: "+err.Error())
	}
	return result, nil
}

type chaoxingBinderAdapter struct{ svc *chaoxingApp.Service }

func (a *chaoxingBinderAdapter) Bind(ctx context.Context, userID, account, password string) (any, *apperror.AppError) {
	if err := a.svc.BindChaoxing(ctx, userID, account, password); err != nil {
		return nil, apperror.NewAppError(apperror.ErrCodeBindFailed, "绑定失败: "+err.Error())
	}
	return map[string]any{"message": "绑定成功"}, nil
}

type vpnCasBinderAdapter struct{ svc *vpncasApp.Service }

func (a *vpnCasBinderAdapter) Bind(ctx context.Context, userID, account, password string) (any, *apperror.AppError) {
	return a.svc.Bind(ctx, userID, account, password)
}
