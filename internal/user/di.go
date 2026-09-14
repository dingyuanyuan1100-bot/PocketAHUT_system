package user

import (
	"github.com/domye/campus/internal/di"
	userIF "github.com/domye/campus/internal/user/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{
		userIF.Provide(&userIF.ProvideDeps{
			Recorder:           ctx.Recorder,
			MailSvc:            ctx.Services.MailSvc,
			Binders:            ctx.Services.Binders,
			Shutdown:           ctx.Shutdown,
			UserRepo:           &ctx.Repos.User,
			UserSessionRepo:    &ctx.Repos.UserSession,
			UserTaskConfigRepo: &ctx.Repos.UserTaskConfig,
			ExtSysUserRepo:     ctx.Repos.ExtSysUser,
			JWTSecret:          ctx.Config.Auth.JWTSecret,
			RegisterBackground: ctx.Background.Register,
		}),
	}
}
