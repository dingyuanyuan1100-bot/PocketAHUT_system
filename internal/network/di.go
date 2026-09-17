package network

import (
	"github.com/domye/campus/internal/di"
	networkApp "github.com/domye/campus/internal/network/application"
	networkIF "github.com/domye/campus/internal/network/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	svc := networkApp.NewService(
		networkApp.NewDrComAdapter(ctx.VpnCasSvc),
		ctx.CredResolver,
		ctx.Repos.ExtSysUserCred,
	)
	// Dr.COM 会话由 vpncas 深操作持久化，本模块无独立对外能力。
	return []router.Registrant{networkIF.Provide(svc)}
}
