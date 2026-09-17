package chaoxing

import (
	"context"
	"time"

	chaoxingApp "github.com/domye/campus/internal/chaoxing/application"
	chaoxingIF "github.com/domye/campus/internal/chaoxing/interfaces"
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/router"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	svc := chaoxingApp.NewService(
		ctx.ClientFactory.NewChaoxingClient(time.Duration(ctx.Config.Chaoxing.Timeout)*time.Second),
		ctx.Repos.ExtSysUserCred,
		ctx.CredResolver,
		ctx.Recorder,
	)
	// 对外暴露：路由 + user 的绑定注册表。
	ctx.ProvideBinder(extSysUserCache.ChaoxingSysCode, chaoxingBinder{svc})
	return []router.Registrant{chaoxingIF.Provide(svc)}
}

// chaoxingBinder 把学习通绑定能力适配为 userDomain.SystemBinder。
type chaoxingBinder struct{ svc *chaoxingApp.Service }

func (b chaoxingBinder) Bind(ctx context.Context, userID, account, password string) (any, *apperror.AppError) {
	if err := b.svc.BindChaoxing(ctx, userID, account, password); err != nil {
		return nil, apperror.NewAppError(apperror.ErrCodeBindFailed, "绑定失败: "+err.Error())
	}
	return map[string]any{"message": "绑定成功"}, nil
}
