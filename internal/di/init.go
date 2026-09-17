package di

import (
	"fmt"
	"strings"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/shared/oplog"
	userDomain "github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/router"
	"github.com/domye/campus/storage/redis"
)

// Init initializes the DI container from an explicit production module set.
//
// 装配分两步：先建共享内核（repos / 日志 / 凭证解析器），再按 composition.Modules()
// 的声明顺序遍历模块——提供方模块在自己的 Register 中填充 Context 的跨模块能力槽位，
// 消费方模块随后读取。遍历结束后校验槽位完整性，缺失时返回错误。
func Init(in *Input, modules ...Module) (*Result, error) {
	// Build repos
	rc := redis.NewClient(in.Redis)
	repos := BuildRepositories(in.DB, rc)

	// Build shared logger & recorder
	logger.NewLogger(repos.Log)
	recorder := oplog.NewRecorder()

	ctx := &Context{
		Background:    NewBackgroundWorkers(),
		Redis:         in.Redis,
		Config:        in.Config,
		Shutdown:      in.Shutdown,
		ClientFactory: in.ClientFactory,
		Templates:     in.Templates,
		Recorder:      recorder,
		Repos:         repos,
		PerfSvc:       in.PerfSvc,
		binders:       make(map[string]userDomain.SystemBinder),
	}
	// 凭证解析器是内核原语（无模块归属），在遍历模块前就绪。
	ctx.CredResolver = credential.NewResolver(repos.ExtSysUser)

	// Build all modules
	var registrants []router.Registrant
	for _, m := range modules {
		registrants = append(registrants, m.Register(ctx)...)
	}

	if missing := ctx.missingSlots(); len(missing) > 0 {
		return nil, fmt.Errorf("跨模块能力未装配: %s（检查 composition.Modules() 中提供方是否排在消费方之前）",
			strings.Join(missing, ", "))
	}

	return &Result{
		Registrants: registrants,
		Recorder:    recorder,
		Background:  ctx.Background,
	}, nil
}
