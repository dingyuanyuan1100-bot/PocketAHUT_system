package user

import (
	"github.com/domye/campus/internal/di"
	userIF "github.com/domye/campus/internal/user/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "user", OwnerPath: "internal/user",
		Access:     []di.AccessScope{di.AccessPublic, di.AccessAuthenticated},
		DataScopes: []di.DataScope{di.DataUserBound, di.DataCredential},
		Effects:    []di.EffectClass{di.EffectRead, di.EffectLocalMutation, di.EffectUpstreamMutation},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{
		userIF.Provide(&userIF.ProvideDeps{
			Recorder:           ctx.Recorder,
			MailSvc:            ctx.Services.MailSvc,
			DormSvc:            ctx.Services.DormSvc,
			JwxtSvc:            ctx.Services.JwxtSvc,
			VpnCasSvc:          ctx.Services.VpnCasSvc,
			ChaoxingSvc:        ctx.Services.ChaoxingSvc,
			Shutdown:           ctx.Shutdown,
			UserRepo:           &ctx.Repos.User,
			UserSessionRepo:    &ctx.Repos.UserSession,
			UserTaskConfigRepo: &ctx.Repos.UserTaskConfig,
			ExtSysUserRepo:     ctx.Repos.ExtSysUser,
			JWTSecret:          ctx.Config.Auth.JWTSecret,
		}),
	}
}
