package dpai

import (
	"github.com/domye/campus/internal/di"
	dpaiApp "github.com/domye/campus/internal/dpai/application"
	dpaiIF "github.com/domye/campus/internal/dpai/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	// 安工小智上游为校内域名，恒经智慧校园 VPN 隧道（每用户智慧校园会话）访问。
	rt := dpaiApp.NewVPNTransport(ctx.ClientFactory.SharedTransport(), ctx.VpnCasSvc, ctx.CredResolver)
	dc := ctx.ClientFactory.NewDpaiClient(rt, ctx.Config.Dpai.BaseURL, ctx.Config.Dpai.AccessToken, ctx.Config.Dpai.AppID)
	svc := dpaiApp.NewService(dc, ctx.Repos.DpaiSession, ctx.Config.Dpai.SystemPrompt)
	return []router.Registrant{
		dpaiIF.Provide(svc),
	}
}
