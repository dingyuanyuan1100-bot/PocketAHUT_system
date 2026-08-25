package application

import (
	"context"

	chaoxingApp "github.com/domye/campus/internal/chaoxing/application"
	dormApp "github.com/domye/campus/internal/dorm/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/internal/user/domain"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/constants"
)

// BindCoordinator 跨系统绑定编排器：按系统代码将绑定请求分发到对应模块的 Service。
type BindCoordinator struct {
	svc         *Service
	dormSvc     *dormApp.Service
	jwxtSvc     *jwxtApp.Service
	vpnCasSvc   *vpncasApp.Service
	chaoxingSvc *chaoxingApp.Service
}

// NewBindCoordinator 创建绑定编排器。
func NewBindCoordinator(svc *Service, dormSvc *dormApp.Service, jwxtSvc *jwxtApp.Service, vpnCasSvc *vpncasApp.Service, chaoxingSvc *chaoxingApp.Service) *BindCoordinator {
	return &BindCoordinator{
		svc:         svc,
		dormSvc:     dormSvc,
		jwxtSvc:     jwxtSvc,
		vpnCasSvc:   vpnCasSvc,
		chaoxingSvc: chaoxingSvc,
	}
}

// Bind 按系统代码分发绑定请求。支持并发调用（下游 Service 自身线程安全）。
func (c *BindCoordinator) Bind(ctx context.Context, userID string, req *domain.BindRequest) (any, *apperror.AppError) {
	switch req.SysCode {
	case constants.DormSysCode:
		if c.dormSvc == nil {
			return nil, apperror.NewAppError(apperror.ErrCodeInternal, "宿舍服务未初始化")
		}
		appResult, appErr := c.dormSvc.BindDorm(ctx, userID, req.Account, req.Password)
		if appErr != nil {
			return nil, appErr
		}
		return appResult, nil

	case constants.ChaoxingSysCode:
		if c.chaoxingSvc == nil {
			return nil, apperror.NewAppError(apperror.ErrCodeInternal, "学习通服务未初始化")
		}
		if err := c.chaoxingSvc.BindChaoxing(ctx, userID, req.Account, req.Password); err != nil {
			return nil, apperror.NewAppError(apperror.ErrCodeBindFailed, "绑定失败: "+err.Error())
		}
		return map[string]any{"message": "绑定成功"}, nil

	case constants.JwxtSysCode:
		if c.jwxtSvc == nil {
			return nil, apperror.NewAppError(apperror.ErrCodeInternal, "教务服务未初始化")
		}
		result, err := c.jwxtSvc.BindJwxt(ctx, userID, req.Account, req.Password)
		if err != nil {
			return nil, apperror.NewAppError(apperror.ErrCodeBindFailed, "绑定失败: "+err.Error())
		}
		return result, nil

	case constants.VpnCasSysCode:
		if c.vpnCasSvc == nil {
			return nil, apperror.NewAppError(apperror.ErrCodeInternal, "智慧校园服务未初始化")
		}
		appResult, appErr := c.vpnCasSvc.Bind(ctx, userID, req.Account, req.Password)
		if appErr != nil {
			return nil, appErr
		}
		return appResult, nil

	default:
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "不支持的系统类型")
	}
}
