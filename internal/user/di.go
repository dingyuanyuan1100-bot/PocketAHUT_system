package user

import (
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/internal/mail"
	userIF "github.com/domye/campus/internal/user/interfaces"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	mailSvc, err := mail.NewService(
		ctx.Config,
		ctx.ClientFactory.MailClient(),
		ctx.Templates.VerificationCode,
		ctx.Repos.MailCache,
		ctx.Repos.User,
	)
	if err != nil {
		logger.FatalLog("初始化邮箱验证码服务失败: " + err.Error())
	}

	return []router.Registrant{
		userIF.Provide(&userIF.ProvideDeps{
			Recorder:           ctx.Recorder,
			MailSvc:            mailSvc,
			Shutdown:           ctx.Shutdown,
			UserRepo:           &ctx.Repos.User,
			UserSessionRepo:    &ctx.Repos.UserSession,
			UserTaskConfigRepo: &ctx.Repos.UserTaskConfig,
			SysCredRepo:        ctx.Repos.ExtSysUserCred,
			Binders:            ctx.Binders(),
			JWTSecret:          ctx.Config.Auth.JWTSecret,
			RegisterBackground: ctx.Background.Register,
		}),
	}
}
