// Package vpncas 提供 VPN 协议内核（会话、Cookie 同步、代理重试）与 CAS 协调。
package vpncas

import (
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/di"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/internal/vpncas/cas"
	"github.com/domye/campus/router"
)

// Module 装配 VPN/CAS 协议内核：CasClient、VpnCasSvc。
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
	return nil
}
