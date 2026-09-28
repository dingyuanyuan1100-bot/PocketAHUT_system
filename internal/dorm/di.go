package dorm

import (
	"context"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/di"
	dormApp "github.com/domye/campus/internal/dorm/application"
	dormIF "github.com/domye/campus/internal/dorm/interfaces"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	svc := dormApp.NewService(
		ctx.Config,
		ctx.ClientFactory.NewDormClient(),
		ctx.Recorder,
		ctx.Repos.Dorm,
		ctx.Repos.ExtSysUserCred,
	)
	ctx.ProvideBinder(credential.DormSysCode, dormBinder{svc})
	return []router.Registrant{dormIF.Provide(svc)}
}

// dormBinder 把晚寝绑定能力适配为 userDomain.SystemBinder。
type dormBinder struct{ svc *dormApp.Service }

func (b dormBinder) Bind(ctx context.Context, userID, account, password string) (any, *apperror.AppError) {
	return b.svc.BindDorm(ctx, userID, account, password)
}
