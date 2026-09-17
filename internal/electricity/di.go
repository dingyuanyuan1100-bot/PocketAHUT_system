package electricity

import (
	"github.com/domye/campus/internal/di"
	electricityApp "github.com/domye/campus/internal/electricity/application"
	electricityIF "github.com/domye/campus/internal/electricity/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	elecClient := ctx.ClientFactory.NewElectricityClient(
		ctx.Repos.ExtSysUserCred,
		ctx.CredResolver,
		ctx.CasClient,
	)
	svc := electricityApp.NewService(elecClient, ctx.Repos.Dorm)
	// 对外暴露：路由 + schedule 的定时任务（凭证授权来自智慧校园绑定，故不登记 binder）。
	ctx.ElectricitySvc = svc
	return []router.Registrant{electricityIF.Provide(svc)}
}
