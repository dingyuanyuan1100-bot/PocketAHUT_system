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
	// 邮箱验证码服务唯一消费者是本模块，故在此构造而不放进共享内核，避免"共享服务只有一个消费者"的空接缝。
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
