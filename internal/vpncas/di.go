// Package vpncas 提供 VPN 协议内核（会话、Cookie 同步、代理重试）与 CAS 协调。
package vpncas

import (
	"context"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/di"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/internal/vpncas/cas"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/router"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

// Module 装配 VPN/CAS 协议内核：CasClient、VpnCasSvc 与智慧校园绑定能力。
//
// 无路由，只对外提供协议能力，因此必须排在所有消费方之前
// （教务/电费/校园网/新闻/88wise 都依赖 CasClient 或 VpnCasSvc）。
type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	transport := ctx.ClientFactory.SharedTransport()
	ctx.CasClient = cas.NewCasClient(transport, client.CasLoginURL)
	ctx.VpnCasSvc = vpncasApp.NewService(
		NewVpnCasClient(transport, ctx.Config.Client.HTTPProxy),
		ctx.CasClient,
		ctx.CredResolver,
		ctx.Repos.ExtSysUserCred,
	)
	ctx.ProvideBinder(extSysUserCache.VpnCasSysCode, vpnCasBinder{ctx.VpnCasSvc})
	return nil
}

// vpnCasBinder 把 VPN 绑定能力适配为 userDomain.SystemBinder。
type vpnCasBinder struct{ svc *vpncasApp.Service }

func (b vpnCasBinder) Bind(ctx context.Context, userID, account, password string) (any, *apperror.AppError) {
	return b.svc.Bind(ctx, userID, account, password)
}
