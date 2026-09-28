package jwxt

import (
	"context"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/di"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	jwxtIF "github.com/domye/campus/internal/jwxt/interfaces"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	svc := jwxtApp.NewService(
		ctx.ClientFactory.NewJwxtClient(),
		ctx.VpnCasSvc,
		jwxtApp.NewJwxtAdapter(ctx.VpnCasSvc),
		jwxtApp.NewJwxtAppAdapter(ctx.VpnCasSvc),
		ctx.Repos.ExtSysUserCred,
		ctx.Repos.JwxtCache,
		ctx.Config.Client.JwxtVpnEnabled,
		ctx.Recorder,
	)
	ctx.JwxtSvc = svc
	ctx.ProvideBinder(credential.JwxtSysCode, jwxtBinder{svc})
	return []router.Registrant{jwxtIF.Provide(svc)}
}

// jwxtBinder 把教务绑定能力适配为 userDomain.SystemBinder。
type jwxtBinder struct{ svc *jwxtApp.Service }

func (b jwxtBinder) Bind(ctx context.Context, userID, account, password string) (any, *apperror.AppError) {
	result, err := b.svc.BindJwxt(ctx, userID, account, password)
	if err != nil {
		return nil, apperror.NewAppError(apperror.ErrCodeBindFailed, "绑定失败: "+err.Error())
	}
	return result, nil
}
