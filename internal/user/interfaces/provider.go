package interfaces

import (
	"context"

	chaoxingApp "github.com/domye/campus/internal/chaoxing/application"
	dormApp "github.com/domye/campus/internal/dorm/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/internal/user/domain"
	userApp "github.com/domye/campus/internal/user/application"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/router"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	userDB "github.com/domye/campus/storage/database/user"
)

// ProvideDeps 聚合 user 模块 Provide 所需的所有依赖。
type ProvideDeps struct {
	Recorder           shared.Recorder
	MailSvc            *mail.Service
	DormSvc            *dormApp.Service
	JwxtSvc            *jwxtApp.Service
	VpnCasSvc          *vpncasApp.Service
	ChaoxingSvc        *chaoxingApp.Service
	Shutdown           chan struct{}
	UserRepo           *userDB.UserRepo
	UserSessionRepo    *userDB.UserSessionRepo
	UserTaskConfigRepo *userDB.UserTaskConfigRepo
	ExtSysUserRepo     *extSysUserDB.ExtUserRepo
	JWTSecret          string
}

func Provide(deps *ProvideDeps) router.Registrant {
	svc := userApp.NewService(userApp.ServiceDeps{
		Recorder:           deps.Recorder,
		MailSvc:            deps.MailSvc,
		UserRepo:           deps.UserRepo,
		UserSessionRepo:    deps.UserSessionRepo,
		UserTaskConfigRepo: deps.UserTaskConfigRepo,
		ExtSysUserRepo:     deps.ExtSysUserRepo,
		JWTSecret:          deps.JWTSecret,
	})
	gopool.Go(func() { svc.StartAuthTokenCleanup(deps.Shutdown) })

	binders := buildBinders(deps)
	coordinator := userApp.NewBindCoordinator(svc, binders)

	return RegisterRoutes(
		NewHandler(svc, deps.MailSvc),
		NewSysBindHandler(svc, coordinator),
	)
}

// buildBinders 按 sysCode 组装 SystemBinder 注册表。
func buildBinders(deps *ProvideDeps) map[string]domain.SystemBinder {
	return map[string]domain.SystemBinder{
		constants.DormSysCode: &dormBinderAdapter{deps.DormSvc},
		constants.JwxtSysCode: &jwxtBinderAdapter{deps.JwxtSvc},
		constants.ChaoxingSysCode: &chaoxingBinderAdapter{deps.ChaoxingSvc},
		constants.VpnCasSysCode: &vpnCasBinderAdapter{deps.VpnCasSvc},
	}
}

// ---------- 适配器：将各模块差异化的 Bind 签名统一为 domain.SystemBinder ----------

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
