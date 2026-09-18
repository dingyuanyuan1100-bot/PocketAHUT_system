package dpai

import (
	dpaiApp "github.com/domye/campus/internal/dpai/application"
	dpaiIF "github.com/domye/campus/internal/dpai/interfaces"
	dpaiInfra "github.com/domye/campus/internal/dpai/infrastructure"
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	// 安工小智上游为校内域名，恒经智慧校园 VPN 隧道（每用户智慧校园会话）访问。
	rt := dpaiInfra.NewVPNTransport(ctx.ClientFactory.SharedTransport(), ctx.VpnCasSvc, ctx.CredResolver)
	dc := dpaiInfra.NewAdapter(ctx.ClientFactory.SharedTransport(), rt, ctx.Config.Client.HTTPProxy, ctx.Config.Dpai.BaseURL, ctx.Config.Dpai.AccessToken, ctx.Config.Dpai.AppID)
	svc := dpaiApp.NewService(dc, ctx.Repos.DpaiSession, ctx.Config.Dpai.SystemPrompt)
	return []router.Registrant{
		dpaiIF.Provide(svc),
	}
}
