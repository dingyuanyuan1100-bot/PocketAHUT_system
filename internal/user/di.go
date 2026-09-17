package user

import (
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/internal/mail"
	userIF "github.com/domye/campus/internal/user/interfaces"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/router"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

type Module struct{}

// requiredBinders user 模块对外提供的绑定入口所依赖的外部系统。
// 新增可绑定系统时必须同步在这里登记，否则启动即失败。
var requiredBinders = []string{
	extSysUserCache.DormSysCode,
	extSysUserCache.JwxtSysCode,
	extSysUserCache.ChaoxingSysCode,
	extSysUserCache.VpnCasSysCode,
}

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

	// 绑定能力由各提供方模块登记；此处按必需 sysCode 校验完整性，
	// 缺提供方即启动失败（否则会退化为用户绑定时才报「不支持的系统类型」）。
	binders, err := ctx.Binders(requiredBinders...)
	if err != nil {
		logger.FatalLog("绑定注册表不完整: " + err.Error() +
			"（检查 composition.Modules() 中提供方是否排在 user 之前）")
	}

	return []router.Registrant{
		userIF.Provide(&userIF.ProvideDeps{
			Recorder:           ctx.Recorder,
			MailSvc:            mailSvc,
			Binders:            binders,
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
